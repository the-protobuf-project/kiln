package openapi

import "github.com/the-protobuf-project/kiln/compiler/ir"

// alternatives works out the type of the schema n that has oneOf or anyOf.
func (c *compiler) alternatives(n *node, v *view, at place) typ {
	c.kindsOf(n) // before the branches that say nothing are taken out
	var left []union
	for _, u := range v.unions {
		if u = c.live(u); len(u.val.list) > 0 {
			left = append(left, u)
		}
	}
	v.unions = left
	own := v.shape()
	if len(left) == 0 || own != objects && own != anything&^nulls {
		for _, u := range left {
			c.rep.drop(u.at, u.key+" that only narrows a schema")
		}
		v.unions = nil
		return c.plain(n, v, at)
	}
	if bare := len(v.props) == 0 && v.extra == nil; bare && len(left) == 1 {
		if t, ok := c.alone(n, left[0], at); ok {
			return t
		}
	}
	for _, u := range left {
		if c.apart(u) {
			if u.tag != nil {
				c.rep.drop(u.tag.span, "a discriminator, which is a property of every branch")
			}
			continue
		}
		v.unions = nil // what the message then holds is not all there can be
		if len(v.props) == 0 {
			c.rep.unsupported(u.at, "any value", "the branches of this %s cannot be told apart", u.key)
			return wellKnown(anyValue)
		}
		c.rep.unsupported(u.at, "only the properties beside it", "the branches of this %s cannot be told apart", u.key)
	}
	return c.message(n, v, at)
}

// live returns u without the branches that are null, which only says that the
// value need not be there. One whose branches all only demand properties has
// none left: what it says is about which values are valid.
func (c *compiler) live(u union) union {
	out := &node{kind: list, span: u.val.span}
	demands := 0
	for _, b := range u.val.list {
		if c.kindsOf(b) == 0 {
			c.rep.drop(b.span, notNull)
			continue
		}
		if v := c.viewOf(b); v.shape() == anything&^nulls && len(v.required) > 0 && len(v.unions) == 0 {
			demands++
		}
		out.list = append(out.list, b)
	}
	if demands > 0 && demands == len(out.list) {
		c.rep.drop(u.at, u.key+" that only demands properties")
		out.list = nil
	}
	u.val = out
	return u
}

// alone returns the type of a schema that is nothing but the union u, when
// that is simpler than a message: the one branch, an enum of all values, or
// what all branches are.
func (c *compiler) alone(n *node, u union, at place) (typ, bool) {
	list := u.val.list
	if len(list) == 1 {
		return c.typeOf(list[0], at), true
	}
	var all kinds
	var values []*node
	closed := true
	for _, b := range list {
		all |= c.kindsOf(b)
		v := c.viewOf(b)
		if v.enum == nil || len(v.unions) > 0 {
			closed = false
			continue
		}
		for _, value := range v.enum.list {
			if note := comment(b); note != "" && len(v.enum.list) == 1 {
				value = &node{kind: value.kind, text: value.text, span: value.span, keys: []member{{key: "description", val: &node{kind: text, text: note}}}}
			}
			values = append(values, value)
		}
	}
	switch {
	case all == strings_ && closed:
		return c.enum(n, values, at), true
	case all == strings_:
		c.rep.count(CodeUnsupported, u.at, "the branches of "+u.key+" cannot be told apart when all are strings, so the API graph has a string")
		return scalar(ir.String), true
	case all&^(numbers|whole) == 0:
		c.rep.count(CodeUnsupported, u.at, "the branches of "+u.key+" cannot be told apart when all are numbers, so the API graph has a number")
		return c.number(&view{}, all == whole), true
	}
	return typ{}, false
}

// apart reports whether a value shows which branch of u it is. It does when
// the branches have different types of JSON, or when there is a discriminator.
// Two objects differ when a property tells them apart; see tagged. In a oneOf,
// where only one branch may fit, it is enough that one demands a property that
// the other does not have.
func (c *compiler) apart(u union) bool {
	list := u.val.list
	for i, a := range list {
		for _, b := range list[:i] {
			ka, kb := c.kindsOf(a), c.kindsOf(b)
			if ka&kb == 0 {
				continue
			}
			if ka != objects || kb != objects {
				return false
			}
			va, vb := c.viewOf(a), c.viewOf(b)
			if u.tag == nil && !c.tagged(va, vb) && !c.tagged(vb, va) && !(u.key == "oneOf" && (lacks(va, vb) || lacks(vb, va))) {
				return false
			}
		}
	}
	return true
}

// lacks reports whether b does not have a property that a demands.
func lacks(a, b *view) bool {
	for _, p := range a.props {
		if a.required[p.key] && b.prop(p.key) == nil {
			return true
		}
	}
	return false
}

// prop returns the schema of the property called key, or nil.
func (v *view) prop(key string) *node {
	for _, p := range v.props {
		if p.key == key {
			return p.val
		}
	}
	return nil
}
