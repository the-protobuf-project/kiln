// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The Context: attached by kiln, or made by running kiln.

use super::{Error, Gen};
use crate::factsv1;
use crate::irv1;
use crate::pluginv1::{Attachment, Context};
use crate::{sys, wire};
use prost::Message;
use std::collections::HashMap;
use std::path::{Path, PathBuf};
use std::process::Command;

/// The environment variable that says which kiln program to run when the
/// request came from protoc or buf. When it is empty, kiln is looked for on
/// PATH.
pub const KILN_ENV: &str = "KILN";

impl Gen {
    /// Returns what kiln knows about the request's files. kiln sends it with
    /// the request; under protoc or buf it is made by running kiln on the
    /// request's descriptors, once. See [`KILN_ENV`].
    pub fn context(&self) -> Result<&Context, Error> {
        self.context.get_or_init(|| self.load()).as_ref().map_err(Clone::clone)
    }

    /// Returns kiln's API graph of every file of the request.
    pub fn ir(&self) -> Result<&irv1::Document, Error> {
        let doc = self.ir.get_or_init(|| {
            serde_json::from_slice(&self.context()?.ir)
                .map_err(|e| Error::msg(format!("kiln sent an API graph that does not decode: {e}")))
        });
        doc.as_ref().map_err(Clone::clone)
    }

    /// Returns kiln's facts about every file of the request.
    pub fn facts(&self) -> Result<&factsv1::Document, Error> {
        let doc = self.facts.get_or_init(|| {
            serde_json::from_slice(&self.context()?.facts)
                .map_err(|e| Error::msg(format!("kiln sent facts that do not decode: {e}")))
        });
        doc.as_ref().map_err(Clone::clone)
    }

    /// Returns the attached Context, or runs kiln for one.
    fn load(&self) -> Result<Context, Error> {
        let a = Attachment::decode(self.raw.as_slice())
            .map_err(|e| Error::msg(format!("the Context that kiln sent does not decode: {e}")))?;
        let c = match a.kiln_context {
            Some(c) => c,
            None => run_kiln(&self.raw)?,
        };
        if c.ir_format != irv1::VERSION || c.facts_format != factsv1::VERSION {
            return Err(Error::msg(format!(
                "kiln {} sent {} and {}, and this plugin reads {} and {}: use a plugin made for that kiln",
                c.kiln_version,
                c.ir_format,
                c.facts_format,
                irv1::VERSION,
                factsv1::VERSION
            )));
        }
        Ok(c)
    }
}

/// Returns the kiln program to run: the one KILN names, or else the one on
/// PATH. It returns [`Error::NoKiln`] when there is none, and an error when
/// KILN names no program.
pub fn find_kiln() -> Result<PathBuf, Error> {
    match std::env::var_os(KILN_ENV).filter(|v| !v.is_empty()) {
        Some(path) => {
            let path = PathBuf::from(path);
            sys::look_path(&path)
                .map_err(|e| Error::msg(format!("{KILN_ENV} is {}, which is no program to run: {e}", path.display())))
        }
        None => sys::look_path(Path::new("kiln")).map_err(|_| Error::NoKiln),
    }
}

/// Writes the files of the request as a descriptor set and has kiln make the
/// Context of it.
fn run_kiln(raw: &[u8]) -> Result<Context, Error> {
    let path = find_kiln()?;
    let dir = sys::TempDir::new("kiln-plugin-").map_err(|e| Error::msg(e.to_string()))?;
    let (input, output) = (dir.path().join("request.binpb"), dir.path().join("context.binpb"));
    std::fs::write(&input, descriptor_set(raw)?).map_err(|e| Error::msg(e.to_string()))?;
    let mut cmd = Command::new(&path);
    cmd.arg(format!("--emit=plugin-context={}", output.display())).arg(&input);
    let (status, said) = sys::run_merged(cmd);
    let failed = |why: String| {
        Error::msg(format!("{} could not compile the request's files ({why}):\n{}", path.display(), said.trim()))
    };
    match status {
        Err(e) => return Err(failed(e.to_string())),
        Ok(s) if !s.success() => return Err(failed(sys::exit_text(s))),
        Ok(_) => {}
    }
    let data = std::fs::read(&output).map_err(|e| {
        Error::msg(format!("{} wrote no Context; it may be too old for this plugin: {e}", path.display()))
    })?;
    Context::decode(data.as_slice())
        .map_err(|e| Error::msg(format!("{} wrote a Context that does not decode: {e}", path.display())))
}

/// Returns the files of the request as an encoded `FileDescriptorSet`. A file
/// to generate is taken from `source_file_descriptors` when the request has
/// it, so options kept only in source are there, as they are when kiln
/// compiles the protos itself. The files are copied as they are encoded, so
/// nothing that this crate does not know is lost.
fn descriptor_set(raw: &[u8]) -> Result<Vec<u8>, Error> {
    let fields = wire::fields(raw).map_err(Error::msg)?;
    let name = |file: &[u8]| wire::last_bytes(file, 1).unwrap_or_default().to_vec();
    let source: HashMap<Vec<u8>, &[u8]> =
        fields.iter().filter(|f| f.number == 17).map(|f| (name(f.payload), f.payload)).collect();
    let mut set = Vec::new();
    for f in fields.iter().filter(|f| f.number == 15) {
        let file = source.get(&name(f.payload)).copied().unwrap_or(f.payload);
        wire::put_bytes(&mut set, 1, file);
    }
    Ok(set)
}
