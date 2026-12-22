package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// headerKeys are the keys of a header that the graph keeps. In Swagger 2.0 the
// header has the keywords of its schema itself.
var headerKeys = keys("$ref description required deprecated schema")

// swaggerHeaderKeys are the keys of a header of Swagger 2.0 that are kept.
var swaggerHeaderKeys = func() map[string]bool {
	out := keys("description required deprecated")
	for k := range schemaWords {
		out[k] = true
	}
	return out
}()

// webSocket lists the headers that RFC 6455 gives a WebSocket response, in
// lower case.
var webSocket = map[string]bool{"sec-websocket-accept": true, "sec-websocket-protocol": true, "sec-websocket-extensions": true}

// headers returns the headers of a response in the order written, and the
// protocol that they state, in lower case, or "". The Upgrade header states it
// with the one value of its schema: its const, its only enum value, or else its
// default. Failing that, a header of RFC 6455 states "websocket". Nothing is
// read from the text of a description.
func (c *compiler) headers(all *node) (out []ir.ResponseHeader, protocol string) {
	var upgraded, named bool
	for _, h := range all.members() {
		n := c.deref(h.val)
		out = append(out, ir.ResponseHeader{Name: h.key})
		if n == nil || !c.expect(n, "a header", object) {
			continue
		}
		keep := headerKeys
		if c.editionOf(n) == "2.0" {
			keep = swaggerHeaderKeys
		}
		c.unused(n, "a header", keep)
		one := &out[len(out)-1]
		one.Description, one.Required, one.Deprecated = n.str("description"), n.is("required"), n.is("deprecated")
		schema := headerSchema(n)
		if schema != nil {
			one.Schema = compact(schema)
		}
		switch name := strings.ToLower(h.key); {
		case name == "upgrade" && !upgraded:
			if protocol = c.protocolOf(schema); protocol != "" {
				upgraded = true
			}
		case webSocket[name]:
			named = true
		}
	}
	if !upgraded && named {
		protocol = "websocket"
	}
	return out, strings.ToLower(protocol)
}

// protocolOf returns the protocol that the schema of an Upgrade header states.
// What the schema says beside its $ref (OpenAPI 3.1) comes first, and else what
// the schema it refers to says. Resolving it names no declaration. schema may be
// nil.
func (c *compiler) protocolOf(schema *node) string {
	if schema == nil {
		return ""
	}
	if own := stated(schema); own != "" || schema.get("$ref") == nil {
		return own
	}
	var out string
	c.unnamed(func() { out = stated(c.deref(schema)) })
	return out
}

// headerSchema returns the schema of the header n as written, or nil. In
// Swagger 2.0 it is made of the keywords that the header has itself.
func headerSchema(n *node) *node {
	if s := n.get("schema"); s != nil {
		return s
	}
	var words []member
	for _, m := range n.keys {
		if schemaWords[m.key] {
			words = append(words, m)
		}
	}
	if len(words) == 0 {
		return nil
	}
	return newObject(n.span, words)
}

// stated returns the one value that the schema n gives: its const, the only
// value of its enum, or else its default, when that is text. n may be nil.
func stated(n *node) string {
	if n == nil {
		return ""
	}
	if v := n.get("const"); v != nil {
		return textOf(v)
	}
	if items := n.get("enum").items(); len(items) == 1 {
		return textOf(items[0])
	}
	return textOf(n.get("default"))
}

// textOf returns the text of n, or "" when n is nil or no text.
func textOf(n *node) string {
	if n == nil || n.kind != text {
		return ""
	}
	return strings.TrimSpace(n.text)
}
