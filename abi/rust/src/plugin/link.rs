// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Checks that the files of a request link: every import is there, and every
//! type a file names is declared, as Go's protodesc.NewFiles does.

use crate::google::protobuf::{DescriptorProto, FieldDescriptorProto, FileDescriptorProto};
use std::collections::HashSet;

/// Returns why files do not link, if they do not.
pub(super) fn check(files: &[FileDescriptorProto]) -> Result<(), String> {
    let mut paths = HashSet::new();
    for f in files {
        if !paths.insert(f.name()) {
            return Err(format!("{} is given twice", f.name()));
        }
    }
    for f in files {
        if let Some(dep) = f.dependency.iter().find(|d| !paths.contains(d.as_str())) {
            return Err(format!("{} imports {dep}, which the request does not hold", f.name()));
        }
    }
    let mut types = HashSet::new();
    for f in files {
        let scope = package_scope(f);
        for m in &f.message_type {
            declare(&scope, m, &mut types);
        }
        for e in &f.enum_type {
            types.insert(format!("{scope}.{}", e.name()));
        }
    }
    let resolver = Resolver { types: &types };
    for f in files {
        let scope = package_scope(f);
        for m in &f.message_type {
            resolver.message(f.name(), &scope, m)?;
        }
        resolver.fields(f.name(), &scope, &f.extension)?;
        for s in &f.service {
            for m in &s.method {
                for t in [m.input_type(), m.output_type()] {
                    resolver.name(f.name(), &scope, t, &format!("{scope}.{}.{}", s.name(), m.name()))?;
                }
            }
        }
    }
    Ok(())
}

/// Returns "." and the package of f, or "" when it has none.
fn package_scope(f: &FileDescriptorProto) -> String {
    if f.package().is_empty() { String::new() } else { format!(".{}", f.package()) }
}

/// Adds the full names of m and what is declared in it.
fn declare(scope: &str, m: &DescriptorProto, types: &mut HashSet<String>) {
    let name = format!("{scope}.{}", m.name());
    for n in &m.nested_type {
        declare(&name, n, types);
    }
    for e in &m.enum_type {
        types.insert(format!("{name}.{}", e.name()));
    }
    types.insert(name);
}

/// Finds the types that names refer to.
struct Resolver<'a> {
    types: &'a HashSet<String>,
}

impl Resolver<'_> {
    /// Checks the fields, extensions and nested messages of m.
    fn message(&self, file: &str, scope: &str, m: &DescriptorProto) -> Result<(), String> {
        let name = format!("{scope}.{}", m.name());
        self.fields(file, &name, &m.field)?;
        self.fields(file, &name, &m.extension)?;
        for n in &m.nested_type {
            self.message(file, &name, n)?;
        }
        Ok(())
    }

    /// Checks the types and the extended messages of fields declared in scope.
    fn fields(&self, file: &str, scope: &str, fields: &[FieldDescriptorProto]) -> Result<(), String> {
        for f in fields {
            let what = format!("{scope}.{}", f.name());
            for t in [f.type_name(), f.extendee()] {
                if !t.is_empty() {
                    self.name(file, scope, t, &what)?;
                }
            }
        }
        Ok(())
    }

    /// Checks that name, used by what in scope, is declared. A name that
    /// starts with "." is full; any other is looked for in scope and then in
    /// each scope around it, as protoc does.
    fn name(&self, file: &str, scope: &str, name: &str, what: &str) -> Result<(), String> {
        let found = if name.starts_with('.') {
            self.types.contains(name)
        } else {
            let mut s = scope;
            loop {
                if self.types.contains(&format!("{s}.{name}")) {
                    break true;
                }
                match s.rfind('.') {
                    Some(i) => s = &s[..i],
                    None => break false,
                }
            }
        };
        if found {
            Ok(())
        } else {
            Err(format!("{file}: {} names {name}, which no file of the request declares", what.trim_start_matches('.')))
        }
    }
}
