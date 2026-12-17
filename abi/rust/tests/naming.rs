// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The naming helpers give what those of abi/go give, on the cases of
//! abi/testdata/naming.json, which the Go tests read too.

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
    let funcs: [Conversion; 11] = [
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
    ];
    for (name, f) in funcs {
        let cases = s[name].as_object().unwrap_or_else(|| panic!("no cases for {name}"));
        assert!(!cases.is_empty(), "no cases for {name}");
        for (input, want) in cases {
            assert_eq!(f(input), want.as_str().unwrap(), "{name}({input:?})");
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
    for c in s["unique"].as_array().unwrap() {
        let mut used: HashSet<String> =
            c["used"].as_array().unwrap().iter().map(|u| u.as_str().unwrap().to_owned()).collect();
        for (base, want) in c["calls"].as_array().unwrap().iter().zip(c["want"].as_array().unwrap()) {
            assert_eq!(naming::unique(base.as_str().unwrap(), &mut used), want.as_str().unwrap());
        }
    }
}

#[test]
fn keywords() {
    let s = shared();
    let funcs: [Keywords; 3] = [("go", naming::go_keyword), ("rust", naming::rust_keyword), ("ts", naming::ts_keyword)];
    for (lang, is) in funcs {
        for (list, want) in [("yes", true), ("no", false)] {
            for w in s["keywords"][lang][list].as_array().unwrap() {
                assert_eq!(is(w.as_str().unwrap()), want, "{lang} keyword {w}");
            }
        }
    }
}
