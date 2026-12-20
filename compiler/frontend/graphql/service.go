package graphql

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// service is the root type of one kind of operation.
type service struct {
	name     string
	root     string // the name of the root type as written
	at, span source.Span
	comment  string
	methods  []*method
	full     string
}

// method is one field of a root type.
type method struct {
	name     string
	field    string // the root field as written
	at, span source.Span
	comment  string
	options  []ir.Option
	in, out  *decl
	stream   bool
	full     string
}

// noSideEffects is the option idempotency_level = NO_SIDE_EFFECTS. The spec
// says a query is a fetch that only reads, and so is a subscription. The
// facts read the option, since a method of GraphQL has no HTTP rule that
// could say it.
var noSideEffects = ir.Option{Name: "idempotency_level", Number: 34, Raw: []byte{1}}

// makeServices makes a service of each root type, in the order query,
// mutation, subscription.
func (c *compiler) makeServices() {
	for _, op := range ops {
		t := c.roots[op]
		if t == nil || t.op != op {
			continue
		}
		s := &service{root: t.name, name: lower.Camel(t.name), at: t.def.name.span, span: t.def.span, comment: c.comment(t.def.desc, nil, nil)}
		if !strings.HasSuffix(s.name, "Service") {
			s.name += "Service"
		}
		for _, f := range t.fields {
			s.methods = append(s.methods, c.method(op, f))
		}
		c.services = append(c.services, s)
	}
}

// method makes the method of the field f of the root of op. Its request has
// a field for each argument. It returns the message that f holds, or else a
// message whose one field holds what f does: a list, a scalar or an enum.
func (c *compiler) method(op string, f *field) *method {
	m := &method{field: f.name.text, name: lower.Camel(f.name.text), at: f.name.span, span: f.span, stream: op == "subscription",
		comment: c.comment(f.desc, f.directives, f.typ)}
	if u := find(f.directives, "deprecated"); u != nil {
		m.options = append(m.options, ir.Option{Name: "deprecated", Number: 33, Raw: []byte{1}, Span: u.span})
	}
	if op != "mutation" {
		m.options = append(m.options, noSideEffects)
	}
	m.in = &decl{name: m.name + "Request", at: f.name.span, span: f.span, made: true}
	for _, a := range f.args {
		m.in.fields = append(m.in.fields, c.slot(m.in, a, true))
	}
	c.decls = append(c.decls, m.in)
	if t := c.types[f.typ.named.text]; f.typ.elem == nil && t.form != scalarForm && t.form != enumForm {
		m.out = t.decl
		return m
	}
	m.out = &decl{name: m.name + "Response", at: f.name.span, span: f.span, made: true}
	reply := c.slot(m.out, &field{name: f.name, typ: f.typ, span: f.span}, false)
	m.out.fields = []*outField{reply}
	c.decls = append(c.decls, m.out)
	return m
}

// keep leaves out the message of a root type that no field holds: its fields
// are methods.
func (c *compiler) keep() {
	used := map[*decl]bool{}
	var visit func(d *decl)
	visit = func(d *decl) {
		if d == nil || used[d] {
			return
		}
		used[d] = true
		for _, f := range d.fields {
			visit(f.decl)
		}
		for _, n := range d.nested {
			visit(n)
		}
	}
	for _, d := range c.decls {
		if !d.root {
			visit(d)
		}
	}
	for _, s := range c.services {
		for _, m := range s.methods {
			visit(m.out)
		}
	}
	kept := c.decls[:0]
	for _, d := range c.decls {
		if used[d] {
			kept = append(kept, d)
		}
	}
	c.decls = kept
}
