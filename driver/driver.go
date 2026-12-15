// Package driver runs the compiler's stages in order: front end, then the
// level 1 builder, then a fact table with the standard keys registered. It
// is the one place that knows the whole pipeline; the
// command line, and later the language server and the viewer, call it
// rather than the stages.
package driver

import (
	"context"
	"errors"

	"github.com/the-protobuf-project/kiln/aip"
	"github.com/the-protobuf-project/kiln/diag"
	"github.com/the-protobuf-project/kiln/fact"
	"github.com/the-protobuf-project/kiln/frontend/proto"
	"github.com/the-protobuf-project/kiln/ir"
	"github.com/the-protobuf-project/kiln/ir/build"
	"github.com/the-protobuf-project/kiln/source"
)

// ErrFailed is returned by Load when an error diagnostic was reported. The
// diagnostics say what went wrong.
var ErrFailed = errors.New("kiln: the build failed")

// Options says what to load.
type Options struct {
	// Inputs are .proto files, or directories searched for them.
	Inputs []string
	// ImportPaths are the directories imports are resolved against. When
	// empty, the directories of the inputs are used.
	ImportPaths []string
}

// Result is what Load produced.
type Result struct {
	// Module is the level 1 IR, or nil when the build failed. It holds the
	// inputs and every file they import.
	Module *ir.Module
	// Facts answers facts about Module, or is nil when the build failed.
	// The standard AIP keys are registered. Its diagnostics go to the sink
	// given to Load.
	Facts *fact.Table
	// Roots lists the files of Module that were asked for, as opposed to
	// the ones that are only imported, sorted by path.
	Roots []ir.FileID
	// Sources holds the text of every file read, for rendering diagnostics.
	// It is set even when the build failed.
	Sources *source.Set
}

// Load compiles the inputs and builds the level 1 IR. Diagnostics go to
// out. The Result is never nil. The error is nil, ErrFailed, or the
// context's error.
func Load(ctx context.Context, opts Options, out diag.Sink) (*Result, error) {
	failed := false
	sink := diag.SinkFunc(func(d diag.Diagnostic) {
		if d.Severity == diag.Error {
			failed = true
		}
		out.Report(d)
	})
	compiled, err := proto.Compile(ctx, proto.Options{Inputs: opts.Inputs, ImportPaths: opts.ImportPaths}, sink)
	res := &Result{Sources: compiled.Sources}
	if err != nil {
		if errors.Is(err, proto.ErrFailed) {
			return res, ErrFailed
		}
		return res, err
	}
	m := build.Module(compiled.Files, compiled.Sources, sink)
	if failed {
		return res, ErrFailed
	}
	res.Module = m
	res.Facts = fact.NewTable(m, out, 0)
	aip.Register(res.Facts)
	for _, f := range compiled.Files {
		if r, ok := m.FileByPath(f.Path()); ok {
			res.Roots = append(res.Roots, ir.FileID(r.Index))
		}
	}
	return res, nil
}
