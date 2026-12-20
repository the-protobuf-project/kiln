package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// decl is a message or an enum before it has its full name and its place in
// the module. Types point at it, so it exists before what is in it is known.
type decl struct {
	place
	isEnum  bool
	src     *node // the schema it is declared from, or nil
	made    bool  // nobody wrote it down: the request or the response of a method
	comment string
	options []ir.Option

	fields []*field
	oneofs []string
	tags   []*tag // the discriminator of each oneof, or nil
	values []*value
	nested []*decl

	full string // set when names are given
	ref  ir.Ref // set when it is stored
}

// field is one field of a message.
type field struct {
	typ
	name     string // may change while names are given
	json     string // the key in JSON, or "" when there is none
	at, span source.Span
	comment  string
	options  []ir.Option
	behavior ir.Behavior
	oneof    uint32
	fallback *node // the default
	number   int32
	// src is the object whose "x-" keys it has: the property or the parameter.
	src *node
	// in is the place of a parameter, such as "query".
	in string
	// format and nullable are what the schema says; see written.
	format   string
	nullable bool
}

// value is one value of an enum.
type value struct {
	name     string
	json     string
	span     source.Span
	comment  string
	number   int32
	assigned string // the full name
}

// declare returns the message or the enum that the schema n is, and whether
// it was made now and is still empty. at is for a schema without a name of its
// own.
func (c *compiler) declare(into map[*node]*decl, n *node, at place, isEnum bool) (*decl, bool) {
	if d := into[n]; d != nil {
		return d, false
	}
	if name, ok := c.named[n]; ok {
		at = place{name: name.name, at: name.at, span: name.span}
	}
	d := &decl{place: at, isEnum: isEnum, comment: comment(n), src: n}
	if n.is("deprecated") {
		d.options = append(d.options, flag("deprecated", 3, n))
	}
	into[n] = d
	c.add(d)
	return d, true
}

// add puts d where it is declared.
func (c *compiler) add(d *decl) {
	if d.parent != nil {
		d.parent.nested = append(d.parent.nested, d)
	} else {
		c.decls = append(c.decls, d)
	}
}

// comment returns what the author says about n: its description, or else its
// title or its summary.
func comment(n *node) string {
	for _, key := range []string{"description", "title", "summary"} {
		if s := strings.TrimSpace(n.str(key)); s != "" {
			return s
		}
	}
	return ""
}

// flag returns the option called name, which n sets to true with a keyword of
// its own.
func flag(name string, number int32, n *node) ir.Option {
	at, _ := n.find(name)
	return ir.Option{Name: name, Number: number, Raw: []byte{1}, Span: at.span}
}

// component lowers one schema of components, so that it is in the graph also
// when nothing refers to it.
func (c *compiler) component(m member) {
	if _, known := c.named[m.val]; !known {
		c.named[m.val] = naming{m.key, m.at, m.span}
	}
	c.typeOf(m.val, place{name: m.key, at: m.at, span: m.span})
	switch last := c.end(m.val); {
	case c.byNode[m.val] != nil || c.around[m.val] != nil || last == nil:
	case last != m.val:
		c.rep.Drop(m.at, "the name of a schema that only stands for another one, so that its users hold that one")
	default:
		c.rep.Drop(m.at, "the name of a schema that becomes no message and no enum, so that its users hold what it stands for")
	}
}

// wrapper returns a message with one field that holds the list or the map n.
func (c *compiler) wrapper(n *node, at place) typ {
	d, fresh := c.declare(c.around, n, at, false)
	if fresh {
		c.queue = append(c.queue, func() {
			c.inline(d, "items", n, n)
		})
	}
	return typ{scalar: ir.MessageType, card: ir.Optional, decl: d}
}

// inline adds a field to d that has no key in JSON: what is in it stands where
// d does. at is what it is written as.
func (c *compiler) inline(d *decl, name string, n, at *node) *field {
	f := &field{name: name, span: at.span}
	d.fields = append(d.fields, f)
	c.describe(f, n, place{parent: d, name: lower.Camel(name), span: at.span})
	return f
}
