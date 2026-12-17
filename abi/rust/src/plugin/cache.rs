// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! The cache of Contexts that kiln made under protoc and buf, which abi/go and
//! abi/c share: the same directory, keys and entries.

use crate::sys;
use std::fmt::Write as _;
use std::io::Write as _;
use std::path::{Path, PathBuf};
use std::time::{Duration, SystemTime, UNIX_EPOCH};

/// The environment variable that says where Contexts that kiln made under
/// protoc or buf are kept, so that a run on the same files, with the same kiln
/// and kiln.yaml, does not run kiln again. "off" turns the cache off. When it
/// is empty, the cache is kiln/plugin-context in the user's cache directory,
/// such as ~/.cache or ~/Library/Caches.
pub const CACHE_ENV: &str = "KILN_PLUGIN_CACHE";

/// The most bytes the cache holds. A run that writes to it removes the entries
/// used longest ago until it holds no more.
pub const CACHE_LIMIT: u64 = 256 << 20;

/// Starts every entry, and names its layout.
const MAGIC: &[u8] = b"KILNCTX1";

/// The entry for one key.
pub(super) struct Cache {
    dir: PathBuf,
    path: PathBuf,
    key: Vec<u8>,
}

impl Cache {
    /// Returns the entry for the descriptor set as the kiln at path, with the
    /// kiln.yaml of the working directory, makes it; or `None` when the cache
    /// is off or the key cannot be known.
    pub(super) fn open(path: &Path, set: &[u8]) -> Option<Cache> {
        let dir = match std::env::var_os(CACHE_ENV).filter(|v| !v.is_empty()) {
            Some(v) if v == "off" => return None,
            Some(v) => PathBuf::from(v),
            None => sys::user_cache_dir()?.join("kiln").join("plugin-context"),
        };
        let key = key(path, set)?;
        let path = dir.join(format!("{:016x}.ctx", fnv64(&key)));
        Some(Cache { dir, path, key })
    }

    /// Returns the encoded Context of the entry, or `None` when there is none.
    /// An entry that is not whole, or not for this key, is not used.
    pub(super) fn get(&self) -> Option<Vec<u8>> {
        let data = std::fs::read(&self.path).ok()?;
        let Some((key, value)) = decode_entry(&data) else {
            self.drop_entry();
            return None;
        };
        if key != self.key.as_slice() {
            return None;
        }
        let _ = std::fs::File::options().write(true).open(&self.path).and_then(|f| f.set_modified(SystemTime::now()));
        Some(value.to_vec())
    }

    /// Keeps value as the entry, written whole or not at all, and keeps the
    /// cache under [`CACHE_LIMIT`]. It fails quietly: a cache only saves time.
    pub(super) fn put(&self, value: &[u8]) {
        if std::fs::create_dir_all(&self.dir).is_err() {
            return;
        }
        let Ok((mut f, tmp)) = sys::create_temp(&self.dir, "tmp-") else {
            return;
        };
        let written = f.write_all(&encode_entry(&self.key, value)).and_then(|()| f.flush());
        drop(f);
        if written.and_then(|()| std::fs::rename(&tmp, &self.path)).is_err() {
            let _ = std::fs::remove_file(&tmp);
            return;
        }
        trim(&self.dir, CACHE_LIMIT);
    }

    /// Removes the entry.
    pub(super) fn drop_entry(&self) {
        let _ = std::fs::remove_file(&self.path);
    }
}

/// Returns everything that the Context depends on: which kiln it is (its
/// path, size and time of change, which a new version changes), kiln.yaml in
/// the working directory, and the set.
fn key(path: &Path, set: &[u8]) -> Option<Vec<u8>> {
    let meta = std::fs::metadata(path).ok()?;
    let mtime = meta.modified().ok()?.duration_since(UNIX_EPOCH).ok()?.as_nanos();
    let config = match std::fs::read("kiln.yaml") {
        Ok(data) => Some(data),
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => None,
        Err(_) => return None,
    };
    let size = config.as_ref().map_or(-1, |c| c.len() as i64);
    let mut head = String::new();
    let _ = write!(
        head,
        "kiln-plugin-context 1\nkiln {}\nsize {}\nmtime {mtime}\nkiln.yaml {size}\n",
        path.display(),
        meta.len()
    );
    let mut key = head.into_bytes();
    key.extend(config.unwrap_or_default());
    key.extend(format!("\nset {}\n", set.len()).bytes());
    key.extend(set);
    Some(key)
}

