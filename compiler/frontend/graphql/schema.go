package graphql

import (
	"cmp"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// typeDef is one named type, with what its extensions add.
type typeDef struct {
	form    form
	name    string
	def     *definition // nil for a built-in scalar
	exts    []*definition
	builtin bool
	// What the definition and its extensions say, in that order.
	fields     []*field
	implements []name
	directives []*directive
	members    []name
	values     []*enumValue
	// op is "query", "mutation" or "subscription" for a root type.
	op   string
	decl *decl
	full string // the full name of a custom scalar
}

// input reports whether t can be the type of an argument or an input field.
func (t *typeDef) input() bool {
	return t.form == scalarForm || t.form == enumForm || t.form == inputForm
}

// scalars are the scalars that every schema has.
var scalars = []string{"Int", "Float", "String", "Boolean", "ID"}

// collect puts the definitions of all files together into one schema. A type
// can be extended in a file that comes before the one that defines it.
func (c *compiler) collect() {
	for _, s := range scalars {
		c.types[s] = &typeDef{form: scalarForm, name: s, builtin: true}
	}
	for _, d := range prelude {
		c.directives[d.name.text] = d
	}
	var exts []*definition
	for _, f := range c.files {
		for _, d := range f.defs {
			switch {
			case d.form == schemaForm:
				c.schema = append(c.schema, d)
			case d.extend:
				exts = append(exts, d)
			case d.form == directiveForm:
				c.directive(d)
			default:
				c.define(d)
			}
		}
	}
	for _, d := range exts {
		c.extend(d)
	}
	for _, t := range c.order {
		c.gather(t)
	}
	c.rootTypes()
}

// reserved reports a name that starts with two underscores, which only the
// types and fields of introspection have.
func (c *compiler) reserved(n name) {
	if strings.HasPrefix(n.text, "__") {
		c.rep.Errorf(CodeInvalid, n.span, "a name that starts with __ is kept for introspection")
	}
}

// define adds a type.
func (c *compiler) define(d *definition) {
	c.reserved(d.name)
	if t := c.types[d.name.text]; t != nil {
		switch {
		case t.builtin && d.form == scalarForm:
			// Some tools write the built-in scalars down. They mean nothing more.
		case t.builtin:
			c.rep.Errorf(CodeDuplicate, d.name.span, "%s is a built-in scalar", d.name.text)
		default:
			c.rep.duplicate(d.name.span, t.def.name.span, "the type %s is defined twice", d.name.text)
		}
		return
	}
	t := &typeDef{form: d.form, name: d.name.text, def: d}
	c.types[t.name] = t
	c.order = append(c.order, t)
}

// directive adds the definition of a directive. One of the spec's own may be
// written down, which changes nothing.
func (c *compiler) directive(d *definition) {
	c.reserved(d.name)
	old := c.directives[d.name.text]
	switch {
	case old == nil:
		c.directives[d.name.text] = d
		c.arguments(&field{args: d.fields})
	case builtin(old):
	default:
		c.rep.duplicate(d.name.span, old.name.span, "the directive @%s is defined twice", d.name.text)
	}
}

// extend adds an extension to its type.
func (c *compiler) extend(d *definition) {
	t := c.types[d.name.text]
	switch {
	case t == nil:
		c.rep.Errorf(CodeUndefined, d.name.span, "there is no type %s to extend", d.name.text)
	case t.builtin:
		c.rep.Errorf(CodeInvalid, d.name.span, "%s is a built-in scalar, and cannot be extended", d.name.text)
	case t.form != d.form:
		c.rep.Add(invalid(d.name.span, "%s is %s, and this extends it as %s", t.name, t.form, d.form).WithLabel(t.def.name.span, "defined here"))
	default:
		t.exts = append(t.exts, d)
	}
}

// gather puts together what the definition of t and its extensions say. A
// name that two of them have is an error.
func (c *compiler) gather(t *typeDef) {
	seen := map[string]source.Span{}
	once := func(n name, what string) bool {
		c.reserved(n)
		if first, ok := seen[n.text]; ok {
			c.rep.duplicate(n.span, first, "%s %s is there twice", what, n.text)
			return false
		}
		seen[n.text] = n.span
		return true
	}
	for _, d := range append([]*definition{t.def}, t.exts...) {
		t.directives = append(t.directives, d.directives...)
		for _, f := range d.fields {
			if once(f.name, "the field") {
				t.fields = append(t.fields, f)
				c.arguments(f)
			}
		}
		for _, n := range d.implements {
			if once(n, "the interface") {
				t.implements = append(t.implements, n)
			}
		}
		for _, n := range d.members {
			if once(n, "the member") {
				t.members = append(t.members, n)
			}
		}
		for _, v := range d.values {
			if once(v.name, "the value") {
				t.values = append(t.values, v)
			}
		}
	}
	if len(t.fields)+len(t.members)+len(t.values) == 0 && t.form != scalarForm {
		what := map[form]string{unionForm: "member", enumForm: "value"}[t.form]
		c.rep.Errorf(CodeInvalid, t.def.name.span, "%s has nothing in it, and the spec asks for one %s at least", t.name, cmp.Or(what, "field"))
	}
}

// arguments checks that no two arguments of f have one name.
func (c *compiler) arguments(f *field) {
	seen := map[string]source.Span{}
	for _, a := range f.args {
		c.reserved(a.name)
		if first, ok := seen[a.name.text]; ok {
			c.rep.duplicate(a.name.span, first, "the argument %s is there twice", a.name.text)
		}
		seen[a.name.text] = a.name.span
	}
}
