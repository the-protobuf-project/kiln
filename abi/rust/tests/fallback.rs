// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Under protoc and buf the plugin runs kiln for the Context. A shell script
//! stands in for kiln here, so this test runs on Unix only.
#![cfg(unix)]

mod common;

use common::{canned, env_lock, request, serve, set_env, summary};
use kiln_abi::google::protobuf::FileDescriptorSet;
use kiln_abi::plugin::Options;
use prost::Message;
use std::os::unix::fs::PermissionsExt;

#[test]
fn fallback() {
    let _lock = env_lock();
    let dir = std::env::temp_dir().join(format!("kiln-abi-fallback-{}", std::process::id()));
    std::fs::create_dir_all(&dir).unwrap();
    std::fs::write(dir.join("context.binpb"), canned("fallback").encode_to_vec()).unwrap();
    let script = format!(
        "#!/bin/sh\nd='{d}'\nif [ -e \"$d/fail\" ]; then echo 'error[proto::link]: no such type' >&2; exit 1; fi\ncp \"$2\" \"$d/input.binpb\" && cp \"$d/context.binpb\" \"${{1#--emit=plugin-context=}}\"\n",
        d = dir.display()
    );
    let kiln = dir.join("kiln");
    std::fs::write(&kiln, script).unwrap();
    std::fs::set_permissions(&kiln, std::fs::Permissions::from_mode(0o755)).unwrap();
    set_env("KILN", &kiln);

    let resp = serve(&Options::default(), &request(None), summary);
    assert_eq!(resp.error, None);
    assert_eq!(resp.file[0].content(), "fallback 2024 EDITION_2024 1 M");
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
