package fact

import (
	"sort"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Redundant returns the registered facts that an annotation sets to what
// would be derived without it, sorted by key and then by node.
func (t *Table) Redundant() []Info {
	var out []Info
	for _, id := range t.Keys() {
		s := t.keys[id]
		if s.annotate == nil || len(s.rules) == 0 {
			continue
		}
		for k := ir.KindFile; k <= ir.KindResource; k++ {
			if s.kind != ir.KindInvalid && s.kind != k {
				continue
			}
			for i := range t.m.Count(k) {
				r := ir.Ref{Kind: k, Index: uint32(i)}
				if _, _, ok := s.annotate(t.m, r); !ok {
					continue
				}
				if info, _ := t.Explain(id, r); info.Source == Annotation && info.Redundant {
					out = append(out, info)
				}
			}
		}
	}
	return out
}

// Override is what a line of configuration sets.
type Override struct {
	ID   string
	Span source.Span
	// Idle is true when every node the line sets the fact of would have the
	// same answer, from an annotation or a rule, without it.
	Idle bool
}

// Overrides returns what configuration sets, one entry for each key and
// span, in the order of the spans.
func (t *Table) Overrides() []Override {
	type line struct {
		id   string
		span source.Span
	}
	idle := map[line]bool{}
	without := map[string]*Table{}
	for e, o := range t.overlays {
		if without[e.id] == nil {
			without[e.id] = t.without(e.id)
		}
		l := line{e.id, o.span}
		same := without[e.id].answers(e, o.value)
		if before, seen := idle[l]; seen {
			same = same && before
		}
		idle[l] = same
	}
	var out []Override
	for l, same := range idle {
		out = append(out, Override{ID: l.id, Span: l.span, Idle: same})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Span.Start != b.Span.Start {
			return a.Span.Start.Before(b.Span.Start)
		}
		return a.ID < b.ID
	})
	return out
}

// without returns a table over the same module with every overlay except
// those of key id. It reports nothing.
func (t *Table) without(id string) *Table {
	out := NewTable(t.m, diag.Discard, t.edition)
	out.keys = t.keys
	for e, o := range t.overlays {
		if e.id != id {
			out.overlays[e] = o
		}
	}
	return out
}

// answers reports whether an annotation or a rule gives e the value v. A
// default does not count: setting a fact to it says that somebody looked.
func (t *Table) answers(e entry, v any) bool {
	s := t.keys[e.id]
	if s == nil || !s.holds(v) {
		return false
	}
	res := t.resolve(s, e.ref)
	return (res.source == Annotation || res.source == Derived) && s.equal(res.value, v)
}
