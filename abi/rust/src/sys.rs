// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! What the crate needs of the system: finding a program, running one, and
//! a temporary directory. The standard library has no such helpers, and the
//! crate takes no dependency for them.

use std::io::{self, Read};
use std::path::{Path, PathBuf};
use std::process::{Command, ExitStatus};
use std::sync::atomic::{AtomicU32, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

/// Finds a program as a shell would: a path with a directory in it is taken
/// as it is, and a bare name is looked for in the directories of PATH.
pub(crate) fn look_path(name: &Path) -> Result<PathBuf, String> {
    if name.components().count() > 1 {
        return executable(name).map(|()| name.to_path_buf());
    }
    let path = std::env::var_os("PATH").unwrap_or_default();
    for dir in std::env::split_paths(&path).filter(|d| !d.as_os_str().is_empty()) {
        for candidate in candidates(&dir.join(name)) {
            if executable(&candidate).is_ok() {
                return Ok(candidate);
            }
        }
    }
    Err(format!("{:?}: executable file not found in $PATH", name.display().to_string()))
}

/// Returns the names a program at path may have: on Windows, with each
/// extension of PATHEXT.
fn candidates(path: &Path) -> Vec<PathBuf> {
    if cfg!(windows) && path.extension().is_none() {
        let exts = std::env::var("PATHEXT").unwrap_or_else(|_| ".COM;.EXE;.BAT;.CMD".into());
        return exts.split(';').filter(|e| !e.is_empty()).map(|e| path.with_extension(&e[1..])).collect();
    }
    vec![path.to_path_buf()]
}

/// Reports why path is not a program that can run, if it is not.
fn executable(path: &Path) -> Result<(), String> {
    let meta = std::fs::metadata(path).map_err(|e| format!("stat {}: {e}", path.display()))?;
    if meta.is_dir() {
        return Err(format!("{} is a directory", path.display()));
    }
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        if meta.permissions().mode() & 0o111 == 0 {
            return Err(format!("{} is not executable", path.display()));
        }
    }
    Ok(())
}

/// Runs cmd with its stdout and stderr in one stream, and returns how it
/// ended and what it said, in the order it said it.
pub(crate) fn run_merged(mut cmd: Command) -> (io::Result<ExitStatus>, String) {
    let mut said = Vec::new();
    let status = (|| {
        let (mut reader, writer) = io::pipe()?;
        cmd.stdout(writer.try_clone()?).stderr(writer);
        let mut child = cmd.spawn()?;
        // The pipe ends only when every writer is closed, also those in cmd.
        drop(cmd);
        reader.read_to_end(&mut said)?;
        child.wait()
    })();
    (status, String::from_utf8_lossy(&said).into_owned())
}

/// Says how a program ended, as Go does: "exit status 1".
pub(crate) fn exit_text(s: ExitStatus) -> String {
    match s.code() {
        Some(code) => format!("exit status {code}"),
        None => s.to_string(),
    }
}

/// A new directory under the system's temporary directory, removed with
/// everything in it when dropped.
pub(crate) struct TempDir(PathBuf);

impl TempDir {
    /// Makes a directory whose name starts with prefix.
    pub(crate) fn new(prefix: &str) -> io::Result<TempDir> {
        static COUNT: AtomicU32 = AtomicU32::new(0);
        let nanos = SystemTime::now().duration_since(UNIX_EPOCH).map_or(0, |d| d.subsec_nanos());
        loop {
            let n = COUNT.fetch_add(1, Ordering::Relaxed);
            let dir = std::env::temp_dir().join(format!("{prefix}{}-{nanos}-{n}", std::process::id()));
            match std::fs::create_dir(&dir) {
                Ok(()) => return Ok(TempDir(dir)),
                Err(e) if e.kind() == io::ErrorKind::AlreadyExists => {}
                Err(e) => return Err(e),
            }
        }
    }

    /// Returns the directory.
    pub(crate) fn path(&self) -> &Path {
        &self.0
    }
}

impl Drop for TempDir {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.0);
    }
}
