package openapi

import "github.com/the-protobuf-project/kiln/compiler/ir"

// upgradeCode is the key of the response that switches protocols and that the
// graph keeps. The other 1xx responses are dropped.
const upgradeCode = "101"

// upgradeKeys are the keys of that response that the graph keeps.
var upgradeKeys = keys("$ref description headers content")

// upgrade is what a method keeps of its 101 response. The frame is known only
// when the module is built: see frame.
type upgrade struct {
	ir.Upgrade
	// schema is the content schema as written, and last what it comes to, or
	// nil when there is none.
	schema, last *node
}

// upgrade keeps the 101 response one of m, and says so. The output of m and
// its streaming are what they were.
func (c *compiler) upgrade(m *method, one member) {
	reply := c.deref(one.val)
	if reply == nil || !c.expect(reply, "a response", object) {
		return
	}
	c.unused(reply, "a response", upgradeKeys)
	up := &upgrade{}
	up.Description = reply.str("description")
	headers := reply.get("headers")
	if c.expect(headers, "headers", object) {
		up.Headers, up.Protocol = c.headers(headers)
	}
	if _, ok := reply.find("content"); ok {
		if best, ok := c.pick(reply); ok {
			if up.schema = best.val.get("schema"); up.schema != nil {
				up.last = c.end(up.schema)
			}
		}
	}
	m.up = up
	c.rep.Count(CodeKept, one.at, "the 101 response is kept as the upgrade of the method; its output stays as it is and it does not stream")
}

// frame returns the upgrade u for the module m, which is built. The frame is
// the message that the schema is, when m has one, and else the schema as
// written. u may be nil.
func (c *compiler) frame(u *upgrade, m *ir.Module) *ir.Upgrade {
	if u == nil {
		return nil
	}
	out := u.Upgrade
	if u.schema == nil {
		return &out
	}
	if d := c.byNode[u.last]; u.last != nil && d != nil && !d.isEnum && !d.made && d.parent == nil {
		if n, _ := lookup(m, ir.KindMessage, d.full); n != nil {
			out.Frame = d.full
			return &out
		}
	}
	out.FrameSchema = compact(u.schema)
	return &out
}
