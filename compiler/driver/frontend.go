package driver

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/descset"
	"github.com/the-protobuf-project/kiln/compiler/frontend/graphql"
	"github.com/the-protobuf-project/kiln/compiler/frontend/openapi"
	"github.com/the-protobuf-project/kiln/compiler/frontend/proto"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// This file is where a front end plugs in. A front end reads the files of one
// language and gives the API graph; nothing after it knows which language that
// was. To add one:
//
//  1. Write a package below compiler/frontend that reports its problems as
//     diagnostics and returns an ir.Module whose spans point into a
//     source.Set. What its language has no word for, such as the numbers of
//     fields, it derives from names and not from places, so that two versions
//     can be compared.
//  2. Give it a layer in internal/repocheck/layers.go.
//  3. Write a function like compileOpenAPI, and put it in frontEnds with the
//     endings of its files, such as ".graphql".
//
// The command line, the facts, the lint rules, --against and every --emit that
// does not need descriptors then work on it.

// CodeMixed is reported when the inputs are for more than one front end.
const CodeMixed = "kiln::input::mixed"

// frontEnd is one language that an API can be written in.
type frontEnd struct {
	// name is what its files are called in a message.
	name string
	// ends lists how the names of its files end. An input goes to the front
	// end that has its ending.
	ends []string
	// protos is set for the front end that an input is for when it is a
	// directory, or has an ending that nobody knows.
	protos bool
	// descriptors is set for a front end that gives level 0.
	descriptors bool
	// compile compiles the inputs of opts. like is nil, or the newer version
	// of the API that they will be compared with, for a language where the
	// full names could differ between the two although clients see no
	// difference. The result is never nil. The error is nil, ErrFailed when
	// an error was reported, or the context's.
	compile func(ctx context.Context, opts Options, like *Result, out diag.Sink) (*compiled, error)
}

// compiled is what a front end gives.
type compiled struct {
	// module holds the inputs and what they import. It is nil after an error.
	module *ir.Module
	// roots names the files of module that were asked for.
	roots []string
	// sources holds the text of every file read, also after an error.
	sources *source.Set
	// descriptors is level 0, which only protos have.
	descriptors []protoreflect.FileDescriptor
}

// frontEnds lists the front ends. Two never share an ending.
var frontEnds = []frontEnd{
	{name: "protos", ends: []string{".proto"}, protos: true, descriptors: true, compile: compileProtos},
	{name: "descriptor sets", ends: []string{".binpb", ".pb"}, descriptors: true, compile: compileDescriptorSets},
	{name: "OpenAPI documents", ends: []string{".yaml", ".yml", ".json"}, compile: compileOpenAPI},
	{name: "GraphQL schemas", ends: []string{".graphql", ".graphqls", ".gql"}, compile: compileGraphQL},
}

// frontEndOf returns the front end that a path is for.
func frontEndOf(path string) frontEnd {
	if path == descset.Stdin {
		return frontEnds[slices.IndexFunc(frontEnds, func(f frontEnd) bool { return f.name == "descriptor sets" })]
	}
	if isIntrospection(path) {
		return frontEnds[slices.IndexFunc(frontEnds, func(f frontEnd) bool { return f.name == "GraphQL schemas" })]
	}
	for _, f := range frontEnds {
		if slices.ContainsFunc(f.ends, func(end string) bool { return strings.HasSuffix(strings.ToLower(path), end) }) && !isDir(path) {
			return f
		}
	}
	return frontEnds[slices.IndexFunc(frontEnds, func(f frontEnd) bool { return f.protos })]
}

// isDir reports whether path is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// choose returns the front end for inputs. It reports an error and returns
// false when they are for several.
func choose(inputs []string, out diag.Sink) (frontEnd, bool) {
	if reportRemote(inputs, out) {
		return frontEndOf(""), false
	}
	first := frontEndOf(strings.Join(inputs[:min(1, len(inputs))], ""))
	for _, p := range inputs {
		if f := frontEndOf(p); f.name != first.name {
			out.Report(diag.New(CodeMixed, diag.Error, source.Span{File: p}, "%s and %s cannot be compiled together", first.name, f.name).
				WithHelp("run kiln once for each"))
			return first, false
		}
	}
	return first, true
}

// HasDescriptors reports whether inputs have level 0, the descriptors that
// protoc plugins and Google's lint rules read. Protos and descriptor sets do.
func HasDescriptors(inputs []string) bool {
	return !slices.ContainsFunc(inputs, func(p string) bool { return !frontEndOf(p).descriptors })
}

// HasSource reports whether inputs are text that kiln can edit. A descriptor
// set is not.
func HasSource(inputs []string) bool {
	return !slices.ContainsFunc(inputs, func(p string) bool { return frontEndOf(p).name == "descriptor sets" })
}

// compileProtos is the front end for protos.
func compileProtos(ctx context.Context, opts Options, _ *Result, out diag.Sink) (*compiled, error) {
	got, err := proto.Compile(ctx, proto.Options{Inputs: opts.Inputs, ImportPaths: opts.ImportPaths, Replace: opts.Replace, Cache: opts.Cache.front(), BuiltinComments: builtinComments(opts)}, out)
	res := &compiled{sources: got.Sources, descriptors: got.Files}
	if errors.Is(err, proto.ErrFailed) {
		return res, ErrFailed
	}
	if err != nil {
		return res, err
	}
	return graph(res, out)
}

// compileOpenAPI is the front end for OpenAPI documents.
func compileOpenAPI(ctx context.Context, opts Options, like *Result, out diag.Sink) (*compiled, error) {
	o := openapi.Options{Inputs: opts.Inputs, Roots: opts.ImportPaths, Replace: opts.Replace}
	if like != nil {
		o.Packages = openapi.Packages(like.Module, like.Roots)
	}
	got, err := openapi.Compile(ctx, o, out)
	if errors.Is(err, openapi.ErrFailed) {
		err = ErrFailed
	}
	return &compiled{module: got.Module, roots: got.Files, sources: got.Sources}, err
}

// compileGraphQL is the front end for GraphQL schemas. All inputs together are
// one schema.
func compileGraphQL(ctx context.Context, opts Options, like *Result, out diag.Sink) (*compiled, error) {
	o := graphql.Options{Inputs: opts.Inputs, Roots: opts.ImportPaths, Replace: opts.Replace}
	if like != nil {
		o.Package = graphql.Package(like.Module, like.Roots)
	}
	got, err := graphql.Compile(ctx, o, out)
	if errors.Is(err, graphql.ErrFailed) {
		err = ErrFailed
	}
	return &compiled{module: got.Module, roots: got.Files, sources: got.Sources}, err
}
