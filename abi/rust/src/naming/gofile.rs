// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Go comments and file names, and names made unique.

use super::snake;
use std::collections::HashSet;

/// Turns a description into Go comment lines: one tab-indented "// " line for
/// each line of desc, each ending in a newline, ready to sit above a field or
/// a declaration. A blank description gives "", so no comment is written.
pub fn go_doc(desc: &str) -> String {
    if desc.trim().is_empty() {
        return String::new();
    }
    let mut out = String::new();
    for line in desc.trim_end_matches('\n').split('\n') {
        out.push_str("\t// ");
        out.push_str(line.trim_end_matches([' ', '\t']));
        out.push('\n');
    }
    out
}

/// Turns a type name into a Go file name in snake_case: "VenueKind" is
/// "venue_kind.go". When the last word is one Go reads as a build constraint
/// (an operating system, an architecture, or "test"), guard is added, so
/// "FooWindows" with guard "enum" is "foo_windows_enum.go"; an empty guard
/// adds nothing. used keeps the names taken so far: a name already in it gets
/// a number, as [`unique`] does.
pub fn go_file(name: &str, guard: &str, used: &mut HashSet<String>) -> String {
    let mut s = snake(name);
    let last = s.rsplit('_').next().unwrap_or_default();
    if !guard.is_empty() && BUILD_WORDS.contains(&last) {
        s = format!("{s}_{guard}");
    }
    unique(&s, used) + ".go"
}

/// Returns base, or base with the smallest number from 2 up that is not in
/// used ("name2", "name3"), and adds the result to used.
pub fn unique(base: &str, used: &mut HashSet<String>) -> String {
    let mut name = base.to_owned();
    let mut i = 2;
    while used.contains(&name) {
        name = format!("{base}{i}");
        i += 1;
    }
    used.insert(name.clone());
    name
}

/// The last words of a file name that Go reads as a build constraint (GOOS
/// and GOARCH values) or as a test file.
const BUILD_WORDS: &[&str] = &[
    "aix",
    "android",
    "darwin",
    "dragonfly",
    "freebsd",
    "hurd",
    "illumos",
    "ios",
    "js",
    "linux",
    "nacl",
    "netbsd",
    "openbsd",
    "plan9",
    "solaris",
    "wasip1",
    "windows",
    "zos",
    "386",
    "amd64",
    "amd64p32",
    "arm",
    "arm64",
    "arm64be",
    "armbe",
    "loong64",
    "mips",
    "mips64",
    "mips64le",
    "mips64p32",
    "mips64p32le",
    "mipsle",
    "ppc",
    "ppc64",
    "ppc64le",
    "riscv",
    "riscv64",
    "s390",
    "s390x",
    "sparc",
    "sparc64",
    "wasm",
    "test",
];
