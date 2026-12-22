// Package driver runs the compiler's stages in order: the front end for the
// language of the inputs, which gives level 1, then a fact table with the standard keys registered and
// the overlay rules of kiln.yaml applied, then the lint rules and the
// comparison with an earlier version. It is the one place that knows the
// whole pipeline; the command line, and later the language server, call it
// rather than the stages.
package driver

import (
	"context"
	"errors"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/aip"
	"github.com/the-protobuf-project/kiln/compiler/compat"
	"github.com/the-protobuf-project/kiln/compiler/config"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/overlay"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// ErrFailed is returned by Load when an error diagnostic was reported. The
// diagnostics say what went wrong.
var ErrFailed = errors.New("kiln: the build failed")

// Options says what to load.
type Options struct {
	// Inputs are .proto files, or directories searched for them; or else
	// OpenAPI documents, or the files of a GraphQL schema. See frontEnds.
	Inputs []string
	// ImportPaths are the directories imports are resolved against. When
	// empty, the directories of the inputs are used.
	ImportPaths []string
	// Config is the path of the configuration file. Empty means kiln.yaml
	// in the working directory, if there is one.
	Config string
	// Edition selects the derivation rules. Zero means the configuration's
	// edition, or the newest when that has none.
	Edition int
	// BuiltinComments says whether the files built into kiln carry the
	// comments of their .proto text. Nil means what the configuration says,
	// which is no unless it has builtins: comments: true.
	BuiltinComments *bool
	// Replace holds text to use instead of what is on disk, keyed by the
	// path of a proto relative to an import root, or of the configuration.
	// A key can also be an absolute path, and that file need not be on disk.
	Replace map[string][]byte
	// Cache makes loading again after a small change quick. It may be nil.
	Cache *Cache
}

// Result is what Load produced.
type Result struct {
	// Descriptors is level 0: the linked descriptors of the files that were
	// asked for, sorted by path, or nil when the build failed or the input is
	// no proto. Only the level 1 builder, Google's lint rules and protoc
	// plugins read it; everything else reads Module and Facts.
	Descriptors []protoreflect.FileDescriptor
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
	// Config is what the configuration file says, or nil when it could not
	// be read.
	Config *config.File

	cache *Cache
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
	front, ok := choose(opts.Inputs, sink)
	if !ok {
		return &Result{Sources: source.NewSet(), cache: opts.Cache}, ErrFailed
	}
	opts = withBuiltins(opts)
	compiled, err := front.compile(ctx, opts, nil, sink)
	res := &Result{Sources: compiled.sources, cache: opts.Cache}
	cfg, ok := config.Load(opts.Config, opts.Replace, res.Sources, sink)
	if !ok {
		return res, ErrFailed
	}
	res.Config = cfg
	compat.Check(accepted(cfg), sink)
	if err != nil {
		return res, err
	}
	m := compiled.module
	res.Module = m
	edition := cfg.Edition
	if opts.Edition != 0 {
		edition = opts.Edition
	}
	res.Facts = fact.NewTable(m, out, edition)
	aip.Register(res.Facts)
	overlay.Apply(res.Facts, overlayRules(cfg), sink)
	if failed {
		return &Result{Sources: res.Sources}, ErrFailed
	}
	res.Descriptors, res.Roots = compiled.descriptors, compiled.rootIDs()
	return res, nil
}

// rootIDs returns the files that were asked for, as the module numbers them.
func (c *compiled) rootIDs() []ir.FileID {
	var out []ir.FileID
	for _, path := range c.roots {
		if r, ok := c.module.FileByPath(path); ok {
			out = append(out, ir.FileID(r.Index))
		}
	}
	return out
}

// FactKeys returns the ids of the standard fact keys, sorted.
func FactKeys() []string {
	t := fact.NewTable(&ir.Module{}, nil, 0)
	aip.Register(t)
	return t.Keys()
}

// overlayRules flattens the overlay section of cfg into one rule per fact.
func overlayRules(cfg *config.File) []overlay.Rule {
	var out []overlay.Rule
	for _, r := range cfg.Overlay {
		for _, s := range r.Set {
			out = append(out, overlay.Rule{Match: r.Match, MatchSpan: r.MatchSpan, Key: s.Key, Value: s.Value, Span: s.Span})
		}
	}
	return out
}
