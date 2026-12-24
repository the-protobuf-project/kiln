// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The path templates of `google.api.http`, the annotation that drives
//! HTTP/JSON transcoding (AIP-127): parsing, matching, and whether the routes
//! of an API can be told apart. The same as `httprule` in abi/go and
//! `kiln_route_*` in the C library, held to the same answers by
//! `abi/testdata/httprule.json`.
//!
//! The grammar is the one in `google/api/http.proto`:
//!
//! ```text
//! Template  = "/" Segments [ Verb ] ;
//! Segments  = Segment { "/" Segment } ;
//! Segment   = "*" | "**" | Literal | Variable ;
//! Variable  = "{" FieldPath [ "=" Segments ] "}" ;
//! FieldPath = Ident { "." Ident } ;
//! Verb      = ":" Literal ;
//! ```
//!
//! ```
//! use kiln_abi::httprule;
//!
//! let mut get = httprule::must_compile("/v1/{name=shelves/*}");
//! let mut archive = httprule::must_compile("/v1/{name=shelves/*}:archive");
//! get.http_method = "GET".into();
//! archive.http_method = "POST".into();
//! let routes = vec![get, archive];
//! assert!(httprule::conflicts(&routes).is_empty());
//! let names = routes[0].match_decoded(&["v1", "shelves", "a%20b"], "").unwrap();
//! assert_eq!(names["name"], "shelves/a b");
//! ```

mod decode;
mod order;
mod parse;
mod route;

pub use decode::{DecodeError, MatchError, decode_segment};
pub use order::{Conflict, Shadowing, compare, conflicts, overlaps, shadowed, sort_by_specificity};
pub use parse::{SyntaxError, parse};
pub use route::{Capture, Match, Route, compile, must_compile};

use std::fmt;

/// One element of a parsed template.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Segment {
    /// A fixed path component, such as `v1` or `books`.
    Literal(String),
    /// `*`: exactly one path component, whatever it holds.
    Single,
    /// `**`: zero or more path components. Only the last segment may be one.
    Multi,
    /// `{field=...}`: a capture of the request field `field` (dotted, as
    /// `["book", "name"]`), over the segments of `sub`. A bare `{name}` has
    /// the one segment `Single`. `sub` holds no `Variable`.
    Variable {
        /// The field path.
        field: Vec<String>,
        /// The segments it captures.
        sub: Vec<Segment>,
    },
}

/// A parsed `google.api.http` path template.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Template {
    /// The template as written.
    pub raw: String,
    /// The segments, with variables not expanded.
    pub segments: Vec<Segment>,
    /// The custom verb (AIP-136) without its colon, or "".
    pub verb: String,
}

impl Template {
    /// Returns the field path of each variable, joined with ".", in order.
    pub fn fields(&self) -> Vec<String> {
        let mut out = Vec::new();
        for s in &self.segments {
            if let Segment::Variable { field, .. } = s {
                out.push(field.join("."));
            }
        }
        out
    }
}

/// The template in its source form, `{name}` for `{name=*}`. Parsing it gives
/// an equal template.
impl fmt::Display for Template {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        for s in &self.segments {
            f.write_str("/")?;
            write_segment(f, s)?;
        }
        if !self.verb.is_empty() {
            write!(f, ":{}", self.verb)?;
        }
        Ok(())
    }
}

fn write_segment(f: &mut fmt::Formatter<'_>, s: &Segment) -> fmt::Result {
    match s {
        Segment::Literal(l) => f.write_str(l),
        Segment::Single => f.write_str("*"),
        Segment::Multi => f.write_str("**"),
        Segment::Variable { field, sub } => {
            write!(f, "{{{}", field.join("."))?;
            if sub.as_slice() != [Segment::Single] {
                f.write_str("=")?;
                for (i, s) in sub.iter().enumerate() {
                    if i > 0 {
                        f.write_str("/")?;
                    }
                    write_segment(f, s)?;
                }
            }
            f.write_str("}")
        }
    }
}
