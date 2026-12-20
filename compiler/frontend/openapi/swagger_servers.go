package openapi

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// servers makes the servers of the document: one for each scheme, in order,
// with the host and the base path after it. Without a host, the base path
// alone is the server. It returns false when there is no server.
func (s *swag) servers() (member, bool) {
	host, _ := s.root.find("host")
	base, _ := s.root.find("basePath")
	schemes, _ := s.root.find("schemes")
	first := host
	for _, m := range []member{base, schemes} {
		if first.val == nil || (m.val != nil && m.span.Start.Offset < first.span.Start.Offset) {
			first = m
		}
	}
	path := ""
	if base.val != nil && s.c.expect(base.val, "basePath", text) {
		path = strings.TrimRight(base.val.text, "/")
	}
	var out []*node
	switch {
	case host.val == nil:
		if base.val != nil && path != "" {
			out = append(out, s.server(base.span, base.val.span, path))
		}
	case !s.c.expect(host.val, "host", text):
	default:
		var names []*node
		if schemes.val != nil && s.c.expect(schemes.val, "schemes", list) {
			names = schemes.val.list
		}
		if len(names) == 0 {
			names = []*node{word(host.val.span, "https")}
		}
		for _, name := range names {
			out = append(out, s.server(name.span, host.val.span, name.text+"://"+host.val.text+path))
		}
	}
	if len(out) == 0 {
		return member{}, false
	}
	return entry("servers", first, &node{kind: list, list: out, span: first.span}), true
}

// server makes one server, whose url is written in the text at url.
func (s *swag) server(span, url source.Span, value string) *node {
	return newObject(span, []member{{key: "url", at: url, span: url, val: word(url, value)}})
}
