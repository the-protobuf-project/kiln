package build

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/httprule"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// checkHTTP reports each google.api.http binding of the methods of s that no
// server can serve as written: no pattern, a path that does not parse, a
// path variable, body or response_body that names no usable field, and two
// bindings of s that match the same requests with neither more specific
// (httprule.Conflicts). A body or response_body of any type is allowed, as
// google/api/http.proto allows it, but only a field at the top level.
func (b *builder) checkHTTP(s *ir.Service) {
	var routes []*httprule.Route
	for j := range s.Methods.Len {
		x := &b.m.Methods[s.Methods.At(int(j))]
		for i, h := range x.HTTP {
			if r := b.checkRule(x, i, h); r != nil {
				routes = append(routes, r)
			}
		}
	}
	for _, c := range httprule.Conflicts(routes) {
		b.errorf(CodeOption, "google.api.http of service %s: %s", s.Name, c.Error())
	}
}

// checkRule checks binding i of x, and returns its compiled route for the
// conflict check, or nil when it is not valid.
func (b *builder) checkRule(x *ir.Method, i int, h ir.HTTPRule) *httprule.Route {
	at := fmt.Sprintf("google.api.http of %s: %s %q", x.Name, h.Verb, h.Path)
	if i > 0 {
		at = fmt.Sprintf("google.api.http of %s: additional binding %s %q", x.Name, h.Verb, h.Path)
	}
	switch {
	case h.Verb == "":
		b.errorf(CodeOption, "google.api.http of %s has a rule with no pattern: give it get, put, post, delete, patch or custom", x.Name)
		return nil
	case h.Path == "":
		b.errorf(CodeOption, "%s: the path is empty", at)
		return nil
	}
	t, err := httprule.Parse(h.Path)
	if err != nil {
		b.errorf(CodeOption, "%s: %v", at, err)
		return nil
	}
	ok := true
	for _, seg := range t.Segments {
		if seg.Kind == httprule.KindVariable {
			if why := b.pathField(x.Input, seg.Field); why != "" {
				b.errorf(CodeOption, "%s: path variable %q %s", at, strings.Join(seg.Field, "."), why)
				ok = false
			}
		}
	}
	if why := b.topField(x.Input, h.Body); why != "" {
		b.errorf(CodeOption, "%s: body %q %s", at, h.Body, why)
	}
	if why := b.topField(x.Output, h.ResponseBody); why != "" {
		b.errorf(CodeOption, "%s: response_body %q %s", at, h.ResponseBody, why)
	}
	r, err := httprule.Compile(t)
	if err != nil || !ok {
		return nil
	}
	r.HTTPMethod, r.Source = h.Verb, fmt.Sprintf("%s binding %d", x.Name, i)
	return r
}

// pathField says why the field at path of message msg cannot be bound by a
// path variable, or returns "". google/api/http.proto allows only a field
// that is not repeated and has a primitive type; a well-known type of
// google.protobuf is allowed too, as its JSON form is a string.
func (b *builder) pathField(msg ir.Ref, path []string) string {
	for k, name := range path {
		f := b.fieldOf(msg, name)
		switch {
		case f == nil:
			return "names no field of " + b.m.Messages[msg.Index].Name
		case f.Card == ir.Map:
			return "binds the map field " + f.Name
		case f.Card == ir.Repeated:
			return "binds the repeated field " + f.Name
		case k < len(path)-1 && f.Type.Scalar != ir.MessageType:
			return "passes through " + f.Name + ", which is not a message"
		case k < len(path)-1:
			msg = f.Type.Ref
		case f.Type.Scalar == ir.MessageType && !strings.HasPrefix(b.m.Messages[f.Type.Ref.Index].Name, "google.protobuf."):
			return "binds the message field " + f.Name + ": bind a field of it, such as {" + strings.Join(path, ".") + ".name}"
		}
	}
	return ""
}

// topField says why name, a body or response_body, is no field at the top
// level of message msg, or returns "" when it is one, "*" or "".
func (b *builder) topField(msg ir.Ref, name string) string {
	switch {
	case name == "" || name == "*" || msg.IsZero():
		return ""
	case strings.Contains(name, "."):
		return "is a nested path: google/api/http.proto allows only a field at the top level of " + b.m.Messages[msg.Index].Name
	case b.fieldOf(msg, name) == nil:
		return "names no field of " + b.m.Messages[msg.Index].Name
	}
	return ""
}

// fieldOf returns the field of message msg called name, or nil.
func (b *builder) fieldOf(msg ir.Ref, name string) *ir.Field {
	if msg.Kind != ir.KindMessage {
		return nil
	}
	fs := b.m.Messages[msg.Index].Fields
	for i := range fs.Len {
		if f := &b.m.Fields[fs.At(int(i))]; f.Short() == name {
			return f
		}
	}
	return nil
}
