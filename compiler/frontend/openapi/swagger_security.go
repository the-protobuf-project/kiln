package openapi

import "slices"

// flowOf maps the flow of a 2.0 security scheme to the key that 3.0 has for
// it.
var flowOf = map[string]string{
	"implicit": "implicit", "password": "password",
	"application": "clientCredentials", "accessCode": "authorizationCode",
}

// schemes makes the security schemes of 3.0 of the definitions m.
func (s *swag) schemes(m member) member {
	if m.val.kind != object {
		return m
	}
	var out []member
	for _, p := range m.val.keys {
		if p.val.kind == object && p.val.str("type") != "" {
			p.val = s.scheme(p.val)
		}
		out = append(out, p)
	}
	return entry("securitySchemes", m, newObject(m.val.span, out))
}

// scheme makes the scheme n: basic is http with the scheme basic, and the flow
// of oauth2, with its urls and scopes, is one of the flows.
func (s *swag) scheme(n *node) *node {
	var out []member
	var flows bool
	for _, m := range n.keys {
		switch m.key {
		case "type":
			if m.val.text == "basic" {
				out = append(out,
					entry("type", m, word(m.val.span, "http")),
					entry("scheme", m, word(m.val.span, "basic")))
				continue
			}
			out = append(out, m)
		case "flow":
			flows = true
			if fm, ok := s.flows(n, m); ok {
				out = append(out, fm)
			}
		case "authorizationUrl", "tokenUrl", "scopes":
			if n.str("type") != "oauth2" {
				out = append(out, m)
			}
		default:
			out = append(out, m)
		}
	}
	if n.str("type") == "oauth2" && !flows {
		s.c.rep.Errorf(CodeInvalid, n.span, "a security scheme of type oauth2 needs a flow")
	}
	return newObject(n.span, out)
}

// flows makes the flows of the scheme n, whose flow is at m.
func (s *swag) flows(n *node, m member) (member, bool) {
	name, ok := flowOf[m.val.text]
	if !ok || m.val.kind != text {
		s.c.rep.Errorf(CodeInvalid, m.val.span, "flow must be implicit, password, application or accessCode")
		return m, false
	}
	var parts []member
	for _, key := range []string{"authorizationUrl", "tokenUrl", "scopes"} {
		if p, ok := n.find(key); ok {
			parts = append(parts, p)
		}
	}
	slices.SortStableFunc(parts, func(a, b member) int { return a.span.Start.Offset - b.span.Start.Offset })
	one := entry(name, m, newObject(m.val.span, parts))
	return entry("flows", m, newObject(m.val.span, []member{one})), true
}
