// Package lint runs rules over a compiled API and reports what they find.
//
// A Rule checks one thing and has a stable code. The rules come from two
// places: package apilinter wraps Google's API linter, whose rules run
// unmodified, and package rules holds kiln's own. Every rule has a Level.
// kiln.yaml may raise it; only a rule that says so may be lowered, because
// the rules are there to be followed at the source.
package lint

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Level says what happens when a rule finds a problem.
type Level uint8

const (
	// Allow means the rule does not run.
	Allow Level = iota
	// Warn means the problem is reported and the build goes on.
	Warn
	// Deny means the problem is an error and fails the build.
	Deny
)

// levels lists the names of the levels, by Level.
var levels = [...]string{"allow", "warn", "deny"}

// String returns "allow", "warn" or "deny".
func (l Level) String() string { return levels[min(int(l), len(levels)-1)] }

// Rule is one check.
type Rule struct {
	// Code is stable and namespaced, such as "core::0131::http-method".
	Code string
	// About says in one line what the rule wants.
	About string
	// URL is where the rule is documented, or "".
	URL string
	// Default is the level of the rule when nothing sets another.
	Default Level
	// Lowerable says the level may be set to Allow.
	Lowerable bool
	// Check looks at the API and reports each problem to p. The severity
	// of what it reports is set from the level.
	Check func(p *Pass)
}

// Pass is what a rule looks at.
type Pass struct {
	// Files is level 0: the files that were asked for.
	Files []protoreflect.FileDescriptor
	// Module is level 1, which also holds the files they import.
	Module *ir.Module
	// Facts answers facts about Module.
	Facts *fact.Table
	// Roots lists the files of Module that were asked for. A rule reports
	// problems in these only.
	Roots []ir.FileID
	// Memo keeps what rules found in files that did not change since an
	// earlier Run. It may be nil; see Known and Keep.
	Memo *Memo

	known  []found // by the index in Files, when there is a Memo
	report func(diag.Diagnostic)
}

// Report hands in one problem.
func (p *Pass) Report(d diag.Diagnostic) { p.report(d) }

// Run checks p with every rule whose level is not Allow and reports the
// problems to out.
func Run(rules []Rule, at *Levels, p Pass, out diag.Sink) {
	if p.Memo != nil {
		p.known = p.Memo.begin(p.Files, p.Module.Sources)
		defer p.Memo.end()
	}
	for _, r := range rules {
		level := at.Of(r)
		if level == Allow {
			continue
		}
		pass := p
		pass.report = func(d diag.Diagnostic) {
			d.Severity = diag.Warning
			if level == Deny {
				d.Severity = diag.Error
			}
			if d.URL == "" {
				d.URL = r.URL
			}
			out.Report(d)
		}
		r.Check(&pass)
	}
}
