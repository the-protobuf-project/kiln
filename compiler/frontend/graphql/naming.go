package graphql

import (
	"cmp"
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// names gives everything its full name, as the OpenAPI front end does. Two
// things can want the same one, such as a type CreateUserRequest and the
// request of the field createUser. A type that is written as the graph calls
// it gets the name, then one written otherwise, such as user_profile, then a
// message that nobody wrote. The others get a number after theirs, and that is
// reported.
func (c *compiler) names() {
	taken := map[string]bool{}
	top := slices.Clone(c.decls)
	rank := func(d *decl) int {
		switch {
		case d.made:
			return 2
		case lower.Camel(d.name) != d.name:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(top, func(a, b *decl) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.span.File, b.span.File), cmp.Compare(a.span.Start.Offset, b.span.Start.Offset))
	})
	for _, d := range top {
		c.name(d, c.scope, lower.Camel(d.name), taken)
	}
	for _, s := range c.services {
		s.full = c.claim(c.scope, s.name, s.at, taken)
		for _, m := range s.methods {
			m.full = c.claim(s.full, m.name, m.at, taken)
		}
	}
	for _, t := range c.order {
		if t.form == scalarForm {
			t.full = c.claim(c.scope, lower.Camel(t.name), t.def.name.span, taken)
		}
	}
}

// claim returns the full name of something in scope that wants to be called
// name, and reports when it has to be another.
func (c *compiler) claim(scope, name string, at source.Span, taken map[string]bool) string {
	got := lower.Unique(name, func(s string) bool { return taken[scope+"."+s] })
	if got != name {
		c.rep.Add(diag.New(CodeRenamed, diag.Note, at, "this is called %s in the API graph, since %s is taken", got, name))
	}
	taken[scope+"."+got] = true
	return scope + "." + got
}

// name names d and all that is in it, and numbers its fields or values. A
// number comes from the name alone, as docs/graphql.md says.
func (c *compiler) name(d *decl, scope, want string, taken map[string]bool) {
	d.full = c.claim(scope, want, d.at, taken)
	numbers := map[int32]bool{}
	if d.isEnum {
		short := d.full[strings.LastIndexByte(d.full, '.')+1:]
		values := slices.Clone(d.values)
		slices.SortStableFunc(values, func(a, b *outValue) int { return cmp.Compare(a.json, b.json) })
		for _, v := range values {
			v.assigned = c.claim(scope, lower.ValueName(short, v.json), v.at, taken)
			v.number = lower.Number(v.assigned[len(scope)+1:], numbers)
		}
		return
	}
	c.nameFields(d.full, d.fields, taken)
	for _, f := range d.fields {
		if len(f.args) > 0 {
			c.nameFields(d.full+"."+f.name, f.args, taken)
		}
	}
	for i, name := range d.oneofs {
		d.oneofs[i] = lower.Unique(name, func(s string) bool { return taken[d.full+"."+s] })
		taken[d.full+"."+d.oneofs[i]] = true
	}
	for _, n := range inOrder(d.nested) {
		c.name(n, d.full, lower.Camel(n.name), taken)
	}
}

// nameFields names the fields in the scope, then numbers them.
func (c *compiler) nameFields(scope string, list []*outField, taken map[string]bool) {
	numbers := map[int32]bool{}
	fields := slices.Clone(list)
	slices.SortStableFunc(fields, func(a, b *outField) int {
		plain := func(f *outField) int {
			if f.json == f.name {
				return 0
			}
			return 1
		}
		return cmp.Or(cmp.Compare(plain(a), plain(b)), cmp.Compare(a.json, b.json), cmp.Compare(a.name, b.name))
	})
	for _, f := range fields {
		at := f.at
		if !at.IsValid() {
			at = f.span
		}
		f.name = c.claim(scope, f.name, at, taken)[len(scope)+1:]
	}
	slices.SortStableFunc(fields, func(a, b *outField) int { return cmp.Compare(a.name, b.name) })
	for _, f := range fields {
		f.number = lower.Number(f.name, numbers)
	}
}

// inOrder returns decls as they are in their files.
func inOrder(decls []*decl) []*decl {
	out := slices.Clone(decls)
	slices.SortStableFunc(out, func(a, b *decl) int {
		return cmp.Or(cmp.Compare(a.span.File, b.span.File), cmp.Compare(a.span.Start.Offset, b.span.Start.Offset))
	})
	return out
}
