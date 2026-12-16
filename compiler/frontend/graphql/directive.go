package graphql

import (
	"fmt"
	"slices"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// placeOf gives where a directive of a type is used, as the definition of a
// directive names it.
var placeOf = map[form]string{
	schemaForm: "SCHEMA", scalarForm: "SCALAR", objectForm: "OBJECT", interfaceForm: "INTERFACE",
	unionForm: "UNION", enumForm: "ENUM", inputForm: "INPUT_OBJECT",
}

// uses checks every use of a directive: that it is defined, may be where it
// is, is there once unless it is repeatable, and has the arguments it needs.
// The graph has a place for the spec's own directives only.
func (c *compiler) uses() {
	var schema []*directive
	for _, d := range c.schema {
		schema = append(schema, d.directives...)
	}
	c.spot("SCHEMA", schema)
	for _, t := range c.order {
		c.spot(placeOf[t.form], t.directives)
		for _, f := range t.fields {
			if t.form == inputForm {
				c.spot("INPUT_FIELD_DEFINITION", f.directives)
				continue
			}
			c.spot("FIELD_DEFINITION", f.directives)
			for _, a := range f.args {
				c.spot("ARGUMENT_DEFINITION", a.directives)
			}
		}
		for _, v := range t.values {
			c.spot("ENUM_VALUE", v.directives)
		}
	}
	for _, d := range c.directiveDefs() {
		for _, a := range d.fields {
			c.spot("ARGUMENT_DEFINITION", a.directives)
		}
		if !builtin(d) {
			c.rep.Drop(d.name.span, "a directive that the schema defines")
		}
	}
}

// spot checks the directives used at one place, which is called where.
func (c *compiler) spot(where string, list []*directive) {
	seen := map[string]source.Span{}
	for _, u := range list {
		key := u.name.text
		def := c.directives[key]
		if def == nil {
			c.rep.Count(CodeUnsupported, u.name.span, fmt.Sprintf("@%s is defined nowhere in the schema, so kiln does not know what it means", key))
			continue
		}
		if !slices.ContainsFunc(def.locations, func(n name) bool { return n.text == where }) {
			c.rep.Errorf(CodeInvalid, u.name.span, "@%s cannot be used on %s", key, where)
			continue
		}
		if first, ok := seen[key]; ok && !def.repeatable {
			c.rep.duplicate(u.span, first, "@%s is used twice here, and it is not repeatable", key)
			continue
		}
		seen[key] = u.span
		c.directiveArgs(u, def)
		if !builtin(def) {
			c.rep.Drop(u.span, "the directive @"+key)
		}
	}
}

// directiveArgs checks the arguments of the use u of the directive def.
func (c *compiler) directiveArgs(u *directive, def *definition) {
	given := map[string]source.Span{}
	for _, a := range u.args {
		f := (&typeDef{fields: def.fields}).field(a.name.text)
		first, twice := given[a.name.text]
		switch {
		case f == nil:
			c.rep.Errorf(CodeInvalid, a.name.span, "@%s has no argument %s", def.name.text, a.name.text)
		case twice:
			c.rep.duplicate(a.name.span, first, "the argument %s is there twice", a.name.text)
		case !c.fits(a.val, f.typ):
			c.rep.Errorf(CodeInvalid, a.val.span, "this is no value of the type %s", typeText(f.typ))
		}
		given[a.name.text] = a.name.span
	}
	for _, f := range def.fields {
		if _, ok := given[f.name.text]; !ok && f.typ.nonNull && f.def == nil {
			c.rep.Errorf(CodeInvalid, u.span, "@%s needs the argument %s", def.name.text, f.name.text)
		}
	}
}
