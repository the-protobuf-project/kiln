// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package httprule

// overlap.go decides the two questions route analysis rests on: can two
// templates match the same request, and if so does one outrank the other.

// Overlaps reports whether some concrete request could match both routes.
//
// Two routes for different HTTP methods or different custom verbs never
// overlap, because the request carries exactly one of each.
func Overlaps(a, b *Route) bool {
	if a.HTTPMethod != b.HTTPMethod || a.Verb != b.Verb {
		return false
	}

	am, bm := a.HasMulti(), b.HasMulti()
	fa, fb := a.fixed(), b.fixed()

	// How many leading positions both routes constrain. A "**" constrains
	// nothing past its own position, so it caps the comparison there.
	var n int
	switch {
	case !am && !bm:
		if len(a.Segments) != len(b.Segments) {
			return false
		}
		n = len(a.Segments)
	case am && !bm:
		if len(b.Segments) < fa {
			return false
		}
		n = fa
	case !am && bm:
		if len(a.Segments) < fb {
			return false
		}
		n = fb
	default:
		n = min(fa, fb)
	}

	for i := 0; i < n; i++ {
		x, y := a.Segments[i], b.Segments[i]
		// Only two literals can be mutually exclusive; every other pairing has
		// at least one wildcard, which the other's value satisfies.
		if x.Kind == KindLiteral && y.Kind == KindLiteral && x.Literal != y.Literal {
			return false
		}
	}
	return true
}

// Compare orders two routes by specificity, most specific first: -1 when a is
// strictly more specific, +1 when b is, and 0 when neither dominates.
//
// A 0 between two overlapping routes is an ambiguity, because it means no rule
// decides which one a shared request belongs to.
//
// The routes are compared position by position, and the first position where
// they differ decides: a literal beats a "*", which beats the end of the
// route, which beats a "**". So a route that pins more segments comes first,
// and so does one that stops where the other goes on with a "**". Only a
// custom verb is left to tell two routes of the same shape apart. Because the
// first difference alone decides, the order has no cycles, and a table sorts
// the same whatever order its routes came in.
func Compare(a, b *Route) int {
	for i := 0; i < len(a.Segments) || i < len(b.Segments); i++ {
		if ra, rb := a.rankAt(i), b.rankAt(i); ra != rb {
			if ra < rb {
				return -1
			}
			return 1
		}
	}
	if av, bv := a.Verb != "", b.Verb != ""; av != bv {
		if av {
			return -1 // a custom verb is an extra constraint
		}
		return 1
	}
	return 0
}

// rankAt ranks what r has at position i for Compare: 0 for a literal, 1 for a
// "*", 2 for the end of the route, and 3 for a "**".
func (r *Route) rankAt(i int) int {
	if i >= len(r.Segments) {
		return 2
	}
	if rank := r.Segments[i].Kind.rank(); rank < 2 {
		return rank
	}
	return 3
}
