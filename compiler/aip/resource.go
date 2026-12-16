package aip

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/aip/pattern"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Parent is the resource that owns a resource (AIP-122), as the Ref of an
// ir.Resource. It is found from the name patterns: the parent of
// "shelves/{shelf}/books/{book}" is the resource with a pattern that
// matches "shelves/{shelf}", whatever its variable is called.
//
// A resource with several patterns can have several parents. The patterns
// are tried in the order written and the first one with a parent in the
// module decides. When several resources have the pattern looked for, the one
// whose package is nearest is used; see ir.Module.Nearest. Parent is the zero Ref for a top-level resource,
// and for one whose parent is not in the module.
var Parent = &fact.Key[ir.Ref]{
	ID: "aip.parent", Kind: ir.KindResource,
	Rules: rule("aip/parent-from-pattern", func(q *fact.Query, r ir.Ref) (ir.Ref, bool) {
		m := q.Module()
		if r.Kind != ir.KindResource || !m.Has(r) {
			return ir.Ref{}, false
		}
		for _, text := range m.Resources[r.Index].Patterns {
			p, err := pattern.Parse(text)
			if err != nil {
				continue
			}
			want, ok := p.Parent()
			if !ok {
				continue
			}
			if owner := withPattern(m, want, r.Index); !owner.IsZero() {
				return owner, true
			}
		}
		return ir.Ref{}, true
	}),
}

// withPattern returns the resource of m, other than the one at index skip,
// that has a pattern matching want, and the one nearest to skip when there
// are several. It returns the zero Ref when there is none.
func withPattern(m *ir.Module, want pattern.Pattern, skip uint32) ir.Ref {
	slashes := len(want.Segments) - 1
	var found []ir.Ref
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
				found = append(found, ir.Ref{Kind: ir.KindResource, Index: uint32(i)})
				break
			}
		}
	}
	return m.Nearest(found, m.PackageOf(ir.Ref{Kind: ir.KindResource, Index: skip}))
}
