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
