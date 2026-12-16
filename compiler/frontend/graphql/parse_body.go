package graphql

// body reads what follows the name of a definition.
func (p *parser) body(d *definition) {
	switch d.form {
	case schemaForm:
		d.directives = p.directives()
		if p.take("{") || !d.extend && p.expect("{") {
			for !p.failed && (len(d.roots) == 0 || !p.take("}")) {
				op := p.name("query, mutation or subscription")
				if !p.failed && op.text != "query" && op.text != "mutation" && op.text != "subscription" {
					p.lx.rep.Errorf(CodeSyntax, op.span, "an operation is query, mutation or subscription, and not %s", op.text)
					p.failed = true
				}
				p.expect(":")
				d.roots = append(d.roots, root{op: op, typ: p.name("the name of an object type")})
			}
		}
	case scalarForm:
		d.directives = p.directives()
	case objectForm, interfaceForm:
		d.implements = p.interfaces()
		d.directives = p.directives()
		d.fields = p.fields("{", "}", true)
	case unionForm:
		d.directives = p.directives()
		if p.take("=") {
			p.take("|")
			d.members = append(d.members, p.name("the name of an object type"))
			for !p.failed && p.take("|") {
				d.members = append(d.members, p.name("the name of an object type"))
			}
		}
	case enumForm:
		d.directives = p.directives()
		d.values = p.values()
	case inputForm:
		d.directives = p.directives()
		d.fields = p.fields("{", "}", false)
	case directiveForm:
		p.expect("@")
		d.name = p.name("the name of the directive")
		d.fields = p.fields("(", ")", false)
		if p.isWord("repeatable") {
			d.repeatable = true
			p.advance()
		}
		if !p.isWord("on") {
			p.fail("on and where the directive can be must come here")
			return
		}
		p.advance()
		p.take("|")
		d.locations = append(d.locations, p.location())
		for !p.failed && p.take("|") {
			d.locations = append(d.locations, p.location())
		}
	}
}

// interfaces reads what a type implements, if it says.
func (p *parser) interfaces() []name {
	if !p.isWord("implements") {
		return nil
	}
	p.advance()
	p.take("&")
	out := []name{p.name("the name of an interface")}
	for !p.failed && p.take("&") {
		out = append(out, p.name("the name of an interface"))
	}
	return out
}

// fields reads fields between open and close, if they are there. There must
// be one at least. withArgs says they are fields of an output type, which can
// have arguments and no default.
func (p *parser) fields(open, close string, withArgs bool) []*field {
	if !p.take(open) {
		return nil
	}
	var out []*field
	for !p.failed && (len(out) == 0 || !p.take(close)) {
		start := p.tok.start
		f := &field{desc: p.description(), name: p.name("the name of a field")}
		if withArgs {
			f.args = p.fields("(", ")", false)
		}
		p.expect(":")
		f.typ = p.typeRef()
		if !withArgs && p.take("=") {
			f.def = p.value()
		}
		f.directives = p.directives()
		f.span = p.spanFrom(start)
		out = append(out, f)
	}
	return out
}

// values reads the values of an enum, if they are there.
func (p *parser) values() []*enumValue {
	if !p.take("{") {
		return nil
	}
	var out []*enumValue
	for !p.failed && (len(out) == 0 || !p.take("}")) {
		start := p.tok.start
		v := &enumValue{desc: p.description(), name: p.name("the name of a value")}
		if t := v.name.text; t == "true" || t == "false" || t == "null" {
			p.lx.rep.Errorf(CodeSyntax, v.name.span, "%s cannot be the name of a value", t)
			p.failed = true
		}
		v.directives = p.directives()
		v.span = p.spanFrom(start)
		out = append(out, v)
	}
	return out
}

// typeRef reads a type: a name or a list, and ! after either.
func (p *parser) typeRef() *typeRef {
	start := p.tok.start
	t := &typeRef{}
	if p.take("[") {
		if !p.deeper() {
			return t
		}
		t.elem = p.typeRef()
		p.depth--
		p.expect("]")
	} else {
		t.named = p.name("a type")
	}
	t.nonNull = p.take("!")
	t.span = p.spanFrom(start)
	return t
}

// directives reads the directives that are used here.
func (p *parser) directives() []*directive {
	var out []*directive
	for !p.failed && p.is("@") {
		start := p.tok.start
		p.advance()
		d := &directive{name: p.name("the name of a directive")}
		if p.take("(") {
			for !p.failed && (len(d.args) == 0 || !p.take(")")) {
				a := &argument{name: p.name("the name of an argument")}
				p.expect(":")
				a.val = p.value()
				d.args = append(d.args, a)
			}
		}
		d.span = p.spanFrom(start)
		out = append(out, d)
	}
	return out
}
