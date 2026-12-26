// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The services, methods and resources of `kiln.ir.v1`.

use super::{Node, SecurityRequirement, Upgrade, is_false};
use serde::{Deserialize, Serialize};

/// A service and its methods.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Service {
    /// The full name and the rest that every declaration has.
    #[serde(flatten)]
    pub node: Node,
    /// Its `google.api.default_host`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub default_host: String,
    /// Its `google.api.oauth_scopes`.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub oauth_scopes: Vec<String>,
    /// Its methods.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub methods: Vec<Method>,
}

/// One method of a service.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Method {
    /// The full name and the rest that every declaration has.
    #[serde(flatten)]
    pub node: Node,
    /// The full name of the input message.
    pub input: String,
    /// The full name of the output message.
    pub output: String,
    /// Set when the client streams.
    #[serde(default, skip_serializing_if = "is_false")]
    pub client_streaming: bool,
    /// Set when the server streams.
    #[serde(default, skip_serializing_if = "is_false")]
    pub server_streaming: bool,
    /// `google.api.http`, then its additional bindings.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub http: Vec<HttpRule>,
    /// `google.api.method_signature`, as lists of fields.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub signatures: Vec<Vec<String>>,
    /// Its `google.longrunning.operation_info`.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub long_running: Option<LongRunning>,
    /// The path as written under "paths" in OpenAPI.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub source_path: String,
    /// All the tags of the operation, as written.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub tags: Vec<String>,
    /// As written.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub summary: String,
    /// As written.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    /// The alternatives in effect: the operation's own, else the document's.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub security: Vec<SecurityRequirement>,
    /// The 101 response of the operation, as written.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub upgrade: Option<Upgrade>,
}

/// One HTTP binding of a method, from `google.api.http`.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct HttpRule {
    /// "GET", or the kind of a custom pattern.
    pub verb: String,
    /// Such as "/v1/{name=shelves/*/books/*}".
    pub path: String,
    /// A field of the request, or "*" for all of it.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub body: String,
    /// The field that is the response body.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub response_body: String,
    /// What the path binds, in the order written.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub variables: Vec<PathVariable>,
}

/// One variable of the path of an [`HttpRule`].
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct PathVariable {
    /// The request field it binds, "book.name" for a nested one.
    pub field: String,
    /// What it matches, as written after "=": "shelves/*/books/*". It is "*"
    /// for a variable with no "=".
    pub template: String,
}

/// The `google.longrunning.operation_info` of a method.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct LongRunning {
    /// The type of the response.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub response_type: String,
    /// The type of the metadata.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub metadata_type: String,
    /// The full name of the message `response_type` resolves to, or empty
    /// when none does.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub response_type_name: String,
    /// The full name of the message `metadata_type` resolves to, or empty.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub metadata_type_name: String,
}

/// A `google.api.resource`, declared on a message or in a file.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Resource {
    /// The type is the name.
    #[serde(flatten)]
    pub node: Node,
    /// Its patterns.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub patterns: Vec<String>,
    /// Its singular name.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub singular: String,
    /// Its plural name.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub plural: String,
    /// The field that holds the name, as written, or empty: then `name`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub name_field: String,
    /// The history, as the enum name written.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub history: String,
    /// The styles, as the enum names written.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub style: Vec<String>,
}
