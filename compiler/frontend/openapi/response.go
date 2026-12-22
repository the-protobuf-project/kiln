package openapi

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// success matches the code of a response that says it went well.
var success = regexp.MustCompile(`^2(\d\d|XX|xx)$`)

// informational matches the code of a response that is no end of the exchange:
// a 101 that switches to another protocol.
var informational = regexp.MustCompile(`^1(\d\d|XX|xx)$`)

// response sets what m returns: what the first response that is a success has
// as its body. That can be a message, or else one is made whose field reply
// is the body, such as for a list.
func (c *compiler) response(m *method, op member) {
	m.out = wellKnown(nothing)
	all := op.val.get("responses")
	if !c.expect(all, "responses", object) {
		return
	}
	var best member
	for _, one := range all.members() {
		if success.MatchString(one.key) && (best.val == nil || one.key < best.key) {
			best = one
		}
	}
	if one, ok := all.find("default"); ok && best.val == nil && one.val.kind != null {
		best = one // the only one that can be a success
	}
	for _, one := range all.members() {
		if one.key == upgradeCode && one.key != best.key {
			c.upgrade(m, one)
			continue
		}
		if one.key != best.key {
			c.told[c.deref(one.val)] = true // it is used, and reported here
		}
		switch {
		case one.key == best.key:
		case success.MatchString(one.key):
			c.rep.Drop(one.at, "a second response that is a success")
		case informational.MatchString(one.key):
			c.rep.Drop(one.at, "a response that switches protocols")
		default:
			c.rep.Drop(one.at, "a response that is an error")
		}
	}
	reply := c.deref(best.val)
	if reply == nil || !c.expect(reply, "a response", object) {
		return
	}
	c.unused(reply, "a response", responseKeys)
	schema := c.media(reply)
	if schema == nil {
		return
	}
	at := place{name: m.name + "Response", span: schema.span}
	d := &decl{place: at, made: true}
	in := at
	if c.kindsOf(schema) != objects {
		in = place{parent: d, name: "Body", span: schema.span}
	}
	t := c.typeOf(schema, in)
	if t.card == ir.Optional && t.scalar == ir.MessageType && (t.decl == nil || t.decl.parent != d) {
		m.out = t
		if t.decl != nil && t.decl.place == at {
			t.decl.made = true
		}
		return
	}
	c.add(d)
	m.out = typ{decl: d}
	m.reply = c.inline(d, "body", schema, schema)
}

// base returns the path that the URL of the API has before those of its
// operations. An operation can have servers of its own, and so can a path.
func (c *compiler) base(d *doc, item, op *node) string {
	for _, n := range []*node{op, item, d.root} {
		if servers := n.get("servers").items(); len(servers) > 0 {
			if n != d.root { // those of a document are in its file
				for _, other := range servers[1:] {
					c.rep.Drop(other.span, "a server after the first")
				}
			}
			c.unused(servers[0], "a server", serverKeys)
			_, path := server(servers[0])
			if strings.Contains(path, "{") {
				c.rep.Drop(servers[0].get("url").span, "a path of a server with a variable that has no default")
				return ""
			}
			return path
		}
	}
	return ""
}

// host returns the host of the first server of a document, or "" when it has
// none or one with a variable in it.
func (c *compiler) host(d *doc) string {
	servers := d.root.get("servers").items()
	if len(servers) == 0 {
		return ""
	}
	host, _ := server(servers[0])
	if strings.Contains(host, "{") {
		c.rep.Drop(servers[0].get("url").span, "a host with a variable in it")
		return ""
	}
	return host
}

// server splits the URL of a server into its host and its path. The path has
// no slash at the end, since those of the operations start with one. A
// variable is its default, which OpenAPI demands: in the HTTP rule it would be
// taken for a field.
func server(n *node) (host, path string) {
	at := n.str("url")
	for _, v := range n.get("variables").members() {
		if value := v.val.get("default"); value != nil && value.kind != object && value.kind != list {
			at = strings.ReplaceAll(at, "{"+v.key+"}", value.text)
		}
	}
	if _, rest, absolute := strings.Cut(at, "://"); absolute {
		host, path, _ = strings.Cut(rest, "/")
		path = "/" + path
	} else if strings.HasPrefix(at, "/") {
		path = at
	}
	path, _, _ = strings.Cut(path, "?")
	if plain, err := url.PathUnescape(path); err == nil {
		path = plain
	}
	return host, strings.TrimRight(path, "/")
}
