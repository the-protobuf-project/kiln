// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! features.(pb.go).strip_enum_prefix, read from the encoded request: the
//! option is an extension, which the prost messages do not keep.

use crate::wire::{self, Field};
use std::collections::HashMap;

/// Do not take the enum's name off its values.
pub(super) const KEEP: u64 = 1;
/// Write both names.
pub(super) const GENERATE_BOTH: u64 = 2;

/// Returns strip_enum_prefix as it holds for each enum value that has it
/// set, by "ENUM.VALUE" with the enum's full name: what the value says, or
/// else its enum, or else what is around that, up to the file.
pub(super) fn modes(request: &[u8]) -> HashMap<String, u64> {
    let mut out = HashMap::new();
    for f in fields(request).iter().filter(|f| f.number == 15) {
        let file = fields(f.payload);
        let package = text(&file, 2);
        let mode = own(&file, 8, 50);
        for d in &file {
            match d.number {
                4 => message(d.payload, &package, mode, &mut out),
                5 => enumeration(d.payload, &package, mode, &mut out),
                _ => {}
            }
        }
    }
    out
}

fn message(data: &[u8], scope: &str, inherited: Option<u64>, out: &mut HashMap<String, u64>) {
    let m = fields(data);
    let name = join(scope, &text(&m, 1));
    let mode = own(&m, 7, 12).or(inherited);
    for d in &m {
        match d.number {
            3 => message(d.payload, &name, mode, out),
            4 => enumeration(d.payload, &name, mode, out),
            _ => {}
        }
    }
}

fn enumeration(data: &[u8], scope: &str, inherited: Option<u64>, out: &mut HashMap<String, u64>) {
    let e = fields(data);
    let name = join(scope, &text(&e, 1));
    let mode = own(&e, 3, 7).or(inherited);
    for v in e.iter().filter(|f| f.number == 2) {
        let value = fields(v.payload);
        if let Some(mode) = own(&value, 3, 2).or(mode) {
            out.insert(format!("{name}.{}", text(&value, 1)), mode);
        }
    }
}

/// Returns strip_enum_prefix as the options of a declaration set it: the
/// options are its field number options, and their features the field
/// number features. A message that comes more than once is merged, as a
/// decoder does: the last value wins, and 0 is not set.
fn own(decl: &[Field<'_>], options: u32, features: u32) -> Option<u64> {
    let mut value = None;
    for o in decl.iter().filter(|f| f.number == options) {
        for fs in fields(o.payload).iter().filter(|f| f.number == features) {
            for go in fields(fs.payload).iter().filter(|f| f.number == 1002) {
                for v in fields(go.payload).iter().filter(|f| f.number == 3) {
                    value = wire::varint_value(v).or(value);
                }
            }
        }
    }
    value.filter(|v| *v != 0)
}

fn fields(data: &[u8]) -> Vec<Field<'_>> {
    wire::fields(data).unwrap_or_default()
}

fn last<'a>(fields: &[Field<'a>], number: u32) -> Option<&'a [u8]> {
    fields.iter().rev().find(|f| f.number == number).map(|f| f.payload)
}

fn text(fields: &[Field<'_>], number: u32) -> String {
    String::from_utf8_lossy(last(fields, number).unwrap_or_default()).into_owned()
}

/// Joins a scope and a name with a dot, when there is a scope.
pub(super) fn join(scope: &str, name: &str) -> String {
    if scope.is_empty() { name.to_owned() } else { format!("{scope}.{name}") }
}
