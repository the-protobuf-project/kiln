package graphql

// check checks what the types refer to, as the spec demands: each type that
// is named must exist and be of the right kind, and each default must fit.
func (c *compiler) check() {
	for _, t := range c.order {
		switch t.form {
		case objectForm, interfaceForm:
			for _, n := range t.implements {
				if it := c.lookup(n); it != nil && it.form != interfaceForm {
					c.rep.Errorf(CodeInvalid, n.span, "%s is %s, and only an interface can be implemented", it.name, it.form)
				}
			}
			for _, f := range t.fields {
				c.ref(f.typ, false)
				c.checkInputs(f.args)
			}
		case inputForm:
			c.checkInputs(t.fields)
		case unionForm:
			for _, n := range t.members {
				if m := c.lookup(n); m != nil && m.form != objectForm {
					c.rep.Errorf(CodeInvalid, n.span, "%s is %s, and a union can only hold object types", m.name, m.form)
				}
			}
		}
	}
	for _, d := range c.directiveDefs() {
		c.checkInputs(d.fields)
	}
	c.uses()
}

// checkInputs checks arguments or the fields of an input type.
func (c *compiler) checkInputs(list []*field) {
	for _, f := range list {
		if c.ref(f.typ, true) && f.def != nil && !c.fits(f.def, f.typ) {
			c.rep.Errorf(CodeInvalid, f.def.span, "this default is no value of the type %s", typeText(f.typ))
		}
	}
}

// lookup returns the type called n, or reports that there is none.
func (c *compiler) lookup(n name) *typeDef {
	t := c.types[n.text]
	if t == nil {
		c.rep.Errorf(CodeUndefined, n.span, "there is no type %s", n.text)
	}
	return t
}

// ref checks the type of a field, and reports whether it is right. in says
// that it is an argument or a field of an input type.
func (c *compiler) ref(r *typeRef, in bool) bool {
	n := r.base()
	t := c.lookup(n)
	switch {
	case t == nil:
		return false
	case in && !t.input():
		c.rep.Errorf(CodeInvalid, n.span, "%s is %s, which cannot be the type of an argument or of a field of an input type", t.name, t.form)
		return false
	case !in && t.form == inputForm:
		c.rep.Errorf(CodeInvalid, n.span, "%s is an input type, which can only be the type of an argument or of a field of an input type", t.name)
		return false
	}
	return true
}

// base returns the named type in r.
func (r *typeRef) base() name {
	for r.elem != nil {
		r = r.elem
	}
	return r.named
}

// typeText returns r as it is written, without spaces.
func typeText(r *typeRef) string {
	out := r.named.text
	if r.elem != nil {
		out = "[" + typeText(r.elem) + "]"
	}
	if r.nonNull {
		out += "!"
	}
	return out
}

// directiveDefs returns the directives that the schema defines, in the order
// of the files.
func (c *compiler) directiveDefs() []*definition {
	var out []*definition
	for _, f := range c.files {
		for _, d := range f.defs {
			if d.form == directiveForm && c.directives[d.name.text] == d {
				out = append(out, d)
			}
		}
	}
	return out
}
