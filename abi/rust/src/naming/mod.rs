// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Turns names into identifiers for generated code: case conversion
//! (snake_case, camelCase, PascalCase, SCREAMING_SNAKE_CASE), English plurals,
//! Go acronyms, and the reserved words of Go, Rust and TypeScript. It knows
//! nothing of protobuf; it works on plain strings. It gives what the Go
//! package `abi/go/naming` gives, and the two are tested on the same cases.

mod case;
mod gofile;
mod keyword;
mod plural;

pub use case::{camel, go_name, go_package, go_pb_name, ident, lower_first, snake, upper_snake};
pub use gofile::{go_doc, go_file, unique};
pub use keyword::{go_keyword, rust_ident, rust_keyword, ts_keyword};
pub use plural::{plural, snake_plural};

/// Returns s with its first character in upper case, when it is an ASCII
/// letter.
fn upper_first(s: &str) -> String {
    let mut chars = s.chars();
    match chars.next() {
        Some(c) => c.to_ascii_uppercase().to_string() + chars.as_str(),
        None => String::new(),
    }
}
