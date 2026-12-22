package openapi

import "github.com/the-protobuf-project/kiln/compiler/ir"

// source sets what the graph keeps of the names as the document has them: the
// operationId, the tag, the path as written, and the names of schemas,
// properties, parameters and values. It runs after the module is built and
// finds each node by its full name. A name is kept only when it is not the last
// part of the full name, and a message that kiln made has none and is marked.
func (c *compiler) source(m *ir.Module) {
	for _, d := range c.decls {
		c.sourceDecl(m, d)
	}
	for _, s := range c.services {
		if n, _ := lookup(m, ir.KindService, s.full); n != nil {
			n.SourceName, n.SourceExtensions = written(s.tag, n.Short()), s.ext
		}
		for _, one := range s.methods {
			if n, r := lookup(m, ir.KindMethod, one.full); n != nil {
				n.SourceName = written(one.srcID, n.Short())
				x := &m.Methods[r.Index]
				x.SourcePath, x.Tags, x.Security = one.srcPath, one.tags, one.security
				x.Summary, x.Description = one.summary, one.description
				n.SourceExtensions, x.Upgrade = one.ext, c.frame(one.up, m)
			}
		}
	}
}

// sourceDecl does the same for d, what is in it and what is nested in it. A
// schema that is not at the top level has no name of its own.
func (c *compiler) sourceDecl(m *ir.Module, d *decl) {
	kind := ir.KindMessage
	if d.isEnum {
		kind = ir.KindEnum
	}
	if n, r := lookup(m, kind, d.full); n != nil {
		if kind == ir.KindMessage {
			m.Messages[r.Index].Synthetic = d.made
			for i, t := range d.tags {
				if t != nil {
					m.Messages[r.Index].Oneofs[i].Discriminator = t.export()
				}
			}
		}
		if !d.made {
			n.SourceExtensions = c.attach(d.src)
		}
		if !d.made && d.parent == nil {
			n.SourceName = written(d.name, n.Short())
		}
	}
	for _, v := range d.values {
		if n, _ := lookup(m, ir.KindEnumValue, v.assigned); n != nil {
			n.SourceName = written(v.json, n.Short())
		}
	}
	for _, f := range d.fields {
		if n, r := lookup(m, ir.KindField, d.full+"."+f.name); n != nil {
			if f.json != "" {
				n.SourceName = written(f.json, n.Short())
			}
			n.SourceExtensions = c.attach(f.src)
			m.Fields[r.Index].Location, m.Fields[r.Index].Format, m.Fields[r.Index].Nullable = f.in, f.format, f.nullable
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
