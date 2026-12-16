package ir

import "strings"

// A resource type can be declared more than once. The versions of an API,
// acme.library.v1 and acme.library.v1beta1, each have a message for the same
// resource, and a file that only refers to a resource may declare it again
// with a resource_definition. Each declaration is a node of its own, and
// which one is meant depends on the package that asks.

// ResourcesOf returns every declaration of the resource type typ, such as
// "library.acme.com/Book", in module order.
func (m *Module) ResourcesOf(typ string) []Ref {
	m.once.Do(m.index)
	return m.types[typ]
}

// Resource returns the first declaration of the resource type typ.
func (m *Module) Resource(typ string) (Ref, bool) {
	if all := m.ResourcesOf(typ); len(all) > 0 {
		return all[0], true
	}
	return Ref{}, false
}

// ResourceFrom returns the declaration of the resource type typ that is
// meant in the proto package pkg; see Nearest.
func (m *Module) ResourceFrom(typ, pkg string) (Ref, bool) {
	r := m.Nearest(m.ResourcesOf(typ), pkg)
	return r, !r.IsZero()
}

// Nearest returns the one of some resources that is meant in the proto
// package pkg: one on a message before one that is only a definition, then
// the one whose package has the most leading elements in common with pkg,
// then the first. It returns the zero Ref when there are none.
func (m *Module) Nearest(resources []Ref, pkg string) Ref {
	var best Ref
	most := -1
	for _, r := range resources {
		res := &m.Resources[r.Index]
		near := common(m.PackageOf(r), pkg)
		if !res.Message.IsZero() {
			near += 1 << 16
		}
		if near > most {
			best, most = r, near
		}
	}
	return best
}

// PackageOf returns the proto package of the node r points at.
func (m *Module) PackageOf(r Ref) string {
	n := m.Node(r)
	if n == nil || int(n.File) >= len(m.Files) {
		return ""
	}
	return m.Files[n.File].Package
}

// common returns how many leading elements two packages share, and one more
// when they are the same.
func common(a, b string) int {
	if a == b {
		return strings.Count(a, ".") + 2
	}
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	n := 0
	for n < len(x) && n < len(y) && x[n] == y[n] {
		n++
	}
	return n
}
