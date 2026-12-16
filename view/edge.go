package view

import (
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// edge adds a line to the box of the node at to, if the graph shows it.
func (b *builder) edge(from string, row int, to ir.Ref, kind string) {
	if to.IsZero() || !b.shown(to) {
		return
	}
	e := Edge{From: from, Row: row, To: id(b.m, to), Kind: kind}
	if !b.drawn[e] {
		b.drawn[e] = true
		b.g.Edges = append(b.g.Edges, e)
	}
}

// methodEdges adds the lines from a method: to the resource it acts on, and
// to its request and response. A method with no resource points at its
// response as if it acted on it, so that it is not left unconnected.
func (b *builder) methodEdges(from string, row int, r ir.Ref, m *ir.Method) {
	on := b.resourceMessage(b.ref("aip.resource", r))
	if on.IsZero() || !b.shown(on) {
		on = m.Output
	}
	b.edge(from, row, on, "acts")
	for _, end := range []ir.Ref{m.Input, m.Output} {
		if end != on {
			b.edge(from, row, end, "carries")
		}
	}
}

// ref returns the node the fact key answers for r, or the zero Ref.
func (b *builder) ref(key string, r ir.Ref) ir.Ref {
	info, _ := b.facts.Explain(key, r)
	out, _ := info.Value.(ir.Ref)
	return out
}

// resourceMessage returns the message of the resource at r, or the zero Ref.
func (b *builder) resourceMessage(r ir.Ref) ir.Ref {
	if r.Kind != ir.KindResource || !b.m.Has(r) {
		return ir.Ref{}
	}
	return b.m.Resources[r.Index].Message
}

// typeName returns the short name of the message or enum at r.
func (b *builder) typeName(r ir.Ref) string {
	if n := b.m.Node(r); n != nil {
		return n.Short()
	}
	return "?"
}

// fieldType returns the type of f as a person would write it.
func (b *builder) fieldType(f *ir.Field) string {
	name := f.Type.Scalar.String()
	if !f.Type.Ref.IsZero() {
		name = b.typeName(f.Type.Ref)
	}
	switch f.Card {
	case ir.Repeated:
		return "repeated " + name
	case ir.Map:
		return "map<" + f.MapKey.String() + ", " + name + ">"
	}
	return name
}

// behavior returns the one behaviour worth a tag, or "".
func behavior(b ir.Behavior) string {
	switch {
	case b.Has(ir.Identifier):
		return "id"
	case b.Has(ir.Required):
		return "required"
	case b.Has(ir.OutputOnly):
		return "output"
	case b.Has(ir.Immutable):
		return "fixed"
	}
	return ""
}

// title names a graph after its packages: the one it has, or what all of
// them start with.
func title(packages []string) string {
	if len(packages) == 0 {
		return "API"
	}
	common := strings.Split(packages[0], ".")
	for _, p := range packages[1:] {
		parts := strings.Split(p, ".")
		n := 0
		for n < len(common) && n < len(parts) && common[n] == parts[n] {
			n++
		}
		common = common[:n]
	}
	if t := strings.Join(common, "."); t != "" {
		return t
	}
	return "API"
}

// hint sets the Hint of every node whose name another node has too.
func (b *builder) hint() {
	count := map[string]int{}
	for _, n := range b.g.Nodes {
		count[n.Name]++
	}
	for i := range b.g.Nodes {
		if n := &b.g.Nodes[i]; count[n.Name] > 1 {
			n.Hint = strings.Trim(strings.TrimSuffix(strings.TrimPrefix(n.Full, b.g.Title), n.Name), ".")
		}
	}
}

// number formats n.
func number(n int32) string { return strconv.FormatInt(int64(n), 10) }
