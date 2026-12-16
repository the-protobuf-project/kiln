package proto

import (
	"context"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// compileAll compiles the requested files. It first compiles them together.
// protocompile stops linking every file once one link error is reported,
// and returns only the first import failure, so when that run fails each
// file is compiled again on its own: that reports the errors of every file
// and keeps the files that are still good. The only error returned is the
// context's.
func compileAll(ctx context.Context, in inputs, rep *report) ([]protoreflect.FileDescriptor, error) {
	found := &resolver{roots: in.roots, replace: in.replace, rep: rep}
	if found.needsNext(in.files) {
		return compileNext(ctx, in.files, found)
	}
	compiler := func() *protocompile.Compiler {
		return &protocompile.Compiler{
			Resolver:       protocompile.WithStandardImports(found),
			Reporter:       rep.reporter(linkCode),
			SourceInfoMode: protocompile.SourceInfoExtraComments | protocompile.SourceInfoExtraOptionLocations,
		}
	}
	linked, err := compiler().Compile(ctx, in.files...)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var out []protoreflect.FileDescriptor
	if err == nil {
		for _, f := range linked {
			out = append(out, f)
		}
		return out, nil
	}
	for _, name := range in.files {
		linked, err := compiler().Compile(ctx, name)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			rep.returned(name, err)
			continue
		}
		out = append(out, linked[0])
	}
	return out, nil
}
