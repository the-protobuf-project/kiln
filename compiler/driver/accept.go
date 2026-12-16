package driver

import (
	"cmp"
	"context"
	"sync"

	"github.com/the-protobuf-project/kiln/compiler/compat"
	"github.com/the-protobuf-project/kiln/compiler/config"
	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// accepted returns the breaking changes that cfg accepts.
func accepted(cfg *config.File) []compat.Accept {
	var out []compat.Accept
	for _, a := range cfg.Accept {
		out = append(out, compat.Accept(a))
	}
	return out
}

// reportBreaks reports breaks to out. The first one that is not accepted, in
// the order they are printed, says how to accept one in the file config; on
// each of many that would bury the breaks. Its reason is blank, which kiln
// refuses, so that nobody can paste the entry without giving one.
func reportBreaks(breaks []compat.Break, config string, out diag.Sink) {
	var found diag.Collector
	for _, b := range breaks {
		if !b.Accepted {
			b.Diagnostic = b.WithHelp("if a break is meant, accept it under against: accept: in %[3]s; for this one, add {break: %[1]s, node: %[2]s, reason: \"\"} and write the reason",
				compat.Short(b.Code), b.Node, cmp.Or(config, "kiln.yaml"))
		}
		found.Report(b.Diagnostic)
	}
	all := found.All()
	// A warning has the help only when there is no error that needs it.
	least := diag.Warning
	if found.HasErrors() {
		least = diag.Error
	}
	said := false
	for _, d := range all {
		if said || d.Severity < least {
			d.Help = ""
		} else {
			said = true
		}
		out.Report(d)
	}
}

// reportUnused reports the entries of the configuration of res that accept
// nothing to out, with the edit that deletes each where that is known to be
// right.
func reportUnused(unused []compat.Unused, res *Result, out diag.Sink) {
	if len(unused) == 0 {
		return
	}
	remove := config.AcceptDeleter(res.Sources.Get(res.Config.Path))
	for _, u := range unused {
		d := u.Diagnostic
		if u.Delete != diag.Unspecified {
			s, ok := remove(u.Entry)
			if ok {
				s.Applicability = max(s.Applicability, u.Delete)
				d = d.WithSuggestion(s)
			} else {
				d = d.WithHelp("delete the entry")
			}
		}
		out.Report(d)
	}
}

// unusedFinder returns a function that reports the entries that accept
// nothing when res is compared with the version rev. Fix asks again after
// each round, and the old version is compiled only once, and only when there
// is an entry. A version that cannot be used reports nothing: the compile
// that follows a fix says what is wrong with it.
func unusedFinder(ctx context.Context, opts Options, rev string) func(res *Result, out diag.Sink) {
	load := sync.OnceValue(func() *oldVersion {
		old, err := loadOld(ctx, opts, rev)
		if err != nil || old.module == nil {
			return nil
		}
		return old
	})
	return func(res *Result, out diag.Sink) {
		if rev == "" || len(res.Config.Accept) == 0 {
			return
		}
		if old := load(); old != nil {
			_, unused := compat.Compare(old.module, res.Module, old.roots, old.name, accepted(res.Config))
			reportUnused(unused, res, out)
		}
	}
}
