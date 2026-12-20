package openapi

import "github.com/the-protobuf-project/kiln/compiler/source"

// A Swagger 2.0 document is rewritten to the tree of an OpenAPI 3.0 one before
// anything else reads it, so that one compiler serves both. Every node that the
// rewrite makes has the span of the 2.0 text it comes from, and a part of the
// document that has no 3.0 key keeps its own, so that a message never names a
// key the document does not have. docs/openapi.md lists what becomes what.

// swag is the rewrite of one document, or of a file that a document refers to.
type swag struct {
	c *compiler
	// root is the tree as it was written.
	root *node
	// consumes and produces are those of the document, or nil.
	consumes, produces *node
	// params holds the parameters of the document, as they are written.
	params *node
}

// swagger rewrites d, which says it is Swagger 2.0 at old, and sets its
// edition. It returns old, and false after an error.
func (c *compiler) swagger(d *doc, old member) (member, bool) {
	if old.val.text != "2.0" {
		c.rep.Errorf(CodeVersion, old.span, "kiln reads Swagger 2.0, and not version %q", old.val.text)
		return old, false
	}
	d.root = c.rewrite(d.root)
	d.edition = "2.0"
	return old, true
}

// swaggerPart rewrites a file that is no document, and that a Swagger document
// refers to. It holds definitions, parameters and responses at its top, or else
// it is left as it is, but for its refs.
func (c *compiler) swaggerPart(d *doc) {
	d.root = c.rewrite(d.root)
}

// rewrite returns the 3.0 tree for root.
func (c *compiler) rewrite(root *node) *node {
	if root.kind != object {
		return root
	}
	s := &swag{c: c, root: root, params: root.get("parameters")}
	for _, one := range []struct {
		key string
		to  **node
	}{{"consumes", &s.consumes}, {"produces", &s.produces}} {
		if l := root.get(one.key); c.expect(l, one.key, list) {
			*one.to = l
		}
	}
	return s.document()
}

// document makes the tree of the document: what has a place in 3.0 moves
// there, in the place of the first key it comes from.
func (s *swag) document() *node {
	var out []member
	var servers, parts bool
	for _, m := range s.root.keys {
		switch m.key {
		case "swagger", "consumes", "produces":
		case "host", "basePath", "schemes":
			if !servers {
				servers = true
				if sm, ok := s.servers(); ok {
					out = append(out, sm)
				}
			}
		case "definitions", "parameters", "responses", "securityDefinitions":
			if !parts {
				parts = true
				out = append(out, s.components(m))
			}
		case "paths":
			m.val = s.paths(m.val)
			out = append(out, m)
		default:
			out = append(out, m)
		}
	}
	n := newObject(s.root.span, out)
	s.walk(n, false, map[*node]bool{})
	return n
}

// word returns a text node.
func word(at source.Span, s string) *node { return &node{kind: text, text: s, span: at} }

// entry returns a member that comes from the key and value at from.
func entry(key string, from member, val *node) member {
	return member{key: key, at: from.at, span: from.span, val: val}
}
