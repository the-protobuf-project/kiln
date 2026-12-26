package compat

import (
	"regexp"
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// service compares an old service with the new one of the same name.
func (c *comparison) service(was *ir.Service) {
	i, ok := c.find(ir.KindService, was.Name)
	if !ok {
		c.report(CodeRemoved, &was.Node, nil, true, "service %s was removed", was.Name)
		return
	}
	for j := was.Methods.Start; j < was.Methods.Start+was.Methods.Len; j++ {
		m := &c.old.Methods[j]
		k, ok := c.find(ir.KindMethod, m.Name)
		if !ok {
			c.report(CodeRemoved, &m.Node, &c.new.Services[i].Node, true, "method %s of %s was removed", m.Short(), was.Short())
			continue
		}
		c.method(m, &c.new.Methods[k])
	}
}

// method compares an old method with the new one of the same name.
func (c *comparison) method(was, now *ir.Method) {
	changed := func(code, format string, args ...any) {
		c.report(code, &was.Node, &now.Node, false, format, args...)
	}
	name := now.Short()
	for _, t := range []struct{ verb, was, now string }{
		{"takes", named(c.old, was.Input, was.ClientStreaming), named(c.new, now.Input, now.ClientStreaming)},
		{"returns", named(c.old, was.Output, was.ServerStreaming), named(c.new, now.Output, now.ServerStreaming)},
	} {
		if t.was != t.now {
			changed(CodeMethodType, "method %s %s %s, which was %s", name, t.verb, t.now, t.was)
		}
	}
	if a, b := was.LongRunning, now.LongRunning; a != nil && (b == nil || !c.sameOperation(a, b)) {
		changed(CodeMethodType, "the operation of method %s resolves to something else", name)
	}
	for _, h := range was.HTTP {
		at := slices.IndexFunc(now.HTTP, func(n ir.HTTPRule) bool { return n.Verb == h.Verb && route(n.Path) == route(h.Path) })
		switch {
		case at < 0:
			changed(CodeMethodHTTP, "method %s no longer answers %s %s", name, h.Verb, h.Path)
		case now.HTTP[at].Body != h.Body:
			changed(CodeMethodHTTP, "the HTTP body of method %s is %s, which was %s", name, part(now.HTTP[at].Body, "nothing"), part(h.Body, "nothing"))
		case now.HTTP[at].ResponseBody != h.ResponseBody:
			changed(CodeMethodHTTP, "the HTTP response of method %s is %s, which was %s", name,
				part(now.HTTP[at].ResponseBody, "the whole message"), part(h.ResponseBody, "the whole message"))
		}
	}
	for _, sig := range was.Signatures {
		if !slices.ContainsFunc(now.Signatures, func(n []string) bool { return slices.Equal(n, sig) }) {
			changed(CodeMethodSignature, "method %s lost the signature %q", name, strings.Join(sig, ","))
		}
	}
}

// named names what a method takes or returns, as a proto would.
func named(m *ir.Module, r ir.Ref, stream bool) string {
	if stream {
		return "stream " + m.Node(r).Name
	}
	return m.Node(r).Name
}

// sameOperation reports whether two operation_info options name the same
// types: by full name where both modules resolve a type, as the indexes of
// a Ref change when other messages come or go, and else as written.
func (c *comparison) sameOperation(a, b *ir.LongRunning) bool {
	same := func(wasRef, nowRef ir.Ref, wasName, nowName string) bool {
		if !wasRef.IsZero() && !nowRef.IsZero() {
			return c.old.Node(wasRef).Name == c.new.Node(nowRef).Name
		}
		return wasName == nowName
	}
	return same(a.Response, b.Response, a.ResponseType, b.ResponseType) && same(a.Metadata, b.Metadata, a.MetadataType, b.MetadataType)
}

// part names the field that an HTTP rule puts in a body.
func part(field, none string) string {
	switch field {
	case "":
		return none
	case "*":
		return "the whole request"
	}
	return field
}

// variable matches a variable of a path template.
var variable = regexp.MustCompile(`\{[^{}=]+(?:=([^{}]*))?\}`)

// route returns a path template without the names of its variables, which are
// no part of the URL: "/v1/{name=shelves/*}" is "/v1/shelves/*".
func route(path string) string {
	return variable.ReplaceAllStringFunc(path, func(v string) string {
		if m := variable.FindStringSubmatch(v); m[1] != "" {
			return m[1]
		}
		return "*"
	})
}

// resource compares an old resource with the new one of the same type: the
// one nearest to its package, which for a resource message must be in it.
func (c *comparison) resource(was *ir.Resource) {
	if c.lost(was.Message) {
		return
	}
	from := len(c.breaks)
	defer func() {
		// Two versions of an API share a resource type but no message, and to
		// accept a break in v1beta1 must not accept the same one in v1.
		for i := from; i < len(c.breaks) && !was.Message.IsZero(); i++ {
			c.breaks[i].Node = c.old.Node(was.Message).Name
		}
	}()
	pkg := c.old.Files[was.File].Package
	all := c.new.ResourcesOf(was.Name)
	if !was.Message.IsZero() {
		// Another version of the API having the resource does not help.
		all = slices.DeleteFunc(slices.Clone(all), func(r ir.Ref) bool { return c.new.PackageOf(r) != pkg })
	}
	r := c.new.Nearest(all, pkg)
	if r.IsZero() {
		c.report(CodeRemoved, &was.Node, c.parent(was.Message), true, "resource type %s was removed", was.Name)
		return
	}
	now := &c.new.Resources[r.Index]
	for _, p := range was.Patterns {
		if !slices.Contains(now.Patterns, p) {
			c.report(CodeResourcePattern, &was.Node, &now.Node, false, "resource %s no longer has the pattern %q", was.Name, p)
		}
	}
}
