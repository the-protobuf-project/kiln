package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// tag is the discriminator of a oneof: the property that tells which branch a
// value is, and the value that tells each.
type tag struct {
	property string
	mapping  []pick
}

// pick is a value of the property, and the field of the oneof that it selects.
type pick struct {
	value string
	field *field
}

// branch is a branch of a oneOf or anyOf, and its field.
type branch struct {
	node  *node
	field *field
}

// discriminator returns the discriminator of the union u, whose branches are
// as given, or nil when there is none. An entry of the mapping is a value that
// tells a branch; a branch that no entry names is told by the name of its
// schema, as OpenAPI has it.
func (c *compiler) discriminator(u union, branches []branch) *tag {
	property := u.tag.str("propertyName")
	if u.tag == nil || property == "" {
		return nil
	}
	c.take(u.tag)
	if m, ok := u.tag.find("defaultMapping"); ok && c.editionOf(u.tag) == "3.2" {
		c.rep.Drop(m.at, "defaultMapping of a discriminator")
	}
	out := &tag{property: property}
	mapping := u.tag.get("mapping").members()
	used := make([]bool, len(mapping))
	for _, b := range branches {
		name := ""
		if last := c.end(b.node); last != nil {
			name = c.named[last].name
		}
		ref := b.node.str("$ref")
		found := false
		for i, m := range mapping {
			if to := m.val.text; to == ref && ref != "" || name != "" && (to == name || strings.HasSuffix(to, "/"+name)) {
				out.mapping = append(out.mapping, pick{m.key, b.field})
				used[i], found = true, true
			}
		}
		if !found && name != "" {
			out.mapping = append(out.mapping, pick{name, b.field})
		}
	}
	for i, m := range mapping {
		if !used[i] {
			c.rep.Drop(m.at, "an entry of a discriminator mapping that names no branch")
		}
	}
	return out
}

// export returns t as the graph has it.
func (t *tag) export() *ir.Discriminator {
	out := &ir.Discriminator{Property: t.property}
	for _, p := range t.mapping {
		out.Mapping = append(out.Mapping, ir.DiscriminatorMapping{Value: p.value, Field: p.field.name})
	}
	return out
}
