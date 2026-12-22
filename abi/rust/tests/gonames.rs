// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! gonames gives the names of protogen, which abi/go wrote into
//! abi/testdata/gonames/names.json for the request beside it.

mod common;

use kiln_abi::gonames::{Names, sanitized};
use kiln_abi::google::protobuf::compiler::CodeGeneratorRequest;
use kiln_abi::naming::go_pb_name;
use prost::Message;
use std::collections::BTreeMap;

fn request() -> Vec<u8> {
    std::fs::read(common::testdata("gonames/request.binpb")).unwrap()
}

/// Returns what gonames says for one key of names.json, in its form.
fn ours(n: &Names, kind: &str, name: &str) -> Option<String> {
    let (scope, last) = name.rsplit_once('.').unwrap_or(("", name));
    Some(match kind {
        "file" => {
            let f = n.file(name)?;
            format!("{} {} {} {}", f.import_path, f.package_name, f.filename_prefix, f.descriptor)
        }
        "message" => n.message(name)?.to_string(),
        "enum" => n.enum_type(name)?.to_string(),
        "value" => match n.enum_value_alias(scope, last) {
            Some(alias) => format!("{} {}", n.enum_value(scope, last)?, alias.name),
            None => n.enum_value(scope, last)?.to_string(),
        },
        "field" => format!("{} {}", n.field(scope, last)?, n.oneof_wrapper(scope, last)?),
        "oneof" => format!("{} {}", n.oneof(scope, last)?, n.oneof_interface(scope, last)?),
        "extension" => format!("{} {}", n.extension(name)?, go_pb_name(last)),
        "service" => n.service(name)?.to_owned(),
        "method" => n.method(scope, last)?.to_owned(),
        _ => return None,
    })
}

#[test]
fn names_of_protogen() {
    let names = Names::new(&request()).unwrap();
    let text = std::fs::read_to_string(common::testdata("gonames/names.json")).unwrap();
    let want: BTreeMap<String, String> = serde_json::from_str(&text).unwrap();
    assert!(want.len() > 60, "only {} names", want.len());
    for (key, want) in &want {
        let (kind, name) = key.split_once(' ').unwrap();
        assert_eq!(ours(&names, kind, name).as_deref(), Some(want.as_str()), "{key}");
    }
}

/// Returns the request with another parameter.
fn with(param: &str) -> Vec<u8> {
    let mut req = CodeGeneratorRequest::decode(request().as_slice()).unwrap();
    req.parameter = Some(param.to_owned());
    req.encode_to_vec()
}

#[test]
fn parameters() {
    const EXT: &str = "Mtricky/v1/ext.proto=example.com/tricky/ext";
    let n = Names::new(&with(&format!("{EXT};extpb,paths=source_relative"))).unwrap();
    let f = n.file("tricky/v1/ext.proto").unwrap();
    assert_eq!((f.package_name.as_str(), f.filename_prefix.as_str()), ("extpb", "tricky/v1/ext"));
    assert_eq!(n.output("tricky/v1/ext.pb.go").unwrap(), "tricky/v1/ext.pb.go");

    let n = Names::new(&with(&format!("{EXT},module=example.com/tricky"))).unwrap();
    let f = n.file("tricky/v1/tricky.proto").unwrap();
    assert_eq!(f.filename_prefix, "example.com/tricky/v1/tricky");
    assert_eq!(n.output(&format!("{}.pb.go", f.filename_prefix)).unwrap(), "v1/tricky.pb.go");
    assert!(n.output("example.org/other/x.pb.go").is_err());
    assert!(n.file("not/there.proto").is_none() && n.message("tricky.v1.Nobody").is_none());

    for (param, want) in [
        ("", "has no Go import path"),
        ("Mtricky/v1/ext.proto=ext", "neither a dot nor a slash"),
        ("Mtricky/v1/ext.proto=a/b,paths=both", "unknown path type"),
        ("Mtricky/v1/ext.proto=a/b,module=a,paths=source_relative", "module= cannot be used"),
        ("Mtricky/v1/ext.proto=example.com/tricky/v1", "has two names"),
    ] {
        let err = Names::new(&with(param)).err().map(|e| e.to_string()).unwrap_or_default();
        assert!(err.contains(want), "{param:?}: {err:?}, want {want:?}");
    }
}

#[test]
fn case() {
    for (input, want) in [
        ("author_id", "AuthorId"),
        ("_x", "XX"),
        ("foo_2bar", "Foo_2Bar"),
        ("Book.detail", "BookDetail"),
        ("Book.Inner", "Book_Inner"),
        ("a__b", "A_B"),
        ("pet_id", "PetId"),
        ("photo_url", "PhotoUrl"),
    ] {
        assert_eq!(go_pb_name(input), want, "go_pb_name({input:?})");
    }
    for (input, want) in [("my-pkg", "my_pkg"), ("go", "_go"), ("v1", "v1"), ("1x", "_1x")] {
        assert_eq!(sanitized(input), want, "sanitized({input:?})");
    }
}
