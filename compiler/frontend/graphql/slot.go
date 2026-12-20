package graphql

import (
	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// slot lowers the field, argument or input field f of the message owner. in
// says that a client sends it, so that a default makes it optional.
func (c *compiler) slot(owner *decl, f *field, in bool) *outField {
	return c.slotOf(owner, f, f.typ, in, f.name.text)
}

// slotArg lowers the argument a of a field below the root. It makes no
// message: a list of lists is written as one list of the innermost item.
func (c *compiler) slotArg(owner *decl, a *field) *outField {
	t := a.typ
	if t.elem != nil && t.elem.elem != nil {
		c.rep.Drop(t.span, "a list of lists in an argument of a field that is not at the root, which is written as one list")
		in := t.elem
		for in.elem != nil {
			in = in.elem
		}
		t = &typeRef{elem: in, nonNull: t.nonNull, span: t.span}
	}
	return c.slotOf(owner, a, t, true, "")
}

// slotOf lowers f as the type t, and calls the message of a list of lists
// after nest.
func (c *compiler) slotOf(owner *decl, f *field, t *typeRef, in bool, nest string) *outField {
	o := &outField{name: lower.Snake(f.name.text), json: f.name.text, at: f.name.span, span: f.span,
		comment: c.comment(f.desc, f.directives, f.typ)}
	c.typeOf(o, owner, t, nest)
	if t.nonNull && (!in || f.def == nil) {
		o.behavior |= ir.Required
	}
	if u := find(f.directives, "deprecated"); u != nil {
		o.options = append(o.options, ir.Option{Name: "deprecated", Number: 3, Raw: []byte{1}, Span: u.span})
	}
	if v := f.def; v != nil {
		switch {
		case v.form == nullValue:
			c.rep.Drop(v.span, "a default of null")
		case o.card != ir.Optional || v.form == listValue || v.form == objectValue:
			c.rep.Drop(v.span, "a default that is a list or an object")
		default:
			o.def = v
		}
	}
	return o
}

// typeOf sets the type of o, a field of owner called name, to r. A list is a
// repeated field. A list of lists is a repeated field of a message nested in
// owner, whose one field items is the inner list.
func (c *compiler) typeOf(o *outField, owner *decl, r *typeRef, name string) {
	if r.elem == nil {
		o.card = ir.Optional
		c.named(o, r.named)
		return
	}
	o.card = ir.Repeated
	if !r.elem.nonNull {
		c.rep.Drop(r.elem.span, "null as an item of a list")
	}
	if r.elem.elem == nil {
		c.named(o, r.elem.named)
		return
	}
	w := &decl{name: lower.Camel(name), at: r.elem.span, span: r.elem.span, made: true, parent: owner}
	owner.nested = append(owner.nested, w)
	items := &outField{name: "items", span: r.elem.span}
	c.typeOf(items, w, r.elem, "items")
	w.fields = []*outField{items}
	o.scalar, o.decl = ir.MessageType, w
}

// builtins gives the type of each built-in scalar. Every other scalar is a
// string, which is how GraphQL sends most of them.
var builtins = map[string]ir.Scalar{"Int": ir.Int32, "Float": ir.Double, "String": ir.String, "Boolean": ir.Bool, "ID": ir.String}

// named sets the type of o to the type called n, which exists.
func (c *compiler) named(o *outField, n name) {
	t := c.types[n.text]
	switch t.form {
	case scalarForm:
		o.scalar = ir.String
		if s, ok := builtins[t.name]; ok && t.builtin {
			o.scalar = s
		}
		if !t.builtin {
			o.custom = t
		}
	case enumForm:
		o.scalar, o.decl = ir.EnumType, t.decl
	default:
		o.scalar, o.decl = ir.MessageType, t.decl
	}
}
