package compat

import (
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// CodeUnknownBreak is reported when an entry names no breaking change.
const CodeUnknownBreak = "kiln::against::unknown-break"

// prefix starts the code of every breaking change. An entry may leave it out.
const prefix = "kiln::breaking::"

// codes lists the codes of breaking changes.
var codes = []string{
	CodeRemoved, CodeRenamed, CodeRenumbered, CodeFieldType, CodeFieldJSON, CodeFieldOneof, CodeFieldBehavior,
	CodeFieldRequired, CodeFieldDefault, CodeEnumClosed, CodeLocal, CodeMethodType, CodeMethodHTTP,
	CodeMethodSignature, CodeResourcePattern, CodeValueJSON,
}

// Accept is an entry that says a breaking change is meant.
//
// It covers every break with its code and its node, since to a client they
// are one: a method that takes and returns something else is one method to
// rewrite. Each of them is still reported, with the reason.
type Accept struct {
	// Break is the code, with or without "kiln::breaking::".
	Break     string
	BreakSpan source.Span
	// Node is the full name of what is broken, as in Break.Node.
	Node     string
	NodeSpan source.Span
	// Reason says why the break is meant.
	Reason string
}

// key is what an entry and the breaks it covers have in common.
type key struct{ code, node string }

// key returns the key of a.
func (a Accept) key() key { return key{prefix + strings.TrimPrefix(a.Break, prefix), a.Node} }

// Check reports the entries that name no breaking change to out.
func Check(accept []Accept, out diag.Sink) {
	for _, a := range accept {
		if slices.Contains(codes, a.key().code) {
			continue
		}
		var names []string
		for _, code := range codes {
			names = append(names, Short(code))
		}
		out.Report(diag.New(CodeUnknownBreak, diag.Error, a.BreakSpan, "no breaking change is called %q", a.Break).
			WithHelp("it may be: %s", strings.Join(names, ", ")))
	}
}

// Short returns the code of a breaking change without what all of them start
// with.
func Short(code string) string { return strings.TrimPrefix(code, prefix) }

// settle turns the breaks that an entry covers into notes and returns the
// entries that cover none. in holds the files that were compared.
func (c *comparison) settle(accept []Accept, in files) []Unused {
	first := map[key]int{}
	for i, a := range accept {
		if _, ok := first[a.key()]; !ok {
			first[a.key()] = i
		}
	}
	used := make([]bool, len(accept))
	for i := range c.breaks {
		b := &c.breaks[i]
		at, ok := first[key{b.Code, b.Node}]
		if !ok {
			continue
		}
		used[at], b.Accepted = true, true
		b.Severity = diag.Note
		// The reason is in the message, since SARIF has no place for notes.
		b.Message += ". Accepted: " + strings.Join(strings.Fields(accept[at].Reason), " ")
		b.Diagnostic = b.WithNote("the entry that accepts it is at %s", accept[at].NodeSpan)
	}
	var out []Unused
	for i, a := range accept {
		if used[i] {
			continue
		}
		u := c.unused(a, in)
		if at := first[a.key()]; at != i {
			u = repeated(a, accept[at])
		}
		u.Entry = i
		out = append(out, u)
	}
	return out
}
