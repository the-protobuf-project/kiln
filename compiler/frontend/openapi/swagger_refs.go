package openapi

import (
	"net/url"
	"strings"
)

// skipped are the keys whose values are data, which no ref is read in.
var skipped = keys("example examples default enum const")

// names are the keys whose values are objects that map names to something.
var names = keys("properties patternProperties definitions parameters responses paths headers" +
	" securityDefinitions securitySchemes schemas requestBodies content scopes")

// moved says where a part of a 2.0 document is in 3.0.
var moved = [][2]string{
	{"/definitions/", "/components/schemas/"},
	{"/parameters/", "/components/parameters/"},
	{"/responses/", "/components/responses/"},
}

// walk fixes what is left of 2.0 in the tree n: refs, a type file, and a
// discriminator that is a name. in is true when n maps names to objects, whose
// keys then are no keywords.
func (s *swag) walk(n *node, in bool, seen map[*node]bool) {
	if n == nil || seen[n] {
		return
	}
	seen[n] = true
	switch n.kind {
	case list:
		for _, one := range n.list {
			s.walk(one, false, seen)
		}
	case object:
		var more []member
		for i := range n.keys {
			m := &n.keys[i]
			if !in {
				if skipped[m.key] || strings.HasPrefix(m.key, "x-") {
					continue
				}
				more = append(more, s.fix(n, m)...)
			}
			s.walk(m.val, !in && names[m.key], seen)
		}
		if len(more) > 0 {
			rebuilt := newObject(n.span, append(n.keys, more...))
			n.keys, n.index = rebuilt.keys, rebuilt.index
		}
	}
}

// fix changes the member m of n, and returns the members that it adds.
func (s *swag) fix(n *node, m *member) []member {
	switch {
	case m.key == "$ref" && m.val.kind == text:
		s.rewrite(m.val)
	case m.key == "type" && m.val.kind == text && m.val.text == "file":
		m.val = word(m.val.span, "string")
		if _, has := n.find("format"); !has {
			return []member{{key: "format", at: m.at, span: m.span, val: word(m.val.span, "binary")}}
		}
	case m.key == "discriminator" && m.val.kind == text:
		name := member{key: "propertyName", at: m.val.span, span: m.val.span, val: m.val}
		m.val = newObject(m.val.span, []member{name})
	}
	return nil
}

// rewrite points the ref r at where 3.0 has what it names. A ref in the
// document to what is not there is left, so that what is said about it names
// the 2.0 text.
func (s *swag) rewrite(r *node) {
	file, pointer, ok := strings.Cut(r.text, "#")
	if !ok {
		return
	}
	for _, to := range moved {
		if rest, found := strings.CutPrefix(pointer, to[0]); found && rest != "" {
			if file == "" && !s.has(to[0], rest) {
				return
			}
			r.text = file + "#" + to[1] + rest
			return
		}
	}
}

// has reports whether the document has what the pointer rest names below the
// part of section. Only the definitions are followed deeper than a name.
func (s *swag) has(section, rest string) bool {
	at := s.root.get(strings.Trim(section, "/"))
	for i, token := range strings.Split(rest, "/") {
		if plain, err := url.PathUnescape(token); err == nil {
			token = plain
		}
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		if i > 0 && section != moved[0][0] {
			return true
		}
		if at = at.get(token); at == nil {
			return false
		}
	}
	return true
}
