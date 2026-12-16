// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package scaffold holds the files of a new Go plugin for kiln, which
// "kiln plugin new" writes: a main, a small example generator, its
// templates, a test, test cases with protos in proto2, proto3 and editions
// 2023 and 2024 and the output they give, a go.mod, a CI workflow and a
// README. The files are here, under the Apache License, so that what kiln
// writes is not under kiln's licence. Their author may put any licence on
// the plugin.
//
// The files are kept in skel, each with ".tmpl" added to its name so the Go
// tools do not read them as code, and with "dot-" in place of a leading dot.
// In them @@NAME@@, @@MODULE@@, @@GO@@, @@ABI@@, @@REPLACE@@ and @@KILN@@
// stand for the values of Options; nothing else is changed, so the
// text/template files of the plugin are written as they are.
package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

// skel holds the files.
//
//go:embed skel
var skel embed.FS

// GoVersion is the go line of the new plugin's go.mod. It is the one of
// abi/go's go.mod, which the plugin requires.
const GoVersion = "1.26.0"

// Module is the module path of abi/go.
const Module = "github.com/the-protobuf-project/kiln/abi/go"

// Options says what the new plugin is called and which abi/go it uses.
type Options struct {
	// Name is the plugin's name without protoc-gen-, such as "docs".
	Name string
	// Module is the plugin's module path. It defaults to
	// "example.com/protoc-gen-NAME".
	Module string
	// ABIVersion is the version of abi/go to require, such as "v0.4.0".
	ABIVersion string
	// ABIDir, when set, is a directory with abi/go, which a replace
	// directive in go.mod then points to.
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
	if o.ABIVersion == "" {
		return nil, fmt.Errorf("say which version of %s the plugin requires", Module)
	}
	if o.Module == "" {
		o.Module = "example.com/protoc-gen-" + o.Name
	}
	replace := ""
	if o.ABIDir != "" {
		replace = "\n// A local abi/go, for development. To use a release, delete the replace\n// line and run \"go get " + Module + "@VERSION\".\nreplace " + Module + " => " + o.ABIDir + "\n"
	}
	fill := strings.NewReplacer(
		"@@NAME@@", o.Name, "@@MODULE@@", o.Module, "@@GO@@", GoVersion,
		"@@ABI@@", o.ABIVersion, "@@REPLACE@@", replace, "@@KILN@@", o.KilnVersion,
	)
	files := map[string][]byte{}
	err := fs.WalkDir(skel, "skel", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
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

// target returns where the file at p in skel goes in the plugin.
func target(p string) string {
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(p, "skel/"), ".tmpl"), "/")
	for i, part := range parts {
		if rest, ok := strings.CutPrefix(part, "dot-"); ok {
			parts[i] = "." + rest
		}
	}
	return path.Join(parts...)
}
