package graphql

// kinds maps the kind of a type, as the introspection says it, to what it
// defines.
var kinds = map[string]form{
	"SCALAR": scalarForm, "OBJECT": objectForm, "INTERFACE": interfaceForm,
	"UNION": unionForm, "ENUM": enumForm, "INPUT_OBJECT": inputForm,
}

// typeDef returns the definition of the type t, or nil for a type that every
// schema has: the scalars of the spec, and the types that start with two
// underscores, which are those of the introspection itself.
func (c *intro) typeDef(t *jnode) *definition {
	k := t.get("kind")
	if k == nil || k.kind != jString {
		c.bad(t, "a type has no kind, such as OBJECT")
		return nil
	}
	f, ok := kinds[k.text]
	if !ok {
		c.bad(k, "%s is no kind of a type, which is SCALAR, OBJECT, INTERFACE, UNION, ENUM or INPUT_OBJECT", k.text)
		return nil
	}
	n := c.name(t, "name", "a type")
	if len(n.text) > 1 && n.text[:2] == "__" || f == scalarForm && builtinScalars[n.text] {
		return nil
	}
	d := &definition{form: f, name: n, span: c.span(t), desc: c.desc(t)}
	switch f {
	case scalarForm:
		if u := t.get("specifiedByURL"); u != nil && u.kind == jString {
			sp := c.span(u)
			d.directives = []*directive{{name: name{text: "specifiedBy", span: sp}, span: sp, args: []*argument{
				{name: name{text: "url", span: sp}, val: &value{form: stringValue, text: u.text, span: sp}}}}}
		}
	case objectForm, interfaceForm:
		for _, i := range c.list(t, "interfaces", n.text) {
			d.implements = append(d.implements, c.ref(i))
		}
		d.fields = c.fields(t)
	case unionForm:
		for _, m := range c.list(t, "possibleTypes", n.text) {
			d.members = append(d.members, c.ref(m))
		}
	case enumForm:
		for _, v := range c.list(t, "enumValues", n.text) {
			d.values = append(d.values, &enumValue{desc: c.desc(v), name: c.name(v, "name", "a value"),
				directives: c.deprecated(v), span: c.span(v)})
		}
	case inputForm:
		d.fields = c.inputValues(t, "inputFields")
	}
	return d
}

// ref returns the name of the named type that n is a reference to.
func (c *intro) ref(n *jnode) name { return c.name(n, "name", "a reference to a type") }

// fields returns the fields of the object type or interface t.
func (c *intro) fields(t *jnode) []*field {
	var out []*field
	for _, f := range c.list(t, "fields", "a type") {
		out = append(out, &field{desc: c.desc(f), name: c.name(f, "name", "a field"), args: c.inputValues(f, "args"),
			typ: c.typeRef(f.get("type"), f, 0), directives: c.deprecated(f), span: c.span(f)})
	}
	return out
}

// inputValues returns the arguments or the input fields at key of obj.
func (c *intro) inputValues(obj *jnode, key string) []*field {
	var out []*field
	for _, a := range c.list(obj, key, "a type") {
		f := &field{desc: c.desc(a), name: c.name(a, "name", "an argument"), typ: c.typeRef(a.get("type"), a, 0),
			directives: c.deprecated(a), span: c.span(a)}
		if d := a.get("defaultValue"); d != nil && d.kind != jNull {
			f.def = c.defaultValue(d)
		}
		out = append(out, f)
	}
	return out
}

// typeRef reads the type n, which is a named type or a wrapper of one. at is
// where it is, for a message when n is not there.
func (c *intro) typeRef(n, at *jnode, depth int) *typeRef {
	switch {
	case n == nil || n.kind != jObject:
		c.bad(at, "this has no type")
		return &typeRef{}
	case depth > maxDepth:
		c.bad(n, "lists cannot be nested more than %d levels deep", maxDepth)
		return &typeRef{}
	}
	k := n.get("kind")
	if k == nil || k.kind != jString || k.text != "LIST" && k.text != "NON_NULL" {
		return &typeRef{named: c.ref(n), span: c.span(n)}
	}
	inner := c.typeRef(n.get("ofType"), n, depth+1)
	if k.text == "LIST" {
		return &typeRef{elem: inner, span: c.span(n)}
	}
	if inner.nonNull {
		c.bad(n, "a type cannot be non-null twice")
	}
	inner.nonNull, inner.span = true, c.span(n)
	return inner
}

// deprecationText is what a schema says when @deprecated has no reason.
const deprecationText = "No longer supported"

// deprecated returns the use of @deprecated that n says it is, if it does.
func (c *intro) deprecated(n *jnode) []*directive {
	if v := n.get("isDeprecated"); v == nil || v.text != "true" {
		return nil
	}
	sp := c.span(n.get("isDeprecated"))
	d := &directive{name: name{text: "deprecated", span: sp}, span: sp}
	if r := n.get("deprecationReason"); r != nil && r.kind == jString && r.text != deprecationText {
		sp = c.span(r)
		d.args = []*argument{{name: name{text: "reason", span: sp}, val: &value{form: stringValue, text: r.text, span: sp}}}
	}
	return []*directive{d}
}
