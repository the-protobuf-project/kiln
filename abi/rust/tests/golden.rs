// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Golden files, the check of two runs, and the plugintest helpers that need
//! no kiln.

mod common;

use kiln_abi::golden;
use kiln_abi::google::protobuf::compiler::CodeGeneratorRequest;
use kiln_abi::google::protobuf::{Edition, FileDescriptorProto};
use kiln_abi::plugin::Options;
use kiln_abi::plugintest;
use prost::Message;
use std::collections::BTreeMap;

fn files(pairs: &[(&str, &str)]) -> BTreeMap<String, String> {
    pairs.iter().map(|(k, v)| (k.to_string(), v.to_string())).collect()
}

fn temp(name: &str) -> std::path::PathBuf {
    let dir = std::env::temp_dir().join(format!("kiln-abi-{name}-{}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    dir
}

#[test]
fn compare_finds_differences() {
    let dir = temp("golden");
    std::fs::create_dir_all(dir.join("sub")).unwrap();
    for (name, text) in [("same", "x"), ("changed", "one\ntwo\n"), ("sub/gone", "g")] {
        std::fs::write(dir.join(name), text).unwrap();
    }
    let got = golden::compare(&dir, &files(&[("same", "x"), ("changed", "one\nTWO\n"), ("new", "n")])).unwrap();
    let text = got.join("\n");
    for want in [
        "output differs for changed",
        "line 2:\n  want: \"two\"\n  got:  \"TWO\"",
        "unexpected output file new",
        "missing output file sub/gone",
    ] {
        assert!(text.contains(want), "no {want:?} in:\n{text}");
    }
    assert!(!text.contains("same"));
    golden::check(&dir, &files(&[("same", "x"), ("changed", "one\ntwo\n"), ("sub/gone", "g")]));
    let err = golden::compare(&dir.join("none"), &files(&[])).unwrap_err();
    assert!(err.contains("run with KILN_UPDATE=1 to make them"), "{err}");
    std::fs::remove_dir_all(&dir).unwrap();
}

#[test]
fn differences_between_runs() {
    let got = golden::differences(&files(&[("a", "1"), ("b", "2")]), &files(&[("a", "x"), ("c", "3")]));
    assert_eq!(got.len(), 3);
    assert!(got[0].contains("a differs") && got[0].contains("sort the keys"));
    assert!(got[1].contains("b is written on the first run only"));
    assert!(got[2].contains("c is written on the second run only"));
    assert!(golden::differences(&files(&[("a", "1")]), &files(&[("a", "1")])).is_empty());
}

#[test]
fn cases() {
    let root = temp("cases");
    for d in ["b/proto", "a/proto", "notacase"] {
        std::fs::create_dir_all(root.join(d)).unwrap();
    }
    std::fs::write(root.join("b/params"), "x=1\n").unwrap();
    let got = plugintest::cases(&root);
    assert_eq!(got.iter().map(|c| c.name.as_str()).collect::<Vec<_>>(), ["a", "b"]);
    assert_eq!((got[0].param.as_str(), got[1].param.as_str()), ("", "x=1"));
    assert_eq!((got[1].protos.clone(), got[1].golden.clone()), (root.join("b/proto"), root.join("b/golden")));
    std::fs::remove_dir_all(&root).unwrap();
}

#[test]
fn detach_and_generate() {
    let req = common::request(Some(&common::canned("1")));
    let which = |g: &kiln_abi::plugin::Gen| {
        g.write("out.txt", if g.attached() { "attached" } else { "bare" });
        Ok(())
    };
    assert_eq!(plugintest::generate(&Options::default(), &req, which)["out.txt"], "attached");
    let detached = plugintest::detach(&req);
    assert_eq!(plugintest::generate(&Options::default(), &detached, which)["out.txt"], "bare");
    assert_eq!(detached, common::request(None));
}

#[test]
#[should_panic(
    expected = "the plugin supports the editions from EDITION_PROTO2 to EDITION_2023, and a.proto is in EDITION_2024"
)]
fn edition_out_of_range() {
    let req = CodeGeneratorRequest {
        file_to_generate: vec!["a.proto".into()],
        proto_file: vec![FileDescriptorProto {
            name: Some("a.proto".into()),
            syntax: Some("editions".into()),
            edition: Some(Edition::Edition2024 as i32),
            ..Default::default()
        }],
        ..Default::default()
    };
    let o = Options { maximum_edition: Edition::Edition2023, ..Options::default() };
    plugintest::generate(&o, &req.encode_to_vec(), |_| Ok(()));
}

/// Runs kiln, when there is one; kiln's own tests run it on a new plugin.
#[test]
fn request_from_kiln() {
    let _lock = common::env_lock();
    if let Err(e) = kiln_abi::plugin::find_kiln() {
        eprintln!("skipped: {e}");
        return;
    }
    let dir = temp("request");
    std::fs::create_dir_all(&dir).unwrap();
    std::fs::write(dir.join("a.proto"), "syntax = \"proto3\";\npackage a;\nmessage A {}\n").unwrap();
    let data = plugintest::request(&dir, "k=v");
    let req = CodeGeneratorRequest::decode(data.as_slice()).unwrap();
    let a = kiln_abi::pluginv1::Attachment::decode(data.as_slice()).unwrap();
    assert_eq!(a.kiln_context.unwrap().kiln_version, "");
    assert_eq!((req.parameter(), req.file_to_generate.as_slice()), ("k=v", &["a.proto".to_owned()][..]));
    assert_eq!(req.proto_file.len(), 1);
    // A proto in an imports directory is in the request and is not generated.
    let imports = temp("request-imports");
    std::fs::create_dir_all(&imports).unwrap();
    std::fs::write(imports.join("b.proto"), "syntax = \"proto3\";\npackage b;\nmessage B {}\n").unwrap();
    std::fs::write(
        dir.join("a.proto"),
        "syntax = \"proto3\";\npackage a;\nimport \"b.proto\";\nmessage A { b.B b = 1; }\n",
    )
    .unwrap();
    let req = CodeGeneratorRequest::decode(plugintest::request_with(&dir, "", [&imports]).as_slice()).unwrap();
    assert_eq!((req.file_to_generate.as_slice(), req.proto_file.len()), (&["a.proto".to_owned()][..], 2));
    std::fs::remove_dir_all(&imports).unwrap();
    std::fs::remove_dir_all(&dir).unwrap();
}
