// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The entry point of a kiln plugin written in Rust.
//!
//! A kiln plugin is an ordinary protoc plugin: a program named
//! `protoc-gen-NAME` that reads a `CodeGeneratorRequest` on stdin and writes
//! a `CodeGeneratorResponse` on stdout. Its `main` is one line:
//!
//! ```no_run
//! use kiln_abi::plugin::{self, Gen, GenResult};
//!
//! fn generate(g: &Gen) -> GenResult {
//!     let graph = g.ir()?;
//!     for f in &graph.files { /* ... */ }
//!     g.write("out.txt", "...");
//!     Ok(())
//! }
//!
//! fn main() {
//!     plugin::run(generate);
//! }
//! ```
//!
//! [`Gen`] gives the request's descriptors, its parameters, and kiln's API
//! graph and facts. When kiln runs the plugin they come with the request.
//! When protoc or buf runs it, `Gen` runs the kiln program on the request's
//! descriptors to get them, so the plugin gives the same output everywhere. A
//! plugin that never asks for them does not need kiln at all.
//!
//! The response says the plugin supports editions, and which. [`Options`]
//! sets the range; by default it is proto2 to edition 2024.

mod cache;
mod compiler;
mod decode;
mod error;
mod kiln;
mod link;
mod run;
mod spawn;
mod strip;
mod version;

pub use cache::{CACHE_ENV, CACHE_LIMIT};
pub use error::{Error, GenResult, NO_KILN};
pub use kiln::{KILN_ENV, find_kiln};
pub use run::{DEFAULT_MAXIMUM_EDITION, DEFAULT_MINIMUM_EDITION, Options, run};
pub use strip::{new_gen, strip_context};
pub use version::check_kiln;

use crate::factsv1;
use crate::google::protobuf::compiler::{CodeGeneratorRequest, code_generator_response};
use crate::google::protobuf::{Edition, FileDescriptorProto};
use crate::irv1;
use crate::pluginv1::Context;
use prost::Message;
use std::cell::{OnceCell, RefCell};
use std::collections::{BTreeMap, HashSet};

/// One run of a plugin: what it was asked, and what it wrote.
pub struct Gen {
    request: CodeGeneratorRequest,
    to_generate: Vec<usize>,
    raw: Vec<u8>,
    min_kiln: &'static str,
    keep_duplicates: bool,
    sent: OnceCell<Option<Context>>,
    context: OnceCell<Result<Context, Error>>,
    ir: OnceCell<Result<irv1::Document, Error>>,
    facts: OnceCell<Result<factsv1::Document, Error>>,
    parts: OnceCell<Parts>,
    no_facts: factsv1::Document,
    out: RefCell<Output>,
}

/// The graph and the facts of each file of the Context, decoded when asked
/// for.
type Parts = Vec<(OnceCell<Result<irv1::File, Error>>, OnceCell<Result<factsv1::Document, Error>>)>;

/// What a plugin wrote.
#[derive(Default)]
struct Output {
    files: Vec<code_generator_response::File>,
    written: HashSet<String>,
    err: Option<Error>,
}

impl Gen {
    /// Reads an encoded request.
    pub(crate) fn new(raw: Vec<u8>) -> Result<Gen, Error> {
        let request = CodeGeneratorRequest::decode(raw.as_slice())
            .map_err(|e| Error::msg(format!("stdin holds no CodeGeneratorRequest: {e}")))?;
        link::check(&request.proto_file).map_err(|e| Error::msg(format!("the request's files do not link: {e}")))?;
        let mut to_generate = Vec::new();
        for name in &request.file_to_generate {
            let i = request.proto_file.iter().position(|f| f.name() == name);
            to_generate
                .push(i.ok_or_else(|| Error::msg(format!("the request asks for {name}, which it does not hold")))?);
        }
        Ok(Gen {
            request,
            to_generate,
            raw,
            min_kiln: "",
            keep_duplicates: false,
            sent: OnceCell::new(),
            context: OnceCell::new(),
            ir: OnceCell::new(),
            facts: OnceCell::new(),
            parts: OnceCell::new(),
            no_facts: factsv1::Document { version: factsv1::VERSION.into(), nodes: Vec::new() },
            out: RefCell::default(),
        })
    }

    /// Returns the request as it came. Its descriptors lack what prost does
    /// not know, such as custom options; [`Gen::raw`] has everything, and the
    /// API graph has the options.
    pub fn request(&self) -> &CodeGeneratorRequest {
        &self.request
    }

    /// Returns the request as it came on stdin, with the Context when kiln
    /// attached one, for a plugin that decodes it with other types.
    pub fn raw(&self) -> &[u8] {
        &self.raw
    }

    /// Returns the descriptors of every file of the request.
    pub fn files(&self) -> &[FileDescriptorProto] {
        &self.request.proto_file
    }

    /// Returns the file at path in the request.
    pub fn file(&self, path: &str) -> Option<&FileDescriptorProto> {
        self.request.proto_file.iter().find(|f| f.name() == path)
    }

    /// Returns the files to generate code for, in the request's order.
    pub fn files_to_generate(&self) -> Vec<&FileDescriptorProto> {
        self.to_generate.iter().map(|&i| &self.request.proto_file[i]).collect()
    }

    /// Returns the parameter string, such as "paths=source_relative,lang=go".
    pub fn param(&self) -> &str {
        self.request.parameter()
    }

    /// Returns the parameters as KEY=VALUE pairs, split at commas. A parameter
    /// with no "=" has the value "". A key given twice keeps its last value.
    pub fn params(&self) -> BTreeMap<String, String> {
        let mut out = BTreeMap::new();
        for p in self.param().split(',').map(str::trim).filter(|p| !p.is_empty()) {
            let (k, v) = p.split_once('=').unwrap_or((p, ""));
            out.insert(k.to_owned(), v.to_owned());
        }
        out
    }

    /// Returns the edition of the file at path in the request: proto2 and
    /// proto3 are `EDITION_PROTO2` and `EDITION_PROTO3`. It is
    /// `EDITION_UNKNOWN` for a file the request does not hold.
    pub fn edition(&self, path: &str) -> Edition {
        match self.file(path) {
            None => Edition::Unknown,
            Some(f) => match f.syntax() {
                "" | "proto2" => Edition::Proto2,
                "proto3" => Edition::Proto3,
                _ => f.edition(),
            },
        }
    }

    /// Adds a file to the response. name is relative to the output directory
    /// and uses forward slashes. Writing one name twice is an error, which the
    /// response reports, unless [`Options::keep_duplicates`] says to leave it
    /// to the host.
    pub fn write(&self, name: impl Into<String>, content: impl Into<String>) {
        let name = name.into();
        let mut out = self.out.borrow_mut();
        if !out.written.insert(name.clone()) && out.err.is_none() && !self.keep_duplicates {
            out.err = Some(Error::msg(format!("the plugin wrote {name} twice")));
        }
        out.files.push(code_generator_response::File {
            name: Some(name),
            content: Some(content.into()),
            ..Default::default()
        });
    }
}
