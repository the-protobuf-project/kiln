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

/// Turns snake_case into a Go PascalCase name, with Go's acronyms:
/// "author_id" is "AuthorID", "isbn" is "ISBN", "display_name" is
/// "DisplayName".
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
