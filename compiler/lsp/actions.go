package lsp

import (
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// quickFix is the kind of every action the server offers.
const quickFix = "quickfix"

// actions answers textDocument/codeAction: one action for each suggestion of
// each problem in the range. The ones that kiln --fix applies are preferred.
func actions(v *view, p documentParams) any {
	out := []Action{}
	if len(p.Context.Only) > 0 && !slices.ContainsFunc(p.Context.Only, func(k string) bool {
		return k == quickFix || strings.HasPrefix(quickFix, k+".")
	}) {
		return out
	}
	c := v.s.converter(v.latest) // its problems are those of the newest texts
	f := c.file(v.name)
	if f == nil || !current(f.Content, v.path(), v.docs) {
		return out
	}
	lines := c.of(f)
	from, to := lines.offset(p.Range.Start), lines.offset(p.Range.End)
	for _, d := range v.latest.found {
		if d.Span.File != v.name || d.Span.End.Offset < from || d.Span.Start.Offset > to {
			continue
		}
		for _, s := range d.Suggestions {
			if a, ok := v.action(c, d, s); ok {
				out = append(out, a)
			}
		}
	}
	return out
}

// path returns where the document is.
func (v *view) path() string { return v.m.Sources.Get(v.name).Disk }

// action returns the action that makes the edits of s, a suggestion of d.
// ok is false when an edit is in a file the client cannot open.
func (v *view) action(c *converter, d diag.Diagnostic, s diag.Suggestion) (Action, bool) {
	a := Action{Title: s.Message, Kind: quickFix, Diagnostics: []Diagnostic{c.diagnostic(d)}}
	a.Preferred = s.Applicability == diag.MachineApplicable
	if a.Title == "" {
		a.Title = "fix: " + d.Message
	}
	if s.Applicability == diag.HasPlaceholders {
		a.Title += " (then fill in the placeholders)"
	}
	byURI := map[string]*DocumentEdit{}
	var order []string
	for _, e := range s.Edits {
		at, ok := c.location(e.Span)
		if !ok {
			return Action{}, false
		}
		if byURI[at.URI] == nil {
			doc := &DocumentEdit{}
			doc.TextDocument.URI = at.URI
			if path, ok := c.disk(e.Span.File); ok && v.docs[path] != nil {
				doc.TextDocument.Version = v.docs[path].version
			}
			byURI[at.URI] = doc
			order = append(order, at.URI)
		}
		byURI[at.URI].Edits = append(byURI[at.URI].Edits, TextEdit{Range: at.Range, NewText: e.NewText})
	}
	for _, uri := range order {
		if v.s.versions {
			a.Edit.DocumentChanges = append(a.Edit.DocumentChanges, *byURI[uri])
			continue
		}
		if a.Edit.Changes == nil {
			a.Edit.Changes = map[string][]TextEdit{}
		}
		a.Edit.Changes[uri] = byURI[uri].Edits
	}
	return a, len(order) > 0
}
