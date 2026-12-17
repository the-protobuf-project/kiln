package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The rules for Rust, which abi/rust is written in:
//
//   - a Rust file has at most MaxLines lines, unless it says it is
//     @generated in its first lines, as prost-build's output does;
//   - the root of a library crate, src/lib.rs beside a Cargo.toml, denies
//     missing docs, so every public item has a doc comment;
//   - no Cargo.toml under abi depends on a path outside abi, the Rust form
//     of the rule in abi.go;
//   - the crates that abi/MODULE.bazel gives Bazel are those that
//     abi/rust/Cargo.toml requires (see cratespec.go).

// denyMissingDocs is the attribute a library crate's root must hold.
const denyMissingDocs = "#![deny(missing_docs)]"

// pathDependency matches the path of a dependency in a Cargo.toml.
var pathDependency = regexp.MustCompile(`\bpath\s*=\s*"([^"]*)"`)

// rustFile checks one Rust file. filename is where to read it; rel is its
// path from the root.
func (c *checker) rustFile(filename, rel string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	if generatedRust(data) {
		return nil
	}
	if n := lineCount(data); n > MaxLines {
		c.add(rel, 0, "file-length", "file has %d lines; the limit is %d", n, MaxLines)
	}
	if filepath.Base(rel) == "lib.rs" && filepath.Base(filepath.Dir(rel)) == "src" {
		manifest := filepath.Join(filepath.Dir(filepath.Dir(filename)), "Cargo.toml")
		if _, err := os.Stat(manifest); err == nil && !strings.Contains(string(data), denyMissingDocs) {
			c.add(rel, 0, "missing-docs", "the root of a library crate must hold %s", denyMissingDocs)
		}
	}
	return nil
}

// generatedRust reports whether a Rust file says it is generated in its first
// five lines.
func generatedRust(data []byte) bool {
	head := strings.SplitN(string(data), "\n", 6)
	for _, line := range head[:min(len(head), 5)] {
		if strings.HasPrefix(strings.TrimSpace(line), "//") && strings.Contains(line, "@generated") {
			return true
		}
	}
	return false
}

// cargoManifest checks one Cargo.toml: under abi, a dependency on a path
// must stay under abi.
func (c *checker) cargoManifest(filename, rel string) error {
	if !inABI(filepath.ToSlash(filepath.Dir(rel))) {
		return nil
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	abiDir := filepath.Join(c.root, abi)
	for i, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		for _, m := range pathDependency.FindAllStringSubmatch(line, -1) {
			target := filepath.Join(filepath.Dir(filename), filepath.FromSlash(m[1]))
			if to, err := filepath.Rel(abiDir, target); err != nil || to == ".." || strings.HasPrefix(to, ".."+string(filepath.Separator)) {
				c.add(rel, i+1, "abi-license", "depends on %s, outside abi; abi is under the Apache License and the rest of the repository under the AGPL", m[1])
			}
		}
	}
	return nil
}
