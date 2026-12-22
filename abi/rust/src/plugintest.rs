// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Runs a plugin's generator in a Rust test, on the request kiln sends it.
//!
//! [`request`] runs the kiln program on a directory of protos, as
//! "kiln --emit=plugin-request" does, so the request is the one kiln makes,
//! with the API graph and the facts attached. kiln is found as the plugin
//! finds it: `KILN`, or else PATH.
//!
//! [`cases`] reads the test cases in the layout that "kiln plugin test" uses:
//!
//! ```text
//! testdata/
//!   NAME/        one case
//!     proto/     the protos; each is a file to generate
//!     imports/   protos that those import, and that are not generated (optional)
//!     params     the parameter string, such as "lang=go" (optional)
//!     golden/    what the plugin writes for them
//! ```
//!
//! A test of a plugin then reads:
//!
//! ```no_run
//! # use kiln_abi::plugin::{Gen, GenResult, Options};
//! # fn generate(_: &Gen) -> GenResult { Ok(()) }
//! use kiln_abi::{golden, plugintest};
//!
//! for c in plugintest::cases("testdata") {
//!     let req = plugintest::request_with(&c.protos, &c.param, &c.imports);
//!     let got = plugintest::generate(&Options::default(), &req, generate);
//!     golden::check(&c.golden, &got);
//!     golden::same(&got, &plugintest::generate(&Options::default(), &req, generate));
//! }
//! ```
//!
//! The functions panic when something fails, as a test should.

use crate::google::protobuf::Edition;
use crate::google::protobuf::compiler::code_generator_response::Feature;
use crate::google::protobuf::compiler::{CodeGeneratorRequest, CodeGeneratorResponse};
use crate::plugin::{GenResult, Options, find_kiln};
use crate::pluginv1::{Attachment, KILN_CONTEXT_FIELD};
use crate::{sys, wire};
use prost::Message;
use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::process::Command;

/// One test case: protos, a parameter, and the files the plugin should write.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Case {
    /// The case's directory name.
    pub name: String,
    /// The directory of the protos.
    pub protos: PathBuf,
    /// The parameter string, from the file params, trimmed.
    pub param: String,
    /// The directory of the files the plugin should write.
    pub golden: PathBuf,
    /// The directory of the protos that the case's protos import and that
    /// are not files to generate, when the case has one.
    pub imports: Option<PathBuf>,
}

/// Returns the cases under root, in name order: every directory in it that
/// has a proto directory. It panics when there is none.
#[track_caller]
pub fn cases(root: impl AsRef<Path>) -> Vec<Case> {
    let root = root.as_ref();
    let mut dirs: Vec<PathBuf> = std::fs::read_dir(root)
        .map(|entries| entries.filter_map(|e| Some(e.ok()?.path())).filter(|d| d.join("proto").is_dir()).collect())
        .unwrap_or_default();
    if dirs.is_empty() {
        panic!("no test cases in {}: each is a directory NAME/proto", root.display());
    }
    dirs.sort();
    dirs.into_iter()
        .map(|dir| {
            let param = match std::fs::read_to_string(dir.join("params")) {
                Ok(p) => p.trim().to_owned(),
                Err(e) if e.kind() == std::io::ErrorKind::NotFound => String::new(),
                Err(e) => panic!("{}: {e}", dir.join("params").display()),
            };
            let name = dir.file_name().unwrap_or_default().to_string_lossy().into_owned();
            let imports = Some(dir.join("imports")).filter(|d| d.is_dir());
            Case { name, protos: dir.join("proto"), param, golden: dir.join("golden"), imports }
        })
        .collect()
}

/// Compiles the protos in dir with kiln and returns the encoded request kiln
/// sends a plugin for them, with param as its parameter. Every proto in dir is
/// a file to generate. The Context names no version of kiln, as in "kiln plugin
/// test", so golden files do not change with it. kiln runs in the current
/// directory, so a kiln.yaml there applies. It panics when kiln is not
/// installed, or the protos do not compile.
#[track_caller]
pub fn request(dir: impl AsRef<Path>, param: &str) -> Vec<u8> {
    request_with(dir, param, None::<&Path>)
}

