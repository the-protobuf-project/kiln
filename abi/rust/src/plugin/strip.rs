// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! A request without kiln's Context, and a [`Gen`] for a request that the
//! plugin changed.

use super::{Error, Gen};
use crate::google::protobuf::compiler::CodeGeneratorRequest;
use crate::pluginv1::KILN_CONTEXT_FIELD;
use crate::wire;
use prost::Message;

/// Returns the encoded request `req` as protoc sends it: without kiln's
/// Context, and with every other field as it is encoded, known or not. A
/// plugin that hands its request to another program, such as protoc-gen-go
/// run as a child, sends this, so that the other program need not skip the
/// Context. `plugin.StripContext` in abi/go.
pub fn strip_context(req: &[u8]) -> Result<Vec<u8>, Error> {
    CodeGeneratorRequest::decode(req).map_err(|e| Error::msg(format!("the request does not decode: {e}")))?;
    let fields = wire::fields(req).map_err(|e| Error::msg(format!("the request does not decode: {e}")))?;
    let mut out = Vec::with_capacity(req.len());
    for f in fields.iter().filter(|f| f.number != KILN_CONTEXT_FIELD) {
        out.extend_from_slice(f.raw);
    }
    Ok(out)
}

/// Returns a [`Gen`] for the encoded request `req`, which the plugin made or
/// changed, such as its own with the files of a reference image added. The
/// Context that kiln sent covers only the files kiln saw. This `Gen` does
/// not use a Context that `req` carries, and has kiln make one from the files
/// of `req` when it is first asked, as under protoc. An error of that run is
/// the error of [`Gen::context`], [`Gen::ir`] and the others.
/// `plugin.NewGen` in abi/go.
///
/// Use it to read. What is written to it is not part of the plugin's
/// response.
pub fn new_gen(req: &[u8]) -> Result<Gen, Error> {
    super::Options::default().new_gen(req)
}

impl super::Options {
    /// Is [`new_gen`] with the plugin's options: its Context is checked
    /// against [`minimum_kiln`](super::Options::minimum_kiln), as that of
    /// [`serve`](super::Options::serve) is.
    pub fn new_gen(&self, req: &[u8]) -> Result<Gen, Error> {
        let mut g = Gen::new(strip_context(req)?)?;
        g.min_kiln = self.minimum_kiln;
        Ok(g)
    }
}
