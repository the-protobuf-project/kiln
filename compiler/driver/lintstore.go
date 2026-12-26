package driver

import (
	"sync"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/lint"
	"github.com/the-protobuf-project/kiln/compiler/lint/apilinter"
	lintstore "github.com/the-protobuf-project/kiln/compiler/lint/store"
)

// LintStored is Lint with a store of results on disk. opts are the options
// that Load had. When st holds the result of the same files, kiln and
// levels, the diagnostics it kept are reported to out as the rules reported
// them, and no rule runs. Otherwise the rules run, and a result without a
// failed rule is kept. Every rule's problems are reported either way: the
// store skips work, not rules. Settings are checked on every call. A nil st
// is Lint.
func LintStored(res *Result, opts Options, deny []string, out diag.Sink, st *lintstore.Store) error {
	return lintStored(LintRules(), res, opts, deny, out, st)
}

// lintStored is LintStored for the rules given.
func lintStored(rules []lint.Rule, res *Result, opts Options, deny []string, out diag.Sink, st *lintstore.Store) error {
	var set []lint.Setting
	for _, l := range res.Config.Lint {
		set = append(set, lint.Setting{Rule: l.Rule, Level: l.Level, Reason: l.Reason, Span: l.Span})
	}
	for _, name := range deny {
		set = append(set, lint.Setting{Rule: name, Level: lint.Deny.String()})
	}
	levels, ok := lint.Configure(rules, set, out)
	if !ok {
		return ErrFailed
	}
	key, keyed := lintstore.Key{}, false
	if st != nil {
		key, keyed = lintKey(rules, res, opts, levels)
	}
	var rec *recorder
	if keyed {
		if found, hit := st.Get(key); hit {
			for _, d := range found {
				out.Report(d)
			}
			return nil
		}
		rec = &recorder{out: out}
		out = rec
	}
	lint.Run(rules, levels, lint.Pass{
		Files: res.Descriptors, Module: res.Module, Facts: res.Facts, Roots: lintedRoots(res), Memo: res.cache.memo(),
	}, out)
	// Only a run that returned is whole: a panic in a rule or in the sink leaves
	// a partial list, which is never kept.
	if rec != nil && !rec.failed {
		st.Put(key, rec.list)
	}
	return nil
}

// lintedRoots returns the roots that lint looks at: those with text, read
// from disk or given. A built-in file asked for by its import path, such as
// google/protobuf/timestamp.proto, has none, and is not the user's to lint.
func lintedRoots(res *Result) []ir.FileID {
	out := make([]ir.FileID, 0, len(res.Roots))
	for _, r := range res.Roots {
		if res.Sources == nil || res.Sources.Get(res.Module.Files[r].Name) != nil {
			out = append(out, r)
		}
	}
	return out
}

// recorder passes diagnostics on and keeps them, in the order they came.
// failed is set when a rule failed, which a stored result may not have.
type recorder struct {
	out    diag.Sink
	mu     sync.Mutex
	list   []diag.Diagnostic
	failed bool
}

// Report keeps d and passes it on.
func (r *recorder) Report(d diag.Diagnostic) {
	r.mu.Lock()
	r.list = append(r.list, d)
	r.failed = r.failed || d.Code == apilinter.CodeRule
	r.mu.Unlock()
	r.out.Report(d)
}
