// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! What the tests share: where the shared test data is, a request, and a
//! plugin that writes what it was given, as in the tests of abi/go.
#![allow(dead_code)]

use kiln_abi::factsv1;
use kiln_abi::google::protobuf::compiler::{CodeGeneratorRequest, CodeGeneratorResponse};
use kiln_abi::google::protobuf::{DescriptorProto, Edition, FileDescriptorProto};
use kiln_abi::irv1;
use kiln_abi::plugin::{Gen, GenResult, Options};
use kiln_abi::pluginv1::{Attachment, Context, File};
use prost::Message;
use std::path::{Path, PathBuf};
use std::sync::{Mutex, MutexGuard};

/// Returns the path of a file in abi/testdata, which the tests of abi/go
/// read too. Under Bazel, KILN_ABI_TESTDATA says where it is.
pub fn testdata(name: &str) -> PathBuf {
    match std::env::var_os("KILN_ABI_TESTDATA") {
        Some(dir) => PathBuf::from(dir).join(name),
        None => Path::new(env!("CARGO_MANIFEST_DIR")).join("../testdata").join(name),
    }
}

/// Serializes the tests that change the environment.
pub fn env_lock() -> MutexGuard<'static, ()> {
    static LOCK: Mutex<()> = Mutex::new(());
    LOCK.lock().unwrap_or_else(|e| e.into_inner())
}

/// Sets an environment variable; the caller holds env_lock.
pub fn set_env(key: &str, value: impl AsRef<std::ffi::OsStr>) {
    // SAFETY: every test that reads or writes the environment holds env_lock.
    unsafe { std::env::set_var(key, value) };
}

/// Returns a Context with one file and one fact, as canned in abi/go.
pub fn canned(version: &str) -> Context {
    let graph = irv1::Document {
        version: irv1::VERSION.into(),
        files: vec![irv1::File {
            node: irv1::Node { name: "a.proto".into(), ..Default::default() },
            syntax: "editions".into(),
            edition: "2024".into(),
            ..Default::default()
        }],
    };
    let facts = r#"{"version":"kiln.facts.v1","nodes":[{"kind":"file","name":"a.proto","file":"a.proto","facts":{"t.answer":{"value":42,"source":"derived"}}}]}"#;
    Context {
        kiln_version: version.into(),
        ir_format: irv1::VERSION.into(),
        ir: serde_json::to_vec(&graph).unwrap(),
        facts_format: factsv1::VERSION.into(),
        facts: facts.into(),
        files: vec![
            File { path: "a.proto".into(), edition: Some(Edition::Edition2024 as i32), ..Default::default() },
            File { path: "a.yaml".into(), edition: Some(Edition::Unknown as i32), ..Default::default() },
        ],
    }
}

/// Returns a request for a.proto, in edition 2024, with c attached.
pub fn request(c: Option<&Context>) -> Vec<u8> {
    let f = FileDescriptorProto {
        name: Some("a.proto".into()),
        package: Some("a".into()),
        syntax: Some("editions".into()),
        edition: Some(Edition::Edition2024 as i32),
        message_type: vec![DescriptorProto { name: Some("M".into()), ..Default::default() }],
        ..Default::default()
    };
    let req = CodeGeneratorRequest {
        file_to_generate: vec!["a.proto".into()],
        parameter: Some("a=1,b".into()),
        proto_file: vec![f.clone()],
        source_file_descriptors: vec![f],
        ..Default::default()
    };
    let mut data = req.encode_to_vec();
    if let Some(c) = c {
        data.extend(Attachment { kiln_context: Some(c.clone()) }.encode_to_vec());
    }
    data
}

/// Runs f on input and returns the response.
pub fn serve(o: &Options, input: &[u8], f: impl FnOnce(&Gen) -> GenResult) -> CodeGeneratorResponse {
    let mut out = Vec::new();
    o.serve(input, &mut out, f).unwrap();
    CodeGeneratorResponse::decode(out.as_slice()).unwrap()
}

/// A plugin that writes what it was given: the summary of abi/go's tests.
pub fn summary(g: &Gen) -> GenResult {
    let graph = g.ir()?;
    let facts = g.facts()?;
    let c = g.context()?;
    let index = facts.index();
    let _answer: i64 = index[&factsv1::Name::new("file", "a.proto", "a.proto")].facts["t.answer"].decode()?;
    let params = g.params();
    let line = [
        c.kiln_version.as_str(),
        graph.files[0].edition.as_str(),
        g.edition("a.proto").as_str_name(),
        params["a"].as_str(),
        g.files_to_generate()[0].message_type[0].name(),
    ]
    .join(" ");
    g.write("out.txt", line);
    Ok(())
}
