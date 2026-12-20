package graphql

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// An introspection result is what a server answers to the introspection
// query. introspect turns it into the definitions that the parser makes of
// the same schema written as text, so that all that follows is one code. The
// places are those of the JSON.

// isIntrospection reports whether the file called name is JSON, which the
// driver only gives to this package when it is an introspection result.
func isIntrospection(name string) bool { return strings.HasSuffix(strings.ToLower(name), ".json") }

// intro is the reading of one result.
type intro struct {
	file   *source.File
	rep    *report
	failed bool
}

// builtinScalars are the scalars that every schema has, and no definition
// says.
var builtinScalars = map[string]bool{"Int": true, "Float": true, "String": true, "Boolean": true, "ID": true}

// introspect returns the definitions of the result in f, and false after an
// error, which it reports.
func introspect(f *source.File, rep *report) ([]*definition, bool) {
	root := parseJSON(f, rep)
	if root == nil {
		return nil, false
	}
	c := &intro{file: f, rep: rep}
	sch := root.get("__schema")
	if sch == nil {
		sch = root.get("data").get("__schema")
	}
	if sch == nil || sch.kind != jObject {
		c.bad(root, "this is JSON, and it is no introspection result: it has no __schema, and no data with one")
		return nil, false
	}
	out := []*definition{c.schema(sch)}
	for _, t := range c.list(sch, "types", "the schema") {
		if d := c.typeDef(t); d != nil {
			out = append(out, d)
		}
	}
	for _, t := range c.list(sch, "directives", "the schema") {
		if d := c.directiveDef(t); d != nil {
			out = append(out, d)
		}
	}
	return out, !c.failed
}

// span returns the place of n.
func (c *intro) span(n *jnode) source.Span {
	return source.Span{File: c.file.Path, Start: c.file.Pos(n.start), End: c.file.Pos(n.end)}
}

// bad reports that the result is not what an introspection result is, at n.
func (c *intro) bad(n *jnode, format string, args ...any) {
	if !c.failed {
		c.rep.Errorf(CodeInvalid, c.span(n), format, args...)
	}
	c.failed = true
}

// schema returns the definition of the schema, with its roots.
func (c *intro) schema(sch *jnode) *definition {
	d := &definition{form: schemaForm, name: name{text: "schema", span: c.span(sch)}, span: c.span(sch), desc: c.desc(sch)}
	for i, op := range ops {
		t := sch.get(op + "Type")
		if t == nil || t.kind == jNull {
			continue
		}
		d.roots = append(d.roots, root{op: name{text: ops[i], span: c.span(t)}, typ: c.name(t, "name", "the root of "+op)})
	}
	return d
}

// desc returns the description of n, or nil when it has none.
func (c *intro) desc(n *jnode) *name {
	v := n.get("description")
	switch {
	case v == nil || v.kind == jNull || v.kind == jString && v.text == "":
		return nil
	case v.kind != jString:
		c.bad(v, "a description must be a string")
		return nil
	}
	return &name{text: v.text, span: c.span(v)}
}

// name returns the string at key of obj, which must be the name of something.
func (c *intro) name(obj *jnode, key, of string) name {
	v := obj.get(key)
	switch {
	case v == nil || v.kind == jNull:
		c.bad(obj, "%s has no %s", of, key)
		return name{}
	case v.kind != jString:
		c.bad(v, "the %s of %s must be a string", key, of)
		return name{}
	case !validName(v.text):
		c.bad(v, "%q is no name in GraphQL: it is made of letters, digits and _, and starts with no digit", v.text)
		return name{}
	}
	return name{text: v.text, span: c.span(v)}
}

// validName reports whether s is a name of GraphQL.
func validName(s string) bool {
	for i := range len(s) {
		if !nameStart(s[i]) && !(i > 0 && digit(s[i])) {
			return false
		}
	}
	return s != ""
}

// list returns the items of the array at key of obj, which is nil when the
// array is not there or null. Each item must be an object.
func (c *intro) list(obj *jnode, key, of string) []*jnode {
	v := obj.get(key)
	if v == nil || v.kind == jNull {
		return nil
	}
	if v.kind != jArray {
		c.bad(v, "the %s of %s must be an array", key, of)
		return nil
	}
	for _, it := range v.items {
		if it.kind != jObject {
			c.bad(it, "an item of %s of %s must be an object", key, of)
			return nil
		}
	}
	return v.items
}
