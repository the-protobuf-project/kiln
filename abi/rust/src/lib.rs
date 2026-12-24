// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The contract between [kiln](https://github.com/the-protobuf-project/kiln)
//! and its plugins, and the helpers that a plugin written in Rust uses. It
//! gives a Rust plugin what the Go module `abi/go` gives a Go plugin.
//!
//! A kiln plugin is an ordinary protoc plugin: a program named
//! `protoc-gen-NAME` that reads a `CodeGeneratorRequest` on stdin and writes
//! a `CodeGeneratorResponse` on stdout. kiln, `protoc` and `buf` all run
//! it. What kiln adds is its API graph and its facts:
//!
//! ```no_run
//! use kiln_abi::plugin::{self, Gen, GenResult};
//!
//! fn generate(g: &Gen) -> GenResult {
//!     let graph = g.ir()?; // attached by kiln, or made by running kiln
//!     for fd in g.files_to_generate() {
//!         if let Some(f) = graph.file(fd.name()) {
//!             g.write(format!("{}.txt", f.node.name), f.package.clone());
//!         }
//!     }
//!     Ok(())
//! }
//!
//! fn main() {
//!     plugin::run(generate);
//! }
//! ```
//!
//! | Module | What it holds |
//! | --- | --- |
//! | [`plugin`] | The entry point: [`plugin::run`] reads the request, gives a [`plugin::Gen`], and writes the response |
//! | [`irv1`], [`factsv1`] | `kiln.ir.v1` and `kiln.facts.v1` as serde types |
//! | [`pluginv1`], [`google`] | The messages of `plugin.proto`, `descriptor.proto` and the compiler's `plugin.proto` |
//! | [`plugintest`], [`golden`] | Running a generator in a Rust test, on the request kiln makes; golden files |
//! | [`naming`], [`header`] | Identifiers and case, the header of a generated file |
//! | [`gonames`] | The Go names of protoc-gen-go: import paths, packages and identifiers |
//! | [`httprule`] | The path templates of `google.api.http`: parsing, matching, conflicts and order |
//!
//! docs/plugins.md in the kiln repository describes the contract. The crate
//! never depends on kiln: it runs the `kiln` program when it needs it.
#![deny(missing_docs)]

pub mod factsv1;
pub mod golden;
pub mod gonames;
pub mod google;
pub mod header;
pub mod httprule;
pub mod irv1;
pub mod naming;
pub mod plugin;
pub mod plugintest;
pub mod pluginv1;

/// The prost crate that the messages of [`pluginv1`] and [`google`] use, so a
/// plugin can encode and decode them without naming a version of prost itself.
pub use prost;

mod base64;
mod sys;
mod wire;
