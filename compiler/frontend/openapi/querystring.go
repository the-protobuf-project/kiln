package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// formType is the one media type that a parameter in the querystring can have.
const formType = "application/x-www-form-urlencoded"

// queryParams tells what an operation has for its query: the first parameter
// in the query, and the one in the querystring, which excludes each other.
type queryParams struct{ query, whole *node }

// note remembers the parameter p, which is in place, and reports it when the
// operation has one of both kinds, or two in the querystring.
func (q *queryParams) note(c *compiler, p *node, in string) {
	switch in {
	case "query":
		if q.query == nil {
			q.query = p
		}
	case "querystring":
		if q.whole != nil {
			c.rep.Errorf(CodeInvalid, p.span, "the operation has two parameters in the querystring, %s and %s: OpenAPI allows one", q.whole.str("name"), p.str("name"))
		}
		q.whole = p
	}
}

// check reports an operation that has parameters in the query and one in the
// querystring, as OpenAPI 3.2 forbids both.
func (q *queryParams) check(c *compiler) {
	if q.query != nil && q.whole != nil {
		c.rep.Errorf(CodeInvalid, q.query.span, "the parameter %s is in the query, and %s is in the querystring: OpenAPI 3.2 forbids both in one operation", q.query.str("name"), q.whole.str("name"))
	}
}

// querystring adds the parameter p, which is in the querystring of a document
// of the edition given, to the request message d: each property of its object
// schema is a field of the query. The properties that are objects or maps have
// no place in a query string, and are dropped.
func (c *compiler) querystring(edition string, d *decl, p *node) {
	c.unusedKeep(p, "a parameter", parameterKeys)
	name := p.str("name")
	fail := func(format string, args ...any) {
		c.rep.Errorf(CodeInvalid, p.span, "the parameter %s is in the querystring, "+format, append([]any{name}, args...)...)
	}
	switch {
	case edition != "3.2":
		fail("which OpenAPI 3.2 has, and this document is %s", edition)
		return
	case name == "":
		c.rep.Errorf(CodeInvalid, p.span, "a parameter needs a name, and in, which is one of path, query, header, cookie, querystring")
		return
	case p.get("schema") != nil || len(p.get("content").members()) != 1:
		fail("and needs one content, the form that holds the query, and no schema")
		return
	}
	media := p.get("content").members()[0]
	kind, _, _ := strings.Cut(strings.ToLower(media.key), ";")
	if strings.TrimSpace(kind) != formType {
		fail("and kiln reads only content of %s, not %s", formType, media.key)
		return
	}
	c.unused(media.val, "a media type", mediaKeys)
	schema := media.val.get("schema")
	if schema == nil {
		fail("and its content has no schema")
		return
	}
	last := c.end(schema)
	if last == nil {
		return
	}
	v := c.viewOf(last)
	if v.shape() != objects || len(v.props) == 0 {
		fail("and its schema must be an object with properties")
		return
	}
	for _, one := range v.props {
		c.formField(d, v, one)
	}
	for _, key := range []string{"description", "deprecated"} {
		if m, ok := p.find(key); ok {
			c.rep.Drop(m.at, key+" of a parameter in the querystring")
		}
	}
}

// formField adds the property one of the schema v of a querystring to d.
func (c *compiler) formField(d *decl, v *view, one prop) {
	if last := c.end(one.val); last != nil && c.viewOf(last).shape() == objects {
		c.rep.Drop(one.at, "a property of the querystring that is an object or a map")
		return
	}
	f := &field{name: lower.Snake(one.key), json: one.key, at: one.at, span: one.span, src: one.val, in: "querystring"}
	for _, other := range d.fields {
		if other.name == f.name {
			f.name += "_querystring"
		}
	}
	d.fields = append(d.fields, f)
	c.describe(f, one.val, place{parent: d, name: lower.Camel(one.key), at: one.at, span: one.span})
	if v.required[one.key] && !f.behavior.Has(ir.OutputOnly) {
		f.behavior |= ir.Required
	}
}
