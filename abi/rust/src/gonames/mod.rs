// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The Go names that protoc-gen-go writes: the import path and the package of
//! each file, and the identifier of each message, enum, enum value, field,
//! oneof, extension, service and method. A plugin whose output refers to the
//! code of protoc-gen-go needs exactly these:
//!
//! ```no_run
//! # use kiln_abi::plugin::{Gen, GenResult};
//! use kiln_abi::gonames::Names;
//!
//! fn generate(g: &Gen) -> GenResult {
//!     let names = Names::new(g.raw())?;
//!     let book = names.message("library.v1.Book"); // "example.com/library/v1", "Book"
//!     let field = names.field("library.v1.Book", "author_id"); // "AuthorId"
//!     # let _ = (book, field);
//!     Ok(())
//! }
//! ```
//!
//! It reads what protoc-gen-go reads: the go_package option of a file, and
//! the parameters `M<file>=<import path>[;<package>]`, `module=` and
//! `paths=`, and refuses what it refuses, in its words. The names are those
//! of protoc-gen-go v1.36, and of the package `abi/go/gonames`: both are
//! tested on abi/testdata/gonames, whose names come from protogen. What is declared is named by its full protobuf name.

mod params;
mod refuse;
mod strip;
mod unicode;
mod walk;

pub use params::sanitized;

use crate::google::protobuf::compiler::CodeGeneratorRequest;
use crate::plugin::Error;
use prost::Message;
use std::collections::{BTreeMap, HashMap};
use std::fmt;

/// A Go identifier and the import path of its package.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Ident {
    /// The import path of the package.
    pub import_path: String,
    /// The identifier.
    pub name: String,
}

impl fmt::Display for Ident {
    /// Writes the identifier as "path".Name.
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{:?}.{}", self.import_path, self.name)
    }
}

/// What protoc-gen-go decides for one .proto file.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct File {
    /// The import path of its Go package.
    pub import_path: String,
    /// The name of its Go package.
    pub package_name: String,
    /// The name of its generated files without their ending: protoc-gen-go
    /// writes this and ".pb.go". With paths=import it starts with the import
    /// path; give the whole name to [`Names::output`], which takes module= off.
    pub filename_prefix: String,
    /// The variable that holds its descriptor, such as
    /// File_library_v1_book_proto.
    pub descriptor: Ident,
}

/// One name: the Go name alone, the type or variable made for it, and for an
/// enum value the second constant of GENERATE_BOTH.
#[derive(Default)]
struct Entry {
    name: String,
    ident: Ident,
    alias: Option<Ident>,
}

/// The Go names of one request.
pub struct Names {
    module: String,
    files: BTreeMap<String, File>,
    names: HashMap<String, Entry>,
}

impl Names {
    /// Reads the parameter and the files of an encoded request, such as
    /// [`crate::plugin::Gen::raw`]. Like protoc-gen-go, it fails when a file
    /// to generate, or a file one of them imports, has no Go import path,
    /// when an import path has neither a dot nor a slash, when two files of
    /// one import path name different packages, and when the parameter asks
    /// for what cannot be; the errors have the texts of protoc-gen-go.
    pub fn new(raw: &[u8]) -> Result<Names, Error> {
        let req = CodeGeneratorRequest::decode(raw)
            .map_err(|e| Error::msg(format!("the request is no CodeGeneratorRequest: {e}")))?;
        let p = params::parse(req.parameter())?;
        let files = p.resolve(&req)?;
        let strip = strip::modes(raw);
        let mut names = HashMap::new();
        for f in &req.proto_file {
            if let Some(file) = files.get(f.name()) {
                walk::Walk { import_path: &file.import_path, strip: &strip, out: &mut names }.file(f);
            }
        }
        Ok(Names { module: p.module, files, names })
    }

    /// Returns what holds for the file at path, and None for a file that is
    /// neither a file to generate nor imported by one, in any number of steps.
    pub fn file(&self, path: &str) -> Option<&File> {
        self.files.get(path)
    }

