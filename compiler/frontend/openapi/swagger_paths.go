package openapi

import "strings"

// paths makes the paths of the document.
func (s *swag) paths(n *node) *node {
	if n.kind != object {
		return n
	}
	out := make([]member, len(n.keys))
	for i, at := range n.keys {
		if at.val.kind == object && at.val.get("$ref") == nil && !strings.HasPrefix(at.key, "x-") {
			at.val = s.item(at.val)
		}
		out[i] = at
	}
	return newObject(n.span, out)
}

// item makes a path.
func (s *swag) item(item *node) *node {
	shared := s.sort(item.get("parameters"))
	out := make([]member, len(item.keys))
	for i, m := range item.keys {
		switch {
		case m.key == "parameters" && m.val.kind == list:
			m.val = &node{kind: list, list: shared.kept, span: m.val.span}
		case verbs[m.key] && m.val.kind == object:
			m.val = s.operation(m.val, shared)
		}
		out[i] = m
	}
	return newObject(item.span, out)
}

// operation makes the operation op of a path whose parameters are shared. What
// it consumes and produces goes into its request body and its responses.
func (s *swag) operation(op *node, shared sorted) *node {
	own := s.sort(op.get("parameters"))
	body, has := s.request(own, shared, op.get("consumes"))
	var out []member
	listed := false
	for _, m := range op.keys {
		switch m.key {
		case "consumes":
		case "produces":
		case "parameters":
			listed = true
			if m.val.kind == list {
				m.val = &node{kind: list, list: own.kept, span: m.val.span}
			}
			out = append(out, m)
			if has {
				out = append(out, body)
			}
		case "responses":
			m.val = s.replies(m.val, op.get("produces"))
			out = append(out, m)
		default:
			out = append(out, m)
		}
	}
	if has && !listed {
		out = append(out, body)
	}
	return newObject(op.span, out)
}
