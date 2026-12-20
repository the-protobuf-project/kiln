package openapi

import "github.com/the-protobuf-project/kiln/compiler/ir"

// Some things are kept in the graph only where a field has them: the format
// of a schema, and null. Where there is no field, such as the schema of a map
// value, the graph has no place for them, and a note says so. So the note is
// held at first, and is given at the end for what no field took; see take.

// hold remembers that the node n says something that the graph may have no
// place for.
func (c *compiler) hold(n *node, what string) {
	if n == nil || c.held[n] != "" {
		return
	}
	c.held[n] = what
	c.heldOrder = append(c.heldOrder, n)
}

// take says that a field of the graph has what the node n says.
func (c *compiler) take(n *node) { c.claimed[n] = true }

// unclaimed reports what was held and no field took.
func (c *compiler) unclaimed() {
	for _, n := range c.heldOrder {
		if !c.claimed[n] {
			c.rep.Drop(n.span, c.held[n])
		}
	}
}

// written sets what the field f has of the schema it is declared with: its
// format and whether it may be null. chain and v are those of the schema, as
// field.go looks at them. Only a property and a parameter have it.
func (c *compiler) written(f *field, chain []*node, v *view) {
	if f.src == nil {
		return
	}
	for _, one := range chain {
		if one.is("nullable") {
			f.nullable = true
			c.take(one.get("nullable"))
		}
	}
	for _, n := range v.nulls {
		f.nullable = true
		c.take(n)
	}
	format := c.formatIn(v, 0)
	if f.card == ir.Repeated && v.items != nil {
		format = c.formatOf(v.items, 0)
	}
	if format != nil {
		f.format = format.text
		c.take(format)
	}
}

// formatOf returns the format of the schema n, or nil.
func (c *compiler) formatOf(n *node, depth int) *node {
	if last := c.end(n); last != nil {
		return c.formatIn(c.viewOf(last), depth)
	}
	return nil
}

// formatIn returns the format that v has, or that of the one branch it is
// when it is a oneOf or anyOf with no other branch than null.
func (c *compiler) formatIn(v *view, depth int) *node {
	if v.format != nil || depth > 8 {
		return v.format
	}
	if len(v.unions) == 1 && len(v.unions[0].val.list) == 1 && len(v.props) == 0 && v.extra == nil {
		return c.formatOf(v.unions[0].val.list[0], depth+1)
	}
	return nil
}
