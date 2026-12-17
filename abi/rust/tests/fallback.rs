// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Under protoc and buf the plugin runs kiln for the Context. A shell script
//! stands in for kiln here, so this test runs on Unix only.
#![cfg(unix)]

mod common;

use common::{canned, env_lock, request, serve, set_env, summary};
use kiln_abi::google::protobuf::FileDescriptorSet;
use kiln_abi::plugin::{CACHE_ENV, Options};
use prost::Message;
use std::os::unix::fs::PermissionsExt;
use std::path::{Path, PathBuf};

/// The stand-in for kiln: it reads the set on stdin, or from a file as a
/// kiln that cannot read stdin does, and writes a canned Context. "fail" in
/// its directory makes it fail, and "old" makes it fail on "-" as an older
/// kiln does. It keeps its arguments in runs.
const SCRIPT: &str = r#"#!/bin/sh
d='DIR'
echo "$*" >> "$d/runs"
if [ -e "$d/fail" ]; then echo 'error[proto::link]: no such type' >&2; exit 1; fi
if [ "$2" = "-" ]; then
  if [ -e "$d/old" ]; then printf 'error[proto::input]: cannot read input: no such file or directory\n --> -\n\n1 error\n' >&2; exit 1; fi
  cat > "$d/input.binpb" && cat "$d/context.binpb"
else
  cp "$2" "$d/input.binpb" && cp "$d/context.binpb" "${1#--emit=plugin-context=}"
fi
"#;

/// Makes the stand-in in a new directory named for test, sets KILN to it,
/// and turns the cache off.
fn fake(test: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!("kiln-abi-{test}-{}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).unwrap();
    std::fs::write(dir.join("context.binpb"), canned("fallback").encode_to_vec()).unwrap();
    let kiln = dir.join("kiln");
    std::fs::write(&kiln, SCRIPT.replace("DIR", &dir.display().to_string())).unwrap();
    std::fs::set_permissions(&kiln, std::fs::Permissions::from_mode(0o755)).unwrap();
    set_env("KILN", &kiln);
    set_env(CACHE_ENV, "off");
    dir
}

/// Returns the arguments of each run of the stand-in.
fn runs(dir: &Path) -> Vec<String> {
    std::fs::read_to_string(dir.join("runs")).unwrap_or_default().lines().map(String::from).collect()
}

/// Runs the summary plugin under "protoc" and checks what it wrote.
fn check() {
    let resp = serve(&Options::default(), &request(None), summary);
    assert_eq!(resp.error, None);
    assert_eq!(resp.file[0].content(), "fallback 2024 EDITION_2024 1 M");
}

#[test]
fn fallback() {
    let _lock = env_lock();
    let dir = fake("fallback");
    check();
    assert_eq!(runs(&dir), ["--emit=plugin-context -"]);
    let set = FileDescriptorSet::decode(std::fs::read(dir.join("input.binpb")).unwrap().as_slice()).unwrap();
    assert_eq!(set.file.len(), 1);
    assert_eq!(set.file[0].name(), "a.proto");

    std::fs::write(dir.join("fail"), "").unwrap();
    let resp = serve(&Options::default(), &request(None), summary);
    assert!(
        resp.error()
            .contains("could not compile the request's files (exit status 1):\nerror[proto::link]: no such type"),
        "{:?}",
        resp.error()
    );
    std::fs::remove_dir_all(&dir).unwrap();
}

#[test]
fn old_kiln_is_run_on_files() {
    let _lock = env_lock();
    let dir = fake("old");
    std::fs::write(dir.join("old"), "").unwrap();
    check();
    let ran = runs(&dir);
    assert_eq!(ran.len(), 2, "{ran:?}");
    assert!(ran[1].starts_with("--emit=plugin-context="), "{ran:?}");
    std::fs::remove_dir_all(&dir).unwrap();
}

#[test]
fn cache() {
    let _lock = env_lock();
    let dir = fake("cache");
    let cache = dir.join("cache");
    set_env(CACHE_ENV, &cache);
    check();
    check();
    assert_eq!(runs(&dir).len(), 1);
    let entries: Vec<_> = std::fs::read_dir(&cache).unwrap().flatten().map(|e| e.path()).collect();
    assert_eq!(entries.len(), 1);
    let mut data = std::fs::read(&entries[0]).unwrap();
    let mid = data.len() / 2;
    data[mid] ^= 1;
    std::fs::write(&entries[0], data).unwrap();
    check();
    assert_eq!(runs(&dir).len(), 2, "a corrupt entry is not used");
    set_env(CACHE_ENV, "off");
    check();
    assert_eq!(runs(&dir).len(), 3);
    std::fs::remove_dir_all(&dir).unwrap();
}
