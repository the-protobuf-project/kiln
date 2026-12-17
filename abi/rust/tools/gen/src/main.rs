//! Regenerates src/pb of the kiln-abi crate: the Rust code of
//! google/protobuf/descriptor.proto and google/protobuf/compiler/plugin.proto,
//! as the protoc on PATH has them. CI runs it with protoc 37.0, the version of
//! the protobuf Bazel module, and fails when the code is not current.
//!
//! kiln/plugin/v1/plugin.proto is not generated here: it is in edition 2023,
//! which prost-build does not read. src/pluginv1.rs is written by hand.

use std::path::Path;

fn main() {
    let out = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../src/pb");
    std::fs::create_dir_all(&out).expect("create src/pb");
    let mut config = prost_build::Config::new();
    config.out_dir(&out);
    // These are the files of package google.protobuf themselves, so they are
    // generated here rather than taken from prost-types, which lacks the
    // edition fields.
    config.compile_well_known_types();
    config
        .compile_protos(
            &[
                "google/protobuf/descriptor.proto",
                "google/protobuf/compiler/plugin.proto",
            ],
            &[] as &[&str],
        )
        .expect("generate the code");
    println!("wrote {}", out.display());
}
