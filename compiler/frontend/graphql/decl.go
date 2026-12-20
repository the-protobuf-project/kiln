package graphql

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// decl is a message or an enum before it has its full name and its place in
// the module. Types point at it, so it exists before what is in it is known.
type decl struct {
	name       string // as the schema has it, before names are given
	at, span   source.Span
	comment    string
	options    []ir.Option
	isEnum     bool
	made       bool    // nobody wrote it down: a request, a response, a list of lists
	kind       string  // object, interface, input or union; empty for what kiln made
	implements []*decl // the interfaces it implements
	root       bool    // a root type, which is kept only when a field holds it
	parent     *decl

	fields []*outField
	oneofs []string
	values []*outValue
	nested []*decl

	full string // set when names are given
	ref  ir.Ref // set when it is stored
}

// outField is one field of a message.
type outField struct {
	name     string // may change while names are given
	json     string // the key in JSON, or "" when there is none
	at, span source.Span
	comment  string
	options  []ir.Option
	scalar   ir.Scalar
	card     ir.Cardinality
	decl     *decl // the message or the enum it holds
	behavior ir.Behavior
	oneof    uint32
	def      *value // the default
	number   int32
	custom   *typeDef    // the custom scalar it is declared with
	args     []*outField // the arguments of a field below the root
}

// outValue is one value of an enum.
type outValue struct {
	json     string
	at, span source.Span
	comment  string
	options  []ir.Option
	number   int32
	assigned string // the full name
}

// lower makes a declaration of each type, then fills them, so that a field
// can hold a type that comes later. Then it makes the services.
func (c *compiler) lower() {
	for _, t := range c.order {
		if t.form == scalarForm {
			continue
		}
		t.decl = &decl{name: t.name, at: t.def.name.span, span: t.def.span, comment: c.comment(t.def.desc, nil, nil),
			isEnum: t.form == enumForm, root: t.op != "", kind: sourceKinds[t.form]}
		c.decls = append(c.decls, t.decl)
	}
	for _, t := range c.order {
		if t.decl != nil {
			c.fill(t)
		}
	}
	c.makeServices()
	c.keep()
}

// sourceKinds says what a type is, as ir.Message.SourceKind has it.
var sourceKinds = map[form]string{objectForm: "object", interfaceForm: "interface", inputForm: "input", unionForm: "union"}

// fill lowers what is in the type t.
func (c *compiler) fill(t *typeDef) {
	d := t.decl
	for _, n := range t.implements {
		if i := c.types[n.text]; i != nil && i.decl != nil {
			d.implements = append(d.implements, i.decl)
		}
	}
	switch t.form {
	case objectForm, interfaceForm, inputForm:
		for _, f := range t.fields {
			o := c.slot(d, f, t.form == inputForm)
			for _, a := range f.args {
				if !d.root {
					o.args = append(o.args, c.slotAs(d, a, true, f.name.text+"_"+a.name.text))
				}
			}
			d.fields = append(d.fields, o)
		}
	case unionForm:
		d.oneofs = []string{lower.Snake(t.name)}
		for _, n := range t.members {
			m := c.types[n.text]
			d.fields = append(d.fields, &outField{name: lower.Snake(n.text), at: n.span, span: n.span,
				scalar: ir.MessageType, card: ir.Optional, decl: m.decl, oneof: 1})
		}
	case enumForm:
		for _, v := range t.values {
			out := &outValue{json: v.name.text, at: v.name.span, span: v.span, comment: c.comment(v.desc, v.directives, nil)}
			if u := find(v.directives, "deprecated"); u != nil {
				out.options = append(out.options, ir.Option{Name: "deprecated", Number: 1, Raw: []byte{1}, Span: u.span})
			}
			d.values = append(d.values, out)
		}
	}
}

// find returns the use of the directive called key, or nil.
func find(list []*directive, key string) *directive {
	for _, u := range list {
		if u.name.text == key {
			return u
		}
	}
	return nil
}

// comment returns the comment of what has the description desc and the
// directives ds. A reason to no longer use it is a paragraph of its own, and
// so is the specification of a custom scalar that r names, since the graph
// has these only as text.
func (c *compiler) comment(desc *name, ds []*directive, r *typeRef) string {
	var parts []string
	if desc != nil && strings.TrimSpace(desc.text) != "" {
		parts = append(parts, strings.TrimSpace(desc.text))
	}
	if u := find(ds, "deprecated"); u != nil {
		if reason := u.arg("reason"); reason != nil && reason.form == stringValue && strings.TrimSpace(reason.text) != "" {
			parts = append(parts, "Deprecated: "+strings.TrimSpace(reason.text))
		}
	}
	if r != nil {
		if t := c.types[r.base().text]; t != nil && t.form == scalarForm && !t.builtin {
			if u := find(t.directives, "specifiedBy"); u != nil && u.arg("url") != nil {
				parts = append(parts, "The scalar "+t.name+" is specified by "+u.arg("url").text+".")
			}
		}
	}
	return strings.Join(parts, "\n\n")
}
