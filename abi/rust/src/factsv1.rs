// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! `kiln.facts.v1`, the facts as JSON that "kiln --emit=facts" writes and that
//! kiln attaches for its plugins, as serde types. docs/facts.md in the kiln
//! repository describes the format and every key. They match the Go types of
//! `abi/go/factsv1`, with which kiln writes the format.
//!
//! Find a node with [`Document::index`] and read a fact with [`Fact::decode`]:
//!
//! ```
//! use kiln_abi::factsv1::{Document, Name};
//!
//! let doc: Document = serde_json::from_str(r#"{"version":"kiln.facts.v1","nodes":[
//!     {"kind":"method","name":"a.Lib.GetBook","file":"a.proto",
//!      "facts":{"aip.read_only":{"value":true,"source":"derived"}}}]}"#).unwrap();
//! let index = doc.index();
//! let node = index[&Name::new("method", "a.Lib.GetBook", "a.proto")];
//! let read_only: bool = node.facts["aip.read_only"].decode().unwrap();
//! assert!(read_only);
//! ```
//!
//! Within one version members and keys are only added, and a reader ignores
//! what it does not know.

use serde::de::DeserializeOwned;
use serde::{Deserialize, Serialize};
use serde_json::value::RawValue;
use std::collections::{BTreeMap, HashMap};

/// The name of the format.
pub const VERSION: &str = "kiln.facts.v1";

/// The whole output.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct Document {
    /// Always [`VERSION`].
    pub version: String,
    /// The nodes, in the order of the module, one kind after the other.
    #[serde(default)]
    pub nodes: Vec<Node>,
}

impl Document {
    /// Returns the nodes by name.
    pub fn index(&self) -> HashMap<Name, &Node> {
        self.nodes.iter().map(|n| (n.name(), n)).collect()
    }
}

/// Says which declaration is meant. The file is needed because a resource
/// type can be declared in more than one.
#[derive(Clone, Debug, Default, PartialEq, Eq, Hash, PartialOrd, Ord, Serialize, Deserialize)]
pub struct Name {
    /// "file", "message", "field", "enum", "value", "service", "method",
    /// "resource" or "extension".
    pub kind: String,
    /// The full name, the type of a resource, or the path of a file.
    pub name: String,
    /// The file it is declared in, as it is imported.
    pub file: String,
}

impl Name {
    /// Returns the name of a declaration.
    pub fn new(kind: impl Into<String>, name: impl Into<String>, file: impl Into<String>) -> Self {
        Name { kind: kind.into(), name: name.into(), file: file.into() }
    }
}

/// One declaration and its facts, by key. Its first three members are its
/// [`Name`].
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct Node {
    /// The kind, as in [`Name::kind`].
    pub kind: String,
    /// The name, as in [`Name::name`].
    pub name: String,
    /// The file, as in [`Name::file`].
    pub file: String,
    /// The facts, by key, such as "aip.read_only".
    #[serde(default)]
    pub facts: BTreeMap<String, Fact>,
}

impl Node {
    /// Returns the node's name.
    pub fn name(&self) -> Name {
        Name::new(self.kind.clone(), self.name.clone(), self.file.clone())
    }
}

/// One answer and where it came from.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Fact {
    /// The answer as JSON, as it was written. A declaration is a [`Name`],
    /// and null when there is none. docs/facts.md gives the shape for each
    /// key.
    #[serde(default = "null")]
    pub value: Box<RawValue>,
    /// "default", "derived", "annotation" or "overlay".
    pub source: String,
    /// The id of the rule that derived the value.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub rule: String,
    /// Where an annotation or an overlay is written.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub at: Option<Position>,
}

impl Fact {
    /// Decodes the value, as `serde_json::from_str` does.
    pub fn decode<T: DeserializeOwned>(&self) -> Result<T, serde_json::Error> {
        serde_json::from_str(self.value.get())
    }
}

/// Returns the JSON null.
fn null() -> Box<RawValue> {
    RawValue::from_string("null".to_owned()).expect("null is JSON")
}

/// A place in a file. `line` and `column` count from 1.
#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Position {
    /// The file.
    pub file: String,
    /// The line, from 1.
    pub line: i64,
    /// The column, from 1.
    pub column: i64,
}
