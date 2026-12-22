package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// service is the operations with one first tag.
type service struct {
	place
	comment string
	file    *doc
	host    string
	tag     string // the first tag as written, or ""
	ext     []ir.SourceExtension
	methods []*method
	full    string
}

// method is one operation.
type method struct {
	place
	comment     string
	deprecated  *node
	in, out     typ
	verb, route string
	// srcID is the operationId as written, and srcPath the path as written.
	srcID, srcPath string
	// summary and description are as written.
	summary, description string
	tags                 []string
	ext                  []ir.SourceExtension
	security             []ir.SecurityRequirement
	// path holds the field of each variable of route, by its name there.
	path map[string]*field
	// body and reply are the fields that the bodies are, or nil.
	body, reply *field
	// up is the 101 response, or nil.
	up   *upgrade
	full string
}

// operations lowers the paths of a document.
func (c *compiler) operations(d *doc) {
	paths, ok := d.root.find("paths")
	if !ok || paths.val.kind == null || !c.expect(paths.val, "paths", object) {
		return
	}
	by := map[string]*service{}
	var mine []*service
	for _, at := range paths.val.members() {
		if strings.HasPrefix(at.key, "x-") {
			c.rep.Drop(at.at, at.key+" of paths")
			continue
		}
		if !strings.HasPrefix(at.key, "/") {
			c.rep.Errorf(CodeInvalid, at.at, "a path must start with /: write /%s", at.key)
			continue
		}
		item := c.deref(at.val)
		if item == nil || !c.expect(item, "a path", object) {
			continue
		}
		keys, dropped := pathKeys, []string{"summary", "description"}
		if d.edition == "3.2" { // the others have no QUERY method nor additional operations
			keys, dropped = pathKeys32, append(dropped, "additionalOperations")
		}
		c.unused(item, "a path", keys)
		for _, key := range dropped {
			if m, ok := item.find(key); ok {
				c.rep.Drop(m.at, key+" of a path")
			}
		}
		if m, ok := item.find("query"); ok && d.edition == "3.2" {
			c.rep.Drop(m.at, "the QUERY method of a path")
		}
		for _, op := range item.members() {
			if !verbs[op.key] {
				continue
			}
			if op.val = c.deref(op.val); op.val == nil || !c.expect(op.val, "an operation", object) {
				continue
			}
			name, tag := serviceName(op.val)
			s := by[name]
			if s == nil {
				s = c.service(d, name, tag, paths)
				by[name] = s
				mine = append(mine, s)
			}
			s.methods = append(s.methods, c.method(d, at, item, op))
		}
	}
	c.services = append(c.services, mine...)
}

// serviceName returns the name of the service of an operation, and its first
// tag, which is nil when it has none.
func serviceName(op *node) (string, *node) {
	for _, tag := range op.get("tags").items() {
		name := lower.Camel(tag.text)
		if strings.HasSuffix(name, "Service") {
			return name, tag
		}
		return name + "Service", tag
	}
	return "DefaultService", nil
}

// service returns the service for a tag, as the list of tags describes it, or
// where it is first used when it is not there.
func (c *compiler) service(d *doc, name string, tag *node, paths member) *service {
	s := &service{place: place{name: name, span: paths.span}, file: d, host: c.host(d)}
	if tag == nil {
		return s
	}
	s.tag = tag.text
	s.at, s.span = tag.span, tag.span
	for _, t := range d.root.get("tags").items() {
		if n, ok := t.find("name"); ok && n.val.text == tag.text {
			s.at, s.span, s.comment, s.ext = n.val.span, t.span, comment(t), c.attach(t)
		}
		c.unusedKeep(t, "a tag", tagKeys)
	}
	return s
}

// method lowers one operation at the path at.
func (c *compiler) method(d *doc, at member, item *node, op member) *method {
	c.unusedKeep(op.val, "an operation", operationKeys)
	m := &method{verb: strings.ToUpper(op.key), path: map[string]*field{}, srcPath: at.key}
	m.name, m.at, m.span = methodName(op.key, at.key), op.at, op.span
	if id := op.val.get("operationId"); id != nil {
		m.srcID = id.text
	}
	if id := op.val.get("operationId"); id != nil && lower.Legible(id.text) {
		m.name, m.at = lower.Camel(id.text), id.span
	}
	m.summary, m.description = op.val.str("summary"), op.val.str("description")
	m.comment = strings.TrimSpace(op.val.str("description"))
	if summary := strings.TrimSpace(op.val.str("summary")); summary != "" && !strings.HasPrefix(m.comment, summary) {
		m.comment = strings.TrimSpace(sentence(summary) + "\n\n" + m.comment)
	}
	if op.val.is("deprecated") {
		m.deprecated = op.val
	}
	for _, tag := range op.val.get("tags").items() {
		m.tags = append(m.tags, tag.text)
	}
	m.ext, m.security = c.attach(op.val), c.security(d, op.val)
	m.route = c.base(d, item, op.val) + at.key
	c.request(d, m, at, item, op)
	c.response(m, op)
	return m
}

// sentence returns s with a full stop, so that the summary of a method is the
// first sentence of its comment.
func sentence(s string) string {
	if strings.ContainsAny(s[len(s)-1:], ".!?") {
		return s
	}
	return s + "."
}

// methodName names an operation without an operationId after what it does:
// GET /users/{id}/posts is GetUsersByIdPosts.
func methodName(verb, path string) string {
	name := lower.Camel(verb)
	for _, part := range strings.Split(path, "/") {
		for part != "" {
			fixed, rest, variable := strings.Cut(part, "{")
			if lower.Legible(fixed) {
				name += strings.TrimPrefix(lower.Camel(fixed), "_")
			}
			inner, after, _ := strings.Cut(rest, "}")
			if variable && lower.Legible(inner) {
				name += "By" + strings.TrimPrefix(lower.Camel(inner), "_")
			}
			part = after
		}
	}
	return name
}
