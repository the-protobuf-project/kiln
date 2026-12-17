// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The compiler that runs the plugin.

use super::Gen;
use crate::pluginv1::{Attachment, Context};
use prost::Message;

impl Gen {
    /// Returns the program that runs the plugin and its version, for the
    /// header of a generated file (see [`crate::header::Info`]): "kiln
    /// v0.4.0" when kiln runs it, and "protoc v6.31.1" when protoc or buf does
    /// and the request says which version. It is "" when the request does not
    /// say, which the header writes as "protoc (unknown)", as protoc-gen-go
    /// does. The tests of "kiln plugin test" and [`crate::plugintest`] send
    /// no version, so golden files do not change with kiln's version and are
    /// the same under kiln and protoc. It never runs kiln.
    pub fn compiler(&self) -> String {
        if let Some(c) = self.sent() {
            if !c.kiln_version.is_empty() {
                return format!("kiln v{}", c.kiln_version.trim_start_matches('v'));
            }
        }
        let Some(v) = &self.request.compiler_version else {
            return String::new();
        };
        let mut s = format!("protoc v{}.{}.{}", v.major(), v.minor(), v.patch());
        if !v.suffix().is_empty() {
            s = format!("{s}-{}", v.suffix());
        }
        s
    }

    /// Reports whether the request came with kiln's Context, that is, whether
    /// kiln runs the plugin.
    pub fn attached(&self) -> bool {
        self.sent().is_some()
    }

    /// Returns the Context that came with the request. It is decoded once.
    pub(crate) fn sent(&self) -> Option<&Context> {
        self.sent.get_or_init(|| Attachment::decode(self.raw.as_slice()).ok().and_then(|a| a.kiln_context)).as_ref()
    }
}
