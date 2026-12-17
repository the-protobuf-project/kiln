// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The reserved words of Go, Rust and TypeScript.

/// The Go keywords.
const GO: &[&str] = &[
    "break",
    "case",
    "chan",
    "const",
    "continue",
    "default",
    "defer",
    "else",
    "fallthrough",
    "for",
    "func",
    "go",
    "goto",
    "if",
    "import",
    "interface",
    "map",
    "package",
    "range",
    "return",
    "select",
    "struct",
    "switch",
    "type",
    "var",
];

/// The strict and reserved keywords of Rust 2024.
const RUST: &[&str] = &[
    "as", "async", "await", "break", "const", "continue", "crate", "dyn", "else", "enum", "extern", "false", "fn",
    "for", "gen", "if", "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return", "self",
    "Self", "static", "struct", "super", "trait", "true", "type", "unsafe", "use", "where", "while", "abstract",
    "become", "box", "do", "final", "macro", "override", "priv", "try", "typeof", "unsized", "virtual", "yield",
];

/// The reserved words of TypeScript and of strict JavaScript, and three names
/// that generated code should not declare.
const TS: &[&str] = &[
    "break",
    "case",
    "catch",
    "class",
    "const",
    "continue",
    "debugger",
    "default",
    "delete",
    "do",
    "else",
    "enum",
    "export",
    "extends",
    "false",
    "finally",
    "for",
    "function",
    "if",
    "import",
    "in",
    "instanceof",
    "new",
    "null",
    "return",
    "super",
    "switch",
    "this",
    "throw",
    "true",
    "try",
    "typeof",
    "var",
    "void",
    "while",
    "with",
    "yield",
    "let",
    "static",
    "implements",
    "interface",
    "package",
    "private",
    "protected",
    "public",
    "await",
    "arguments",
    "eval",
    "undefined",
    "NaN",
    "Infinity",
];

/// Reports whether s is a Go keyword, which cannot be a name.
pub fn go_keyword(s: &str) -> bool {
    GO.contains(&s)
}

/// Reports whether s is a Rust keyword, strict or reserved, up to the 2024
/// edition of Rust.
pub fn rust_keyword(s: &str) -> bool {
    RUST.contains(&s)
}

/// Returns s as a Rust identifier. A keyword becomes a raw identifier
/// ("type" is "r#type"), except the four that Rust does not allow as raw
/// identifiers ("crate", "self", "Self", "super"), which get an underscore at
/// the end ("self_").
pub fn rust_ident(s: &str) -> String {
    match s {
        "crate" | "self" | "Self" | "super" => format!("{s}_"),
        _ if rust_keyword(s) => format!("r#{s}"),
        _ => s.to_owned(),
    }
}

/// Reports whether s is a reserved word of TypeScript or of JavaScript in
/// strict mode, or one of the names "undefined", "NaN" and "Infinity", none
/// of which generated code should declare.
pub fn ts_keyword(s: &str) -> bool {
    TS.contains(&s)
}
