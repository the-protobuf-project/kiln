// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Names everything a file declares.

use super::strip::{GENERATE_BOTH, KEEP, join};
use super::{Entry, Ident};
use crate::google::protobuf::{DescriptorProto, EnumDescriptorProto, FieldDescriptorProto, FileDescriptorProto};
use crate::naming::go_pb_name;
use std::collections::{HashMap, HashSet};

/// The names a message has before its fields are named.
const METHODS: [&str; 8] =
    ["Reset", "String", "ProtoMessage", "Marshal", "Unmarshal", "ExtensionRangeArray", "ExtensionMap", "Descriptor"];

/// Names what one file declares into out, by "KIND FULL_NAME".
pub(super) struct Walk<'a> {
    pub import_path: &'a str,
    pub strip: &'a HashMap<String, u64>,
    pub out: &'a mut HashMap<String, Entry>,
}

impl Walk<'_> {
    pub(super) fn file(&mut self, f: &FileDescriptorProto) {
        let package = f.package();
        for m in &f.message_type {
            self.message(package, m.name(), m);
        }
        for e in &f.enum_type {
            self.enumeration(package, e.name(), None, e);
        }
        for x in &f.extension {
            self.extension(package, None, x);
        }
        for s in &f.service {
            let full = join(package, s.name());
            self.put("service", &full, go_pb_name(s.name()), None);
            for m in &s.method {
                self.put("method", &format!("{full}.{}", m.name()), go_pb_name(m.name()), None);
            }
        }
    }

    fn ident(&self, name: String) -> Ident {
        Ident { import_path: self.import_path.to_owned(), name }
    }

    /// Records one name; without a type or variable of its own, that is the
    /// name too.
    fn put(&mut self, kind: &str, full: &str, name: String, ident: Option<String>) {
        let ident = self.ident(ident.unwrap_or_else(|| name.clone()));
        self.out.insert(format!("{kind} {full}"), Entry { name, ident, alias: None });
    }

    /// Names a message, which is at below under its package, and what is in
    /// it. The fields are named in the order written, which decides who gets
    /// the underscore when two names clash.
    fn message(&mut self, package: &str, below: &str, m: &DescriptorProto) {
        let (full, typ) = (join(package, below), go_pb_name(below));
        self.put("message", &full, typ.clone(), None);
        let child = |name: &str| go_pb_name(&format!("{below}.{name}"));
        let taken: HashSet<String> =
            m.nested_type.iter().map(|n| child(n.name())).chain(m.enum_type.iter().map(|e| child(e.name()))).collect();
        let mut used: HashMap<String, bool> = METHODS.iter().map(|n| ((*n).to_owned(), true)).collect();
        // unique adds underscores to a name until it is free. A oneof counts
        // as having no getter, which is not so; protoc-gen-go keeps it so.
        let mut unique = |mut name: String, getter: bool| {
            let is = |used: &HashMap<String, bool>, n: &str| used.get(n).copied().unwrap_or(false);
            while is(&used, &name) || (getter && is(&used, &format!("Get{name}"))) {
                name.push('_');
            }
            used.insert(name.clone(), true);
            used.insert(format!("Get{name}"), getter);
            name
        };
        let mut oneofs = HashSet::new();
        for f in &m.field {
            let name = unique(go_pb_name(f.name()), true);
            let mut wrapper = format!("{typ}_{name}");
            if let Some(o) = f.oneof_index.and_then(|i| m.oneof_decl.get(usize::try_from(i).ok()?)) {
                if oneofs.insert(o.name()) {
                    let name = unique(go_pb_name(o.name()), false);
                    let interface = format!("is{typ}_{name}");
                    self.put("oneof", &format!("{full}.{}", o.name()), name, Some(interface));
                }
                while taken.contains(&wrapper) {
                    wrapper.push('_');
                }
            }
            self.put("field", &format!("{full}.{}", f.name()), name, Some(wrapper));
        }
        for n in &m.nested_type {
            self.message(package, &format!("{below}.{}", n.name()), n);
        }
        for e in &m.enum_type {
            self.enumeration(package, &format!("{below}.{}", e.name()), Some(&typ), e);
        }
        for x in &m.extension {
            self.extension(&full, Some(&typ), x);
        }
    }

    /// Names an enum and its values. A value starts with the type of the
    /// message around its enum, or else of its enum, and its own name
    /// follows as written, or without the enum's name under
    /// strip_enum_prefix.
    fn enumeration(&mut self, package: &str, below: &str, parent: Option<&str>, e: &EnumDescriptorProto) {
        let (full, typ) = (join(package, below), go_pb_name(below));
        self.put("enum", &full, typ.clone(), None);
        let before = parent.unwrap_or(&typ);
        let prefix = e.name().to_lowercase().replace('_', "");
        for v in &e.value {
            let key = format!("{full}.{}", v.name());
            let long = format!("{before}_{}", v.name());
            let short = format!("{before}_{}", trim_enum_prefix(v.name(), &prefix));
            let mode = self.strip.get(&key).copied().unwrap_or(KEEP);
            let (name, alias) = match mode {
                KEEP => (long, None),
                GENERATE_BOTH => (short, Some(self.ident(long))),
                _ => (short, None),
            };
            let ident = self.ident(name.clone());
            self.out.insert(format!("value {key}"), Entry { name, ident, alias });
        }
    }

    /// Names an extension declared in scope, which is a package or, with the
    /// Go type parent, a message.
    fn extension(&mut self, scope: &str, parent: Option<&str>, x: &FieldDescriptorProto) {
        let name = go_pb_name(x.name());
        let variable = match parent {
            Some(typ) => format!("E_{typ}_{name}"),
            None => format!("E_{name}"),
        };
        self.put("extension", &join(scope, x.name()), name, Some(variable));
    }
}

/// Takes the name of an enum off the start of the name of one of its values:
/// prefix is the enum's name in small letters without underscores. The
/// value's name comes back whole when it does not start with the prefix, or
/// is nothing more than it.
fn trim_enum_prefix<'a>(whole: &'a str, prefix: &str) -> &'a str {
    let (mut s, mut prefix) = (whole.as_bytes(), prefix.as_bytes());
    while let ([c, rest @ ..], [p, more @ ..]) = (s, prefix) {
        if *c == b'_' {
            s = rest;
        } else if c.to_ascii_lowercase() != *p {
            return whole;
        } else {
            (s, prefix) = (rest, more);
        }
    }
    let rest = whole[whole.len() - s.len()..].trim_start_matches('_');
    if !prefix.is_empty() || rest.is_empty() { whole } else { rest }
}
