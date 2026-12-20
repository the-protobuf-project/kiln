// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! What an OpenAPI document or a GraphQL schema says and a proto cannot. A
//! proto input has none of it, and it is in the JSON only, not in the text form.

use super::{Node, Span};
use serde::{Deserialize, Serialize};
use serde_json::value::RawValue;

/// One "x-" key of the OpenAPI object a node came from.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct SourceExtension {
    /// The key as written, such as "x-immutable".
    pub name: String,
    /// The value as JSON, unchanged.
    #[serde(deserialize_with = "super::raw::deserialize")]
    pub value: Box<RawValue>,
    /// Where it is written.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub span: Option<Span>,
}

impl PartialEq for SourceExtension {
    fn eq(&self, other: &Self) -> bool {
        self.name == other.name && self.value.get() == other.value.get() && self.span == other.span
    }
}

/// The OpenAPI info object, as written.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Info {
    /// The title of the API.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub title: String,
    /// The version of the API.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub version: String,
    /// A short summary.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub summary: String,
    /// A longer description.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    /// The URL of the terms of service.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub terms_of_service: String,
    /// The contact.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub contact: Option<Contact>,
    /// The license.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub license: Option<License>,
}

/// The contact of an OpenAPI info object.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Contact {
    /// The name.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub name: String,
    /// The URL.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub url: String,
    /// The email address.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub email: String,
}

/// The license of an OpenAPI info object.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct License {
    /// The name.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub name: String,
    /// The SPDX identifier.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub identifier: String,
    /// The URL.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub url: String,
}

/// One server of an OpenAPI document.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Server {
    /// Its URL.
    pub url: String,
    /// What it is.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    /// The variables of its URL.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub variables: Vec<ServerVariable>,
}

/// A variable of a server URL.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct ServerVariable {
    /// Its name.
    pub name: String,
    /// Its default value.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub default: String,
    /// The values it may have.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub r#enum: Vec<String>,
    /// What it is.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
}

/// A custom scalar of a GraphQL schema. Its name is the full name.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
pub struct Scalar {
    /// The full name and the rest that every declaration has.
    #[serde(flatten)]
    pub node: Node,
    /// The URL of its `@specifiedBy` directive.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub specified_by: String,
}

/// Tells which member of a oneof a value is, as OpenAPI does.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Discriminator {
    /// The name of the property that tells.
    pub property: String,
    /// Which value selects which field.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub mapping: Vec<DiscriminatorMapping>,
}

/// Maps a value of the discriminator property to a member.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct DiscriminatorMapping {
    /// A value of the property.
    pub value: String,
    /// The name of the field of the oneof that the value selects.
    pub field: String,
}
