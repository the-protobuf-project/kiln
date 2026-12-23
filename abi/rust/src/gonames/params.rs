// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The parameters and the go_package options, read as protoc-gen-go does.

use super::{File, Ident};
use crate::google::protobuf::FileDescriptorProto;
use crate::google::protobuf::compiler::CodeGeneratorRequest;
use crate::naming::go_keyword;
use crate::plugin::Error;
use std::collections::{BTreeMap, HashMap, HashSet};

/// What the parameter says about Go names.
#[derive(Default)]
pub(super) struct Params {
    pub module: String,
    source_relative: bool,
    /// Those of the M parameters, by file.
    import_paths: HashMap<String, String>,
    packages: HashMap<String, String>,
}

/// Reads the parameters that protoc-gen-go knows, and skips the rest, which
/// are the plugin's own.
pub(super) fn parse(parameter: &str) -> Result<Params, Error> {
    let mut p = Params::default();
    for param in parameter.split(',') {
        let (key, value) = param.split_once('=').unwrap_or((param, ""));
        match (key, value) {
            ("module", _) => p.module = value.to_owned(),
            ("paths", "import") => p.source_relative = false,
            ("paths", "source_relative") => p.source_relative = true,
            ("paths", _) => {
                let said = format!("unknown path type {value:?}: paths= takes \"import\" or \"source_relative\"");
                return Err(Error::msg(said));
            }
            _ if key.starts_with('M') => {
                let (import_path, package) = split(value);
                if !package.is_empty() {
                    p.packages.insert(key[1..].to_owned(), package.to_owned());
                }
                if !import_path.is_empty() {
                    p.import_paths.insert(key[1..].to_owned(), import_path.to_owned());
                }
            }
            _ => {}
        }
    }
    if !p.module.is_empty() && p.source_relative {
        return Err(Error::msg("module= cannot be used with paths=source_relative"));
    }
    Ok(p)
}

/// Cuts "path;name", as in go_package, into the two.
fn split(s: &str) -> (&str, &str) {
    s.split_once(';').unwrap_or((s, ""))
}

/// Returns the last part of a slash-separated path.
fn base(path: &str) -> &str {
    let path = path.trim_end_matches('/');
    path.rsplit('/').next().unwrap_or(path)
}

/// Turns s into a Go identifier as protoc-gen-go does for a package name:
/// what is neither a letter nor a digit becomes an underscore, and a keyword
/// of Go, or a name that does not start with a letter, gets an underscore
/// before it. "my-pkg" is "my_pkg" and "go" is "_go".
pub fn sanitized(s: &str) -> String {
    let s: String = s.chars().map(|c| if c.is_alphabetic() || c.is_ascii_digit() { c } else { '_' }).collect();
    if go_keyword(&s) || !s.chars().next().is_some_and(char::is_alphabetic) { format!("_{s}") } else { s }
}

impl Params {
    /// Returns the Go package of each file to generate and of each file they
    /// import. An M parameter comes before go_package.
    pub(super) fn resolve(&self, req: &CodeGeneratorRequest) -> Result<BTreeMap<String, File>, Error> {
        let mut out = BTreeMap::new();
        for f in needed(req) {
            let name = f.name();
            let (mut own, own_name) = split(f.options.as_ref().map_or("", |o| o.go_package()));
            let import_path = self.import_paths.get(name).map_or(own, String::as_str);
            let mut package = self.packages.get(name).map_or(own_name, String::as_str).to_owned();
            if import_path.is_empty() {
                return Err(Error::msg(format!(
                    "{name} has no Go import path: give the file a go_package option, or the plugin the parameter M{name}=IMPORT_PATH"
                )));
            }
            if !import_path.contains(['.', '/']) {
                return Err(Error::msg(format!(
                    "{name} has the Go import path {import_path:?}, which has neither a dot nor a slash: it must be an import path, not a package name"
                )));
            }
            if package.is_empty() {
                // The name comes from go_package when that has a path, also
                // when an M parameter gives another path.
                if own.is_empty() {
                    own = import_path;
                }
                package = sanitized(base(own));
            }
            let stem = name.strip_suffix(".proto").or_else(|| name.strip_suffix(".protodevel")).unwrap_or(name);
            let filename_prefix = match self.source_relative {
                true => stem.to_owned(),
                false => format!("{}/{}", import_path.trim_end_matches('/'), base(stem)),
            };
            let descriptor = Ident { import_path: import_path.to_owned(), name: format!("File_{}", sanitized(name)) };
            let file = File { import_path: import_path.to_owned(), package_name: package, filename_prefix, descriptor };
            out.insert(name.to_owned(), file);
        }
        consistent(&out)?;
        Ok(out)
    }
}

/// Reports the first two files of one import path that name different
/// packages.
fn consistent(files: &BTreeMap<String, File>) -> Result<(), Error> {
    let mut first: HashMap<&str, (&str, &str)> = HashMap::new();
    for (name, f) in files {
        let (was, package) = *first.entry(&f.import_path).or_insert((name, &f.package_name));
        if package != f.package_name {
            return Err(Error::msg(format!(
                "the Go package {:?} has two names: {package} ({was}) and {} ({name})",
                f.import_path, f.package_name
            )));
        }
    }
    Ok(())
}

/// Returns the files to generate and, before each, the files it imports. A
/// file that is imported only for its options is not one of them. With no
/// file to generate, it is every file.
fn needed(req: &CodeGeneratorRequest) -> Vec<&FileDescriptorProto> {
    if req.file_to_generate.is_empty() {
        return req.proto_file.iter().collect();
    }
    let by_name: HashMap<&str, &FileDescriptorProto> = req.proto_file.iter().map(|f| (f.name(), f)).collect();
    let (mut out, mut seen) = (Vec::new(), HashSet::new());
    for name in &req.file_to_generate {
        add(name, &by_name, &mut seen, &mut out);
    }
    out
}

fn add<'a>(
    name: &str,
    by_name: &HashMap<&str, &'a FileDescriptorProto>,
    seen: &mut HashSet<String>,
    out: &mut Vec<&'a FileDescriptorProto>,
) {
    let Some(f) = by_name.get(name) else { return };
    if !seen.insert(name.to_owned()) {
        return;
    }
    for dep in &f.dependency {
        add(dep, by_name, seen, out);
    }
    out.push(f);
}
