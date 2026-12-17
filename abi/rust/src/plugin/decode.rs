// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The graph and the facts, decoded whole or a file at a time.

use super::{Error, Gen};
use crate::factsv1;
use crate::irv1;
use crate::pluginv1::Range;
use serde::de::DeserializeOwned;

impl Gen {
    /// Returns kiln's API graph of every file of the request. It decodes the
    /// whole graph; [`Gen::ir_file`] decodes one file.
    pub fn ir(&self) -> Result<&irv1::Document, Error> {
        let doc = self.ir.get_or_init(|| {
            serde_json::from_slice(&self.context()?.ir)
                .map_err(|e| Error::msg(format!("kiln sent an API graph that does not decode: {e}")))
        });
        doc.as_ref().map_err(Clone::clone)
    }

    /// Returns kiln's facts about every file of the request. It decodes them
    /// all; [`Gen::facts_file`] decodes those of one file.
    pub fn facts(&self) -> Result<&factsv1::Document, Error> {
        let doc = self.facts.get_or_init(|| {
            serde_json::from_slice(&self.context()?.facts)
                .map_err(|e| Error::msg(format!("kiln sent facts that do not decode: {e}")))
        });
        doc.as_ref().map_err(Clone::clone)
    }

    /// Returns kiln's graph of the file at path, as [`Gen::ir`] has it, or
    /// `None` when the request has no such file. When the Context says where
    /// each file is, as a Context from a newer kiln does, only that file is
    /// decoded, so a plugin that reads the files it generates does not pay for
    /// those it imports.
    pub fn ir_file(&self, path: &str) -> Result<Option<&irv1::File>, Error> {
        let (i, indexed) = self.locate(path)?;
        let Some(i) = i.filter(|_| indexed) else {
            return if indexed { Ok(None) } else { Ok(self.ir()?.file(path)) };
        };
        let slot = &self.parts()?[i].0;
        let f = slot.get_or_init(|| {
            let c = self.context()?;
            decode(&c.ir, c.files[i].ir.unwrap_or_default(), false)
                .map_err(|e| Error::msg(format!("kiln sent an API graph that does not decode: {e}")))
        });
        f.as_ref().map(Some).map_err(Clone::clone)
    }

    /// Returns kiln's facts about the nodes declared in the file at path, in
    /// the order of [`Gen::facts`], and no nodes when the request has no such
    /// file. Like [`Gen::ir_file`], it decodes only those when the Context
    /// says where they are.
    pub fn facts_file(&self, path: &str) -> Result<&factsv1::Document, Error> {
        let (Some(i), indexed) = self.locate(path)? else {
            return Ok(&self.no_facts);
        };
        let slot = &self.parts()?[i].1;
        let doc = slot.get_or_init(|| {
            let c = self.context()?;
            let mut doc = factsv1::Document { version: factsv1::VERSION.into(), nodes: Vec::new() };
            if !indexed {
                doc.nodes = self.facts()?.nodes.iter().filter(|n| n.file == path).cloned().collect();
            }
            for &r in &c.files[i].facts {
                let part: Vec<factsv1::Node> = decode(&c.facts, r, true)
                    .map_err(|e| Error::msg(format!("kiln sent facts that do not decode: {e}")))?;
                doc.nodes.extend(part);
            }
            Ok(doc)
        });
        doc.as_ref().map_err(Clone::clone)
    }

    /// Returns the place of the file at path in the Context's files, and
    /// whether the Context says where each file is.
    fn locate(&self, path: &str) -> Result<(Option<usize>, bool), Error> {
        let files = &self.context()?.files;
        Ok((files.iter().position(|f| f.path == path), files.first().is_some_and(|f| f.ir.is_some())))
    }

    /// Returns a place for the graph and the facts of each file of the
    /// Context, once decoded.
    fn parts(&self) -> Result<&super::Parts, Error> {
        let n = self.context()?.files.len();
        Ok(self.parts.get_or_init(|| (0..n).map(|_| Default::default()).collect()))
    }
}

/// Decodes the bytes of data that r names, between "[" and "]" when list is
/// set.
fn decode<T: DeserializeOwned>(data: &[u8], r: Range, list: bool) -> Result<T, String> {
    let part = usize::try_from(r.offset)
        .ok()
        .zip(usize::try_from(r.length).ok())
        .and_then(|(o, n)| data.get(o..o.checked_add(n)?))
        .ok_or_else(|| format!("the range {}+{} is outside its {} bytes", r.offset, r.length, data.len()))?;
    if !list {
        return serde_json::from_slice(part).map_err(|e| e.to_string());
    }
    let mut text = Vec::with_capacity(part.len() + 2);
    text.push(b'[');
    text.extend(part);
    text.push(b']');
    serde_json::from_slice(&text).map_err(|e| e.to_string())
}
