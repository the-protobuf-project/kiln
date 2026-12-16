// Package graphql is the GraphQL front end: it turns schemas, written in the
// type system definition language of the October 2021 edition of the spec,
// into the API graph.
//
// The graph is the one protos become, so everything after it works the same.
// docs/graphql.md says what becomes what. In short, an object type, an
// interface and an input type are messages, a union is a message with a
// oneof, an enum is an enum, and each field of Query, Mutation and
// Subscription is a method.
//
// Compile works in four steps. It reads the files with a lexer and a parser
// of its own (load.go, lex.go, parse.go and what they lead to, ast.go). It
// puts the definitions of all files together into one schema and checks it
// as the spec demands (schema.go, roots.go, check.go, directive.go,
// value.go). It lowers the types to declarations that point at each other
// (decl.go, slot.go, service.go). Then it names and numbers those, with the
// rules of package lower that the OpenAPI front end has too, and lays them
// out as an ir.Module (naming.go, emit.go, store.go).
//
// What the graph has no place for is reported, never lost in silence.
package graphql

import (
	"context"
	"errors"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// ErrFailed is returned by Compile when at least one error diagnostic was
// reported. The diagnostics say what went wrong.
var ErrFailed = errors.New("graphql: compilation failed")

// Syntax is the ir.File.Syntax of what this package makes.
const Syntax = "graphql"

// Options says what to compile.
type Options struct {
	// Inputs are the files. Together they are one schema.
	Inputs []string
	// Roots are the directories that the names of files are relative to. When
	// empty, it is the deepest directory that all inputs are in. The name of
	// the first one is the package.
	Roots []string
	// Replace holds text to compile instead of what is on disk, keyed by the
	// name of a file.
	Replace map[string][]byte
	// Package is the package to name declarations in, instead of the one that
	// the directory gives. An old version of a schema is compared under the
	// names of the new one, since a client sees no package. ir.File.Package
	// is still the one of the directory.
	Package string
}

// Result is what Compile produced.
type Result struct {
	// Module is the API graph, or nil when the build failed.
	Module *ir.Module
	// Files names the files of Module, sorted. All of them were asked for.
	Files []string
	// Sources holds every file read. Spans point into it.
	Sources *source.Set
}

// compiler is one run of Compile.
type compiler struct {
	opts  Options
	set   *source.Set
	rep   *report
	files []*file // sorted by name
	// pkg is the package of the files, and scope the one that declarations
	// are named in.
	pkg, scope string

	types      map[string]*typeDef
	order      []*typeDef // as defined, file by file
	directives map[string]*definition
	schema     []*definition // the schema and its extensions
	roots      map[string]*typeDef

	decls    []*decl // at the top level
	services []*service
}

// Compile compiles the schema in opts. Diagnostics go to sink in an order
// that depends only on the input. The Result is never nil. The error is nil,
// ErrFailed when an error was reported, or the context's.
func Compile(ctx context.Context, opts Options, sink diag.Sink) (*Result, error) {
	if sink == nil {
		sink = diag.Discard
	}
	c := &compiler{opts: opts, set: source.NewSet(), rep: newReport(sink), types: map[string]*typeDef{},
		directives: map[string]*definition{}, roots: map[string]*typeDef{}}
	res := &Result{Sources: c.set}
	c.inputs()
	if err := ctx.Err(); err != nil {
		return res, err
	}
	var m *ir.Module
	if !c.rep.Failed() {
		c.collect()
		c.check()
	}
	if !c.rep.Failed() {
		c.lower()
		m = c.module()
	}
	if c.rep.Flush() {
		return res, ErrFailed
	}
	res.Module = m
	for _, f := range c.files {
		res.Files = append(res.Files, f.name)
	}
	return res, ctx.Err()
}
