// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package scaffold holds the files of a new plugin for kiln, in Go or in
// Rust, which "kiln plugin new" writes: a main, a small example generator, a
// test, test cases with protos in proto2, proto3 and editions 2023 and 2024
// and the output they give, a go.mod or a Cargo.toml, a CI workflow and a
// README. Both languages share the test cases, so a new Go plugin and a new
// Rust plugin write the same files. The files are here, under the Apache License, so that what kiln
// writes is not under kiln's licence. Their author may put any licence on
// the plugin.
//
// The files are kept in skel (Go, and the test cases) and rustskel (Rust),
// each with ".tmpl" added to its name so the tools do not read them as code,
// and with "dot-" in place of a leading dot. In them @@NAME@@, @@MODULE@@,
// @@GO@@, @@ABI@@, @@REPLACE@@, @@ABIDEP@@ and @@KILN@@ stand for the values
// of Options; nothing else is changed, so the text/template files of the
// plugin are written as they are.
package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// skel holds the files.
//
//go:embed skel rustskel
var skel embed.FS

// GoVersion is the go line of the new plugin's go.mod. It is the one of
// abi/go's go.mod, which the plugin requires.
const GoVersion = "1.26.0"

// Module is the module path of abi/go.
const Module = "github.com/the-protobuf-project/kiln/abi/go"

// Crate is the name of the Rust crate in abi/rust.
const Crate = "kiln-abi"

// The languages a plugin can be written in.
const (
	Go   = "go"
	Rust = "rust"
	C    = "c" // see CFiles
)

// Options says what the new plugin is called and which abi/go it uses.
type Options struct {
	// Name is the plugin's name without protoc-gen-, such as "docs".
	Name string
	// Lang is Go, Rust or C; "" is Go.
	Lang string
	// Module is the plugin's module path, which the header names; a Rust
	// plugin names its repository here. It defaults to
	// "example.com/protoc-gen-NAME".
	Module string
	// ABIVersion is the version of abi/go or of the kiln-abi crate to
	// require, such as "v0.4.0".
	ABIVersion string
	// ABIDir, when set, is a directory with abi/go, which a replace
	// directive in go.mod then points to, or with abi/rust, which Cargo.toml
	// then depends on by path.
	ABIDir string
	// KilnVersion is the version of kiln that CI installs, such as
	// "v0.4.0", or a branch.
	KilnVersion string
}

// name is what a plugin may be called: protoc takes the name from a flag,
// --NAME_out, so it holds letters, digits, "_" and "-" only.
var name = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// Files returns the files of the new plugin by their slash-separated paths.
func Files(o Options) (map[string][]byte, error) {
	if !name.MatchString(o.Name) {
		return nil, fmt.Errorf("%q is not a plugin name: use lower-case letters, digits, \"_\" and \"-\", starting with a letter, such as \"docs\"", o.Name)
	}
	if o.Lang == "" {
		o.Lang = Go
	}
	if o.Lang == C {
		return CFiles(o)
	}
	if o.Lang != Go && o.Lang != Rust {
		return nil, fmt.Errorf("a plugin is written in %s, %s or %s, not %q", Go, Rust, C, o.Lang)
	}
	if o.ABIVersion == "" && o.ABIDir == "" {
		return nil, fmt.Errorf("say which version of %s or %s the plugin requires", Module, Crate)
	}
	if o.Module == "" {
		o.Module = "example.com/protoc-gen-" + o.Name
	}
	fill := strings.NewReplacer(
		"@@NAME@@", o.Name, "@@MODULE@@", o.Module, "@@GO@@", GoVersion,
		"@@ABI@@", o.ABIVersion, "@@REPLACE@@", replace(o), "@@ABIDEP@@", rustDependency(o), "@@KILN@@", o.KilnVersion,
	)
	files := map[string][]byte{}
	err := fs.WalkDir(skel, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !wanted(o.Lang, p) {
			return err
		}
		data, err := skel.ReadFile(p)
		if err != nil {
			return err
		}
		files[target(p)] = []byte(fill.Replace(string(data)))
		return nil
	})
	return files, err
}

// wanted reports whether the file at p in skel belongs to a plugin in lang:
// those of its own directory, and the test cases, which both share.
func wanted(lang, p string) bool {
	if strings.HasPrefix(p, "skel/testdata/") {
		return true
	}
	if lang == Rust {
		return strings.HasPrefix(p, "rustskel/")
	}
	return strings.HasPrefix(p, "skel/")
}

// replace returns the replace directive of go.mod, for a local abi/go.
func replace(o Options) string {
	if o.ABIDir == "" || o.Lang == Rust {
		return ""
	}
	return "\n// A local abi/go, for development. To use a release, delete the replace\n// line and run \"go get " + Module + "@VERSION\".\nreplace " + Module + " => " + o.ABIDir + "\n"
}

// rustDependency returns the line of Cargo.toml that requires the kiln-abi
// crate: a version, or a path to a local abi/rust.
func rustDependency(o Options) string {
	if o.ABIDir != "" {
		return "# A local kiln-abi, for development. To use a release, write its version\n# in place of the path, such as kiln-abi = \"0.4.0\".\n" +
			Crate + " = { path = " + strconv.Quote(o.ABIDir) + " }"
	}
	return Crate + " = " + strconv.Quote(strings.TrimPrefix(o.ABIVersion, "v"))
}

// target returns where the file at p in skel goes in the plugin.
func target(p string) string {
	p = strings.TrimPrefix(strings.TrimPrefix(p, "rustskel/"), "skel/")
	parts := strings.Split(strings.TrimSuffix(p, ".tmpl"), "/")
	for i, part := range parts {
		if rest, ok := strings.CutPrefix(part, "dot-"); ok {
			parts[i] = "." + rest
		}
	}
	return path.Join(parts...)
}
