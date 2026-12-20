package openapi

import "slices"

// schemaWords are the keys that a parameter that is not in the body has for
// its schema, which OpenAPI 3.0 puts under the key schema.
var schemaWords = keys("type format items enum default maximum exclusiveMaximum minimum exclusiveMinimum" +
	" maxLength minLength pattern maxItems minItems uniqueItems multipleOf")

// styles maps a collectionFormat to the style of a parameter of a query, and
// of a path or a header. A format that has none is left as it is.
var styles = map[string][2]string{
	"csv": {"form", "simple"}, "multi": {"form", ""},
	"ssv": {"spaceDelimited", ""}, "pipes": {"pipeDelimited", ""},
}

// param makes the parameter p, which is no body and has no form, as 3.0 has
// it: the keys of its schema under schema, and collectionFormat as style and
// explode.
func (s *swag) param(p *node) *node {
	if !slices.Contains([]string{"path", "query", "header"}, p.str("in")) {
		return p // the compiler says what it is
	}
	var rest, words []member
	for _, m := range p.keys {
		if schemaWords[m.key] {
			words = append(words, m)
		} else {
			rest = append(rest, m)
		}
	}
	if p.get("type") == nil {
		s.c.rep.Errorf(CodeInvalid, p.span, "a parameter that is not in the body needs a type")
	}
	at := p.span
	if len(words) > 0 {
		at = words[0].at
	}
	rest = append(rest, member{key: "schema", at: at, span: at, val: newObject(p.span, words)})
	if style, ok := p.find("collectionFormat"); ok && p.str("type") == "array" {
		rest = s.style(rest, p.str("in"), style)
	}
	out := newObject(p.span, rest)
	s.c.native(out, "a parameter", parameterKeys, map[string]string{"style": "collectionFormat", "explode": ""})
	return out
}

// style replaces the member collectionFormat of rest by style and explode,
// when 3.0 has them for it.
func (s *swag) style(rest []member, in string, format member) []member {
	pair, known := styles[format.val.text]
	name := pair[0]
	if in != "query" && format.val.text == "csv" {
		name = pair[1]
	} else if in != "query" {
		known = false
	}
	if !known {
		return rest
	}
	rest = slices.DeleteFunc(rest, func(m member) bool { return m.key == "collectionFormat" })
	explode := &node{kind: boolean, text: "false", span: format.val.span}
	if format.val.text == "multi" {
		explode.text = "true"
	}
	return append(rest,
		member{key: "style", at: format.at, span: format.span, val: word(format.val.span, name)},
		member{key: "explode", at: format.at, span: format.span, val: explode})
}

// native reports the keys of n that are not in used, as the compiler does
// when it reads n, but for the keys in renamed, which are named as the document
// has them; "" there is a key that is not reported. It does so only when n has
// a key that the compiler does not know, so that a later release that reads
// them reports nothing here.
func (c *compiler) native(n *node, what string, used map[string]bool, renamed map[string]string) {
	known := true
	for key := range renamed {
		known = known && used[key]
	}
	if known {
		return
	}
	c.told[n] = true
	for _, m := range n.members() {
		name, synthetic := renamed[m.key]
		switch {
		case synthetic && name != "":
			c.rep.Drop(m.at, name+" of "+what)
		case !synthetic && !used[m.key]:
			c.rep.Drop(m.at, m.key+" of "+what)
		}
	}
}
