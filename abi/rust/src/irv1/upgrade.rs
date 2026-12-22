// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The 101 response of an OpenAPI operation, which switches protocols.

use super::is_false;
use serde::{Deserialize, Serialize};
use serde_json::value::RawValue;

/// The 101 response of an OpenAPI operation, which switches to another
/// protocol, such as a WebSocket. The input, the output and the streaming of the
/// method do not change.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct Upgrade {
    /// In lower case, and set only when the document states it.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub protocol: String,
    /// The description of the response, as written.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    /// The headers of the response in document order, as written.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub headers: Vec<ResponseHeader>,
    /// The full name of the message that the content schema is.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub frame: String,
    /// The content schema as written, when `frame` is not set.
    #[serde(default, skip_serializing_if = "Option::is_none", deserialize_with = "super::raw::deserialize_option")]
    pub frame_schema: Option<Box<RawValue>>,
}

impl PartialEq for Upgrade {
    fn eq(&self, other: &Self) -> bool {
        self.protocol == other.protocol
            && self.description == other.description
            && self.headers == other.headers
            && self.frame == other.frame
            && self.frame_schema.as_deref().map(RawValue::get) == other.frame_schema.as_deref().map(RawValue::get)
    }
}

/// One header of a response, as written.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct ResponseHeader {
    /// Its name.
    pub name: String,
    /// What it is.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    /// Set when it is required.
    #[serde(default, skip_serializing_if = "is_false")]
    pub required: bool,
    /// Set when it is deprecated.
    #[serde(default, skip_serializing_if = "is_false")]
    pub deprecated: bool,
    /// Its schema as written.
    #[serde(default, skip_serializing_if = "Option::is_none", deserialize_with = "super::raw::deserialize_option")]
    pub schema: Option<Box<RawValue>>,
}

impl PartialEq for ResponseHeader {
    fn eq(&self, other: &Self) -> bool {
        self.name == other.name
            && self.description == other.description
            && self.required == other.required
            && self.deprecated == other.deprecated
            && self.schema.as_deref().map(RawValue::get) == other.schema.as_deref().map(RawValue::get)
    }
}
