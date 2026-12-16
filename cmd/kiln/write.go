package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// codeGenerator is reported when a protoc plugin fails.
const codeGenerator = "kiln::generator-failed"

// artifact is one thing to write: a file, or stdout when path is empty.
type artifact struct {
	path string
	data []byte
}

// produce runs o and returns what it made. A plugin that fails is reported
// to out, and then the error is driver.ErrFailed.
func (o output) produce(cmd *cobra.Command, res *driver.Result, deps bool, out diag.Sink) ([]artifact, error) {
	if o.gen == nil {
		data, err := emitters[o.kind](res, deps)
		return []artifact{{o.path, data}}, err
	}
	files, err := o.gen.Run(cmd.Context(), res.Descriptors, cmd.ErrOrStderr())
	if err != nil {
		out.Report(diag.New(codeGenerator, diag.Error, source.Span{}, "%v", err))
		return nil, driver.ErrFailed
	}
	var made []artifact
	for _, f := range files {
		made = append(made, artifact{filepath.Join(o.path, filepath.FromSlash(f.Name)), f.Content})
	}
	return made, nil
}

// writeAll writes files to disk and to stdout. It is called once everything
// has been produced, so a failure in one output leaves the others alone.
func writeAll(stdout io.Writer, files []artifact) error {
	seen := map[string]bool{}
	for _, f := range files {
		path := filepath.Clean(f.path)
		if f.path != "" && seen[path] {
			return fmt.Errorf("two outputs write %s", path)
		}
		seen[path] = true
	}
	for _, f := range files {
		if f.path == "" {
			if _, err := stdout.Write(f.data); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(f.path, f.data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
