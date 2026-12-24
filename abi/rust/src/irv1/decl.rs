// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The declarations of `kiln.ir.v1` inside a file.

use super::{Discriminator, Node, Resource, is_false};
use serde::{Deserialize, Serialize};

/// A message and what is declared in it.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Message {
    /// The full name and the rest that every declaration has.
    #[serde(flatten)]
    pub node: Node,
    /// Set for a message that is only visible in its file.
    #[serde(default, skip_serializing_if = "is_false")]
    pub local: bool,
    /// Set when its `features.json_format` is not that of its file.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub json_format: String,
    /// Its `google.api.resource`.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub resource: Option<Resource>,
    /// Its fields.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub fields: Vec<Field>,
    /// Its oneofs.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub oneofs: Vec<Oneof>,
    /// The messages declared in it.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub messages: Vec<Message>,
    /// The enums declared in it.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub enums: Vec<Enum>,
    /// The extensions declared in it.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub extensions: Vec<Field>,
    /// Its extension ranges.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub extendable: Vec<Numbers>,
    /// Its reserved numbers.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub reserved: Vec<Numbers>,
    /// Its reserved names.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub reserved_names: Vec<String>,
    /// Set for a message that kiln made for a request or a response: it is not in the source.
    #[serde(default, skip_serializing_if = "is_false")]
    pub synthetic: bool,
    /// The kind of a GraphQL type: "object", "interface", "input" or "union".
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub source_kind: String,
    /// The full names of the interfaces a GraphQL type implements.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub implements: Vec<String>,
}

/// A oneof of a message.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Oneof {
    /// Its name.
    pub name: String,
    /// Set for the oneof that a proto3 optional field makes.
    #[serde(default, skip_serializing_if = "is_false")]
    pub synthetic: bool,
    /// Set for a oneof of OpenAPI that has one.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub discriminator: Option<Discriminator>,
}

/// A range of field or value numbers, both ends included.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Numbers {
    /// The first number.
    pub first: i32,
    /// The last number.
    pub last: i32,
}

/// A field of a message, or an extension.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Field {
    /// The full name and the rest that every declaration has.
    #[serde(flatten)]
    pub node: Node,
    /// The message an extension extends.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub extends: String,
    /// The field number.
    pub number: i32,
    /// The scalar type, or "message" or "enum".
    #[serde(rename = "type")]
    pub type_: String,
    /// The full name of the message or enum.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub type_name: String,
    /// "singular", "optional", "repeated" or "map".
    pub cardinality: String,
    /// The type of a map's keys; `type_` is that of its values.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub map_key: String,
    /// The name in JSON; empty when its value is not under a key of its own.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub json_name: String,
    /// The oneof it is in.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub oneof: String,
    /// The default value, when one is written, also when it is "".
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub default: Option<String>,
    /// The `google.api.field_behavior` values, such as "required".
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub behavior: Vec<String>,
    /// Its `google.api.resource_reference`.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub reference: Option<Reference>,
    /// "required" of proto2, not `field_behavior`.
    #[serde(default, skip_serializing_if = "is_false")]
    pub required: bool,
    /// Set for a list of numbers that is not packed.
    #[serde(default, skip_serializing_if = "is_false")]
    pub expanded: bool,
    /// Set for a group.
    #[serde(default, skip_serializing_if = "is_false")]
    pub delimited: bool,
    /// Set for a string, or a map with strings as keys or values, that
    /// parsers do not check to be UTF-8: every string of proto2, and
    /// `features.utf8_validation = NONE` in an edition.
    #[serde(default, skip_serializing_if = "is_false")]
    pub unverified: bool,
    /// Where an OpenAPI parameter is: "path", "query", "header", "cookie" or "querystring".
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub location: String,
    /// The OpenAPI "format" as written, also when kiln maps it to a type.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub format: String,
    /// Set when OpenAPI allows null for it.
    #[serde(default, skip_serializing_if = "is_false")]
    pub nullable: bool,
    /// The full name of the GraphQL custom scalar it is declared with.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub scalar_name: String,
    /// The arguments of a GraphQL field below the root.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub arguments: Vec<Field>,
}

/// The `google.api.resource_reference` of a field.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Reference {
    /// The type of that resource, or "*".
    #[serde(rename = "type", default, skip_serializing_if = "String::is_empty")]
    pub type_: String,
    /// Set when the resource is a parent of this type.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub child_type: String,
}

/// An enum and its values.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Enum {
    /// The full name and the rest that every declaration has.
    #[serde(flatten)]
    pub node: Node,
    /// Set for an enum that is only visible in its file.
    #[serde(default, skip_serializing_if = "is_false")]
    pub local: bool,
    /// Set for a closed enum: numbers that are none of its values are refused.
    #[serde(default, skip_serializing_if = "is_false")]
    pub closed: bool,
    /// As that of a message.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub json_format: String,
    /// Its values.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub values: Vec<EnumValue>,
    /// Its reserved numbers.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub reserved: Vec<Numbers>,
    /// Its reserved names.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub reserved_names: Vec<String>,
}

/// One value of an enum.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct EnumValue {
    /// The full name and the rest that every declaration has.
    #[serde(flatten)]
    pub node: Node,
    /// Its number.
    pub number: i32,
    /// What it is in JSON, when that is not its name.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub json_name: Option<String>,
}
