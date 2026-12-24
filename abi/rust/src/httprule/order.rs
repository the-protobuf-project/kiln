// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Overlap, precedence, and what they say about a set of routes.

use super::route::{Match, Route};
use std::cmp::Ordering;
use std::fmt;

/// Reports whether one request could match both routes. Routes of other
/// HTTP methods or other custom verbs never overlap.
pub fn overlaps(a: &Route, b: &Route) -> bool {
    if a.http_method != b.http_method || a.verb != b.verb {
        return false;
    }
    let (fa, fb) = (a.fixed(), b.fixed());
    let n = match (a.has_multi(), b.has_multi()) {
        (false, false) if a.segments.len() != b.segments.len() => return false,
        (false, false) => a.segments.len(),
        (true, false) if b.segments.len() < fa => return false,
        (true, false) => fa,
        (false, true) if a.segments.len() < fb => return false,
        (false, true) => fb,
        (true, true) => fa.min(fb),
    };
    // Only two literals can exclude each other.
    a.segments[..n].iter().zip(&b.segments[..n]).all(|pair| match pair {
        (Match::Literal(x), Match::Literal(y)) => x == y,
        _ => true,
    })
}

/// Orders two routes by specificity, the more specific first. The first
/// position where they differ decides: a literal before `*`, before the end
/// of the route, before `**`. Then a custom verb goes first. `Equal` between
/// two routes that overlap means nothing decides between them.
pub fn compare(a: &Route, b: &Route) -> Ordering {
    let rank = |r: &Route, i: usize| match r.segments.get(i) {
        Some(Match::Literal(_)) => 0,
        Some(Match::Single) => 1,
        None => 2,
        Some(Match::Multi) => 3,
    };
    (0..a.segments.len().max(b.segments.len()))
        .map(|i| rank(a, i).cmp(&rank(b, i)))
        .find(|o| o.is_ne())
        .unwrap_or_else(|| a.verb.is_empty().cmp(&b.verb.is_empty()))
}

/// Two routes that overlap with nothing to decide between them.
#[derive(Clone, Debug)]
pub struct Conflict<'a> {
    /// The first route.
    pub a: &'a Route,
    /// The second.
    pub b: &'a Route,
    /// A path that both match.
    pub example: String,
}

impl fmt::Display for Conflict<'_> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "ambiguous routes: {} {:?} ({}) and {} {:?} ({}) both match {:?}, and neither is more specific",
            self.a.http_method,
            self.a.template.raw,
            self.a.source,
            self.b.http_method,
            self.b.template.raw,
            self.b.source,
            self.example
        )
    }
}

/// Two routes that overlap, where `winner` serves every request they share.
#[derive(Clone, Debug)]
pub struct Shadowing<'a> {
    /// The more specific route.
    pub winner: &'a Route,
    /// The other.
    pub loser: &'a Route,
    /// A path that both match.
    pub example: String,
}

/// Returns every pair of routes that conflict, in order.
pub fn conflicts(routes: &[Route]) -> Vec<Conflict<'_>> {
    let mut out = Vec::new();
    for (i, a) in routes.iter().enumerate() {
        for b in &routes[i + 1..] {
            if overlaps(a, b) && compare(a, b).is_eq() {
                out.push(Conflict { a, b, example: example(a, b) });
            }
        }
    }
    out
}

/// Returns every pair of routes that overlap where one wins, in order.
pub fn shadowed(routes: &[Route]) -> Vec<Shadowing<'_>> {
    let mut out = Vec::new();
    for (i, a) in routes.iter().enumerate() {
        for b in &routes[i + 1..] {
            if !overlaps(a, b) {
                continue;
            }
            match compare(a, b) {
                Ordering::Less => out.push(Shadowing { winner: a, loser: b, example: example(a, b) }),
                Ordering::Greater => out.push(Shadowing { winner: b, loser: a, example: example(b, a) }),
                Ordering::Equal => {}
            }
        }
    }
    out
}

/// Sorts routes the more specific first, the order to match in; routes that
/// compare equal by their source, so the order does not depend on the input.
pub fn sort_by_specificity(routes: &mut [Route]) {
    routes.sort_by(|a, b| compare(a, b).then_with(|| a.source.cmp(&b.source)));
}

/// Returns a path that both routes match, with literals where either has one.
pub(super) fn example(a: &Route, b: &Route) -> String {
    let mut n = a.segments.len().max(b.segments.len());
    if !a.has_multi() {
        n = a.segments.len();
    }
    if !b.has_multi() {
        n = n.min(b.segments.len());
    }
    let mut path = String::new();
    for i in 0..n {
        path.push('/');
        match (a.segments.get(i), b.segments.get(i)) {
            (Some(Match::Literal(l)), _) | (_, Some(Match::Literal(l))) => path.push_str(l),
            _ => path.push('x'),
        }
    }
    if path.is_empty() {
        path.push('/');
    }
    if !a.verb.is_empty() {
        path = format!("{path}:{}", a.verb);
    }
    path
}
