// Package overlay sets facts from configuration, so a proto that cannot or
// should not be edited can still be told what it means.
//
// A rule names a selector, a fact key and a value. Apply finds the nodes the
// selector matches and overrides the fact on each. Rules apply in order and
// the later rule wins; when two rules set the same fact of the same node,
// CodeShadowed is reported as a note naming both lines, so the winner is
// never a surprise.
//
// A selector is one of:
//
//   - a resource type, such as "library.acme.com/Book", which selects the
//     resource, or its message when the fact is about messages;
//   - a glob over full names, such as "acme.library.v1.LibraryService.Get*",
//     where * stands for any run of characters inside one name element and
//     ** for any number of elements;
//   - for a fact about files, a glob over the file's path.
package overlay

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Diagnostic codes this package reports.
const (
	// CodeUnknownFact is reported when a rule sets a fact no key defines.
	CodeUnknownFact = "kiln::overlay::unknown-fact"
	// CodeNoMatch is a warning: the selector matches no node the fact
	// applies to, so the rule does nothing.
	CodeNoMatch = "kiln::overlay::no-match"
	// CodeBadValue is reported when the value does not fit the fact's type.
	CodeBadValue = "kiln::overlay::bad-value"
	// CodeShadowed is a note: a later rule replaces what an earlier one set.
	CodeShadowed = "kiln::overlay-shadowed"
)

// Rule sets one fact on the nodes a selector matches.
type Rule struct {
	// Match is the selector and MatchSpan where it was written.
	Match     string
	MatchSpan source.Span
	// Key is the fact to set.
	Key string
	// Value is the value as configuration gave it: a bool, a number or a
	// string. Span is where it was written.
	Value any
	Span  source.Span
}

// Apply overrides facts in t as rules say, in order, and reports problems
// to out. The keys the rules name must be registered in t. Call it before
// asking t for facts.
func Apply(t *fact.Table, rules []Rule, out diag.Sink) {
	for _, rule := range rules {
		kind, ok := t.Kind(rule.Key)
		if !ok {
			d := diag.New(CodeUnknownFact, diag.Error, rule.Span, "no fact is called %q", rule.Key)
			if near := sameOwner(t.Keys(), rule.Key); len(near) > 0 {
				d = d.WithHelp("the facts of that owner are: %s", strings.Join(near, ", "))
			}
			out.Report(d)
			continue
		}
		refs := Select(t.Module(), rule.Match, kind)
		if len(refs) == 0 {
			what := "node"
			if kind != 0 {
				what = kind.String()
			}
			out.Report(diag.New(CodeNoMatch, diag.Warning, rule.MatchSpan, "%q matches no %s, so this rule sets nothing", rule.Match, what))
			continue
		}
		value, err := t.Decode(rule.Key, rule.Value)
		if err != nil {
			out.Report(diag.New(CodeBadValue, diag.Error, rule.Span, "%v", err))
			continue
		}
		for _, r := range refs {
			prev, shadowed := t.Override(rule.Key, r, value, rule.Span)
			if shadowed && prev != rule.Span {
				out.Report(diag.New(CodeShadowed, diag.Note, rule.Span, "this replaces the %s set for %s at %s", rule.Key, t.Module().Node(r).Name, prev).
					WithLabel(prev, "the earlier value"))
			}
		}
	}
}

// sameOwner returns the keys that share key's owner, the part before the
// first dot.
func sameOwner(keys []string, key string) []string {
	owner, _, _ := strings.Cut(key, ".")
	var out []string
	for _, k := range keys {
		if strings.HasPrefix(k, owner+".") {
			out = append(out, k)
		}
	}
	return out
}
