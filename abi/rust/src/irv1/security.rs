// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The security of an OpenAPI document.

use serde::{Deserialize, Serialize};

/// A security scheme of an OpenAPI document.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct SecurityScheme {
    /// Its name.
    pub name: String,
    /// "apiKey", "http", "oauth2", "openIdConnect" or "mutualTLS".
    #[serde(rename = "type")]
    pub type_: String,
    /// What it is.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    /// The "in" of OpenAPI: where an API key is sent.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub location: String,
    /// The "name" of OpenAPI: the header, query or cookie of an API key.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub parameter_name: String,
    /// The HTTP scheme, such as "bearer".
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub scheme: String,
    /// The format of a bearer token.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub bearer_format: String,
    /// The "openIdConnectUrl" of OpenAPI.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub open_id_connect_url: String,
    /// The flows of an OAuth 2 scheme.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub flows: Vec<OAuthFlow>,
}

/// One flow of an OAuth 2 security scheme.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct OAuthFlow {
    /// The key as written, such as "clientCredentials".
    pub flow: String,
    /// Where the user authorizes.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub authorization_url: String,
    /// Where a token is asked for.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub token_url: String,
    /// Where a token is refreshed.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub refresh_url: String,
    /// Its scopes.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub scopes: Vec<Scope>,
}

/// One scope of an OAuth 2 flow.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Scope {
    /// Its name.
    pub name: String,
    /// What it allows.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
}

/// One alternative of the security of a method: all its schemes are needed
/// together. One with no schemes means no authentication.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct SecurityRequirement {
    /// The schemes it needs.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub schemes: Vec<SchemeUse>,
}

/// A security scheme that a requirement needs, and its scopes.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct SchemeUse {
    /// The name of the scheme, as in `File::security_schemes`.
    pub name: String,
    /// The scopes it needs.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub scopes: Vec<String>,
}
