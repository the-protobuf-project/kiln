package driver

import (
	"context"
	"errors"

	"github.com/the-protobuf-project/kiln/compiler/compat"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/snapshot"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Diagnostic codes for a version that cannot be compared with.
const (
	// CodeAgainstBroken is reported when the old version does not compile.
	CodeAgainstBroken = "kiln::against::broken"
	// CodeAgainstEmpty is reported when the old version has no such files.
	CodeAgainstEmpty = "kiln::against::empty"
)

// Against reports what res, which Load made from opts, breaks for clients of
// the version rev: a git revision, a directory, or a document. The files of
// that version are added to res.Sources as "rev:path". A break that the
// configuration accepts is a note, and an entry there that accepts none is a
// warning. The error is nil, ErrFailed when the old version does not compile,
// or says why there is no such version.
func Against(ctx context.Context, opts Options, res *Result, rev string, out diag.Sink) error {
	if reportRemote([]string{rev}, out) {
		return ErrFailed
	}
	old, err := loadOld(ctx, opts, res, rev)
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

// loadOld compiles the version rev of the inputs of opts. res is the newer
// version, which a front end may need to name things as it did.
func loadOld(ctx context.Context, opts Options, res *Result, rev string) (*oldVersion, error) {
	front, _ := choose(opts.Inputs, diag.Discard) // Load has checked that there is one
	snap, err := snapshot.Take(ctx, rev, snapshot.Inputs{Paths: opts.Inputs, ImportPaths: opts.ImportPaths, Ends: front.ends, Tree: front.protos})
	if err != nil {
		return nil, err
	}
	defer snap.Close()
	v := &oldVersion{name: snap.Name}
	if len(snap.Inputs) == 0 {
		d := diag.New(CodeAgainstEmpty, diag.Note, source.Span{}, "%s has none of these %s, so nothing can break", snap.Name, front.name)
		v.problem = &d
		return v, nil
	}
	var found diag.Collector // what is wrong with the old version is history
	old, err := front.compile(ctx, Options{Inputs: snap.Inputs, ImportPaths: snap.ImportPaths, BuiltinComments: opts.BuiltinComments}, res, &found)
	if err != nil && !errors.Is(err, ErrFailed) {
		return nil, err
	}
	for _, path := range old.sources.Paths() {
		v.sources = append(v.sources, source.NewFile(snap.Name+":"+path, old.sources.Get(path).Content))
	}
	for _, d := range found.All() {
		if d.Severity == diag.Error {
			d.Span.File = snap.Name + ":" + d.Span.File
			broken := diag.New(CodeAgainstBroken, diag.Error, d.Span, "%s does not compile: %s", snap.Name, d.Message)
			v.problem = &broken
			return v, nil
		}
	}
	v.module, v.roots = old.module, old.rootIDs()
	return v, nil
}
