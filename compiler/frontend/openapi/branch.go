package openapi

import "github.com/the-protobuf-project/kiln/compiler/ir"

// tagged reports whether a property of a tells it from b: one that a demands
// with a fixed value, such as "type" or "deleted", and that b demands with
// another, or does not have.
func (c *compiler) tagged(a, b *view) bool {
	for _, p := range a.props {
		here := c.values(p.val)
		if !a.required[p.key] || len(here) == 0 {
			continue
		}
		other := b.prop(p.key)
		if other == nil {
			return true
		}
		there := c.values(other)
		shared := len(there) == 0 || !b.required[p.key]
		for value := range here {
			shared = shared || there[value]
		}
		if !shared {
			return true
		}
	}
	return false
}

// values returns the only values that n allows, or nil.
func (c *compiler) values(n *node) map[string]bool {
	_, last := c.strip(n)
	if last == nil {
		return nil
	}
	v := c.viewOf(last)
	if v.enum == nil {
		return nil
	}
	out := map[string]bool{}
	for _, value := range v.enum.list {
		out[value.text] = true
	}
	return out
}

// branches adds a oneof to d with a field for each branch of u. Such a field
// has no key in JSON: its value stands where the message does.
func (c *compiler) branches(d *decl, u union) {
	d.oneofs = append(d.oneofs, "one_of")
	for _, b := range u.val.list {
		name := c.branchName(b, u.tag)
		f := &field{name: name, span: b.span, oneof: uint32(len(d.oneofs)), comment: comment(b)}
		if ref := b.get("$ref"); ref != nil {
			f.at = ref.span
		}
		f.typ = c.single(b, place{parent: d, name: camel(name), span: b.span})
		d.fields = append(d.fields, f)
	}
}

// branchName names the field of a branch: after the schema that it refers to,
// its title, the value that tells it apart, or else what type it has.
func (c *compiler) branchName(b, tag *node) string {
	_, last := c.strip(b)
	if name, ok := c.named[last]; ok && last != nil {
		return snake(name.name)
	}
	if title := b.str("title"); legible(title) {
		return snake(title)
	}
	v := c.viewOf(b)
	for _, p := range v.props {
		if want := tag.str("propertyName"); want != "" && want != p.key || !v.required[p.key] {
			continue
		}
		if only := c.values(p.val); len(only) == 1 {
			for value := range only {
				return snake(value)
			}
		}
	}
	switch c.kindsOf(b) {
	case strings_:
		return "string_value"
	case numbers | whole, whole:
		return "number_value"
	case booleans:
		return "bool_value"
	case lists:
		return "list_value"
	case objects:
		return "object_value"
	}
	return "value"
}

// several works out the type of a schema that allows several types of JSON, as
// if it were a oneOf of schemas that each allow one.
func (c *compiler) several(n *node, v *view, at place) typ {
	u := union{member: member{key: "oneOf", at: n.span, span: n.span}}
	u.val = &node{kind: list, span: n.span}
	for _, one := range []struct {
		is   kinds
		name string
	}{{strings_, "string"}, {numbers, "number"}, {whole, "integer"}, {booleans, "boolean"}, {lists, "array"}, {objects, "object"}} {
		if v.shape()&one.is == 0 || one.is == whole && v.shape()&numbers != 0 {
			continue
		}
		branch := []member{{key: "type", val: &node{kind: text, text: one.name, span: n.span}}}
		for _, m := range n.keys {
			if m.key != "type" && m.key != "title" && m.key != "description" {
				branch = append(branch, m)
			}
		}
		u.val.list = append(u.val.list, newObject(n.span, branch))
	}
	return c.message(n, &view{unions: []union{u}}, at)
}

// enum returns the enum of the strings in values.
func (c *compiler) enum(n *node, values []*node, at place) typ {
	var kept []*value
	seen := map[string]bool{}
	for _, one := range values {
		if one.kind == null || one.kind == list || one.kind == object || seen[one.text] {
			continue
		}
		seen[one.text] = true
		kept = append(kept, &value{json: one.text, span: one.span, comment: one.str("description")})
	}
	if len(kept) == 0 {
		return scalar(ir.String)
	}
	d, fresh := c.declare(c.byNode, n, at, true)
	if fresh {
		d.values = kept
	}
	return typ{scalar: ir.EnumType, card: ir.Optional, decl: d}
}
