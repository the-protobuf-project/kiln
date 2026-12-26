// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Running a plugin: reading the request and writing the response.

use super::{Error, Gen, GenResult};
use crate::google::protobuf::Edition;
use crate::google::protobuf::compiler::CodeGeneratorResponse;
use crate::google::protobuf::compiler::code_generator_response::Feature;
use prost::Message;
use std::io::{self, Read, Write};

/// The oldest edition a plugin supports when its [`Options`] do not say.
pub const DEFAULT_MINIMUM_EDITION: Edition = Edition::Proto2;
/// The newest edition a plugin supports when its [`Options`] do not say.
pub const DEFAULT_MAXIMUM_EDITION: Edition = Edition::Edition2024;

/// How a plugin runs. The default is fine for most.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct Options {
    /// The oldest edition the plugin supports. `Edition::Unknown`, the
    /// default, means [`DEFAULT_MINIMUM_EDITION`]. protoc, buf and kiln refuse
    /// to run the plugin on a file outside the range.
    pub minimum_edition: Edition,
    /// The newest edition the plugin supports, included. `Edition::Unknown`
    /// means [`DEFAULT_MAXIMUM_EDITION`].
    pub maximum_edition: Edition,
    /// Says the plugin supports no editions at all. The response then has
    /// neither `FEATURE_SUPPORTS_EDITIONS` nor a range, as that of a plugin
    /// written before editions, and protoc, buf and kiln refuse a file of an
    /// edition in their words for that. proto2 and proto3 files are not
    /// affected.
    pub no_editions: bool,
    /// The oldest kiln the plugin works with, such as "0.5.0": the first kiln
    /// that sends every member of the graph and facts it reads. Members added
    /// to kiln.ir.v1 and kiln.facts.v1 keep the format, so an older kiln sends
    /// the format the plugin reads without them. When it is set,
    /// [`Gen::context`], and so everything that reads the graph or facts,
    /// fails with an error that names both versions when an older kiln made
    /// the Context. A Context with no version, as `kiln plugin test` makes,
    /// passes, and so does one from a kiln built from a checkout. "" checks
    /// nothing. See [`check_kiln`](super::check_kiln).
    pub minimum_kiln: &'static str,
    /// Hands back every file that the plugin writes under a name it wrote
    /// before, and leaves the name to the host, as a plugin made with protogen
    /// does: protoc fails the run, buf warns and keeps the first. Without it,
    /// a name written twice fails the run in the plugin's words.
    /// `KeepDuplicates` in Go.
    pub keep_duplicates: bool,
}

/// Reads the request from stdin, calls f, and writes the response to stdout,
/// as `Options::default().run(f)` does.
pub fn run<F: FnOnce(&Gen) -> GenResult>(f: F) {
    Options::default().run(f);
}

impl Options {
    /// Reads the request from stdin, calls f, and writes the response to
    /// stdout. An error that f returns goes into the response, where protoc,
    /// buf and kiln report it. When stdin or stdout fail, or stdin holds no
    /// request, it prints why and exits with status 1.
    pub fn run<F: FnOnce(&Gen) -> GenResult>(&self, f: F) {
        if let Err(e) = self.serve(io::stdin().lock(), io::stdout().lock(), f) {
            eprintln!("{}: {e}", crate::header::program_name());
            std::process::exit(1);
        }
    }

    /// Is [`Options::run`] with other streams, for tests.
    pub fn serve<F: FnOnce(&Gen) -> GenResult>(
        &self,
        mut input: impl Read,
        mut output: impl Write,
        f: F,
    ) -> Result<(), Error> {
        let mut data = Vec::new();
        input.read_to_end(&mut data).map_err(|e| Error::msg(e.to_string()))?;
        let mut g = Gen::new(data)?;
        g.min_kiln = self.minimum_kiln;
        g.keep_duplicates = self.keep_duplicates;
        let mut resp =
            CodeGeneratorResponse { supported_features: Some(Feature::Proto3Optional as u64), ..Default::default() };
        if !self.no_editions {
            resp.supported_features = Some(Feature::Proto3Optional as u64 | Feature::SupportsEditions as u64);
            resp.minimum_edition = Some(or(self.minimum_edition, DEFAULT_MINIMUM_EDITION) as i32);
            resp.maximum_edition = Some(or(self.maximum_edition, DEFAULT_MAXIMUM_EDITION) as i32);
        }
        let result = f(&g);
        let out = g.out.into_inner();
        match (result, out.err) {
            (Err(e), _) => resp.error = Some(e.to_string()),
            (Ok(()), Some(e)) => resp.error = Some(e.to_string()),
            (Ok(()), None) => resp.file = out.files,
        }
        output.write_all(&resp.encode_to_vec()).and_then(|()| output.flush()).map_err(|e| Error::msg(e.to_string()))
    }
}

/// Returns e, or def when e is `Edition::Unknown`.
fn or(e: Edition, def: Edition) -> Edition {
    if e == Edition::Unknown { def } else { e }
}
