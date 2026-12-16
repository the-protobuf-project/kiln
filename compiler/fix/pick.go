package fix

import (
	"sort"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// choice is a suggestion to apply and the diagnostic it is from.
type choice struct {
	from  diag.Diagnostic
	edits []diag.Edit
	// line is the line the diagnostic points at.
	line string
}

// key names a choice in a way that survives edits elsewhere in its file.
func (c choice) key() string {
	return c.from.Code + "\x00" + c.from.Span.File + "\x00" + c.line + "\x00" + c.from.Message
}

// pick returns the suggestions to apply in one round, in the order of the
// diagnostics. A suggestion is taken whole or not at all, and one that
// touches the same text as an earlier one waits for the next round.
func pick(s *State, unsafe bool, tried map[string]bool) []choice {
	var out []choice
	taken := map[string][]diag.Edit{}
	for _, d := range s.Diagnostics {
		edits := usable(s, d, unsafe)
		if len(edits) == 0 || clash(taken, edits) {
			continue
		}
		c := choice{from: d, edits: edits}
		if f := s.Sources.Get(d.Span.File); f != nil && d.Span.IsValid() {
			c.line = f.Line(d.Span.Start.Line)
		}
		if tried[c.key()] {
			continue
		}
		for _, e := range edits {
			taken[e.Span.File] = append(taken[e.Span.File], e)
		}
		out = append(out, c)
	}
	return out
}

// usable returns the edits of the first suggestion of d that may be applied.
func usable(s *State, d diag.Diagnostic, unsafe bool) []diag.Edit {
	for _, g := range d.Suggestions {
		ok := g.Applicability == diag.MachineApplicable || unsafe && g.Applicability == diag.MaybeIncorrect
		for _, e := range g.Edits {
			ok = ok && e.Span.IsValid() && s.Sources.Get(e.Span.File) != nil && s.Editable(e.Span.File)
		}
		if ok {
			return g.Edits
		}
	}
	return nil
}

// clash reports whether one of edits touches text that a taken one does. The
// very same edit may be shared: two fixes can need the same import.
func clash(taken map[string][]diag.Edit, edits []diag.Edit) bool {
	for _, e := range edits {
		for _, t := range taken[e.Span.File] {
			if t != e && touch(t.Span, e.Span) {
				return true
			}
		}
	}
	return false
}

// touch reports whether a and b share a byte, start at the same place, or
// one is an insertion inside the other.
func touch(a, b source.Span) bool {
	return a.Start.Offset == b.Start.Offset ||
		max(a.Start.Offset, b.Start.Offset) < min(a.End.Offset, b.End.Offset) ||
		inside(a, b) || inside(b, a)
}

// inside reports whether a is an insertion strictly inside b.
func inside(a, b source.Span) bool {
	return a.Start.Offset == a.End.Offset && b.Start.Offset < a.Start.Offset && a.Start.Offset < b.End.Offset
}

// apply returns the files of before with the edits of todo made to the text
// in set.
func apply(set *source.Set, before map[string][]byte, todo []choice) map[string][]byte {
	byFile := map[string]map[diag.Edit]bool{}
	for _, c := range todo {
		for _, e := range c.edits {
			if byFile[e.Span.File] == nil {
				byFile[e.Span.File] = map[diag.Edit]bool{}
			}
			byFile[e.Span.File][e] = true
		}
	}
	after := map[string][]byte{}
	for path, text := range before {
		after[path] = text
	}
	for path, unique := range byFile {
		var edits []diag.Edit
		for e := range unique {
			edits = append(edits, e)
		}
		sort.Slice(edits, func(i, j int) bool { return edits[i].Span.Start.Offset < edits[j].Span.Start.Offset })
		text := set.Get(path).Content
		var out []byte
		at := 0
		for _, e := range edits {
			out = append(append(out, text[at:e.Span.Start.Offset]...), e.NewText...)
			at = e.Span.End.Offset
		}
		after[path] = append(out, text[at:]...)
	}
	return after
}
