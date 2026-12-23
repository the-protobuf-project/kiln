// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The refusals, in the words of protoc-gen-go v1.36, so that a plugin which
//! moves from protogen to this module fails with the same words.

use crate::plugin::Error;

/// The page that protoc-gen-go names in its refusals.
const DOC_URL: &str = "https://protobuf.dev/reference/go/go-generated#package";

/// Says that neither go_package nor an M parameter names the Go package of
/// the file.
pub(super) fn no_import_path(file: &str) -> Error {
    Error::msg(format!(
        "unable to determine Go import path for {file:?}\n\n\
         Please specify either:\n\
         \t• a \"go_package\" option in the .proto source file, or\n\
         \t• a \"M\" argument on the command line.\n\n\
         See {DOC_URL} for more information.\n"
    ))
}

/// Says that the import path has neither a dot nor a slash, so it is most
/// likely a package name.
pub(super) fn bad_import_path(import_path: &str, file: &str) -> Error {
    Error::msg(format!(
        "invalid Go import path {import_path:?} for {file:?}\n\n\
         The import path must contain at least one period ('.') or forward slash ('/') character.\n\n\
         See {DOC_URL} for more information.\n"
    ))
}

/// Says that paths= has a value that is neither of its two.
pub(super) fn path_type(value: &str) -> Error {
    Error::msg(format!("unknown path type {value:?}: want \"import\" or \"source_relative\""))
}

/// Refuses a value of annotate_code that is not a boolean.
pub(super) fn check_annotate(key: &str, value: &str) -> Result<(), Error> {
    match value {
        "true" | "" | "false" => Ok(()),
        _ => Err(Error::msg(format!("bad value for parameter {key:?}: want \"true\" or \"false\""))),
    }
}

/// Refuses a value of default_api_level, or of apilevelM<file>, that is
/// not an API level.
pub(super) fn check_api_level(key: &str, value: &str) -> Result<(), Error> {
    match value {
        "API_OPEN" | "API_HYBRID" | "API_OPAQUE" => Ok(()),
        _ => Err(Error::msg(format!(
            "unknown API level {value:?} for parameter {key:?}: want \"API_OPEN\", \"API_HYBRID\" or \"API_OPAQUE\""
        ))),
    }
}
