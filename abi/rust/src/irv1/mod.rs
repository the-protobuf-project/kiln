// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! `kiln.ir.v1`, the API graph as JSON that "kiln --emit=ir-json" writes and
//! that kiln attaches for its plugins, as serde types. docs/ir.md in the kiln
//! repository describes every member. They match the Go types of `abi/go/irv1`,
//! with which kiln writes the format.
//!
//! ```
//! let doc: kiln_abi::irv1::Document =
//!     serde_json::from_str(r#"{"version":"kiln.ir.v1","files":[{"name":"a.proto","syntax":"proto3"}]}"#).unwrap();
//! assert_eq!(doc.file("a.proto").unwrap().syntax, "proto3");
//! ```
//!
//! Within one version members are only added, and a reader ignores what it
//! does not know. A member that is empty or false is left out of the JSON.
//! Each declaration has a [`Node`], in the member `node`, whose members are
//! written in the declaration's own JSON object.

mod decl;
mod oneof;
mod raw;
mod security;
mod service;
mod source;
mod upgrade;

pub use decl::*;
pub use oneof::Oneof;
pub use security::*;
use serde::{Deserialize, Serialize};
pub use service::*;
pub use source::*;
pub use upgrade::*;

/// The name of the format.
pub const VERSION: &str = "kiln.ir.v1";

/// The whole output.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Document {
    /// Always [`VERSION`].
    pub version: String,
    /// The files, each after the files it imports.
    #[serde(default)]
    pub files: Vec<File>,
}

impl Document {
    /// Returns the file with the given path.
    pub fn file(&self, path: &str) -> Option<&File> {
        self.files.iter().find(|f| f.node.name == path)
    }
}

/// What every declaration has.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Node {
    /// The full name, the type of a resource, or the path of a file.
    pub name: String,
    /// The file the node is written in, when that is not the one it is
    /// listed under.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub file: String,
    /// The comment before it, without its markers.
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
    /// The name as written in the source, set only when it differs from the last part of the name.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub source_name: String,
    /// The "x-" keys of the OpenAPI object the node came from, in the order written.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub source_extensions: Vec<SourceExtension>,
}

/// One option, as protobuf encodes its value. (`Option` in Go.)
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Opt {
    /// "deprecated", or the full name of an extension.
    pub name: String,
    /// Its field number in the options message.
    pub number: i32,
    /// The value in the protobuf wire format, base64 in the JSON.
    #[serde(default, serialize_with = "crate::base64::serialize", deserialize_with = "crate::base64::deserialize")]
    pub value: Vec<u8>,
    /// Where it is written.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub span: Option<Span>,
}

/// A place in the file the node is in. `end` is the place after the last
/// character.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Span {
    /// The first character.
    pub start: Position,
    /// The place after the last character.
    pub end: Position,
}

/// A place in a file. `line` and `column` count from 1, `offset` from 0, all
/// in bytes.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Position {
    /// The line, from 1.
    pub line: i64,
    /// The column, from 1, in bytes.
    pub column: i64,
    /// The offset in the file, from 0, in bytes.
    pub offset: i64,
}

/// One file and what it declares.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct File {
    /// The name is the path of the file.
    #[serde(flatten)]
    pub node: Node,
    /// The package.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub package: String,
    /// "proto2", "proto3", "editions", "openapi" or "graphql".
    pub syntax: String,
    /// Set when `syntax` is "editions", such as "2023" or "2024"; for OpenAPI
    /// it is the version, such as "3.1".
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub edition: String,
    /// `features.json_format` as it holds in a protobuf file: "allow" or
    /// "legacy_best_effort". A message or an enum says its own when another holds.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub json_format: String,
    /// The imports.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub imports: Vec<FileImport>,
    /// The messages at the top of the file.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub messages: Vec<Message>,
    /// The enums at the top of the file.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub enums: Vec<Enum>,
    /// The services.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub services: Vec<Service>,
    /// The extensions at the top of the file.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub extensions: Vec<Field>,
    /// The resources of `google.api.resource_definition`.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub resources: Vec<Resource>,
    /// The OpenAPI info object.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub info: Option<Info>,
    /// All the servers of an OpenAPI document, in order.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub servers: Vec<Server>,
    /// The security schemes of an OpenAPI document.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub security_schemes: Vec<SecurityScheme>,
    /// The custom scalars of a GraphQL schema.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub scalars: Vec<Scalar>,
}

/// One import of a file.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct FileImport {
    /// The path of the imported file.
    pub path: String,
    /// Set for "import public".
    #[serde(default, skip_serializing_if = "is_false")]
    pub public: bool,
    /// Set for "import option", in edition 2024.
    #[serde(default, skip_serializing_if = "is_false")]
    pub option: bool,
}

/// Reports whether b is false, for `skip_serializing_if`.
#[allow(clippy::trivially_copy_pass_by_ref)]
pub(crate) fn is_false(b: &bool) -> bool {
    !*b
}
