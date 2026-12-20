package openapi

import "strings"

// components makes the components of the document, in the place of first, the
// first of the keys that they come from.
func (s *swag) components(first member) member {
	var out []member
	if m, ok := s.root.find("definitions"); ok {
		out = append(out, entry("schemas", m, m.val))
	}
	if m, ok := s.root.find("parameters"); ok {
		out = append(out, s.parameters(m)...)
	}
	if m, ok := s.root.find("responses"); ok {
		out = append(out, entry("responses", m, s.replies(m.val, nil)))
	}
	if m, ok := s.root.find("securityDefinitions"); ok {
		out = append(out, s.schemes(m))
	}
	return entry("components", first, newObject(first.span, out))
}

// parameters makes the parameters of the document, and the request bodies that
// those in the body become. Those of a form are in the operations that use
// them.
func (s *swag) parameters(m member) []member {
	if m.val.kind != object {
		return []member{m}
	}
	var params, bodies []member
	for _, p := range m.val.keys {
		switch {
		case p.val.kind != object || strings.HasPrefix(p.key, "x-"):
			params = append(params, p)
		case p.val.str("in") == "body":
			p.val = s.body(p.val, nil)
			bodies = append(bodies, p)
		case p.val.str("in") == "formData":
		default:
			p.val = s.param(p.val)
			params = append(params, p)
		}
	}
	var out []member
	if len(params) > 0 {
		out = append(out, entry("parameters", m, newObject(m.val.span, params)))
	}
	if len(bodies) > 0 {
		out = append(out, entry("requestBodies", m, newObject(m.val.span, bodies)))
	}
	return out
}
