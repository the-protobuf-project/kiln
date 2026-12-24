// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The parser: one function for each production of the grammar.

use super::{Segment, Template};
use std::collections::HashSet;
use std::fmt;

/// A template that does not parse, with the byte offset of what is wrong.
/// It prints the template and a caret under that offset.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct SyntaxError {
    /// The template.
    pub template: String,
    /// The byte offset in it.
    pub pos: usize,
    /// What is wrong.
    pub msg: String,
}

impl fmt::Display for SyntaxError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let pos = self.pos.min(self.template.len());
        write!(f, "invalid path template: {}\n\t{}\n\t{}^", self.msg, self.template, " ".repeat(pos))
    }
}

impl std::error::Error for SyntaxError {}

/// Parses a path template. Besides the grammar it holds the rules the grammar
/// does not say: `**` only last, no variable inside a variable, and no field
/// captured twice.
pub fn parse(s: &str) -> Result<Template, SyntaxError> {
    let mut p = Parser { src: s, pos: 0 };
    if !p.accept(b'/') {
        return Err(p.err(p.pos, "template must begin with \"/\"".into()));
    }
    let segments = p.segments(false)?;
    let mut t = Template { raw: s.into(), segments, verb: String::new() };
    if p.accept(b':') {
        t.verb = p.literal()?;
    }
    if let Some(c) = p.peek_char() {
        return Err(p.err(p.pos, format!("unexpected {}", quote(c))));
    }
    validate(&t)?;
    Ok(t)
}

struct Parser<'a> {
    src: &'a str,
    pos: usize,
}

impl Parser<'_> {
    fn peek(&self) -> Option<u8> {
        self.src.as_bytes().get(self.pos).copied()
    }

    fn peek_char(&self) -> Option<char> {
        self.src[self.pos..].chars().next()
    }

    fn accept(&mut self, b: u8) -> bool {
        if self.peek() != Some(b) {
            return false;
        }
        self.pos += 1;
        true
    }

    fn err(&self, pos: usize, msg: String) -> SyntaxError {
        SyntaxError { template: self.src.into(), pos, msg }
    }

    fn segments(&mut self, nested: bool) -> Result<Vec<Segment>, SyntaxError> {
        let mut out = vec![self.segment(nested)?];
        while self.accept(b'/') {
            out.push(self.segment(nested)?);
        }
        Ok(out)
    }

    fn segment(&mut self, nested: bool) -> Result<Segment, SyntaxError> {
        if self.accept(b'{') {
            if nested {
                return Err(self.err(self.pos - 1, "a variable may not contain another variable".into()));
            }
            return self.variable();
        }
        if self.accept(b'*') {
            return Ok(if self.accept(b'*') { Segment::Multi } else { Segment::Single });
        }
        Ok(Segment::Literal(self.literal()?))
    }

    fn literal(&mut self) -> Result<String, SyntaxError> {
        let start = self.pos;
        while self.peek().is_some_and(|b| !b"/{}*:=".contains(&b)) {
            self.pos += 1;
        }
        if self.pos == start {
            return Err(match self.peek_char() {
                None => self.err(self.pos, "expected a path component, found end of template".into()),
                Some(c) => self.err(self.pos, format!("expected a path component, found {}", quote(c))),
            });
        }
        Ok(self.src[start..self.pos].into())
    }

    fn variable(&mut self) -> Result<Segment, SyntaxError> {
        let mut field = vec![self.ident()?];
        while self.accept(b'.') {
            field.push(self.ident()?);
        }
        let sub = if self.accept(b'=') { self.segments(true)? } else { vec![Segment::Single] };
        if !self.accept(b'}') {
            return Err(self.err(self.pos, "expected \"}\" to close the variable".into()));
        }
        Ok(Segment::Variable { field, sub })
    }

    fn ident(&mut self) -> Result<String, SyntaxError> {
        let start = self.pos;
        while let Some(b) = self.peek() {
            let ok = b.is_ascii_alphabetic() || b == b'_' || (b.is_ascii_digit() && self.pos != start);
            if !ok {
                break;
            }
            self.pos += 1;
        }
        if self.pos == start {
            return Err(match self.peek_char() {
                None => self.err(self.pos, "expected a field name, found end of template".into()),
                Some(c) => self.err(self.pos, format!("expected a field name, found {}", quote(c))),
            });
        }
        Ok(self.src[start..self.pos].into())
    }
}

/// Quotes a character as Go's %q does a byte: '{'.
fn quote(c: char) -> String {
    format!("{c:?}")
}

/// Holds the rules that the grammar does not say.
fn validate(t: &Template) -> Result<(), SyntaxError> {
    let err = |msg: String| SyntaxError { template: t.raw.clone(), pos: 0, msg };
    let mut seen = HashSet::new();
    let mut kinds = Vec::new();
    for s in &t.segments {
        match s {
            Segment::Variable { field, sub } => {
                let key = field.join(".");
                if !seen.insert(key.clone()) {
                    return Err(err(format!(
                        "field \"{key}\" is captured twice; each field may be bound by at most one variable"
                    )));
                }
                kinds.extend(sub.iter().map(|s| *s == Segment::Multi));
            }
            s => kinds.push(*s == Segment::Multi),
        }
    }
    if let Some(at) = kinds.iter().position(|&multi| multi)
        && at != kinds.len() - 1
    {
        return Err(err(format!("\"**\" must be the final segment, but {} more follow it", kinds.len() - 1 - at)));
    }
    Ok(())
}