/// Removes the entries of dir used longest ago until the rest hold at most
/// limit bytes, and files that a run left half written an hour ago.
fn trim(dir: &Path, limit: u64) {
    let Ok(entries) = std::fs::read_dir(dir) else { return };
    let mut kept = Vec::new();
    let mut total = 0;
    for e in entries.flatten() {
        let (path, Ok(meta)) = (e.path(), e.metadata()) else { continue };
        let modified = meta.modified().unwrap_or(UNIX_EPOCH);
        if path.extension().is_some_and(|x| x == "ctx") {
            total += meta.len();
            kept.push((modified, meta.len(), path));
        } else if modified.elapsed().unwrap_or_default() > Duration::from_secs(3600) {
            let _ = std::fs::remove_file(&path);
        }
    }
    kept.sort();
    for (_, len, path) in kept {
        if total <= limit {
            return;
        }
        let _ = std::fs::remove_file(&path);
        total -= len;
    }
}

/// The FNV-1a hash of data, 64 bits.
pub(super) fn fnv64(data: &[u8]) -> u64 {
    data.iter().fold(0xcbf2_9ce4_8422_2325, |h, &b| (h ^ u64::from(b)).wrapping_mul(0x0000_0100_0000_01b3))
}

/// Returns the bytes of an entry: MAGIC, the key and the value each after its
/// length, and the FNV-1a hash of all of that. Numbers are 8 bytes,
/// little-endian.
pub(super) fn encode_entry(key: &[u8], value: &[u8]) -> Vec<u8> {
    let mut out = MAGIC.to_vec();
    out.extend((key.len() as u64).to_le_bytes());
    out.extend(key);
    out.extend((value.len() as u64).to_le_bytes());
    out.extend(value);
    let sum = fnv64(&out);
    out.extend(sum.to_le_bytes());
    out
}

/// Returns the key and the value of an entry, when it is whole.
pub(super) fn decode_entry(data: &[u8]) -> Option<(&[u8], &[u8])> {
    let (body, sum) = data.split_at_checked(data.len().checked_sub(8)?)?;
    if !body.starts_with(MAGIC) || fnv64(body).to_le_bytes() != sum {
        return None;
    }
    let (key, rest) = cut(&body[MAGIC.len()..])?;
    let (value, rest) = cut(rest)?;
    rest.is_empty().then_some((key, value))
}

/// Returns the bytes after a length at the start of data, and the rest.
fn cut(data: &[u8]) -> Option<(&[u8], &[u8])> {
    let (n, rest) = data.split_first_chunk::<8>()?;
    let n = usize::try_from(u64::from_le_bytes(*n)).ok()?;
    (n <= rest.len()).then(|| rest.split_at(n))
}

#[cfg(test)]
mod tests {
    use super::*;

    /// The entry and the file name that abi/go writes for the key "key" and
    /// the value "value", which abi/c reads too.
    #[test]
    fn entry_is_that_of_go() {
        let entry = encode_entry(b"key", b"value");
        assert_eq!(entry, include_bytes!("../../../testdata/cache/entry.bin"));
        assert_eq!(decode_entry(&entry), Some((&b"key"[..], &b"value"[..])));
        let name = format!("{:016x}\n", fnv64(b"key"));
        assert_eq!(name.as_bytes(), include_bytes!("../../../testdata/cache/name.txt"));
        for i in 0..entry.len() {
            let mut bad = entry.clone();
            bad[i] ^= 0x20;
            assert_eq!(decode_entry(&bad), None, "a change at byte {i} is not seen");
        }
    }
}
