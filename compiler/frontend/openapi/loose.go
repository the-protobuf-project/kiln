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

// site says that the schema n stands where only one value fits, such as the
// value of a map, and no field describes it. What it holds is lost there, also
// when a field has the same schema.
func (c *compiler) site(n *node) { c.sites = append(c.sites, n) }

// lost marks what the sites hold that no field has: a format, unless the field
// of a list has it for its items, and every null.
func (c *compiler) lost() {
	for _, n := range c.sites {
		last := c.end(n)
		if last == nil {
			continue
		}
		v := c.viewOf(last)
		if f := c.formatIn(v, 0); f != nil && !c.placed[n] {
			c.loud[f] = true
		}
		for _, null := range v.nulls {
			c.loud[null] = true
		}
	}
}

// bare holds the format of each branch b of a union that is all of one type
// and so has no field for a branch.
func (c *compiler) bare(b *node) {
	c.site(b)
	if f := c.formatOf(b, 0); f != nil && formats[f.text] == 0 && f.text != "date-time" {
		c.hold(f, "the format "+f.text)
	}
}

// unclaimed reports what was held and no field took.
func (c *compiler) unclaimed() {
	c.lost()
	for _, n := range c.heldOrder {
		if !c.claimed[n] || c.loud[n] {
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
		c.placed[v.items] = true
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
