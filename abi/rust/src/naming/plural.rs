// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! English plurals.

use super::snake;

/// Returns the English plural of a snake_case noun. Only the last word
/// changes. A word that already ends in "s" stays the same, so "settings" does
/// not become "settingss"; "x", "z", "ch" and "sh" take "es"; a consonant and
/// "y" become "ies" ("policy" is "policies"); any other word takes "s".
/// Irregular plurals ("shelf") are not handled.
pub fn plural(snake: &str) -> String {
    let (head, word) = match snake.rfind('_') {
        Some(i) => snake.split_at(i + 1),
        None => ("", snake),
    };
    format!("{head}{}", plural_word(word))
}

/// Is [`plural`] of [`snake`]: "BookAuthor" is "book_authors".
pub fn snake_plural(s: &str) -> String {
    plural(&snake(s))
}

/// Returns the plural of one lowercase word.
fn plural_word(w: &str) -> String {
    let b = w.as_bytes();
    if w.is_empty() || w.ends_with('s') {
        w.to_owned()
    } else if ["x", "z", "ch", "sh"].iter().any(|s| w.ends_with(s)) {
        format!("{w}es")
    } else if w.ends_with('y') && b.len() >= 2 && !b"aeiou".contains(&b[b.len() - 2]) {
        format!("{}ies", &w[..w.len() - 1])
    } else {
        format!("{w}s")
    }
}
