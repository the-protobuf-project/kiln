// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Percent-decoding of captured segments.

use std::fmt;

/// A captured segment that does not decode: a request that a server answers
/// with 400, INVALID_ARGUMENT.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct DecodeError {
    /// The field the segment belongs to, or "" from [`decode_segment`].
    pub field: String,
    /// The segment.
    pub segment: String,
    /// Why it does not decode.
    pub reason: String,
}

impl fmt::Display for DecodeError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        if self.field.is_empty() {
            write!(f, "httprule: path segment {:?}: {}", self.segment, self.reason)
        } else {
            write!(f, "httprule: field {:?}: path segment {:?}: {}", self.field, self.segment, self.reason)
        }
    }
}

impl std::error::Error for DecodeError {}

/// Why [`super::Route::match_decoded`] gave no captures.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum MatchError {
    /// The path does not match: a 404.
    NoMatch,
    /// It matches, but a captured segment does not decode: a 400.
    Decode(DecodeError),
}

impl fmt::Display for MatchError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            MatchError::NoMatch => f.write_str("httprule: path does not match route"),
            MatchError::Decode(e) => e.fmt(f),
        }
    }
}

impl std::error::Error for MatchError {}

/// Percent-decodes one path segment, but leaves `%2F` as written: a "/" in
/// a captured resource name would make it look like a longer name.
pub fn decode_segment(s: &str) -> Result<String, DecodeError> {
    let err = |reason: &str| DecodeError { field: String::new(), segment: s.into(), reason: reason.into() };
    let b = s.as_bytes();
    let mut out = Vec::with_capacity(b.len());
    let mut i = 0;
    while i < b.len() {
        if b[i] != b'%' {
            out.push(b[i]);
            i += 1;
            continue;
        }
        if i + 2 >= b.len() {
            return Err(err("truncated percent-escape"));
        }
        let (Some(hi), Some(lo)) = (hex(b[i + 1]), hex(b[i + 2])) else {
            return Err(err("percent-escape is not two hex digits"));
        };
        match hi << 4 | lo {
            b'/' => out.extend_from_slice(&b[i..i + 3]),
            byte => out.push(byte),
        }
        i += 3;
    }
    String::from_utf8(out).map_err(|_| err("decodes to invalid UTF-8"))
}

fn hex(b: u8) -> Option<u8> {
    (b as char).to_digit(16).map(|d| d as u8)
}
