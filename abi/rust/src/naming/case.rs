// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Case conversion.

use super::upper_first;

/// Lowercase words and their Go spelling, as in
/// https://go.dev/wiki/CodeReviewComments#initialisms.
const GO_ACRONYMS: &[(&str, &str)] = &[
    ("id", "ID"),
    ("url", "URL"),
    ("http", "HTTP"),
    ("https", "HTTPS"),
    ("uuid", "UUID"),
    ("api", "API"),
    ("uri", "URI"),
    ("ip", "IP"),
    ("isbn", "ISBN"),
    ("sql", "SQL"),
    ("db", "DB"),
    ("json", "JSON"),
    ("xml", "XML"),
    ("html", "HTML"),
    ("ok", "OK"),
    ("uid", "UID"),
];

/// Turns a protobuf name into the Go name that protoc-gen-go writes:
/// "author_id" is "AuthorId", "_x" is "XX" and "foo_2bar" is "Foo_2Bar". A
/// word starts at an underscore or a capital letter. An underscore before a
/// small letter is dropped, and one at the start becomes "X". A dot, as in
/// the name of a nested message, becomes an underscore, or nothing before a
/// small letter. It has no acronyms; [`go_name`] has. [`crate::gonames`]
/// gives the names that protoc-gen-go builds on this one.
pub fn go_pb_name(s: &str) -> String {
    let b = s.as_bytes();
    let lower = |i: usize| b.get(i).is_some_and(u8::is_ascii_lowercase);
    let mut out = Vec::with_capacity(b.len());
    let mut i = 0;
    while i < b.len() {
        match b[i] {
            b'.' if lower(i + 1) => {}
            b'.' => out.push(b'_'),
            b'_' if i == 0 || b[i - 1] == b'.' => out.push(b'X'),
            b'_' if lower(i + 1) => {}
            c @ b'0'..=b'9' => out.push(c),
            c => {
                out.push(c.to_ascii_uppercase());
                while lower(i + 1) {
                    i += 1;
                    out.push(b[i]);
                }
            }
        }
        i += 1;
    }
    String::from_utf8_lossy(&out).into_owned()
}

/// Turns snake_case into a Go PascalCase name, with Go's acronyms:
/// "author_id" is "AuthorID", "isbn" is "ISBN", "display_name" is
/// "DisplayName". This is for names that are the plugin's own: protoc-gen-go
/// writes "AuthorId", which is [`go_pb_name`].
pub fn go_name(s: &str) -> String {
    let mut out = String::new();
    for part in s.split('_') {
        let lower = part.to_lowercase();
        match GO_ACRONYMS.iter().find(|(w, _)| *w == lower) {
            Some((_, upper)) => out.push_str(upper),
            None => out.push_str(&upper_first(part)),
        }
    }
    out
}

/// Turns snake_case into camelCase. The first word stays as it is; a later
/// "id" or "ids" word becomes "ID" or "IDs": "author_id" is "authorID",
/// "display_name" is "displayName".
pub fn camel(s: &str) -> String {
    let mut parts = s.split('_');
    let mut out = parts.next().unwrap_or_default().to_owned();
    for p in parts {
        match p.to_lowercase().as_str() {
            "id" => out.push_str("ID"),
            "ids" => out.push_str("IDs"),
            _ => out.push_str(&upper_first(p)),
        }
    }
    out
}

/// Lowers the first letter of s: "BookAuthor" is "bookAuthor".
pub fn lower_first(s: &str) -> String {
    let mut chars = s.chars();
    match chars.next() {
        Some(c) => c.to_ascii_lowercase().to_string() + chars.as_str(),
        None => String::new(),
    }
}

/// Turns PascalCase or camelCase into snake_case and keeps runs of capitals
/// together: "BookAuthor" is "book_author", "AuthorID" is "author_id",
/// "HTTPServer" is "http_server". A capital starts a new word when the letter
/// before it is not a capital, or when it ends a run of capitals and a
/// lowercase letter follows (the "S" in "HTTPServer").
pub fn snake(s: &str) -> String {
    let chars: Vec<char> = s.chars().collect();
    let mut out = String::new();
    for (i, &c) in chars.iter().enumerate() {
        if i > 0 && c.is_ascii_uppercase() {
            let prev_upper = chars[i - 1].is_ascii_uppercase();
            let next_lower = chars.get(i + 1).is_some_and(char::is_ascii_lowercase);
            if !prev_upper || next_lower {
                out.push('_');
            }
        }
        out.push(c);
    }
    out.to_lowercase()
}

/// Turns a name into SCREAMING_SNAKE_CASE. A name already in that form stays
/// the same ("FOCUS_TIME"); a lowercase letter followed by a capital gets an
/// underscore between them ("focusTime" is "FOCUS_TIME"). Runs of
/// underscores become one.
pub fn upper_snake(s: &str) -> String {
    let mut out = String::new();
    let mut prev_lower = false;
    for c in s.chars() {
        if c.is_ascii_uppercase() && prev_lower {
            out.push('_');
        }
        out.push(c);
        prev_lower = c.is_ascii_lowercase();
    }
    let mut out = out.to_uppercase();
    while out.contains("__") {
        out = out.replace("__", "_");
    }
    out
}

/// Turns a name into a Go package name: lowercase, with no underscores.
/// "bookstore_v1" is "bookstorev1".
pub fn go_package(s: &str) -> String {
    s.replace('_', "").to_lowercase()
}

/// Puts an underscore before s when s does not start with a letter or an
/// underscore, so it can be an identifier: "9S" is "_9S". The empty string
/// is "_".
pub fn ident(s: &str) -> String {
    match s.bytes().next() {
        None => "_".to_owned(),
        Some(c) if c.is_ascii_alphabetic() || c == b'_' => s.to_owned(),
        Some(_) => format!("_{s}"),
    }
}
