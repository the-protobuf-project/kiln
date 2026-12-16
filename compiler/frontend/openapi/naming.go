package openapi

import (
	"cmp"
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// names gives everything its full name. Two things can want the same one, such
// as the schemas pet and Pet, or a schema and the request of a method. Who is
// written as the graph calls it gets the name, then who comes first. The
// others get a number after theirs, and that is reported.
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
		want := lower.Camel(d.name)
		if free := httpName(want); d.made && taken[c.scope(d.span)+"."+want] && free != want {
			want = free
		}
		c.name(d, c.scope(d.span), want, taken)
	}
	for _, s := range c.services {
		s.full = c.claim(s.file.scope, s.name, place{name: s.name, at: s.at, span: s.span}, taken)
		for _, m := range s.methods {
			m.full = c.claim(s.full, m.name, m.place, taken)
		}
	}
}

// httpName returns the second choice for the name of the request or the
// response of a method. APIs often have a schema CreatePetRequest, which is
// the body and not all of the request.
func httpName(name string) string {
	for _, end := range []string{"Request", "Response"} {
		if start, ok := strings.CutSuffix(name, end); ok {
			return start + "Http" + end
		}
	}
	return name
}

// scope returns the package that what is at a place is named in.
func (c *compiler) scope(at source.Span) string { return c.byName[at.File].scope }

// claim returns the full name of something in scope that wants to be called
// name, and reports when it has to be another.
func (c *compiler) claim(scope, name string, at place, taken map[string]bool) string {
	got := lower.Unique(name, func(s string) bool { return taken[scope+"."+s] })
	if got != name {
		where := at.at
		if !where.IsValid() {
			where = at.span
		}
		c.rep.Add(diag.New(CodeRenamed, diag.Note, where, "this is called %s in the API graph, since %s is taken", got, name))
	}
	taken[scope+"."+got] = true
	return scope + "." + got
}

// name names d and all that is in it.
func (c *compiler) name(d *decl, scope, want string, taken map[string]bool) {
	d.full = c.claim(scope, want, d.place, taken)
	numbers := map[int32]bool{}
	if d.isEnum {
		short := d.full[strings.LastIndexByte(d.full, '.')+1:]
		values := slices.Clone(d.values)
		slices.SortStableFunc(values, func(a, b *value) int { return cmp.Compare(a.json, b.json) })
		for _, v := range values {
			v.assigned = c.claim(scope, lower.ValueName(short, v.json), place{at: v.span}, taken)
			v.number = lower.Number(v.assigned[len(scope)+1:], numbers)
		}
		return
	}
	fields := slices.Clone(d.fields)
	slices.SortStableFunc(fields, func(a, b *field) int {
		plain := func(f *field) int {
			if f.json == f.name {
				return 0
			}
			return 1
		}
		return cmp.Or(cmp.Compare(plain(a), plain(b)), cmp.Compare(a.json, b.json), cmp.Compare(a.name, b.name))
	})
	for _, f := range fields {
		f.name = c.claim(d.full, f.name, place{at: f.at, span: f.span}, taken)[len(d.full)+1:]
	}
	slices.SortStableFunc(fields, func(a, b *field) int { return cmp.Compare(a.name, b.name) })
	for _, f := range fields {
		f.number = lower.Number(f.name, numbers)
	}
	for i, name := range d.oneofs {
		d.oneofs[i] = lower.Unique(name, func(s string) bool { return taken[d.full+"."+s] })
		taken[d.full+"."+d.oneofs[i]] = true
	}
	for _, n := range inOrder(d.nested) {
		c.name(n, d.full, lower.Camel(n.name), taken)
	}
}

// inOrder returns decls as they are in their file.
func inOrder(decls []*decl) []*decl {
	out := slices.Clone(decls)
	slices.SortStableFunc(out, func(a, b *decl) int { return cmp.Compare(a.span.Start.Offset, b.span.Start.Offset) })
	return out
}
