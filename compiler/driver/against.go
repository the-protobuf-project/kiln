package driver

import (
	"context"
	"errors"

	"github.com/the-protobuf-project/kiln/compiler/compat"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/proto"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/build"
	"github.com/the-protobuf-project/kiln/compiler/snapshot"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Diagnostic codes for a version that cannot be compared with.
const (
	// CodeAgainstBroken is reported when the old version does not compile.
	CodeAgainstBroken = "kiln::against::broken"
	// CodeAgainstEmpty is reported when the old version has no such protos.
	CodeAgainstEmpty = "kiln::against::empty"
)

// Against reports what res, which Load made from opts, breaks for clients of
// the version rev: a git revision, or a directory. The files of that version
// are added to res.Sources as "rev:path". The error is nil, ErrFailed when the
// old version does not compile, or says why there is no such version.
func Against(ctx context.Context, opts Options, res *Result, rev string, out diag.Sink) error {
	snap, err := snapshot.Take(ctx, rev, opts.Inputs, opts.ImportPaths)
	if err != nil {
		return err
	}
	defer snap.Close()
	if len(snap.Inputs) == 0 {
		out.Report(diag.New(CodeAgainstEmpty, diag.Note, source.Span{}, "%s has none of these protos, so nothing can break", snap.Name))
		return nil
	}
	var found diag.Collector // what is wrong with the old version is history
	old, err := proto.Compile(ctx, proto.Options{Inputs: snap.Inputs, ImportPaths: snap.ImportPaths}, &found)
	if err != nil && !errors.Is(err, proto.ErrFailed) {
		return err
	}
	var module *ir.Module
	if err == nil {
		module = build.Module(old.Files, old.Sources, &found)
	}
	for _, path := range old.Sources.Paths() {
		res.Sources.Add(source.NewFile(snap.Name+":"+path, old.Sources.Get(path).Content))
	}
	for _, d := range found.All() {
		if d.Severity == diag.Error {
			d.Span.File = snap.Name + ":" + d.Span.File
			out.Report(diag.New(CodeAgainstBroken, diag.Error, d.Span, "%s does not compile: %s", snap.Name, d.Message))
			return ErrFailed
		}
	}
	var roots []ir.FileID
	for _, f := range old.Files {
		if r, ok := module.FileByPath(f.Path()); ok {
			roots = append(roots, ir.FileID(r.Index))
		}
	}
	compat.Compare(module, res.Module, roots, snap.Name, out)
	return nil
}
