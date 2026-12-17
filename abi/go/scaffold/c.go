// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// cskel holds the files of a plugin in C, kept as skel is. The test cases
// and .gitattributes come from skel, so a plugin in C has the same cases
// and the same golden files as one in Go.
//
//go:embed cskel
var cskel embed.FS

// CFiles returns the files of a new plugin in C, by their slash-separated
// paths. It builds with CMake or Bazel on kiln's C library, abi/c. With
// ABIDir set (the abi/go directory of a checkout of kiln), the builds use
// the abi/c beside it; else they fetch the release of ABIVersion.
func CFiles(o Options) (map[string][]byte, error) {
	if !name.MatchString(o.Name) {
		return nil, fmt.Errorf("%q is not a plugin name: use lower-case letters, digits, \"_\" and \"-\", starting with a letter, such as \"docs\"", o.Name)
	}
	if o.ABIVersion == "" {
		return nil, fmt.Errorf("say which version of kiln's C library the plugin requires")
	}
	if o.Module == "" {
		o.Module = "example.com/protoc-gen-" + o.Name
	}
	cabi, override := "", ""
	if o.ABIDir != "" {
		root := path.Dir(o.ABIDir)
		cabi = root + "/c"
		override = "\n# A local tpp_kiln.abi, for development. To use a release, delete this.\n" +
			"local_path_override(\n    module_name = \"tpp_kiln.abi\",\n    path = \"" + root + "\",\n)\n"
	}
	fill := strings.NewReplacer(
		"@@NAME@@", o.Name, "@@MODULE@@", o.Module, "@@KILN@@", o.KilnVersion,
		"@@ABINUM@@", strings.TrimPrefix(o.ABIVersion, "v"), "@@CABI@@", cabi, "@@BAZELOVERRIDE@@", override,
	)
	files := map[string][]byte{}
	add := func(fsys fs.FS, root string, keep func(string) bool) error {
		return fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !keep(p) {
				return err
			}
			data, err := fs.ReadFile(fsys, p)
			if err != nil {
				return err
			}
			files[target(strings.Replace(p, root+"/", "skel/", 1))] = []byte(fill.Replace(string(data)))
			return nil
		})
	}
	if err := add(cskel, "cskel", func(string) bool { return true }); err != nil {
		return nil, err
	}
	shared := func(p string) bool {
		return strings.HasPrefix(p, "skel/testdata/") || p == "skel/dot-gitattributes.tmpl"
	}
	if err := add(skel, "skel", shared); err != nil {
		return nil, err
	}
	return files, nil
}
