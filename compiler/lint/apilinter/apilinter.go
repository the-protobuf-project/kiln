// Package apilinter runs the rules of Google's API linter inside kiln.
//
// The rules run unmodified, on the descriptors kiln has already linked, so
// updating the module github.com/googleapis/api-linter is all it takes to
// follow Google. What this package adds is kiln's: each rule becomes a
// lint.Rule with a level, a problem points at a name instead of a whole
// declaration, and a problem that can be fixed carries the fix. See fixes
// in fix.go.
//
// The linter lets a comment such as "api-linter: core::0131=disabled" switch
// a rule off. kiln does not: a rule is followed or the API is changed. The
// one exception is Exempt.
package apilinter

import (
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"github.com/googleapis/api-linter/v2/rules"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/lint"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Exempt is the one rule that may be allowed, in kiln.yaml or by a comment:
// it forbids using a message of another package, which an API built on a
// schema that somebody else owns cannot avoid.
const Exempt = "core::0215::foreign-type-reference"

// CodeRule is reported when a rule fails instead of giving an answer.
const CodeRule = "kiln::lint::rule-failed"

// Rules returns every rule of the API linter.
func Rules() []lint.Rule {
	registry := upstream.NewRuleRegistry()
	if err := rules.Add(registry); err != nil {
		panic(err) // two upstream rules share a name; every test would fail
	}
	var out []lint.Rule
	for name, rule := range registry {
		code := string(name)
		r := lint.Rule{
			Code: code, About: about(code), Default: lint.Warn, Lowerable: code == Exempt,
			URL:   upstream.Problem{RuleID: name}.GetRuleURI(),
			Check: func(p *lint.Pass) { check(p, name, rule) },
		}
		if strings.HasPrefix(code, "cloud::") {
			r.Default = lint.Allow // off upstream too: for Google Cloud's own APIs
		}
		out = append(out, r)
	}
	return out
}

// about describes a rule from its code, "core::0131::http-method", which is
// all that the linter says about a rule besides its page.
func about(code string) string {
	parts := strings.Split(code, "::")
	if len(parts) < 3 {
		return code
	}
	return "AIP-" + strings.TrimLeft(parts[1], "0") + ": " + strings.ReplaceAll(parts[len(parts)-1], "-", " ")
}

// check runs one rule on every file of p.
func check(p *lint.Pass, name upstream.RuleName, rule upstream.ProtoRule) {
	run := func(obeyComments bool) []upstream.Problem {
		linter := upstream.New(upstream.RuleRegistry{name: rule},
			upstream.Configs{{EnabledRules: []string{"all"}}}, upstream.IgnoreCommentDisables(!obeyComments))
		perFile := make([]upstream.Response, len(p.Files))
		errs := make([]error, len(p.Files))
		each(len(p.Files), func(i int) {
			answers, err := linter.LintProtos(p.Files[i])
			if len(answers) > 0 {
				perFile[i] = answers[0]
			}
			errs[i] = err
		})
		var found []upstream.Problem
		for i, fd := range p.Files {
			if errs[i] != nil {
				p.Report(diag.New(CodeRule, diag.Warning, source.Span{File: fd.Path()}, "rule %s did not finish: %v", name, errs[i]))
			}
			found = append(found, perFile[i].Problems...)
		}
		return found
	}
	found := run(name == Exempt)
	if len(found) == 0 {
		return
	}
	obeyed := map[string]bool{}
	if name != Exempt {
		for _, q := range run(true) {
			obeyed[identity(q)] = true
		}
	}
	c := newContext(p)
	for _, q := range found {
		d := c.convert(q)
		if name != Exempt && !obeyed[identity(q)] {
			d = d.WithNote("the comment that disables this rule has no effect: kiln follows every AIP rule")
		}
		p.Report(d)
	}
}

// each calls do with every number below n, on all processors, and returns when
// all calls have. The rules only read descriptors, so files do not depend on
// one another.
func each(n int, do func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(n, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				do(i)
			}
		})
	}
	wg.Wait()
}

// identity names a problem, to find the same one in another run.
func identity(q upstream.Problem) string {
	return q.Descriptor.ParentFile().Path() + "\x00" + string(q.Descriptor.FullName()) + "\x00" + q.Message
}
