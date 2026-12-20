package openapi

import (
	"strconv"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// describe sets what the schema n says about the field f: its type, and what
// is to be known about its value. at is where n is written.
func (c *compiler) describe(f *field, n *node, at place) {
	f.typ = c.typeOf(n, at)
	chain, last := c.strip(n)
	if last == nil {
		return
	}
	v := c.viewOf(last)
	// say returns a keyword, looking first at what is nearest to the field.
	say := func(key string) (member, bool) {
		for _, one := range chain[:len(chain)-1] {
			if m, ok := one.find(key); ok && m.val.kind != null {
				return m, true
			}
		}
		m, ok := v.words[key]
		return m, ok
	}
	for i, one := range chain {
		if shared := i > 0 && i == len(chain)-1 && f.decl != nil; shared || f.comment != "" {
			break // a type with a name has the comment itself
		}
		f.comment = comment(one)
	}
	if m, ok := say("readOnly"); ok && m.val.text == "true" {
		f.behavior |= ir.OutputOnly
	}
	if m, ok := say("writeOnly"); ok && m.val.text == "true" {
		f.behavior |= ir.InputOnly
	}
	if m, ok := say("deprecated"); ok && m.val.text == "true" && (f.decl == nil || len(chain) > 1 && chain[len(chain)-2].is("deprecated")) {
		f.options = append(f.options, ir.Option{Name: "deprecated", Number: 3, Raw: []byte{1}, Span: m.span})
	}
	if v.format != nil && v.format.text == "password" && f.scalar == ir.String {
		f.options = append(f.options, ir.Option{Name: "debug_redact", Number: 16, Raw: []byte{1}, Span: v.format.span})
	}
	if m, ok := say("default"); ok {
		if f.fits(m.val) {
			f.fallback = m.val
		} else {
			c.rep.Drop(m.at, "the default of a schema that is no single string, number or boolean")
		}
	}
	c.written(f, chain, v)
	c.bounds(f, v)
}

// fits reports whether n can be the default of f.
func (f *field) fits(n *node) bool {
	if f.card != ir.Optional {
		return false
	}
	switch f.scalar {
	case ir.EnumType:
		return f.decl.valueOf(n.text) != nil
	case ir.String:
		return n.kind == text || n.kind == number
	case ir.Bool:
		return n.kind == boolean
	case ir.Double, ir.Float:
		_, err := strconv.ParseFloat(n.text, 64)
		return n.kind == number && err == nil
	case ir.Int32, ir.Int64:
		_, err := strconv.ParseInt(n.text, 10, 64)
		return n.kind == number && err == nil
	case ir.Uint32, ir.Uint64:
		_, err := strconv.ParseUint(n.text, 10, 64)
		return n.kind == number && err == nil
	}
	return false
}

// valueOf returns the value of the enum d that is json in JSON, or nil.
func (d *decl) valueOf(json string) *value {
	for _, v := range d.values {
		if v.json == json {
			return v
		}
	}
	return nil
}
