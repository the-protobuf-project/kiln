package openapi

import (
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// The messages of protobuf that stand for what has no shape of its own.
const (
	anyValue  = "google.protobuf.Value"
	anyObject = "google.protobuf.Struct"
	nothing   = "google.protobuf.Empty"
	timestamp = "google.protobuf.Timestamp"
)

// typ is what a schema holds: the type of a field.
type typ struct {
	scalar ir.Scalar
	card   ir.Cardinality
	// decl is the message or the enum, and known the name of one of protobuf's
	// instead.
	decl  *decl
	known string
}

// wellKnown returns the type of a message of protobuf.
func wellKnown(name string) typ { return typ{scalar: ir.MessageType, card: ir.Optional, known: name} }

// scalar returns the type of a single value. It always has presence: a member
// that is not in the JSON differs from one that is zero.
func scalar(s ir.Scalar) typ { return typ{scalar: s, card: ir.Optional} }

// place is where a schema is written, for one that has no name of its own.
type place struct {
	parent *decl // the message around it, or nil
	name   string
	// at is where the name is written, if it is, and span what the
	// declaration covers.
	at, span source.Span
}

// formats gives the type of a string or a number with a format. A format that
// is not here says more than the graph can.
var formats = map[string]ir.Scalar{
	"byte": ir.Bytes, "binary": ir.Bytes, "password": ir.String,
	"int32": ir.Int32, "int64": ir.Int64, "int8": ir.Int32, "int16": ir.Int32,
	"uint8": ir.Uint32, "uint16": ir.Uint32, "uint32": ir.Uint32, "uint64": ir.Uint64,
	"float": ir.Float, "double": ir.Double,
}

// strip goes from a schema that only stands for another one to that one: along
// a $ref, or an allOf with one part that says anything. chain is the schemas
// on the way, the last one being what it came to, which is nil after an error.
func (c *compiler) strip(n *node) (chain []*node, last *node) {
	seen := map[*node]bool{}
	for {
		if seen[n] {
			at := n.span
			if ref := n.get("$ref"); ref != nil {
				at = ref.span
			}
			c.rep.Errorf(CodeCycle, at, "this schema is defined as itself")
			return chain, nil
		}
		seen[n] = true
		chain = append(chain, n)
		if n.is("nullable") {
			c.hold(n.get("nullable"), notNull)
		}
		next := n
		if ref := n.get("$ref"); ref != nil && n.get("allOf") == nil && !shaped(n) {
			if next = c.resolve(n); next == nil {
				return chain, nil
			}
		} else if _, own := c.named[n]; !own && ref == nil && !shaped(n) {
			next = only(n)
		} else {
			return chain, n
		}
		if next == n && n.get("$ref") == nil {
			return chain, n // an allOf whose only part says nothing more
		}
		c.unusedKeep(n, "a schema", schemaKeys)
		n = next
	}
}

// shaped reports whether n itself says what its value holds, and not only
// that it is an object.
func shaped(n *node) bool {
	for _, m := range n.keys {
		if shaping[m.key] && m.val.kind != null {
			return true
		}
	}
	return false
}

// only returns the one part of the allOf of n that says what it holds, or n
// when there is another number of them.
func only(n *node) *node {
	found := n
	for _, part := range n.get("allOf").items() {
		if part.get("$ref") == nil && part.get("allOf") == nil && part.get("type") == nil && !shaped(part) {
			continue
		}
		if found != n {
			return n
		}
		found = part
	}
	return found
}

// end returns what strip comes to from n. It is kept, so that a long chain of
// schemas that each stand for the next is followed once and not once for each.
func (c *compiler) end(n *node) *node {
	if last, ok := c.ends[n]; ok {
		return last
	}
	chain, last := c.strip(n)
	for _, one := range chain {
		c.ends[one] = last
	}
	return last
}

// typeOf returns the type of the schema n, which is written at the place at.
func (c *compiler) typeOf(n *node, at place) typ {
	if t, done := c.types[n]; done {
		return t // also of every schema on the way to the one it stands for
	}
	chain, last := c.strip(n)
	if last == nil {
		return wellKnown(anyValue)
	}
	if t, done := c.types[last]; done {
		return t
	}
	if c.busy[last] {
		c.rep.Errorf(CodeCycle, last.span, "this schema is defined as itself")
		return wellKnown(anyValue)
	}
	c.busy[last] = true
	t := c.work(last, at)
	delete(c.busy, last)
	for _, one := range chain {
		c.types[one] = t
	}
	return t
}

// single returns the type of n where there can only be one value: in a list,
// in a map, and in a oneof. A list or a map then gets a message around it. So
// does a list that is being worked out, which is one that holds itself.
func (c *compiler) single(n *node, at place) typ {
	c.site(n)
	last := c.end(n)
	if last == nil {
		return wellKnown(anyValue)
	}
	if !c.busy[last] {
		if t := c.typeOf(n, at); t.card != ir.Repeated && t.card != ir.Map {
			return t
		}
	}
	return c.wrapper(last, at)
}
