// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The naming helpers give what those of abi/go give, on the cases of
//! abi/testdata/naming.json, which the Go and C tests read too.

mod common;

use kiln_abi::naming;
use serde_json::Value;
use std::collections::HashSet;

/// A conversion and the name of its cases.
type Conversion = (&'static str, fn(&str) -> String);

/// A test for reserved words and the name of its cases.
type Keywords = (&'static str, fn(&str) -> bool);

fn shared() -> Value {
    let path = common::testdata("naming.json");
    serde_json::from_str(&std::fs::read_to_string(&path).unwrap()).unwrap()
}

#[test]
fn conversions() {
    let s = shared();
    let funcs: [Conversion; 13] = [
        ("go_name", naming::go_name),
        ("camel", naming::camel),
        ("lower_first", naming::lower_first),
        ("snake", naming::snake),
        ("upper_snake", naming::upper_snake),
        ("go_package", naming::go_package),
        ("ident", naming::ident),
        ("snake_plural", naming::snake_plural),
        ("plural", naming::plural),
        ("go_doc", naming::go_doc),
        ("rust_ident", naming::rust_ident),
        ("go_pb_name", naming::go_pb_name),
        ("go_sanitized", kiln_abi::gonames::sanitized),
    ];
    for (name, f) in funcs {
        let cases = s[name].as_array().unwrap_or_else(|| panic!("no cases for {name}"));
        assert!(!cases.is_empty(), "no cases for {name}");
        for pair in cases {
            let (input, want) = (pair[0].as_str().unwrap(), pair[1].as_str().unwrap());
            assert_eq!(f(input), want, "{name}({input:?})");
        }
    }
}

#[test]
fn go_file_and_unique() {
    let s = shared();
    for run in s["go_file"].as_array().unwrap() {
        let mut used = HashSet::new();
        for c in run.as_array().unwrap() {
            let (name, guard) = (c["name"].as_str().unwrap(), c["guard"].as_str().unwrap());
            assert_eq!(
                naming::go_file(name, guard, &mut used),
                c["want"].as_str().unwrap(),
                "go_file({name:?}, {guard:?})"
            );
        }
    }
    for run in s["unique"].as_array().unwrap() {
        let mut used = HashSet::new();
        for c in run.as_array().unwrap() {
            let base = c["base"].as_str().unwrap();
            assert_eq!(naming::unique(base, &mut used), c["want"].as_str().unwrap(), "unique({base:?})");
        }
    }
}

#[test]
fn keywords() {
    let s = shared();
    let funcs: [Keywords; 3] = [
        ("go_keyword", naming::go_keyword),
        ("rust_keyword", naming::rust_keyword),
        ("ts_keyword", naming::ts_keyword),
    ];
    for (name, is) in funcs {
        let cases = s[name].as_array().unwrap_or_else(|| panic!("no cases for {name}"));
        assert!(!cases.is_empty(), "no cases for {name}");
        for pair in cases {
            let (word, want) = (pair[0].as_str().unwrap(), pair[1].as_bool().unwrap());
            assert_eq!(is(word), want, "{name}({word:?})");
        }
    }
}
