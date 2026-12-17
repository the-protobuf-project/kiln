// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The errors of a plugin.

use std::fmt;

/// What a generator returns: an error goes into the response, where protoc,
/// buf and kiln report it.
pub type GenResult = Result<(), Box<dyn std::error::Error>>;

/// What [`Error::NoKiln`] says.
pub const NO_KILN: &str = "this plugin reads the API graph and facts from kiln, which is not installed: install it (\"brew install --cask the-protobuf-project/tap/kiln\", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path";

/// An error of the plugin helpers.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Error {
    /// The plugin needs kiln and cannot find it. It says [`NO_KILN`].
    NoKiln,
    /// Anything else, as a message.
    Message(String),
}

impl Error {
    /// Returns an error with a message.
    pub(crate) fn msg(text: impl Into<String>) -> Error {
        Error::Message(text.into())
    }
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Error::NoKiln => f.write_str(NO_KILN),
            Error::Message(m) => f.write_str(m),
        }
    }
}

impl std::error::Error for Error {}
