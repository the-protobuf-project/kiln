// Package apilinter runs the rules of Google's API linter inside kiln.
//
// The rules run unmodified, on the descriptors kiln has already linked, so
// updating the module github.com/googleapis/api-linter is all it takes to
// follow Google. What this package adds is kiln's: each rule becomes a
// lint.Rule with a level, a problem points at a name instead of a whole
// declaration, and a problem that can be fixed carries the fix. See fixes
// in fix.go.
//
// A problem that no change to the API could fix is dropped: see outOfScope.
// One rule compares an option that edition 2024 removed: see javaFiles.
//
// The linter lets a comment such as "api-linter: core::0131=disabled" switch
// a rule off. kiln does not: a rule is followed or the API is changed. The
// one exception is Exempt.
package apilinter

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	upstream "github.com/googleapis/api-linter/v2/lint"
	"github.com/googleapis/api-linter/v2/rules"
	"google.golang.org/protobuf/reflect/protoreflect"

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
		rule = emptySegments(javaFiles(rule))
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

// check runs one rule on every file of p. A file that did not change since an
// earlier run is not checked again: its problems are those of then.
func check(p *lint.Pass, name upstream.RuleName, rule upstream.ProtoRule) {
	code := string(name)
	found := make([][]diag.Diagnostic, len(p.Files))
	var todo []int
	for i := range p.Files {
		var known bool
		if found[i], known = p.Known(code, i); !known {
			todo = append(todo, i)
		}
	}
	answers := make([]answer, len(todo))
	each(len(todo), func(j int) { answers[j] = ask(name, rule, p.Files[todo[j]]) })
	var c *context
	for j, a := range answers {
		if len(a.problems) > 0 && c == nil {
			c = newContext(p)
		}
		i := todo[j]
		found[i] = a.convert(c, p.Files[i], name)
		p.Keep(code, i, found[i])
	}
	for _, ds := range found {
		for _, d := range ds {
			p.Report(d)
		}
	}
}

// answer is what a rule says about one file.
type answer struct {
	problems []upstream.Problem
	// obeyed holds the identity of the problems that the linter reports also
	// when a comment may switch the rule off.
	obeyed []string
	errs   []error
}

// ask runs one rule on one file.
func ask(name upstream.RuleName, rule upstream.ProtoRule, fd protoreflect.FileDescriptor) answer {
	var a answer
	run := func(obeyComments bool) []upstream.Problem {
		linter := upstream.New(upstream.RuleRegistry{name: rule},
			upstream.Configs{{EnabledRules: []string{"all"}}}, upstream.IgnoreCommentDisables(!obeyComments))
		answers, err := linter.LintProtos(fd)
		if err != nil {
			a.errs = append(a.errs, err)
		}
		if len(answers) == 0 {
			return nil
		}
		return answers[0].Problems
	}
	a.problems = slices.DeleteFunc(run(name == Exempt), outOfScope)
	if len(a.problems) > 0 && name != Exempt {
		for _, q := range run(true) {
			a.obeyed = append(a.obeyed, identity(q))
		}
	}
	return a
}

// convert returns the diagnostics of a, about the file fd.
func (a answer) convert(c *context, fd protoreflect.FileDescriptor, name upstream.RuleName) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, err := range a.errs {
		out = append(out, diag.New(CodeRule, diag.Warning, source.Span{File: fd.Path()}, "rule %s did not finish: %v", name, err))
	}
	for _, q := range a.problems {
		d := c.convert(q)
		if name != Exempt && !slices.Contains(a.obeyed, identity(q)) {
			d = d.WithNote("the comment that disables this rule has no effect: kiln follows every AIP rule")
		}
		out = append(out, d)
	}
	return out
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
