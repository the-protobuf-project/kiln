package openapi

import (
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// request makes the request message of m: a field for each parameter, and one
// for the body. It is made also when there is nothing in it, so that the first
// parameter an operation gets changes nothing else.
func (c *compiler) request(file *doc, m *method, at member, item *node, op member) {
	d := &decl{place: place{name: m.name + "Request", at: m.at, span: m.span}, made: true}
	c.add(d)
	m.in = typ{decl: d}
	seen := map[string]bool{}
	var q queryParams
	for _, list := range [][]*node{op.val.get("parameters").items(), item.get("parameters").items()} {
		for _, one := range list {
			p := c.deref(one)
			if p == nil || !c.expect(p, "a parameter", object) {
				continue
			}
			name, in := p.str("name"), p.str("in")
			if key := in + " " + name; !seen[key] { // one of the operation wins over one of the path
				seen[key] = true
				if file.edition == "3.2" { // older documents have no querystring
					q.note(c, p, in)
					if in == "querystring" {
						c.querystring(d, p)
						continue
					}
				}
				c.parameter(m, d, p, name, in)
			}
		}
	}
	q.check(c)
	for _, name := range variables(at.key) {
		if m.path[name] == nil {
			c.rep.Unsupported(at.at, "a string", "the path has {%s}, which is no parameter", name)
			f := &field{typ: scalar(ir.String), name: lower.Snake(name), json: name, span: at.at, behavior: ir.Required, in: "path"}
			m.path[name] = f
			d.fields = append(d.fields, f)
		}
	}
	body := c.deref(op.val.get("requestBody"))
	if body == nil || !c.expect(body, "requestBody", object) {
		return
	}
	c.unused(body, "a request body", bodyKeys)
	schema := c.media(body)
	if schema == nil {
		return
	}
	m.body = c.inline(d, "body", schema, body)
	if note := strings.TrimSpace(body.str("description")); note != "" {
		m.body.comment = note
	}
	if body.is("required") {
		m.body.behavior |= ir.Required
	}
}

// parameter adds the parameter p to the request message d.
func (c *compiler) parameter(m *method, d *decl, p *node, name, in string) {
	c.unusedKeep(p, "a parameter", parameterKeys)
	places := []string{"path", "query", "header", "cookie"}
	if name == "" || !slices.Contains(places, in) {
		c.rep.Errorf(CodeInvalid, p.span, "a parameter needs a name, and in, which is one of %s", strings.Join(places, ", "))
		return
	}
	if in == "header" && slices.Contains([]string{"accept", "content-type", "authorization"}, strings.ToLower(name)) {
		c.rep.Drop(p.span, "a header that OpenAPI has other words for")
		return
	}
	at, _ := p.find("name")
	f := &field{name: lower.Snake(name), json: name, at: at.val.span, span: p.span, src: p, in: in}
	for _, other := range d.fields {
		if other.name == f.name {
			f.name += "_" + in // such as id in the path and in the query
		}
	}
	d.fields = append(d.fields, f)
	schema := p.get("schema")
	if schema == nil && p.get("content") != nil {
		schema = c.media(p)
	}
	if schema == nil {
		c.rep.Errorf(CodeInvalid, p.span, "the parameter %s has no schema", name)
		return
	}
	c.describe(f, schema, place{parent: d, name: lower.Camel(name), span: schema.span})
	if note := strings.TrimSpace(p.str("description")); note != "" {
		f.comment = note
	}
	if p.is("required") || in == "path" {
		f.behavior |= ir.Required
	}
	if p.is("deprecated") && !slices.ContainsFunc(f.options, func(o ir.Option) bool { return o.Name == "deprecated" }) {
		f.options = append(f.options, flag("deprecated", 3, p))
	}
	switch in {
	case "path":
		m.path[name] = f
	}
}

// variables returns the names in braces in a path, in order.
func variables(path string) []string {
	var out []string
	for {
		_, rest, ok := strings.Cut(path, "{")
		name, after, closed := strings.Cut(rest, "}")
		if !ok || !closed {
			return out
		}
		out = append(out, name)
		path = after
	}
}

// media returns the schema of the content of a body: the one for JSON, or else
// the first. It returns nil when there is no content. A body that has no
// schema, as of a file, is bytes.
func (c *compiler) media(body *node) *node {
	best, ok := c.pick(body)
	if !ok {
		return nil
	}
	schema := best.val.get("schema")
	if !isJSON(best.key) {
		c.rep.Count(CodeUnsupported, best.at, "a body that is "+best.key+" is in the API graph as if it were JSON")
	}
	if schema == nil && !isJSON(best.key) {
		return bytesSchema(best)
	}
	if schema == nil {
		return newObject(best.val.span, nil) // any value
	}
	return schema
}

// pick returns the media type of the content of body that the graph holds: the
// JSON one, and else the first. The others are reported as dropped, and so is
// what the one has besides its schema. It returns false when there is none.
func (c *compiler) pick(body *node) (member, bool) {
	content := body.get("content")
	if !c.expect(content, "content", object) || len(content.members()) == 0 {
		return member{}, false
	}
	list := content.members()
	best := list[0]
	for _, m := range list {
		if isJSON(m.key) && (!isJSON(best.key) || m.key == "application/json") {
			best = m
		}
	}
	for _, m := range list {
		if m.key != best.key {
			c.rep.Drop(m.at, "another media type of the same body, "+m.key)
		}
	}
	if c.editionOf(body) == "3.2" { // only 3.2 has a media type to refer to
		if best.val = c.deref(best.val); best.val == nil {
			return member{}, false
		}
	}
	c.unused(best.val, "a media type", mediaKeys)
	return best, true
}

// bytesSchema returns the schema of bytes, for the body m.
func bytesSchema(m member) *node {
	word := func(key, value string) member {
		return member{key: key, at: m.at, span: m.at, val: &node{kind: text, text: value, span: m.at}}
	}
	return newObject(m.span, []member{word("type", "string"), word("format", "binary")})
}

// isJSON reports whether a media type is JSON, such as application/json,
// application/problem+json, or */*, which allows it.
func isJSON(media string) bool {
	kind, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(media)), ";")
	kind = strings.TrimSpace(kind)
	return kind == "*/*" || kind == "application/*" || strings.HasSuffix(kind, "/json") || strings.HasSuffix(kind, "+json")
}
