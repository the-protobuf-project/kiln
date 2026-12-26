// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The minimum kiln of a plugin: the cases in abi/testdata/kilnversion.json,
//! which the Go and C tests read too, and Options::minimum_kiln.

mod common;

use kiln_abi::plugin::{Options, check_kiln};
use serde_json::Value;

#[test]
fn shared_cases() {
    let path = common::testdata("kilnversion.json");
    let doc: Value = serde_json::from_str(&std::fs::read_to_string(&path).unwrap()).unwrap();
    let cases = doc["cases"].as_array().unwrap();
    assert!(!cases.is_empty());
    for c in cases {
        let (kiln, minimum, want) =
            (c["kiln"].as_str().unwrap(), c["minimum"].as_str().unwrap(), c["result"].as_str().unwrap());
        let got = match check_kiln(kiln, minimum) {
            Ok(()) => "ok",
            Err(e) if e.to_string().contains("minimum kiln is") => "bad_minimum",
            Err(_) => "old",
        };
        assert_eq!(got, want, "kiln {kiln:?}, minimum {minimum:?}");
    }
}

#[test]
fn minimum_kiln() {
    for (version, fails) in [("0.3.0", true), ("0.5.0", false), ("", false)] {
        let req = common::request(Some(&common::canned(version)));
        let o = Options { minimum_kiln: "0.5.0", ..Default::default() };
        let mut got = None;
        let resp = common::serve(&o, &req, |g| {
            got = g.context().err().map(|e| e.to_string());
            Ok(())
        });
        assert!(resp.error.is_none());
        assert_eq!(got.is_some(), fails, "kiln {version:?}: {got:?}");
        if let Some(e) = got {
            assert!(e.contains("kiln 0.5.0 or newer") && e.contains("kiln 0.3.0 made"), "{e}");
        }
    }
}
