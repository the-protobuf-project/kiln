package aip

import (
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/aip/pattern"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Parent is the resource that owns a resource (AIP-122), as the Ref of an
// ir.Resource. It is found from the name patterns: the parent of
// "shelves/{shelf}/books/{book}" is the resource with a pattern that
// matches "shelves/{shelf}", whatever its variable is called. Of two
// resources with such a pattern, the one that calls the variable "shelf"
// too is the parent.
//
// A resource with several patterns can have several parents, and this is
// the first of them only: the first of Parents. It is the zero Ref for a
// top-level resource, and for one whose parent is not in the module.
var Parent = &fact.Key[ir.Ref]{
	ID: "aip.parent", Kind: ir.KindResource,
	Rules: rule("aip/parent-from-pattern", func(q *fact.Query, r ir.Ref) (ir.Ref, bool) {
		owners, ok := owners(q.Module(), r)
		if !ok || len(owners) == 0 {
			return ir.Ref{}, ok
		}
		return owners[0], true
	}),
}

// Parents is every resource that owns a resource (AIP-122): the parent of
// each of its patterns, in the order the patterns are written, each once.
// A document under "projects/{project}/documents/{document}" and under
// "folders/{folder}/documents/{document}" has the two. It is empty for a
// top-level resource. A pattern whose parent is not in the module adds
// nothing. When several resources have the pattern looked for, the one whose
// package is nearest is used; see ir.Module.Nearest.
var Parents = &fact.Key[[]ir.Ref]{
	ID: "aip.parents", Kind: ir.KindResource, Default: []ir.Ref{},
	Rules: rule("aip/parents-from-patterns", func(q *fact.Query, r ir.Ref) ([]ir.Ref, bool) {
		return owners(q.Module(), r)
	}),
}

// owners returns the parent of each pattern of the resource at r that has
// one in m, in the order of the patterns and each once. It returns false
// when r is not a resource of m.
func owners(m *ir.Module, r ir.Ref) ([]ir.Ref, bool) {
	if r.Kind != ir.KindResource || !m.Has(r) {
		return nil, false
	}
	out := []ir.Ref{}
	for _, text := range m.Resources[r.Index].Patterns {
		p, err := pattern.Parse(text)
		if err != nil {
			continue
		}
		want, ok := p.Parent()
		if !ok {
			continue
		}
		if owner := withPattern(m, want, r.Index); !owner.IsZero() && !slices.Contains(out, owner) {
			out = append(out, owner)
		}
	}
	return out, true
}

// withPattern returns the resource of m, other than the one at index skip,
// that has a pattern matching want. When there are several, those that name
// their variables as want does go before the others, then the nearest to
// skip does, then the first declared. It returns the zero Ref when there
// is none.
func withPattern(m *ir.Module, want pattern.Pattern, skip uint32) ir.Ref {
	slashes := len(want.Segments) - 1
	var found, same []ir.Ref
	for i := range m.Resources {
		if uint32(i) == skip {
			continue
		}
		for _, text := range m.Resources[i].Patterns {
			// Most patterns have another length: do not parse those.
			if strings.Count(text, "/") != slashes {
				continue
			}
			if p, err := pattern.Parse(text); err == nil && p.Matches(want) {
				ref := ir.Ref{Kind: ir.KindResource, Index: uint32(i)}
				if found = append(found, ref); sameNames(p, want) {
					same = append(same, ref)
				}
				break
			}
		}
	}
	if len(same) > 0 {
		found = same
	}
	return m.Nearest(found, m.PackageOf(ir.Ref{Kind: ir.KindResource, Index: skip}))
}

// sameNames reports whether p and o, which match, also name their variables
// alike.
func sameNames(p, o pattern.Pattern) bool {
	for i, s := range p.Segments {
		if s.Text != o.Segments[i].Text {
			return false
		}
	}
	return true
}
