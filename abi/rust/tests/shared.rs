// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The Rust helpers read what the Go code encodes, and answer with the same
//! bytes. abi/go's TestShared writes abi/testdata/plugin.

mod common;

use common::{serve, summary, testdata};
use kiln_abi::google::protobuf::Edition;
use kiln_abi::google::protobuf::compiler::CodeGeneratorRequest;
use kiln_abi::plugin::Options;
use kiln_abi::pluginv1::Attachment;
use prost::Message;

fn read(name: &str) -> Vec<u8> {
    std::fs::read(testdata(&format!("plugin/{name}"))).unwrap()
}

#[test]
fn request_and_attachment_encode_as_in_go() {
    let req = read("request.binpb");
    assert_eq!(CodeGeneratorRequest::decode(req.as_slice()).unwrap().encode_to_vec(), req);
    let attachment = read("attachment.binpb");
    let a = Attachment::decode(attachment.as_slice()).unwrap();
    assert_eq!(a.encode_to_vec(), attachment);
    let c = a.kiln_context.unwrap();
    assert_eq!(c.kiln_version, "attached");
    assert_eq!(c.files.len(), 2);
    assert_eq!(c.files[0].edition(), Edition::Edition2024);
    // An edition that is set and zero is kept: the field has explicit presence.
    assert_eq!(c.files[1].edition, Some(Edition::Unknown as i32));
    assert!(c.files[0].ir.is_some() && !c.files[0].facts.is_empty(), "the Context says where each file is");
}

#[test]
fn a_file_decodes_alone_as_whole() {
    let _lock = common::env_lock();
    common::set_env("KILN", "no-kiln-is-run");
    let mut indexed = read("request.binpb");
    indexed.extend(read("attachment.binpb"));
    for input in [indexed, common::request(Some(&common::canned("plain")))] {
        serve(&Options::default(), &input, |g| {
            let f = g.ir_file("a.proto")?;
            assert_eq!(f, g.ir()?.file("a.proto"));
            assert_eq!(g.ir_file("b.proto")?, None);
            let facts = g.facts_file("a.proto")?;
            assert_eq!(serde_json::to_string(facts).unwrap(), serde_json::to_string(g.facts()?).unwrap());
            assert!(g.facts_file("b.proto")?.nodes.is_empty());
            Ok(())
        });
    }
}

#[test]
fn response_is_byte_for_byte_that_of_go() {
    let _lock = common::env_lock();
    common::set_env("KILN", "no-kiln-is-run");
    let mut input = read("request.binpb");
    input.extend(read("attachment.binpb"));
    let resp = serve(&Options::default(), &input, summary);
    assert_eq!(resp.file[0].content(), "attached 2024 EDITION_2024 1 M");
    assert_eq!(resp.encode_to_vec(), read("response.binpb"));
}
