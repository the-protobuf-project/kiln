package driver

import (
	"github.com/the-protobuf-project/kiln/compiler/config"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// withBuiltins returns opts with BuiltinComments set: as given, or else as the
// configuration says. The configuration is read once more here because the
// front end needs the answer before Load reads it for good; a configuration
// that cannot be read says no, and Load reports why.
func withBuiltins(opts Options) Options {
	if opts.BuiltinComments != nil {
		return opts
	}
	var on bool
	if cfg, ok := config.Load(opts.Config, opts.Replace, source.NewSet(), diag.Discard); ok {
		on = cfg.Builtins.Comments
	}
	opts.BuiltinComments = &on
	return opts
}

// builtinComments reports whether built-in files carry their comments in a
// build with opts.
func builtinComments(opts Options) bool {
	return opts.BuiltinComments != nil && *opts.BuiltinComments
}
