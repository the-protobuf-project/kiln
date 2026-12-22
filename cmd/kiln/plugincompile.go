package main

import (
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// compileCase compiles the protos of c as kiln does before it runs a
// plugin, with kiln.yaml of the plugin's directory when it has one. The
// protos in the case's imports directory can be imported, and are not files
// to generate. Errors are printed to w.
func compileCase(cmd *cobra.Command, dir string, c testCase, w io.Writer) (*driver.Result, error) {
	opts := driver.Options{Inputs: []string{c.protos}}
	if c.imports != "" {
		opts.ImportPaths = []string{c.protos, c.imports}
	}
	if config := filepath.Join(dir, "kiln.yaml"); fileExists(config) {
		opts.Config = config
	}
	var found diag.Collector
	res, err := driver.Load(cmd.Context(), opts, &found)
	if err == nil && found.HasErrors() {
		err = driver.ErrFailed
	}
	if err != nil && res != nil {
		var errs []diag.Diagnostic
		for _, d := range found.All() {
			if d.Severity == diag.Error {
				errs = append(errs, d)
			}
		}
		formats["human"](w, res.Sources, errs)
	}
	return res, err
}

// fileExists reports whether path is a file.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// dirExists reports whether path is a directory.
func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
