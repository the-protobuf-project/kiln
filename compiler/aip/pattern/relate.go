package pattern

import "strings"

// String returns p as it was written.
func (p Pattern) String() string {
	parts := make([]string, len(p.Segments))
	for i, s := range p.Segments {
		parts[i] = s.Text
	}
	return strings.Join(parts, "/")
}

// Singleton reports whether p names a singleton resource (AIP-156): its
// last segment is a literal, as in "users/{user}/settings".
func (p Pattern) Singleton() bool {
	n := len(p.Segments)
	return n > 0 && !p.Segments[n-1].IsVariable()
}

// CollectionIDs returns the literal segments of p in the order written:
// "shelves" and "books" for "shelves/{shelf}/books/{book}". The last
// segment of a singleton is a literal too, so it is included.
func (p Pattern) CollectionIDs() []string {
	var out []string
	for _, s := range p.Segments {
		if !s.IsVariable() {
			out = append(out, s.Text)
		}
	}
	return out
}

// Variables returns the names of the variables of p in the order written:
// "shelf" and "book" for "shelves/{shelf}/books/{book}".
func (p Pattern) Variables() []string {
	var out []string
	for _, s := range p.Segments {
		out = append(out, s.Variables...)
	}
	return out
}

// Parent returns the pattern of the resource that owns p: p without its
// last segment and without the literals that then end it. It returns false
// when nothing is left, which makes p a top-level pattern.
//
//	shelves/{shelf}/books/{book}  ->  shelves/{shelf}
//	users/{user}/settings         ->  users/{user}
//	shelves/{shelf}               ->  none
func (p Pattern) Parent() (Pattern, bool) {
	n := len(p.Segments) - 1
	for n > 0 && !p.Segments[n-1].IsVariable() {
		n--
	}
	if n <= 0 {
		return Pattern{}, false
	}
	return Pattern{Segments: p.Segments[:n:n]}, true
}

// Matches reports whether p and o name the same place: they have the same
// number of segments, the same literals, and variables at the same
// positions. The names of the variables are not compared, so
// "shelves/{shelf}" matches "shelves/{shelf_id}". The zero Pattern matches
// nothing.
func (p Pattern) Matches(o Pattern) bool {
	if len(p.Segments) == 0 || len(p.Segments) != len(o.Segments) {
		return false
	}
	for i, s := range p.Segments {
		t := o.Segments[i]
		if len(s.Variables) != len(t.Variables) || (!s.IsVariable() && s.Text != t.Text) {
			return false
		}
	}
	return true
}

// IsParentOf reports whether p is the parent pattern of child: whether
// child.Parent matches p.
func (p Pattern) IsParentOf(child Pattern) bool {
	parent, ok := child.Parent()
	return ok && p.Matches(parent)
}
