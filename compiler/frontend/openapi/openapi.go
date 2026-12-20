// Package openapi is the OpenAPI front end: it turns OpenAPI 3.0, 3.1 and 3.2
// documents and Swagger 2.0 ones, in YAML or JSON, into the API graph.
//
// The graph is the one protos become, so everything after it works the same.
// docs/openapi.md says what becomes what. In short, a document is a file, a
// schema is a message, a field or an enum, and an operation is a method.
//
// Compile works in three steps. It reads the documents and what they refer to
// into trees whose every node knows its place in the text (node.go, yaml.go,
// json.go, load.go, ref.go). It lowers the trees to declarations that point at
// each other (schema.go to operation.go). Then it names and numbers those and
// lays them out as an ir.Module (naming.go, emit.go), with the names and
// numbers of package lower.
//
// What the graph has no place for is reported, never lost in silence; see
// report.go. Nothing is ever fetched: a $ref to a URL is an error.
package openapi

import (
	"context"
	"errors"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// ErrFailed is returned by Compile when at least one error diagnostic was
// reported. The diagnostics say what went wrong.
var ErrFailed = errors.New("openapi: compilation failed")

// Syntax is the ir.File.Syntax of what this package makes. The edition is the
// version of OpenAPI, "3.0", "3.1" or "3.2", or "2.0" for Swagger.
const Syntax = "openapi"

// Options says what to compile.
type Options struct {
	// Inputs are the documents.
	Inputs []string
	// Roots are the directories that the names of files are relative to. When
	// empty, it is the deepest directory that all inputs are in. A $ref does
	// not use them: it is relative to the file it is in.
	Roots []string
	// Replace holds text to compile instead of what is on disk, keyed by the
	// name of a file.
	Replace map[string][]byte
	// Packages holds packages to name declarations in, keyed by the name of a
	// document, instead of the one that its title and version give; see the
	// function Packages. An old
	// version of a document is compared under the names of the new one, since
	// its title and version are no part of what clients use. ir.File.Package
	// is still what the document itself says.
	Packages map[string]string
}

// Result is what Compile produced.
type Result struct {
	// Module is the API graph, or nil when the build failed.
	Module *ir.Module
	// Files names the files of Module that were asked for, sorted: the inputs,
	// and the files they refer to that are no documents of their own.
	Files []string
	// Sources holds every file read. Spans point into it.
	Sources *source.Set
}

// compiler is one run of Compile.
type compiler struct {
	opts Options
	set  *source.Set
	rep  *report

	docs   map[string]*doc // by absolute path; nil for one that cannot be read
	byName map[string]*doc
	order  []*doc // in the order loaded

	named map[*node]naming // schemas that have a name of their own
	views map[*node]*view
	types map[*node]typ
	busy  map[*node]bool // schemas whose type is being worked out
	kinds map[*node]kinds
	ends  map[*node]*node // what strip comes to, of every schema on the way
	told  map[*node]bool  // nodes whose unused keywords were reported
	queue []func()        // messages that are declared and not yet filled

	decls    []*decl         // the ones at the top level
	byNode   map[*node]*decl // the message or the enum that a schema is
	around   map[*node]*decl // the message around a list or a map
	services []*service

	attached map[*node]bool // objects whose "x-" keys a node of the graph has
	keepers  []keeper       // objects that left their "x-" keys to attach

	held      map[*node]string // what the graph may have no place for, by node
	heldOrder []*node
	claimed   map[*node]bool // what a field of the graph has after all
	sites     []*node        // schemas used where only one value fits, which no field describes
	placed    map[*node]bool // those whose format a field has: the items of a list
	loud      map[*node]bool // what is held and has a use with no place, though a field has it too
}

// Compile compiles the documents in opts. Diagnostics go to sink in an order
// that depends only on the input. The Result is never nil. The error is nil,
// ErrFailed when an error was reported, or the context's.
func Compile(ctx context.Context, opts Options, sink diag.Sink) (*Result, error) {
	if sink == nil {
		sink = diag.Discard
	}
	c := &compiler{
		opts: opts, set: source.NewSet(), rep: newReport(sink),
		docs: map[string]*doc{}, byName: map[string]*doc{},
		named: map[*node]naming{}, views: map[*node]*view{}, types: map[*node]typ{}, busy: map[*node]bool{},
		kinds: map[*node]kinds{}, ends: map[*node]*node{}, told: map[*node]bool{}, byNode: map[*node]*decl{}, around: map[*node]*decl{},
		attached: map[*node]bool{}, held: map[*node]string{}, claimed: map[*node]bool{}, placed: map[*node]bool{}, loud: map[*node]bool{},
	}
	res := &Result{Sources: c.set}
	asked := c.inputs()
	for _, d := range asked {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		c.document(d)
	}
	m := c.module()
	c.stray()
	c.unclaimed()
	if c.rep.Flush() {
		return res, ErrFailed
	}
	res.Module, res.Files = m, c.own()
	return res, ctx.Err()
}

// document lowers everything a document that was asked for declares.
func (c *compiler) document(d *doc) {
	c.unusedKeep(d.root, "a document", documentKeys)
	c.operations(d)
	parts := d.root.get("components")
	sections := []string{"parameters", "requestBodies", "responses"}
	if d.edition == "3.2" {
		c.unused(parts, "components", componentKeys32)
		sections = append(sections, "mediaTypes")
	} else {
		c.unused(parts, "components", componentKeys)
	}
	for _, m := range parts.get("schemas").members() {
		c.component(m)
	}
	for len(c.queue) > 0 {
		next := c.queue[0]
		c.queue = c.queue[1:]
		next()
	}
	for _, section := range sections {
		for _, m := range parts.get(section).members() {
			if !c.told[m.val] && m.val.get("$ref") == nil {
				c.rep.Drop(m.span, "a part of components that no operation uses")
			}
		}
	}
}
