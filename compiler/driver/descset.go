package driver

import (
	"context"
	"errors"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/descset"
	"github.com/the-protobuf-project/kiln/compiler/ir/build"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// compileDescriptorSets is the front end for descriptor sets. There is no
// text, so the graph has no spans; comments come from the source code info.
func compileDescriptorSets(ctx context.Context, opts Options, _ *Result, out diag.Sink) (*compiled, error) {
	got, err := descset.Compile(ctx, opts.Inputs, opts.Replace, out)
	res := &compiled{sources: source.NewSet(), descriptors: got.Files}
	if errors.Is(err, descset.ErrFailed) {
		return res, ErrFailed
	}
	if err != nil {
		return res, err
	}
	return graph(res, out)
}

// graph builds the module of res from its descriptors, which are the roots,
// for the front ends that have descriptors.
func graph(res *compiled, out diag.Sink) (*compiled, error) {
	var found diag.Collector
	res.module = build.Module(res.descriptors, res.sources, &found)
	for _, d := range found.All() {
		out.Report(d)
	}
	if found.HasErrors() {
		return res, ErrFailed
	}
	for _, f := range res.descriptors {
		res.roots = append(res.roots, f.Path())
	}
	return res, nil
}