/// Does what [`request`] does, and lets the protos import those in the
/// directories imports, which are not generated; [`Case::imports`] fits as it is.
#[track_caller]
pub fn request_with(dir: impl AsRef<Path>, param: &str, imports: impl IntoIterator<Item: AsRef<Path>>) -> Vec<u8> {
    let kiln = find_kiln().unwrap_or_else(|e| panic!("{e}"));
    let tmp = sys::TempDir::new("kiln-plugintest-").unwrap_or_else(|e| panic!("{e}"));
    let out = tmp.path().join("request.binpb");
    let mut cmd = Command::new(&kiln);
    cmd.arg(format!("--emit=plugin-request={}", out.display()));
    for i in imports {
        cmd.arg("-I").arg(dir.as_ref()).arg("-I").arg(i.as_ref());
    }
    cmd.arg(dir.as_ref());
    match sys::run_merged(cmd) {
        (Ok(s), _) if s.success() => {}
        (status, said) => {
            let why = status.map_or_else(|e| e.to_string(), sys::exit_text);
            panic!("{} could not compile {} ({why}):\n{said}", kiln.display(), dir.as_ref().display())
        }
    }
    let data =
        std::fs::read(&out).unwrap_or_else(|e| panic!("{} wrote no request; it may be too old: {e}", kiln.display()));
    CodeGeneratorRequest::decode(data.as_slice()).unwrap_or_else(|e| panic!("{e}"));
    let Some(mut context) = Attachment::decode(data.as_slice()).ok().and_then(|a| a.kiln_context) else {
        panic!("{} wrote a request with no Context", kiln.display());
    };
    context.kiln_version.clear();
    let mut req = known_fields(&data, !param.is_empty());
    if !param.is_empty() {
        wire::put_bytes(&mut req, 2, param.as_bytes());
    }
    wire::put_bytes(&mut req, KILN_CONTEXT_FIELD, &context.encode_to_vec());
    req
}

/// Returns req without kiln's Context, as protoc and buf send it. A plugin
/// that reads the graph then runs kiln for it.
#[track_caller]
pub fn detach(req: &[u8]) -> Vec<u8> {
    CodeGeneratorRequest::decode(req).unwrap_or_else(|e| panic!("{e}"));
    known_fields(req, false)
}

/// Returns the fields of an encoded request that CodeGeneratorRequest
/// declares, as they are encoded, without the parameter when drop_param is
/// set. Nothing inside them changes, so custom options stay.
fn known_fields(req: &[u8], drop_param: bool) -> Vec<u8> {
    let mut out = Vec::new();
    for f in wire::fields(req).unwrap_or_else(|e| panic!("{e}")) {
        if matches!(f.number, 1 | 3 | 15 | 17) || (f.number == 2 && !drop_param) {
            out.extend_from_slice(f.raw);
        }
    }
    out
}

/// Runs f on req as a plugin with options runs, and returns the files it
/// wrote by name. An error in the response panics, and so does a file to
/// generate in an edition that options do not support, as protoc, buf and
/// kiln then refuse the output.
#[track_caller]
pub fn generate<F: FnOnce(&crate::plugin::Gen) -> GenResult>(
    options: &Options,
    req: &[u8],
    f: F,
) -> BTreeMap<String, String> {
    let mut out = Vec::new();
    options.serve(req, &mut out, f).unwrap_or_else(|e| panic!("{e}"));
    let resp = CodeGeneratorResponse::decode(out.as_slice()).unwrap_or_else(|e| panic!("{e}"));
    if let Some(e) = &resp.error {
        panic!("the plugin failed: {e}");
    }
    if let Some(why) = refused(req, &resp) {
        panic!("{why}");
    }
    resp.file.into_iter().map(|f| (f.name.unwrap_or_default(), f.content.unwrap_or_default())).collect()
}

/// Returns why protoc, buf and kiln would refuse resp for req: a file to
/// generate is in an edition that resp does not claim.
fn refused(req: &[u8], resp: &CodeGeneratorResponse) -> Option<String> {
    let r = CodeGeneratorRequest::decode(req).ok()?;
    let editions = resp.supported_features() & Feature::SupportsEditions as u64 != 0;
    let name = |e: i32| Edition::try_from(e).map_or_else(|_| e.to_string(), |e| e.as_str_name().to_owned());
    r.proto_file
        .iter()
        .filter(|f| r.file_to_generate.iter().any(|g| g == f.name()) && f.syntax() == "editions")
        .find(|f| !editions || f.edition.unwrap_or(0) < resp.minimum_edition() || f.edition.unwrap_or(0) > resp.maximum_edition())
        .map(|f| {
            format!(
                "the plugin supports the editions from {} to {}, and {} is in {}, so protoc, buf and kiln refuse its output",
                name(resp.minimum_edition()),
                name(resp.maximum_edition()),
                f.name(),
                name(f.edition.unwrap_or(0))
            )
        })
}
