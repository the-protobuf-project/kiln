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
// are added to res.Sources as "rev:path". A break that the configuration
// accepts is a note, and an entry there that accepts none is a warning. The
// error is nil, ErrFailed when the old version does not compile, or says why
// there is no such version.
func Against(ctx context.Context, opts Options, res *Result, rev string, out diag.Sink) error {
	old, err := loadOld(ctx, opts, rev)
	if err != nil {
		return err
	}
	for _, f := range old.sources {
		res.Sources.Add(f)
	}
	if old.problem != nil {
		out.Report(*old.problem)
		if old.problem.Severity == diag.Error {
			return ErrFailed
		}
		return nil
	}
	breaks, unused := compat.Compare(old.module, res.Module, old.roots, old.name, accepted(res.Config))
	reportBreaks(breaks, res.Config.Path, out)
	reportUnused(unused, res, out)
	return nil
}

// oldVersion is an earlier version of the inputs, compiled.
type oldVersion struct {
	name string
	// module is nil when problem says why there is nothing to compare with.
	module  *ir.Module
	problem *diag.Diagnostic
	roots   []ir.FileID
	// sources are its files, named as "rev:path".
	sources []*source.File
}

// loadOld compiles the version rev of the inputs of opts.
func loadOld(ctx context.Context, opts Options, rev string) (*oldVersion, error) {
	snap, err := snapshot.Take(ctx, rev, opts.Inputs, opts.ImportPaths)
	if err != nil {
		return nil, err
	}
	defer snap.Close()
	v := &oldVersion{name: snap.Name}
	if len(snap.Inputs) == 0 {
		d := diag.New(CodeAgainstEmpty, diag.Note, source.Span{}, "%s has none of these protos, so nothing can break", snap.Name)
		v.problem = &d
		return v, nil
	}
	var found diag.Collector // what is wrong with the old version is history
	old, err := proto.Compile(ctx, proto.Options{Inputs: snap.Inputs, ImportPaths: snap.ImportPaths}, &found)
	if err != nil && !errors.Is(err, proto.ErrFailed) {
		return nil, err
	}
	var module *ir.Module
	if err == nil {
		module = build.Module(old.Files, old.Sources, &found)
	}
	for _, path := range old.Sources.Paths() {
		v.sources = append(v.sources, source.NewFile(snap.Name+":"+path, old.Sources.Get(path).Content))
	}
	for _, d := range found.All() {
		if d.Severity == diag.Error {
			d.Span.File = snap.Name + ":" + d.Span.File
			broken := diag.New(CodeAgainstBroken, diag.Error, d.Span, "%s does not compile: %s", snap.Name, d.Message)
			v.problem = &broken
			return v, nil
		}
	}
	v.module = module
	for _, f := range old.Files {
		if r, ok := module.FileByPath(f.Path()); ok {
			v.roots = append(v.roots, ir.FileID(r.Index))
		}
	}
	return v, nil
}
