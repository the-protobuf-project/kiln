// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The messages of `kiln/plugin/v1/plugin.proto`, the contract between kiln and
//! its plugins.
//!
//! The file is in edition 2023, which prost-build does not read, so these
//! types are written by hand with prost's derive, by the rules of edition
//! 2023: the file sets `field_presence = IMPLICIT`, so a field is a plain
//! value that is not written when it is empty, and `File.edition` has
//! explicit presence, so it is an `Option`. A test checks that they encode
//! byte for byte as the Go code that protoc-gen-go generates.

use crate::google::protobuf::Edition;

/// What kiln knows about the files of a request, beyond their descriptors.
///
/// It covers every file of the request's `proto_file`, not only those in
/// `file_to_generate`, so a plugin can follow a type into a file that is only
/// imported. Each [`File`] says where its part of `ir` and `facts` is, so a
/// plugin can decode the files it reads and skip the rest.
#[derive(Clone, PartialEq, ::prost::Message)]
pub struct Context {
    /// The version of kiln that made it, such as "0.4.0".
    #[prost(string, tag = "1")]
    pub kiln_version: String,
    /// The format of `ir`, "kiln.ir.v1". A plugin that does not know the
    /// format should stop with an error and not guess.
    #[prost(string, tag = "2")]
    pub ir_format: String,
    /// The API graph, as the JSON that "kiln --emit=ir-json --deps" writes.
    #[prost(bytes = "vec", tag = "3")]
    pub ir: Vec<u8>,
    /// The format of `facts`, "kiln.facts.v1".
    #[prost(string, tag = "4")]
    pub facts_format: String,
    /// The facts, as the JSON that "kiln --emit=facts --deps" writes.
    #[prost(bytes = "vec", tag = "5")]
    pub facts: Vec<u8>,
    /// Every file, in the order of `ir`: a file comes after the ones it
    /// imports.
    #[prost(message, repeated, tag = "6")]
    pub files: Vec<File>,
}

/// Which edition a file is written in, so a plugin can tell without reading
/// descriptors or JSON.
#[derive(Clone, PartialEq, ::prost::Message)]
pub struct File {
    /// The path of the file, as in the request's `proto_file`.
    #[prost(string, tag = "1")]
    pub path: String,
    /// The edition: `EDITION_PROTO2`, `EDITION_PROTO3`, `EDITION_2023` and so
    /// on, and `EDITION_UNKNOWN` for a file that is not a proto. The enum is
    /// closed, so the field has explicit presence.
    #[prost(enumeration = "Edition", optional, tag = "2")]
    pub edition: Option<i32>,
    /// Where the graph of the file is in `Context.ir`: the bytes of its
    /// object in "files", which decode alone as a `kiln.ir.v1` File. `None`
    /// when the kiln that made the Context is older than this field; then
    /// decode `ir` whole.
    #[prost(message, optional, tag = "3")]
    pub ir: Option<Range>,
    /// Where the facts of the nodes declared in the file are in
    /// `Context.facts`, in the order of facts. Each range holds whole objects
    /// of "nodes" with the commas between them, so "[" + bytes + "]" decodes as
    /// a JSON array of `kiln.facts.v1` nodes. Empty when `ir` is `None`.
    #[prost(message, repeated, tag = "4")]
    pub facts: Vec<Range>,
}

/// A run of bytes in a field of the Context.
#[derive(Clone, Copy, PartialEq, ::prost::Message)]
pub struct Range {
    /// The first byte, counted from 0.
    #[prost(uint64, tag = "1")]
    pub offset: u64,
    /// How many bytes.
    #[prost(uint64, tag = "2")]
    pub length: u64,
}

/// How the Context travels in a `CodeGeneratorRequest`.
///
/// kiln writes the request and then this message after it. A reader of
/// `CodeGeneratorRequest` sees an unknown field and skips it; a reader of
/// `Attachment` sees only the Context. The field number is the largest that
/// protobuf allows, so the request will never use it.
#[derive(Clone, PartialEq, ::prost::Message)]
pub struct Attachment {
    /// The Context.
    #[prost(message, optional, tag = "536870911")]
    pub kiln_context: Option<Context>,
}

/// The field number of [`Attachment::kiln_context`].
pub const KILN_CONTEXT_FIELD: u32 = 536_870_911;
