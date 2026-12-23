package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/compiler/source"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// codeGenerator is reported when a protoc plugin fails.
const codeGenerator = "kiln::generator-failed"

// artifact is one thing to write: a file, or stdout when path is empty.
// With point set it is no file of its own: the plugin by wants data put
// into the file at path, at that insertion point.
type artifact struct {
	path string
	data []byte
	// point is the insertion point, and by the plugin that asked for it.
	point, by string
}

// produce runs o and returns what it made. A plugin that fails is reported
// to out, and then the error is driver.ErrFailed.
func (o output) produce(cmd *cobra.Command, res *driver.Result, deps bool, out diag.Sink) ([]artifact, error) {
	if o.gen == nil {
		data, err := emitters[o.kind](res, deps)
		return []artifact{{path: o.path, data: data}}, err
	}
	files, err := o.gen.Run(cmd.Context(), res.Descriptors, cmd.ErrOrStderr())
	if err != nil {
		out.Report(diag.New(codeGenerator, diag.Error, source.Span{}, "%v", err))
		return nil, driver.ErrFailed
	}
	var made []artifact
	for _, f := range files {
		made = append(made, artifact{path: filepath.Join(o.path, filepath.FromSlash(f.Name)), data: f.Content, point: f.InsertionPoint, by: o.gen.Name})
	}
	return made, nil
}

// attachContext gives every plugin among outputs the Context of res, which
// is made once.
func attachContext(res *driver.Result, outputs []output) error {
	var c *pluginv1.Context
	for _, o := range outputs {
		if o.gen == nil {
			continue
		}
		if c == nil {
			var err error
			if c, err = protoc.NewContext(version, res.Facts); err != nil {
				return err
			}
		}
		o.gen.Context = c
	}
	return nil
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
