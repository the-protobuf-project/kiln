// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Compares what a plugin writes with golden files kept in a directory, for
//! Rust tests. Run the tests with `KILN_UPDATE=1` to rewrite the golden files
//! from the current output instead.
//!
//! The comparison is byte for byte, so stop git from changing line endings in
//! the golden directory, and in the input protos, whose comments often reach
//! the output. Add to .gitattributes:
//!
//! ```text
//! testdata/** text eol=lf
//! ```

use std::collections::BTreeMap;
use std::path::Path;

/// The environment variable that makes [`check`] rewrite the golden files
/// instead of comparing with them, when it is set and not "0" or "false".
pub const UPDATE_ENV: &str = "KILN_UPDATE";

/// Reports whether [`UPDATE_ENV`] is set.
pub fn update() -> bool {
    std::env::var(UPDATE_ENV).is_ok_and(|v| !v.is_empty() && v != "0" && v != "false")
}

/// Compares files, a map from a slash-separated path to its content, with
/// the files under dir, and panics listing each file that differs, is
/// missing, or is extra. With [`UPDATE_ENV`] set it makes dir hold exactly
/// files.
#[track_caller]
pub fn check(dir: impl AsRef<Path>, files: &BTreeMap<String, String>) {
    let problems =
        if update() { write(dir.as_ref(), files).map(|()| Vec::new()) } else { compare(dir.as_ref(), files) };
    match problems {
        Ok(p) if p.is_empty() => {}
        Ok(p) => panic!("{}", p.join("\n")),
        Err(e) => panic!("{e}"),
    }
}

/// Returns how files differ from the golden files under dir, one line or
/// more for each file. It is an error when dir cannot be read.
pub fn compare(dir: &Path, files: &BTreeMap<String, String>) -> Result<Vec<String>, String> {
    let want = read(dir)
        .map_err(|e| format!("read golden files in {} (run with {UPDATE_ENV}=1 to make them): {e}", dir.display()))?;
    let mut out = Vec::new();
    for (name, got) in files {
        match want.get(name) {
            None => out.push(format!("unexpected output file {name} (run with {UPDATE_ENV}=1 if it is right)")),
            Some(w) if w != got => out.push(format!(
                "output differs for {name} (run with {UPDATE_ENV}=1 if it is right):\n{}",
                first_diff(w, got)
            )),
            Some(_) => {}
        }
    }
    for name in want.keys().filter(|n| !files.contains_key(*n)) {
        out.push(format!("missing output file {name} (the golden file exists, nothing was written)"));
    }
    Ok(out)
}

/// Panics listing every file that differs between two runs of a plugin on
/// the same input. Run the plugin twice in one test and pass both outputs.
///
/// A golden test alone does not find this kind of bug. A `HashMap` is
/// iterated in a random order, so a plugin that writes its entries without
/// sorting them can write different output on each run.
#[track_caller]
pub fn same(first: &BTreeMap<String, String>, second: &BTreeMap<String, String>) {
    let problems = differences(first, second);
    if !problems.is_empty() {
        panic!("{}", problems.join("\n"));
    }
}

/// Returns how two runs differ, file by file.
pub fn differences(first: &BTreeMap<String, String>, second: &BTreeMap<String, String>) -> Vec<String> {
    let names: std::collections::BTreeSet<&String> = first.keys().chain(second.keys()).collect();
    let mut out = Vec::new();
    for name in names {
        match (first.get(name), second.get(name)) {
            (None, _) => out.push(format!("output changes between runs: {name} is written on the second run only")),
            (_, None) => out.push(format!("output changes between runs: {name} is written on the first run only")),
            (Some(a), Some(b)) if a != b => out.push(format!(
                "output changes between runs: {name} differs.\n{}\nThis is almost always a HashMap written in its own order; sort the keys first, or use a BTreeMap.",
                first_diff(a, b)
            )),
            _ => {}
        }
    }
    out
}

/// Replaces dir with files.
fn write(dir: &Path, files: &BTreeMap<String, String>) -> Result<(), String> {
    if dir.exists() {
        std::fs::remove_dir_all(dir).map_err(|e| format!("clean golden: {e}"))?;
    }
    for (name, content) in files {
        let path = dir.join(name);
        if let Some(parent) = path.parent() {
            std::fs::create_dir_all(parent).map_err(|e| format!("mkdir: {e}"))?;
        }
        std::fs::write(&path, content).map_err(|e| format!("write golden: {e}"))?;
    }
    Ok(())
}

/// Returns every file under dir by its slash-separated path.
pub(crate) fn read(dir: &Path) -> std::io::Result<BTreeMap<String, String>> {
    let mut out = BTreeMap::new();
    let mut stack = vec![dir.to_path_buf()];
    while let Some(d) = stack.pop() {
        for entry in std::fs::read_dir(&d)? {
            let path = entry?.path();
            if path.is_dir() {
                stack.push(path);
            } else {
                let rel = path.strip_prefix(dir).unwrap_or(&path);
                let name: Vec<String> =
                    rel.components().map(|c| c.as_os_str().to_string_lossy().into_owned()).collect();
                out.insert(name.join("/"), std::fs::read_to_string(&path)?);
            }
        }
    }
    Ok(out)
}

/// Shows the first line that differs between want and got.
pub(crate) fn first_diff(want: &str, got: &str) -> String {
    let (w, g): (Vec<&str>, Vec<&str>) = (want.split('\n').collect(), got.split('\n').collect());
    for i in 0..w.len().max(g.len()) {
        let (a, b) = (w.get(i).copied().unwrap_or("<EOF>"), g.get(i).copied().unwrap_or("<EOF>"));
        if a != b {
            return format!("line {}:\n  want: {a:?}\n  got:  {b:?}", i + 1);
        }
    }
    "contents differ".to_owned()
}
