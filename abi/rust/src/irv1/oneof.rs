// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The oneofs of a message in `kiln.ir.v1`.

use super::{Discriminator, Opt, Span, is_false};
use serde::{Deserialize, Serialize};

/// A oneof of a message.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Oneof {
    /// Its name.
    pub name: String,
    /// Set for the oneof that a proto3 optional field makes.
    #[serde(default, skip_serializing_if = "is_false")]
    pub synthetic: bool,
    /// Set for a oneof of OpenAPI that has one.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub discriminator: Option<Discriminator>,
    /// The comment before it, as for a [`Node`].
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub comment: String,
    /// The options that have no member of their own.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub options: Vec<Opt>,
    /// The whole declaration.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub span: Option<Span>,
    /// Only its name.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub name_span: Option<Span>,
}
