package driver

import (
	"context"
	"sort"
	"sync"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fix"
	"github.com/the-protobuf-project/kiln/compiler/lint"
	"github.com/the-protobuf-project/kiln/compiler/lint/apilinter"
	native "github.com/the-protobuf-project/kiln/compiler/lint/rules"
)

// LintRules returns every lint rule, sorted by code.
var LintRules = sync.OnceValue(func() []lint.Rule {
	all := append(apilinter.Rules(), native.Rules()...)
	sort.Slice(all, func(i, j int) bool { return all[i].Code < all[j].Code })
	return all
})

// Lint runs the lint rules on what Load produced and reports to out. Levels
// come from the configuration and then from deny, the names of rules whose
// problems are errors. The error is nil or ErrFailed, for a setting that
// cannot be used; problems that a rule finds are only reported.
func Lint(res *Result, deny []string, out diag.Sink) error {
	var set []lint.Setting
	for _, l := range res.Config.Lint {
		set = append(set, lint.Setting{Rule: l.Rule, Level: l.Level, Reason: l.Reason, Span: l.Span})
	}
	for _, name := range deny {
		set = append(set, lint.Setting{Rule: name, Level: lint.Deny.String()})
	}
	levels, ok := lint.Configure(LintRules(), set, out)
	if !ok {
		return ErrFailed
	}
	lint.Run(LintRules(), levels, lint.Pass{
		Files: res.Descriptors, Module: res.Module, Facts: res.Facts, Roots: res.Roots, Memo: res.cache.memo(),
	}, out)
	return nil
}

// Fix applies the suggestions of everything Load and Lint report for opts,
// in memory; see package fix. With rev, a version as Against takes it, it also
// deletes the entries of the configuration that accept none of the breaks
// since. The breaks themselves have no fix, and Fix does not look at them.
// The caller writes the result.
func Fix(ctx context.Context, opts Options, deny []string, rev string, unsafe bool) (*fix.Result, error) {
	unused := unusedFinder(ctx, opts, rev)
	return fix.Run(func(replace map[string][]byte) (*fix.State, error) {
		var found diag.Collector
		opts.Replace = replace
		res, err := Load(ctx, opts, &found)
		if err != nil {
			return nil, err
		}
		if err := Lint(res, deny, &found); err != nil {
			return nil, err
		}
		unused(res, &found)
		mine := map[string]bool{res.Config.Path: true}
		for _, r := range res.Roots {
			mine[res.Module.Files[r].Name] = true
		}
		return &fix.State{
			Diagnostics: found.All(), Sources: res.Sources,
			Editable: func(path string) bool { return mine[path] },
		}, nil
	}, unsafe)
}
