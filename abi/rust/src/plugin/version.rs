// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The minimum kiln of a plugin: `plugin.CheckKiln` in abi/go.

use super::Error;
use super::KILN_ENV;
use std::cmp::Ordering;

/// Returns an error when `kiln`, the version that kiln sent in its Context,
/// is older than `minimum`, or when `minimum` is no version. An empty
/// minimum, and a kiln version that is empty, as `kiln plugin test` sends,
/// that is no version, or that is 0.0.0 with a pre-release, as a build from
/// a checkout sends ("0.0.0-dev"), pass. It is
/// the check of [`Options::minimum_kiln`](super::Options::minimum_kiln).
pub fn check_kiln(kiln: &str, minimum: &str) -> Result<(), Error> {
    if minimum.is_empty() {
        return Ok(());
    }
    let want = parse(minimum).ok_or_else(|| {
        Error::msg(format!("the plugin's minimum kiln is {minimum:?}, which is no version such as 0.5.0"))
    })?;
    match parse(kiln) {
        Some(have) if !checkout(&have) && compare(&have, &want) == Ordering::Less => Err(Error::msg(format!(
            "this plugin needs kiln {} or newer, and kiln {} made the graph: install a newer kiln (\"brew upgrade --cask the-protobuf-project/tap/kiln\", or see https://github.com/the-protobuf-project/kiln/releases), or set {KILN_ENV} to its path",
            minimum.strip_prefix('v').unwrap_or(minimum),
            kiln.strip_prefix('v').unwrap_or(kiln)
        ))),
        _ => Ok(()),
    }
}

/// A version split into its numbers and its pre-release identifiers, as
/// semantic versioning has them. Build metadata is dropped.
struct Version<'a> {
    core: [&'a str; 3],
    pre: Option<Vec<&'a str>>,
}

/// Reports whether `v` is the version of a build from a checkout, 0.0.0
/// with a pre-release such as "dev", which passes every minimum.
fn checkout(v: &Version<'_>) -> bool {
    v.core == ["0"; 3] && v.pre.is_some()
}

/// Reads a version such as "0.4.3", "v0.5.0-rc.1" or "0.5". A missing number
/// is 0.
fn parse(s: &str) -> Option<Version<'_>> {
    let s = s.strip_prefix('v').unwrap_or(s);
    let s = s.split_once('+').map_or(s, |(v, _)| v);
    let (s, pre) = match s.split_once('-') {
        Some((v, p)) => (v, Some(p)),
        None => (s, None),
    };
    let mut core = ["0"; 3];
    let parts: Vec<&str> = s.split('.').collect();
    if parts.len() > 3 {
        return None;
    }
    for (i, p) in parts.into_iter().enumerate() {
        if !number(p) {
            return None;
        }
        core[i] = p;
    }
    let pre = match pre {
        None => None,
        Some(p) => {
            let ids: Vec<&str> = p.split('.').collect();
            let ok = |id: &&str| !id.is_empty() && id.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'-');
            if !ids.iter().all(ok) {
                return None;
            }
            Some(ids)
        }
    };
    Some(Version { core, pre })
}

/// Reports whether s is a number with no leading zero.
fn number(s: &str) -> bool {
    !s.is_empty() && s.bytes().all(|b| b.is_ascii_digit()) && (s == "0" || !s.starts_with('0'))
}

fn digits(s: &str) -> bool {
    s.bytes().all(|b| b.is_ascii_digit())
}

/// Compares two versions. A pre-release is older than its release.
fn compare(a: &Version, b: &Version) -> Ordering {
    for i in 0..3 {
        let c = numbers(a.core[i], b.core[i]);
        if c != Ordering::Equal {
            return c;
        }
    }
    match (&a.pre, &b.pre) {
        (None, None) => Ordering::Equal,
        (None, Some(_)) => Ordering::Greater,
        (Some(_), None) => Ordering::Less,
        (Some(x), Some(y)) => {
            for (p, q) in x.iter().zip(y.iter()) {
                let c = match (digits(p), digits(q)) {
                    (true, true) => numbers(p, q),
                    (true, false) => Ordering::Less,
                    (false, true) => Ordering::Greater,
                    (false, false) => p.cmp(q),
                };
                if c != Ordering::Equal {
                    return c;
                }
            }
            x.len().cmp(&y.len())
        }
    }
}

/// Compares two numbers written in decimal, of any length.
fn numbers(a: &str, b: &str) -> Ordering {
    let (a, b) = (a.trim_start_matches('0'), b.trim_start_matches('0'));
    a.len().cmp(&b.len()).then_with(|| a.cmp(b))
}
