// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Running kiln for the Context, as abi/go does.

use super::Error;
use crate::sys;
use std::path::Path;
use std::process::Command;

/// Runs "kiln --emit=plugin-context -" in the working directory, so that
/// kiln.yaml there applies, with the descriptor set on stdin, and returns the
/// encoded Context that kiln writes to stdout. An older kiln, which cannot
/// read stdin, is run on files instead.
pub(super) fn ask_kiln(path: &Path, set: &[u8]) -> Result<Vec<u8>, Error> {
    let mut cmd = Command::new(path);
    cmd.arg("--emit=plugin-context").arg("-");
    let (status, out, said) = match sys::run_piped(cmd, set) {
        Ok(ran) => ran,
        Err(e) => return Err(failed(path, &e.to_string(), "")),
    };
    let said = String::from_utf8_lossy(&said);
    if !status.success() {
        if old_kiln(&out, &said) {
            return ask_kiln_files(path, set);
        }
        return Err(failed(path, &sys::exit_text(status), &said));
    }
    if out.is_empty() {
        return Err(Error::msg(format!("{} wrote no Context; it may be too old for this plugin", path.display())));
    }
    Ok(out)
}

/// Reports whether kiln failed because it took "-" for a proto that is not
/// there, as kiln did before it read stdin.
fn old_kiln(out: &[u8], said: &str) -> bool {
    out.is_empty() && said.contains("error[proto::input]") && said.contains("--> -\n")
}

/// The error when kiln fails, with what it said.
fn failed(path: &Path, why: &str, said: &str) -> Error {
    Error::msg(format!("{} could not compile the request's files ({why}):\n{}", path.display(), said.trim()))
}

/// [`ask_kiln`] for a kiln that cannot read stdin: it writes the set to a
/// temporary file and has kiln write the Context to another.
fn ask_kiln_files(path: &Path, set: &[u8]) -> Result<Vec<u8>, Error> {
    let dir = sys::TempDir::new("kiln-plugin-").map_err(|e| Error::msg(e.to_string()))?;
    let (input, output) = (dir.path().join("request.binpb"), dir.path().join("context.binpb"));
    std::fs::write(&input, set).map_err(|e| Error::msg(e.to_string()))?;
    let mut cmd = Command::new(path);
    cmd.arg(format!("--emit=plugin-context={}", output.display())).arg(&input);
    let (status, said) = sys::run_merged(cmd);
    match status {
        Err(e) => return Err(failed(path, &e.to_string(), &said)),
        Ok(s) if !s.success() => return Err(failed(path, &sys::exit_text(s), &said)),
        Ok(_) => {}
    }
    std::fs::read(&output)
        .map_err(|e| Error::msg(format!("{} wrote no Context; it may be too old for this plugin: {e}", path.display())))
}
