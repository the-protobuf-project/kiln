package graphql

import "github.com/the-protobuf-project/kiln/compiler/ir"

// source sets what the graph keeps of the names as the schema has them: the
// root type, the root field, and the names of types, fields, arguments and
// values. It runs after the module is built and finds each node by its full
// name. A name is kept only when it is not the last part of the full name, and
// a message that kiln made has none and is marked.
func (c *compiler) source(m *ir.Module) {
	for _, d := range c.decls {
		c.sourceDecl(m, d)
	}
	for _, s := range c.services {
		if n, _ := lookup(m, ir.KindService, s.full); n != nil {
			n.SourceName = written(s.root, n.Short())
		}
		for _, one := range s.methods {
			if n, _ := lookup(m, ir.KindMethod, one.full); n != nil {
				n.SourceName = written(one.field, n.Short())
			}
		}
	}
}

// sourceDecl does the same for d, what is in it and what is nested in it.
func (c *compiler) sourceDecl(m *ir.Module, d *decl) {
	kind := ir.KindMessage
	if d.isEnum {
		kind = ir.KindEnum
	}
	if n, r := lookup(m, kind, d.full); n != nil {
		if kind == ir.KindMessage {
			m.Messages[r.Index].Synthetic = d.made
		}
		if !d.made {
			n.SourceName = written(d.name, n.Short())
		}
	}
	for _, v := range d.values {
		if n, _ := lookup(m, ir.KindEnumValue, v.assigned); n != nil {
			n.SourceName = written(v.json, n.Short())
		}
	}
	for _, f := range d.fields {
		if n, _ := lookup(m, ir.KindField, d.full+"."+f.name); n != nil && f.json != "" {
			n.SourceName = written(f.json, n.Short())
		}
	}
	for _, n := range d.nested {
		c.sourceDecl(m, n)
	}
}

// written returns name, or "" when it is the same as short.
func written(name, short string) string {
	if name == short {
		return ""
	}
	return name
}

// lookup returns the node of the kind that has the full name, or nil.
func lookup(m *ir.Module, kind ir.Kind, name string) (*ir.Node, ir.Ref) {
	r, ok := m.Lookup(name)
	if !ok || r.Kind != kind {
		return nil, ir.Ref{}
	}
	return m.Node(r), r
}
