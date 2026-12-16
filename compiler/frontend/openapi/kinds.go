package openapi

import "github.com/the-protobuf-project/kiln/compiler/diag"

// kinds is a set of the types that JSON has.
type kinds uint8

const (
	nulls kinds = 1 << iota
	booleans
	numbers
	strings_
	lists
	objects
	// whole is added to numbers when they have no fraction.
	whole

	anything = nulls | booleans | numbers | strings_ | lists | objects | whole
)

// notNull names what nullable says.
const notNull = "null as something else than a value that is not there"

// typeNames returns the types that the keyword type names.
func (c *compiler) typeNames(n *node) kinds {
	var out kinds
	names := n.list
	if n.kind != list {
		names = []*node{n}
	}
	for _, name := range names {
		switch name.text {
		case "null":
			out |= nulls
			if n.kind == list {
				c.rep.Drop(name.span, notNull)
			}
		case "boolean":
			out |= booleans
		case "number":
			out |= numbers | whole
		case "integer":
			out |= whole
		case "string":
			out |= strings_
		case "array":
			out |= lists
		case "object":
			out |= objects
		default:
			if name.kind == null { // written as null and not as "null"
				out |= nulls
				continue
			}
			c.rep.Errorf(CodeInvalid, name.span, "%q is no type: it is one of array, boolean, integer, null, number, object and string", name.text)
		}
	}
	return out
}

// kindsOf returns the types that a value of the schema n can have besides
// null, which counts as no value.
func (c *compiler) kindsOf(n *node) kinds {
	if k, ok := c.kinds[n]; ok {
		return k
	}
	c.kinds[n] = anything // of a schema that is part of itself
	v := c.viewOf(n)
	out := v.shape()
	for _, u := range v.unions {
		var any kinds
		for _, branch := range u.val.list {
			any |= c.kindsOf(branch)
		}
		if any != 0 {
			out &= any
		}
	}
	c.kinds[n] = out
	return out
}

// shape returns the types that v allows, leaving out null. Where it names
// none, other keywords tell: a schema with properties is about an object.
func (v *view) shape() kinds {
	if v.all&^nulls == 0 {
		return 0 // only null, or nothing at all
	}
	if v.types != 0 {
		return v.all &^ nulls
	}
	switch {
	case v.enum != nil:
		var out kinds
		for _, value := range v.enum.list {
			out |= kindOf(value)
		}
		return out
	case len(v.props) > 0 || v.extra != nil || v.closed:
		return objects
	case v.items != nil:
		return lists
	case v.format != nil && formats[v.format.text] != 0, v.words["contentEncoding"].val != nil:
		return strings_
	}
	return anything &^ nulls
}

// kindOf returns the type of the value n, or 0 for null.
func kindOf(n *node) kinds {
	return [...]kinds{0, booleans, numbers | whole, strings_, lists, objects}[n.kind]
}

// same reports whether two nodes say the same. left is how many nodes may
// still be looked at: an alias of YAML can make a few lines stand for a great
// many, and then it gives up and says no.
func same(a, b *node, left *int) bool {
	if a == b {
		return true
	}
	*left--
	if *left < 0 || a.kind != b.kind || a.text != b.text || len(a.list) != len(b.list) || len(a.keys) != len(b.keys) {
		return false
	}
	for i := range a.list {
		if !same(a.list[i], b.list[i], left) {
			return false
		}
	}
	for _, m := range a.keys {
		other, ok := b.find(m.key)
		if !ok || !same(m.val, other.val, left) {
			return false
		}
	}
	return true
}

// conflict says that no value fits both a property and an earlier one.
func conflict(now, old prop) diag.Diagnostic {
	return diag.New(CodeConflict, diag.Warning, now.at, "no value of %s fits every part of this allOf", now.key).
		WithLabel(old.at, "it is something else here").
		WithNote("the API graph has the later one")
}
