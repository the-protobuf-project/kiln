// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The path templates give the answers of abi/go's httprule: the cases of
//! abi/testdata/httprule.json, which the Go and C tests read too.

mod common;

use kiln_abi::httprule::{self, Match, MatchError, Route};
use serde_json::{Value, json};
use std::cmp::Ordering;

fn shared() -> Value {
    serde_json::from_str(&std::fs::read_to_string(common::testdata("httprule.json")).unwrap()).unwrap()
}

fn get(s: &str) -> Route {
    let mut r = httprule::must_compile(s);
    r.http_method = "GET".into();
    r.source = s.into();
    r
}

fn segs(path: &str) -> Vec<&str> {
    path.strip_prefix('/').unwrap_or(path).split('/').collect()
}

#[test]
fn parse() {
    for c in shared()["parse"].as_array().unwrap() {
        let s = c["template"].as_str().unwrap();
        let t = match httprule::parse(s) {
            Err(e) => {
                assert_eq!(json!(e.pos), c["error_pos"], "{s}: {e}");
                continue;
            }
            Ok(t) => t,
        };
        assert!(c["error_pos"].is_null(), "{s} parses");
        assert_eq!(json!(t.to_string()), c["string"], "{s}");
        assert_eq!(t.verb, c["verb"].as_str().unwrap_or(""), "{s}");
        assert_eq!(json!(t.fields()), *c.get("fields").unwrap_or(&json!([])), "{s}");
        let r = httprule::compile(t);
        let flat: Vec<String> = r
            .segments
            .iter()
            .map(|m| match m {
                Match::Literal(l) => l.clone(),
                Match::Single => "*".into(),
                Match::Multi => "**".into(),
            })
            .collect();
        assert_eq!(json!(flat), c["segments"], "{s}");
        let caps: Vec<Value> = r
            .captures
            .iter()
            .map(|c| json!({"field": c.name(), "start": c.start, "end": c.end.map_or(-1, |e| e as i64)}))
            .collect();
        assert_eq!(json!(caps), *c.get("captures").unwrap_or(&json!([])), "{s}");
    }
}

#[test]
fn decode() {
    for c in shared()["decode"].as_array().unwrap() {
        let s = c[0].as_str().unwrap();
        assert_eq!(json!(httprule::decode_segment(s).ok()), c[1], "{s}");
    }
}

#[test]
fn matching() {
    for c in shared()["match"].as_array().unwrap() {
        let (s, path, verb) =
            (c["template"].as_str().unwrap(), c["path"].as_str().unwrap(), c["verb"].as_str().unwrap_or(""));
        let r = httprule::must_compile(s);
        assert_eq!(json!(r.match_path(&segs(path), verb)), c["raw"], "{s} {path}");
        match r.match_decoded(&segs(path), verb) {
            Ok(m) => assert_eq!(json!(m), c["decoded"], "{s} {path}"),
            Err(MatchError::NoMatch) => assert!(c["raw"].is_null() && c["bad_field"].is_null(), "{s} {path}"),
            Err(MatchError::Decode(e)) => assert_eq!(json!(e.field), c["bad_field"], "{s} {path}"),
        }
    }
}

#[test]
fn pairs() {
    for c in shared()["pairs"].as_array().unwrap() {
        let (a, b) = (get(c["a"].as_str().unwrap()), get(c["b"].as_str().unwrap()));
        let order = match httprule::compare(&a, &b) {
            Ordering::Less => -1,
            Ordering::Equal => 0,
            Ordering::Greater => 1,
        };
        assert_eq!(
            (json!(httprule::overlaps(&a, &b)), json!(order)),
            (c["overlaps"].clone(), c["compare"].clone()),
            "{c}"
        );
        let both = [a.clone(), b.clone()];
        let (conflicts, shadowed) = (httprule::conflicts(&both), httprule::shadowed(&both));
        assert_eq!(
            (json!(conflicts.len()), json!(shadowed.len())),
            (c["conflicts"].clone(), c["shadowed"].clone()),
            "{c}"
        );
        for example in conflicts.iter().map(|x| &x.example).chain(shadowed.iter().map(|x| &x.example)) {
            assert_eq!(json!(example), c["example"], "{c}");
        }
    }
}

#[test]
fn tables() {
    for c in shared()["tables"].as_array().unwrap() {
        let mut routes: Vec<Route> = c["routes"].as_array().unwrap().iter().map(|s| get(s.as_str().unwrap())).collect();
        let found: Vec<Value> =
            httprule::conflicts(&routes).iter().map(|x| json!([x.a.source, x.b.source, x.example])).collect();
        assert_eq!(json!(found), c["conflicts"]);
        let found: Vec<Value> =
            httprule::shadowed(&routes).iter().map(|x| json!([x.winner.source, x.loser.source, x.example])).collect();
        assert_eq!(json!(found), c["shadowed"]);
        httprule::sort_by_specificity(&mut routes);
        let sorted: Vec<&str> = routes.iter().map(|r| r.source.as_str()).collect();
        assert_eq!(json!(sorted), c["sorted"]);
    }
}
