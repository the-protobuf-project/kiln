package graphql

import "github.com/the-protobuf-project/kiln/compiler/source"

// ops lists the kinds of operation, in the order their services come.
var ops = []string{"query", "mutation", "subscription"}

// rootTypes finds the root type of each kind of operation: what the schema
// says, or else the object types called Query, Mutation and Subscription.
func (c *compiler) rootTypes() {
	var def *definition
	for _, d := range c.schema {
		switch {
		case !d.extend && def != nil:
			c.rep.duplicate(d.name.span, def.name.span, "the schema is defined twice")
		case !d.extend:
			def = d
		}
	}
	// Without a definition, an extension extends the schema of the default
	// roots, as graphql-js takes it. Subgraphs of Apollo Federation 2 start
	// with "extend schema @link(...)" and define no schema.
	if def == nil {
		for _, op := range ops {
			if t := c.types[defaultRoots[op]]; t != nil && t.form == objectForm {
				c.roots[op] = t
			}
		}
	}
	seen := map[string]source.Span{}
	for _, d := range c.schema {
		for _, r := range d.roots {
			if first, ok := seen[r.op.text]; ok {
				c.rep.duplicate(r.op.span, first, "the schema names the root of %s twice", r.op.text)
				continue
			}
			seen[r.op.text] = r.op.span
			t := c.types[r.typ.text]
			switch {
			case t == nil:
				c.rep.Errorf(CodeUndefined, r.typ.span, "there is no type %s", r.typ.text)
			case t.form != objectForm:
				c.rep.Errorf(CodeInvalid, r.typ.span, "%s is %s, and the root of an operation must be an object type", t.name, t.form)
			default:
				c.roots[r.op.text] = t
			}
		}
	}
	if _, ok := seen["query"]; def != nil && !ok {
		c.rep.Errorf(CodeInvalid, def.name.span, "the schema names no root of query, and the spec asks for one")
	}
	for _, op := range ops {
		t := c.roots[op]
		if t == nil {
			continue
		}
		if t.op != "" {
			c.rep.Errorf(CodeInvalid, t.def.name.span, "%s is the root of both %s and %s, and the spec asks for one type each", t.name, t.op, op)
			continue
		}
		t.op = op
	}
}

// defaultRoots gives the name of the root type of an operation when the schema
// does not say it.
var defaultRoots = map[string]string{"query": "Query", "mutation": "Mutation", "subscription": "Subscription"}
