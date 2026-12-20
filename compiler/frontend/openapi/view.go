package openapi

// view is everything that a schema says about its value, with what it refers
// to and the parts of its allOf taken together.
type view struct {
	props    []prop
	required map[string]bool
	demands  []*node // what is in required, as it is written
	// types holds the types that are named, and all is what every part allows.
	types  kinds
	all    kinds
	enum   *node // a list, or one value for a const
	items  *node
	extra  *node // additionalProperties, when it is a schema
	closed bool  // additionalProperties is false
	format *node
	// nulls holds what says that the value may be null: a nullable that is
	// true, null among the types, a branch that is null.
	nulls []*node
	// unions holds each oneOf and anyOf.
	unions []union
	// words holds the last value of every other keyword, such as minLength.
	words map[string]member
}

// prop is one property.
type prop struct {
	member
	// owner is the schema with a name that the property is written in, when
	// that is not the one that is looked at.
	owner *node
}

// union is one oneOf or anyOf.
type union struct {
	member
	// tag is the discriminator beside it, or nil.
	tag *node
}

// viewOf returns the view of n, which is made once.
func (c *compiler) viewOf(n *node) *view {
	if v := c.views[n]; v != nil {
		return v
	}
	v := &view{required: map[string]bool{}, all: anything, words: map[string]member{}}
	c.views[n] = v
	c.collect(v, n, nil, map[*node]bool{})
	return v
}

// collect adds what n says to v. owner is the schema with a name that n is
// part of, or nil for the one that v is about. What was seen is not looked at
// again, which also ends a schema that is part of itself.
func (c *compiler) collect(v *view, n, owner *node, seen map[*node]bool) {
	if n == nil || seen[n] {
		return
	}
	seen[n] = true
	if n.kind == boolean {
		return // true allows everything, and so would the graph for false
	}
	if !c.expect(n, "a schema", object) {
		return
	}
	c.unusedKeep(n, "a schema", schemaKeys)
	if n.get("$ref") != nil {
		if to := c.resolve(n); to != nil {
			c.collect(v, to, to, seen)
		}
	}
	if parts := n.get("allOf"); c.expect(parts, "allOf", list) {
		for _, part := range parts.items() {
			c.collect(v, part, owner, seen)
		}
	}
	for _, m := range n.members() {
		c.keyword(v, n, m, owner)
	}
}

// keyword adds one keyword of the schema n to v.
func (c *compiler) keyword(v *view, n *node, m member, owner *node) {
	switch m.key {
	case "type":
		types := c.typeNames(m.val)
		v.types |= types &^ nulls
		v.all &= types | nulls
		if m.val.kind == list {
			for _, name := range m.val.list {
				if name.text == "null" || name.kind == null {
					v.nulls = append(v.nulls, name)
				}
			}
		}
	case "properties":
		if c.expect(m.val, "properties", object) {
			for _, p := range m.val.members() {
				c.property(v, prop{p, owner})
			}
		}
	case "required":
		if c.expect(m.val, "required", list) {
			for _, name := range m.val.list {
				v.required[name.text] = true
				v.demands = append(v.demands, name)
			}
		}
	case "items":
		v.items = m.val
	case "enum":
		if c.expect(m.val, "enum", list) {
			v.enum = m.val
		}
	case "const":
		v.enum = &node{kind: list, span: m.val.span, list: []*node{m.val}}
	case "additionalProperties":
		switch {
		case m.val.kind != boolean:
			v.extra = m.val
		case m.val.text == "false":
			v.closed = true
			c.rep.Drop(m.span, "additionalProperties: false")
		}
	case "format":
		v.format = m.val
	case "oneOf", "anyOf":
		if c.expect(m.val, m.key, list) {
			tag := n.get("discriminator")
			c.hold(tag, "a discriminator, which is a property of every branch")
			v.unions = append(v.unions, union{m, tag})
		}
	case "prefixItems":
		c.rep.Unsupported(m.at, "a list of any values", "a list whose elements each have a schema of their own")
	case "nullable":
		if m.val.text == "true" {
			c.hold(m.val, notNull)
			v.nulls = append(v.nulls, m.val)
		}
	default:
		v.words[m.key] = m
	}
}

// property adds p to v. A property that several parts of an allOf have must
// fit all of them, so it becomes an allOf of what they say.
func (c *compiler) property(v *view, p prop) {
	for i, old := range v.props {
		if old.key != p.key {
			continue
		}
		left := 1000
		if same(old.val, p.val, &left) {
			return
		}
		if c.kindsOf(old.val)&c.kindsOf(p.val) == 0 {
			c.rep.Add(conflict(p, old))
		} else {
			both := &node{kind: list, span: p.val.span, list: []*node{old.val, p.val}}
			p.val = newObject(p.val.span, []member{{key: "allOf", at: p.at, span: p.span, val: both}})
		}
		v.props[i] = p
		return
	}
	v.props = append(v.props, p)
}
