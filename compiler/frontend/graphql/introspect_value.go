package graphql

import (
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// defaultValue reads the default that n holds, which is a string in the
// syntax of values. Every place in the value is that of the string.
func (c *intro) defaultValue(n *jnode) *value {
	if n.kind != jString {
		c.bad(n, "a default value is a string that holds a value, such as \"10\"")
		return nil
	}
	lx := &lexer{file: source.NewFile(c.file.Path, []byte(n.text)), src: []byte(n.text), rep: newReport(diag.Discard)}
	p := &parser{lx: lx}
	p.advance()
	v := p.value()
	if p.failed || lx.failed || p.tok.kind != end {
		c.bad(n, "%q is no value in GraphQL", n.text)
		return nil
	}
	v.respan(c.span(n))
	return v
}

// respan puts the place sp on v and all it holds.
func (v *value) respan(sp source.Span) {
	v.span = sp
	for _, it := range v.items {
		it.respan(sp)
	}
	for _, f := range v.fields {
		f.name.span = sp
		f.val.respan(sp)
	}
}

// directiveDef returns the definition of the directive d, or nil for one of
// the spec's own, which every schema has.
func (c *intro) directiveDef(d *jnode) *definition {
	n := c.name(d, "name", "a directive")
	for _, b := range prelude {
		if b.name.text == n.text {
			return nil
		}
	}
	def := &definition{form: directiveForm, name: n, span: c.span(d), desc: c.desc(d), fields: c.inputValues(d, "args")}
	if r := d.get("isRepeatable"); r != nil && r.text == "true" {
		def.repeatable = true
	}
	locs := d.get("locations")
	if locs == nil || locs.kind != jArray || len(locs.items) == 0 {
		c.bad(d, "a directive has no locations, which say where it can be")
		return def
	}
	for _, l := range locs.items {
		if l.kind != jString || !locations[l.text] {
			c.bad(l, "this is no place for a directive")
			continue
		}
		def.locations = append(def.locations, name{text: l.text, span: c.span(l)})
	}
	return def
}
