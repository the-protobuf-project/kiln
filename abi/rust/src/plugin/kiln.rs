// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The Context: attached by kiln, or made by running kiln.

use super::cache::Cache;
use super::spawn::ask_kiln;
use super::{Error, Gen};
use crate::factsv1;
use crate::irv1;
use crate::pluginv1::{Attachment, Context};
use crate::{sys, wire};
use prost::Message;
use std::collections::HashMap;
use std::path::{Path, PathBuf};

/// The environment variable that says which kiln program to run when the
/// request came from protoc or buf. When it is empty, kiln is looked for on
/// PATH.
pub const KILN_ENV: &str = "KILN";

impl Gen {
    /// Returns what kiln knows about the request's files. kiln sends it with
    /// the request; under protoc or buf it is made by running kiln on the
    /// request's descriptors, once, or read from the cache of an earlier run
    /// (see [`CACHE_ENV`](super::CACHE_ENV)). See [`KILN_ENV`].
    pub fn context(&self) -> Result<&Context, Error> {
        self.context.get_or_init(|| self.load()).as_ref().map_err(Clone::clone)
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
        super::check_kiln(&c.kiln_version, self.min_kiln)?;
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

/// Has kiln make the Context of the files of the request, or reads it from
/// the cache when kiln made it before for the same files, kiln and kiln.yaml.
fn run_kiln(raw: &[u8]) -> Result<Context, Error> {
    let path = find_kiln()?;
    let set = descriptor_set(raw)?;
    let cache = Cache::open(&path, &set);
    if let Some(data) = cache.as_ref().and_then(Cache::get) {
        match Context::decode(data.as_slice()) {
            Ok(c) => return Ok(c),
            Err(_) => cache.as_ref().map_or((), Cache::drop_entry),
        }
    }
    let data = ask_kiln(&path, &set)?;
    let c = Context::decode(data.as_slice())
        .map_err(|e| Error::msg(format!("{} wrote a Context that does not decode: {e}", path.display())))?;
    if let Some(cache) = &cache {
        cache.put(&data);
    }
    Ok(c)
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
