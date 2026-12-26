// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The entry point behaves as abi/go's: the Context attached or made by
//! running kiln, the errors, the editions and the parameters.

mod common;

use common::{canned, env_lock, request, serve, set_env, summary};
use kiln_abi::google::protobuf::compiler::{CodeGeneratorRequest, Version};
use kiln_abi::google::protobuf::{DescriptorProto, Edition, FieldDescriptorProto, FileDescriptorProto};
use kiln_abi::plugin::{
    DEFAULT_MAXIMUM_EDITION, DEFAULT_MINIMUM_EDITION, Error, NO_KILN, Options, new_gen, strip_context,
};
use prost::Message;

#[test]
fn attached() {
    let _lock = env_lock();
    set_env("KILN", std::env::temp_dir().join("no-kiln-here"));
    let resp = serve(&Options::default(), &request(Some(&canned("attached"))), summary);
    assert_eq!(resp.error, None);
    assert_eq!(resp.file.len(), 1);
    assert_eq!(resp.file[0].content(), "attached 2024 EDITION_2024 1 M");
    assert_eq!(
        (resp.minimum_edition(), resp.maximum_edition()),
        (DEFAULT_MINIMUM_EDITION as i32, DEFAULT_MAXIMUM_EDITION as i32)
    );
    assert_eq!(resp.supported_features(), 3);
}

#[test]
fn no_kiln() {
    let _lock = env_lock();
    let empty = std::env::temp_dir().join(format!("kiln-abi-empty-{}", std::process::id()));
    std::fs::create_dir_all(&empty).unwrap();
    let path = std::env::var_os("PATH").unwrap_or_default();
    set_env("KILN", "");
    set_env("PATH", &empty);
    let resp = serve(&Options::default(), &request(None), summary);
    set_env("PATH", path);
    assert!(resp.error().contains(NO_KILN), "error {:?}", resp.error());
    assert_eq!(Error::NoKiln.to_string(), NO_KILN);
    set_env("KILN", empty.join("kiln"));
    let resp = serve(&Options::default(), &request(None), summary);
    assert!(resp.error().starts_with("KILN is ") && resp.error().contains("which is no program"), "{:?}", resp.error());
    // A plugin that does not ask for the graph needs no kiln.
    let resp = serve(&Options::default(), &request(None), |g| {
        g.write("a", "");
        Ok(())
    });
    assert_eq!((resp.error, resp.file.len()), (None, 1));
}

#[test]
fn options_and_errors() {
    let o = Options { maximum_edition: Edition::Edition2023, ..Options::default() };
    let resp = serve(&o, &request(None), |_| Err("no go_package".into()));
    assert_eq!(resp.error(), "no go_package");
    assert_eq!((resp.minimum_edition(), resp.maximum_edition()), (Edition::Proto2 as i32, Edition::Edition2023 as i32));
    let resp = serve(&Options::default(), &request(None), |g| {
        g.write("a", "");
        g.write("a", "");
        Ok(())
    });
    assert!(resp.error().contains("wrote a twice") && resp.file.is_empty(), "{:?}", resp.error());
    let keep = Options { keep_duplicates: true, ..Default::default() };
    let resp = serve(&keep, &request(None), |g| {
        g.write("a", "");
        g.write("a", "");
        Ok(())
    });
    assert!(resp.error.is_none() && resp.file.len() == 2, "{:?}", resp.error());
    let err = Options::default().serve(&b"garbage"[..], &mut Vec::new(), summary).unwrap_err();
    assert!(err.to_string().starts_with("stdin holds no CodeGeneratorRequest"), "{err}");
    let mut bad = canned("9");
    bad.ir_format = "kiln.ir.v2".into();
    let resp = serve(&Options::default(), &request(Some(&bad)), summary);
    assert!(resp.error().contains("kiln 9 sent kiln.ir.v2"), "{:?}", resp.error());
}

#[test]
fn no_editions() {
    let o = Options { no_editions: true, maximum_edition: Edition::Edition2023, ..Options::default() };
    let resp = serve(&o, &request(None), |_| Ok(()));
    assert_eq!(resp.supported_features(), 1);
    assert_eq!((resp.minimum_edition, resp.maximum_edition), (None, None));
}

