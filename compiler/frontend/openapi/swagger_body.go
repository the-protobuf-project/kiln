package openapi

import "github.com/the-protobuf-project/kiln/compiler/source"

// jsonType is the media type of a body that has no consumes or produces.
const jsonType = "application/json"

// types returns the media types that list names, or else the document's, or
// else JSON, whose place is then at.
func (s *swag) types(list, fallback *node, at source.Span) []member {
	for _, l := range []*node{list, fallback} {
		var out []member
		for _, t := range l.items() {
			if t.kind == text {
				out = append(out, member{key: t.text, at: t.span, span: t.span})
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return []member{{key: jsonType, at: at, span: at}}
}

// content makes the content of a body, with the schema in each of types.
func (s *swag) content(types []member, schema *node, at member) member {
	out := make([]member, len(types))
	for i, t := range types {
		media := newObject(at.span, nil)
		if schema != nil {
			media = newObject(at.span, []member{entry("schema", at, schema)})
		}
		t.val = media
		out[i] = t
	}
	return entry("content", at, newObject(at.span, out))
}

// body makes the request body of the parameter p, which is in the body.
func (s *swag) body(p, consumes *node) *node {
	var out []member
	for _, m := range p.keys {
		if m.key != "name" && m.key != "in" && m.key != "schema" {
			out = append(out, m)
		}
	}
	at, _ := p.find("in")
	schema, has := p.find("schema")
	if !has {
		schema = at
	}
	types := s.types(consumes, s.consumes, schema.at)
	if has {
		out = append(out, s.content(types, schema.val, schema))
	} else {
		out = append(out, s.content(types, nil, schema))
	}
	return newObject(p.span, out)
}

// reply makes the response r, whose schema becomes its content.
func (s *swag) reply(r, produces *node) *node {
	schema, has := r.find("schema")
	if r.kind != object || r.get("$ref") != nil || !has || schema.val.kind == null {
		return r
	}
	var out []member
	for _, m := range r.keys {
		if m.key != "schema" {
			out = append(out, m)
			continue
		}
		out = append(out, s.content(s.types(produces, s.produces, m.at), m.val, m))
	}
	return newObject(r.span, out)
}

// replies makes the responses of an operation, or of the document.
func (s *swag) replies(n, produces *node) *node {
	if n == nil || n.kind != object {
		return n
	}
	out := make([]member, len(n.keys))
	for i, m := range n.keys {
		if len(m.key) < 2 || m.key[:2] != "x-" {
			m.val = s.reply(m.val, produces)
		}
		out[i] = m
	}
	return newObject(n.span, out)
}