    /// Returns the name to write a generated file under, given its name as
    /// [`File::filename_prefix`] starts it: with module=, the module and a
    /// slash are taken off, and a name outside the module is an error.
    pub fn output(&self, name: &str) -> Result<String, Error> {
        if self.module.is_empty() {
            return Ok(name.to_owned());
        }
        name.strip_prefix(&format!("{}/", self.module)).map(str::to_owned).ok_or_else(|| {
            Error::msg(format!("{name}: the generated file is not in the module {:?} of module=", self.module))
        })
    }

    /// Returns the Go type of a message. A nested message has the names
    /// around it before its own: "Book_Chapter".
    pub fn message(&self, full_name: &str) -> Option<&Ident> {
        self.get("message", full_name).map(|e| &e.ident)
    }

    /// Returns the Go type of an enum, named as a message is.
    pub fn enum_type(&self, full_name: &str) -> Option<&Ident> {
        self.get("enum", full_name).map(|e| &e.ident)
    }

    /// Returns the Go constant of a value of the enum: "Color_COLOR_RED",
    /// or "Book_HARDCOVER" for an enum inside the message Book. With
    /// features.(pb.go).strip_enum_prefix the enum's name is taken off.
    pub fn enum_value(&self, enum_name: &str, value: &str) -> Option<&Ident> {
        self.get("value", &format!("{enum_name}.{value}")).map(|e| &e.ident)
    }

    /// Returns the constant that protoc-gen-go also writes for an enum value
    /// under STRIP_ENUM_PREFIX_GENERATE_BOTH, with the enum's name still in it.
    pub fn enum_value_alias(&self, enum_name: &str, value: &str) -> Option<&Ident> {
        self.get("value", &format!("{enum_name}.{value}")).and_then(|e| e.alias.as_ref())
    }

    /// Returns the name of the struct field of a field of the message, such
    /// as "AuthorId"; its getter is "Get" and that name. A name that would
    /// clash with a method of the message, or a getter, ends in underscores.
    pub fn field(&self, message: &str, field: &str) -> Option<&str> {
        self.get("field", &format!("{message}.{field}")).map(|e| e.name.as_str())
    }

    /// Returns the struct type that holds a field when it is the member of
    /// its oneof that is set: "Book_Isbn". It ends in an underscore when a
    /// message or an enum nested in the same message has that name.
    pub fn oneof_wrapper(&self, message: &str, field: &str) -> Option<&Ident> {
        self.get("field", &format!("{message}.{field}")).map(|e| &e.ident)
    }

    /// Returns the name of the struct field of a oneof, such as "Kind".
    pub fn oneof(&self, message: &str, oneof: &str) -> Option<&str> {
        self.get("oneof", &format!("{message}.{oneof}")).map(|e| e.name.as_str())
    }

    /// Returns the interface type of the struct field of a oneof, which the
    /// wrappers of its fields implement: "isBook_Kind". It is not exported.
    pub fn oneof_interface(&self, message: &str, oneof: &str) -> Option<&Ident> {
        self.get("oneof", &format!("{message}.{oneof}")).map(|e| &e.ident)
    }

    /// Returns the Go variable of an extension: "E_Hint", or "E_Book_Hint"
    /// for one that is declared inside the message Book.
    pub fn extension(&self, full_name: &str) -> Option<&Ident> {
        self.get("extension", full_name).map(|e| &e.ident)
    }

    /// Returns the Go name of a service: "LibraryService".
    pub fn service(&self, full_name: &str) -> Option<&str> {
        self.get("service", full_name).map(|e| e.name.as_str())
    }

    /// Returns the Go name of a method of the service: "GetBook".
    pub fn method(&self, service: &str, method: &str) -> Option<&str> {
        self.get("method", &format!("{service}.{method}")).map(|e| e.name.as_str())
    }

    fn get(&self, kind: &str, name: &str) -> Option<&Entry> {
        self.names.get(&format!("{kind} {name}"))
    }
}