#[test]
fn strip_and_new_gen() {
    let req = request(Some(&canned("attached")));
    let stripped = strip_context(&req).unwrap();
    assert!(stripped.len() < req.len());
    assert_eq!(
        CodeGeneratorRequest::decode(stripped.as_slice()).unwrap(),
        CodeGeneratorRequest::decode(req.as_slice()).unwrap()
    );
    assert_eq!(strip_context(&stripped).unwrap(), stripped);
    assert!(!new_gen(&req).unwrap().attached());
    assert!(strip_context(b"\xff").is_err());
    // An unknown group stays, as any unknown field does, and as in abi/go.
    let group = [0x12, 0x01, b'x', 0xa3, 0x01, 0xa4, 0x01];
    assert_eq!(strip_context(&group).unwrap(), group);
}

#[test]
fn params_files_and_compiler() {
    let mut req = CodeGeneratorRequest::decode(request(None).as_slice()).unwrap();
    req.parameter = Some(" k=v , flag,k=w,,x=a=b".into());
    req.compiler_version =
        Some(Version { major: Some(6), minor: Some(31), patch: Some(1), suffix: Some("rc1".into()) });
    let resp = serve(&Options::default(), &req.encode_to_vec(), |g| {
        let p = g.params();
        assert_eq!((p["k"].as_str(), p["flag"].as_str(), p["x"].as_str(), p.len()), ("w", "", "a=b", 3));
        assert_eq!(g.compiler(), "protoc v6.31.1-rc1");
        assert!(!g.attached());
        assert_eq!(g.edition("a.proto"), Edition::Edition2024);
        assert_eq!(g.edition("none.proto"), Edition::Unknown);
        assert_eq!(g.files().len(), 1);
        assert_eq!(g.file("a.proto").unwrap().package(), "a");
        Ok(())
    });
    assert_eq!(resp.error, None);
    let resp = serve(&Options::default(), &request(Some(&canned("0.4.0"))), |g| {
        assert_eq!(g.compiler(), "kiln v0.4.0");
        assert!(g.attached());
        Ok(())
    });
    assert_eq!(resp.error, None);
    let resp = serve(&Options::default(), &request(Some(&canned(""))), |g| {
        assert_eq!(g.compiler(), "");
        Ok(())
    });
    assert_eq!(resp.error, None);
}

#[test]
fn files_that_do_not_link() {
    let file = |name: &str, deps: &[&str], field_type: &str| FileDescriptorProto {
        name: Some(name.into()),
        package: Some("p".into()),
        dependency: deps.iter().map(|d| d.to_string()).collect(),
        message_type: vec![DescriptorProto {
            name: Some("M".into()),
            field: vec![FieldDescriptorProto {
                name: Some("f".into()),
                type_name: Some(field_type.into()),
                ..Default::default()
            }],
            ..Default::default()
        }],
        ..Default::default()
    };
    let cases = [
        (vec![file("a.proto", &[], ".p.M")], ""),
        (vec![file("a.proto", &[], "M")], ""),
        (vec![file("a.proto", &["b.proto"], ".p.M")], "a.proto imports b.proto, which the request does not hold"),
        (vec![file("a.proto", &[], ".p.N")], "a.proto: p.M.f names .p.N, which no file of the request declares"),
        (vec![file("a.proto", &[], ".p.M"), file("a.proto", &[], ".p.M")], "a.proto is given twice"),
    ];
    for (files, want) in cases {
        let req = CodeGeneratorRequest { proto_file: files, ..Default::default() };
        let got = Options::default().serve(req.encode_to_vec().as_slice(), &mut Vec::new(), |_| Ok(()));
        match got {
            Ok(()) => assert_eq!(want, ""),
            Err(e) => assert_eq!(e.to_string(), format!("the request's files do not link: {want}")),
        }
    }
    let req = CodeGeneratorRequest { file_to_generate: vec!["x.proto".into()], ..Default::default() };
    let err = Options::default().serve(req.encode_to_vec().as_slice(), &mut Vec::new(), |_| Ok(())).unwrap_err();
    assert_eq!(err.to_string(), "the request asks for x.proto, which it does not hold");
}
