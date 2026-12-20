package openapi

import (
	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// work works out the type of the schema n, which stands for itself.
func (c *compiler) work(n *node, at place) typ {
	if n.kind == boolean {
		return wellKnown(anyValue)
	}
	v := c.viewOf(n)
	if tag, ok := v.words["discriminator"]; ok && len(v.unions) == 0 {
		c.rep.Unsupported(tag.at, "only what they have in common", "a schema that stands for every one that extends it")
	}
	if len(v.unions) > 0 {
		return c.alternatives(n, v, at)
	}
	return c.plain(n, v, at)
}

// plain works out the type of a schema without oneOf and anyOf.
func (c *compiler) plain(n *node, v *view, at place) typ {
	switch k := v.shape(); {
	case k&strings_ != 0 && v.enum != nil && k&^strings_ == 0:
		return c.enum(n, v.enum.list, at)
	case k == objects:
		return c.object(n, v, at)
	case k == lists:
		return c.array(v, at)
	case k == strings_:
		return c.string(v)
	case k == numbers|whole, k == whole:
		return c.number(v, k == whole)
	case k == booleans:
		c.leftover(v)
		return scalar(ir.Bool)
	case k == anything&^nulls || k == 0:
		return wellKnown(anyValue)
	}
	return c.several(n, v, at)
}

// leftover reports the values of an enum that is no string and a format that
// says more than the graph can.
func (c *compiler) leftover(v *view) {
	if v.enum != nil && len(v.enum.list) > 0 {
		c.rep.Drop(v.enum.span, "the list of values of a schema that is no string")
	}
	if v.format != nil {
		c.rep.Drop(v.format.span, "the format "+v.format.text)
	}
}

// string works out the type of a string.
func (c *compiler) string(v *view) typ {
	encoding := v.words["contentEncoding"]
	if v.format != nil && v.format.text == "date-time" {
		return wellKnown(timestamp)
	}
	if encoding.val != nil && encoding.val.text == "base64" {
		return scalar(ir.Bytes)
	}
	for _, m := range []member{encoding, v.words["contentMediaType"]} {
		if m.val != nil {
			c.rep.Drop(m.at, m.key+" of a schema")
		}
	}
	if v.format != nil {
		if s := formats[v.format.text]; s == ir.Bytes || s == ir.String {
			return scalar(s)
		}
	}
	c.leftover(v)
	return scalar(ir.String)
}

// number works out the type of a number, or of one that is whole.
func (c *compiler) number(v *view, integer bool) typ {
	s := ir.Double
	if integer {
		s = ir.Int64
	}
	if v.format != nil {
		f := formats[v.format.text]
		if fraction := f == ir.Float || f == ir.Double; f != 0 && f != ir.Bytes && f != ir.String && !(integer && fraction) {
			s, v = f, &view{enum: v.enum}
		}
	}
	c.leftover(v)
	return scalar(s)
}

// array works out the type of a list.
func (c *compiler) array(v *view, at place) typ {
	t := wellKnown(anyValue)
	if v.items != nil {
		t = c.single(v.items, at.within("Item", v.items))
	}
	t.card = ir.Repeated
	return t
}

// within returns the place of the schema n that is in the one at p. It has the
// name of that with suffix after it, which nobody wrote.
func (p place) within(suffix string, n *node) place {
	return place{parent: p.parent, name: p.name + suffix, span: n.span}
}

// object works out the type of an object. One with properties is a message.
// One without has any, so it is a map, or no message in particular.
func (c *compiler) object(n *node, v *view, at place) typ {
	if len(v.props) > 0 || v.closed {
		return c.message(n, v, at)
	}
	if v.extra == nil || len(v.extra.keys) == 0 {
		return wellKnown(anyObject)
	}
	t := c.single(v.extra, at.within("Value", v.extra))
	t.card = ir.Map
	return t
}

// message returns the message that the object n is.
func (c *compiler) message(n *node, v *view, at place) typ {
	d, fresh := c.declare(c.byNode, n, at, false)
	if fresh {
		c.queue = append(c.queue, func() { c.fill(d, n, v) })
	}
	return typ{scalar: ir.MessageType, card: ir.Optional, decl: d}
}

// fill gives the message d the properties of v.
func (c *compiler) fill(d *decl, n *node, v *view) {
	for _, p := range v.props {
		in := d
		if p.owner != nil && p.owner != n {
			// What has no name is named after the schema it is written in.
			if t := c.typeOf(p.owner, place{}); t.decl != nil && t.decl == c.byNode[p.owner] {
				in = t.decl
			}
		}
		f := &field{name: lower.Snake(p.key), json: p.key, at: p.at, span: p.span, src: p.val}
		d.fields = append(d.fields, f)
		c.describe(f, p.val, place{parent: in, name: lower.Camel(p.key), at: p.at, span: p.span})
		if v.required[p.key] && !f.behavior.Has(ir.OutputOnly) {
			f.behavior |= ir.Required // of what only the service sets, it is a promise and no demand
		}
	}
	c.unknown(v)
	for _, u := range v.unions {
		c.branches(d, u)
	}
	if v.extra != nil && len(v.extra.keys) > 0 {
		at := place{parent: d, name: "AdditionalProperties", span: v.extra.span}
		t := c.single(v.extra, at)
		t.card = ir.Map
		d.fields = append(d.fields, &field{typ: t, name: "additional_properties", span: v.extra.span, comment: comment(v.extra)})
	}
}

// unknown reports what is required and is none of the properties.
func (c *compiler) unknown(v *view) {
	has := map[string]bool{}
	for _, p := range v.props {
		has[p.key] = true
	}
	for _, name := range v.demands {
		if !has[name.text] {
			c.rep.Drop(name.span, "a required property that the schema does not describe")
		}
	}
}
