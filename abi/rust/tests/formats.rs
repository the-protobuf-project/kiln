// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! kiln.ir.v1 and kiln.facts.v1: what kiln writes is decoded and encoded
//! again, and nothing may be lost. abi/testdata/formats holds kiln's output
//! for two APIs (kiln's TestFormatsGolden keeps it current); in a checkout of
//! kiln, the golden file of kiln's own IR export is read too.

mod common;

use kiln_abi::{factsv1, irv1};
use serde::Serialize;
use serde::de::DeserializeOwned;
use std::path::Path;

/// Decodes the file at path as T, encodes it again, and compares the two as
/// JSON values.
fn round_trip<T: DeserializeOwned + Serialize>(path: &Path) -> T {
    let text = std::fs::read_to_string(path).unwrap_or_else(|e| panic!("{}: {e}", path.display()));
    let doc: T = serde_json::from_str(&text).unwrap_or_else(|e| panic!("{}: {e}", path.display()));
    let want: serde_json::Value = serde_json::from_str(&text).unwrap();
    let got = serde_json::to_value(&doc).unwrap();
    assert!(want == got, "{} changes when it is decoded and encoded again", path.display());
    doc
}

#[test]
fn ir() {
    for name in ["library", "editions"] {
        let doc: irv1::Document = round_trip(&common::testdata(&format!("formats/{name}.ir.json")));
        assert_eq!(doc.version, irv1::VERSION);
    }
    let editions: irv1::Document = round_trip(&common::testdata("formats/editions.ir.json"));
    let syntaxes: Vec<(&str, &str)> = editions.files.iter().map(|f| (f.syntax.as_str(), f.edition.as_str())).collect();
    for want in [("proto2", ""), ("proto3", ""), ("editions", "2023"), ("editions", "2024")] {
        assert!(syntaxes.contains(&want), "no {want:?} in {syntaxes:?}");
    }
}

/// The members that only an OpenAPI document or a GraphQL schema has: some of
/// them are read, and the document is written again with the same values.
/// The bytes are not the same where a value of an extension is an object or a
/// list: kiln indents it, and a declaration reads it through `serde(flatten)`,
/// which gives it back without white space.
#[test]
fn source() {
    let path = common::testdata("formats/source.ir.json");
    let doc: irv1::Document = round_trip(&path);
    let file = &doc.files[0];
    let info = file.info.as_ref().unwrap();
    assert_eq!((info.title.as_str(), file.servers.len(), file.security_schemes.len()), ("Pets", 2, 4));
    assert_eq!(file.servers[0].variables[0].r#enum, ["api", "test"]);
    assert_eq!(file.security_schemes[3].flows[0].flow, "clientCredentials");
    assert_eq!(file.scalars[0].node.name, "pets.UUID");
    let pet = &file.messages[0];
    assert_eq!((pet.node.source_name.as_str(), pet.source_kind.as_str(), pet.implements.len()), ("pet", "object", 1));
    assert!(file.messages[1].synthetic);
    let owner: serde_json::Value = serde_json::from_str(pet.node.source_extensions[1].value.get()).unwrap();
    assert_eq!(owner["on_call"][1], 2);
    // Read on its own, a value is the text it was written in.
    let own: irv1::SourceExtension = serde_json::from_str(r#"{"name":"x-a","value": {"b" :[1, 2.50]}}"#).unwrap();
    assert_eq!(own.value.get(), r#"{"b" :[1, 2.50]}"#);
    assert_eq!(pet.node.source_extensions[0].name, "x-immutable");
    assert_eq!(pet.oneofs[0].discriminator.as_ref().unwrap().mapping[1].field, "dog");
    let tag = &pet.fields[1];
    assert_eq!((tag.location.as_str(), tag.format.as_str(), tag.nullable), ("query", "uuid", true));
    assert_eq!(tag.arguments[0].format, "int32");
    let method = &file.services[0].methods[0];
    assert_eq!((method.source_path.as_str(), method.tags.len(), method.security.len()), ("/pets/{id}", 2, 2));
    assert!(method.security[1].schemes.is_empty());
    let up = method.upgrade.as_ref().unwrap();
    assert_eq!((up.protocol.as_str(), up.frame.as_str(), up.headers.len()), ("websocket", "pets.Pet", 2));
    assert!(up.headers[0].required && up.headers[1].deprecated && up.headers[1].schema.is_none());
    let schema: serde_json::Value = serde_json::from_str(up.headers[0].schema.as_ref().unwrap().get()).unwrap();
    assert_eq!(schema["enum"][0], "websocket");
    let watch = file.services[0].methods[1].upgrade.as_ref().unwrap();
    assert!(watch.frame.is_empty() && watch.frame_schema.is_some());
    let own: irv1::Upgrade = serde_json::from_str(r#"{"frame_schema": {"a" :[1, 2.50]}}"#).unwrap();
    assert_eq!(own.frame_schema.unwrap().get(), r#"{"a" :[1, 2.50]}"#);
}

#[test]
fn facts() {
    for name in ["library", "editions"] {
        let doc: factsv1::Document = round_trip(&common::testdata(&format!("formats/{name}.facts.json")));
        assert_eq!(doc.version, factsv1::VERSION);
    }
    let doc: factsv1::Document = round_trip(&common::testdata("formats/library.facts.json"));
    let index = doc.index();
    let get = &index
        [&factsv1::Name::new("method", "acme.library.v1.LibraryService.GetBook", "acme/library/v1/library.proto")];
    assert_eq!(get.facts["aip.method_class"].decode::<String>().unwrap(), "get");
    assert!(get.facts["aip.read_only"].decode::<bool>().unwrap());
}

/// The golden file of kiln's IR export, which has spans, options and every
/// member. It is outside abi/, so it is read only in a checkout of kiln.
#[test]
fn kilns_own_golden_file() {
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../compiler/ir/export/testdata/library.json");
    if !path.exists() {
        eprintln!("skipped: {} is not here", path.display());
        return;
    }
    let doc: irv1::Document = round_trip(&path);
    let option = &doc.files[0].node.options[0];
    assert_eq!((option.name.as_str(), option.number, option.value.as_slice()), ("x.y", 7, &[8u8, 1][..]));
}
