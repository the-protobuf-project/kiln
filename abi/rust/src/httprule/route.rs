// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! A template compiled for matching.

use super::decode::{DecodeError, MatchError, decode_segment};
use super::{Segment, Template, parse};
use std::collections::BTreeMap;

/// One element of a compiled template, with no variable left in it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Match {
    /// A fixed path component.
    Literal(String),
    /// `*`: one path component.
    Single,
    /// `**`: zero or more path components, last.
    Multi,
}

/// Where the value of one variable is in a matched path: segments `start`
/// up to `end`, or to the end of the path when `end` is `None` (a capture
/// that ends in `**`; `ToEnd` in abi/go).
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Capture {
    /// The field path.
    pub field: Vec<String>,
    /// The first segment.
    pub start: usize,
    /// One past the last segment, or `None` for the end of the path.
    pub end: Option<usize>,
}

impl Capture {
    /// Returns the field path joined with ".".
    pub fn name(&self) -> String {
        self.field.join(".")
    }
}

/// A compiled template. `http_method` and `source` are the caller's: set
/// them before comparing routes, so that routes of other methods do not
/// overlap and messages can say where a route came from.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Route {
    /// The parsed template.
    pub template: Template,
    /// The segments to match, variables expanded.
    pub segments: Vec<Match>,
    /// The custom verb, or "".
    pub verb: String,
    /// Where each variable is.
    pub captures: Vec<Capture>,
    /// "GET", "POST" and so on.
    pub http_method: String,
    /// Where the route came from, such as "library.v1.Library.GetBook binding 0".
    pub source: String,
}

/// Compiles a parsed template.
pub fn compile(t: Template) -> Route {
    let mut segments = Vec::new();
    let mut captures = Vec::new();
    let flat = |s: &Segment| match s {
        Segment::Literal(l) => Match::Literal(l.clone()),
        Segment::Multi => Match::Multi,
        _ => Match::Single,
    };
    for s in &t.segments {
        let Segment::Variable { field, sub } = s else {
            segments.push(flat(s));
            continue;
        };
        let start = segments.len();
        segments.extend(sub.iter().map(flat));
        let end = if sub.contains(&Segment::Multi) { None } else { Some(segments.len()) };
        captures.push(Capture { field: field.clone(), start, end });
    }
    let verb = t.verb.clone();
    Route { template: t, segments, verb, captures, http_method: String::new(), source: String::new() }
}

/// Parses and compiles s, and panics when it does not parse: for tests and
/// templates written in code.
#[track_caller]
pub fn must_compile(s: &str) -> Route {
    compile(parse(s).unwrap_or_else(|e| panic!("{e}")))
}

impl Route {
    /// Reports whether the route ends in `**`.
    pub fn has_multi(&self) -> bool {
        self.segments.last() == Some(&Match::Multi)
    }

    /// Returns the number of leading segments that match one each.
    pub(super) fn fixed(&self) -> usize {
        self.segments.len() - usize::from(self.has_multi())
    }

    /// Matches the segments of a path, split on "/" and still
    /// percent-encoded, and returns the value of each variable as written,
    /// not decoded; `None` when the path does not match.
    pub fn match_path(&self, segs: &[&str], verb: &str) -> Option<BTreeMap<String, String>> {
        if !self.matches(segs, verb) {
            return None;
        }
        Some(self.captures.iter().map(|c| (c.name(), segs[c.start..c.end.unwrap_or(segs.len())].join("/"))).collect())
    }

    /// Is [`Route::match_path`] with each value percent-decoded, but for
    /// `%2F`, which stays as written (`Match` in abi/go). A path that does not
    /// match is [`MatchError::NoMatch`], and a value that does not decode is
    /// [`MatchError::Decode`], naming its field.
    pub fn match_decoded(&self, segs: &[&str], verb: &str) -> Result<BTreeMap<String, String>, MatchError> {
        if !self.matches(segs, verb) {
            return Err(MatchError::NoMatch);
        }
        let mut out = BTreeMap::new();
        for c in &self.captures {
            let mut parts = Vec::new();
            for s in &segs[c.start..c.end.unwrap_or(segs.len())] {
                parts.push(decode_segment(s).map_err(|e| MatchError::Decode(DecodeError { field: c.name(), ..e }))?);
            }
            out.insert(c.name(), parts.join("/"));
        }
        Ok(out)
    }

    fn matches(&self, segs: &[&str], verb: &str) -> bool {
        let n = self.fixed();
        if verb != self.verb || segs.len() < n || (!self.has_multi() && segs.len() != n) {
            return false;
        }
        self.segments[..n].iter().zip(segs).all(|(m, s)| match m {
            Match::Literal(l) => l == s,
            // An empty component, of a doubled or trailing slash, is none.
            Match::Single => !s.is_empty(),
            Match::Multi => true,
        })
    }
}
