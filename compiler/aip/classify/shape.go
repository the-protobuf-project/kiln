package classify

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// The well-known messages the shapes mention.
const (
	emptyName     = "google.protobuf.Empty"
	fieldMaskName = "google.protobuf.FieldMask"
	operationName = "google.longrunning.Operation"
)

// shape is one method with what the checks look at.
type shape struct {
	m      *ir.Module
	method *ir.Method
	name   string // the method's short name
	pkg    string // the proto package of the method's file
	in     ir.Ref // the request message
	out    ir.Ref // the response message
	valid  bool   // in and out both point at messages of m
}

// newShape gathers the parts of method the checks need.
func newShape(m *ir.Module, method *ir.Method) *shape {
	s := &shape{m: m, method: method, name: method.Short(), in: method.Input, out: method.Output}
	if int(method.File) < len(m.Files) {
		s.pkg = m.Files[method.File].Package
	}
	s.valid = s.isMessage(s.in) && s.isMessage(s.out)
	return s
}

// isMessage reports whether r points at a message of the module.
func (s *shape) isMessage(r ir.Ref) bool { return r.Kind == ir.KindMessage && s.m.Has(r) }

// short returns the short name of the message at r.
func (s *shape) short(r ir.Ref) string { return s.m.Messages[r.Index].Short() }

// requestNamed reports whether the request is called <Method>Request.
func (s *shape) requestNamed() bool { return s.short(s.in) == s.name+"Request" }

// responseNamed reports whether the response is called <Method>Response.
func (s *shape) responseNamed() bool { return s.short(s.out) == s.name+"Response" }

// find returns the first field of the message at msg that ok accepts, or
// nil when there is none.
func (s *shape) find(msg ir.Ref, ok func(f *ir.Field) bool) *ir.Field {
	fields := s.m.Messages[msg.Index].Fields
	if uint64(fields.End()) > uint64(len(s.m.Fields)) {
		return nil
	}
	for i := range int(fields.Len) {
		if f := &s.m.Fields[fields.At(i)]; ok(f) {
			return f
		}
	}
	return nil
}

// single reports whether f holds one value: it is not repeated and not a map.
func single(f *ir.Field) bool { return f.Card == ir.Singular || f.Card == ir.Optional }

// has reports whether the message at msg has a single field called name of
// the scalar type want.
func (s *shape) has(msg ir.Ref, name string, want ir.Scalar) bool {
	return s.find(msg, func(f *ir.Field) bool { return f.Short() == name && f.Type.Scalar == want && single(f) }) != nil
}

// holds reports whether the message at msg has a single field whose type
// is the message at typ.
func (s *shape) holds(msg, typ ir.Ref) bool {
	return s.find(msg, func(f *ir.Field) bool { return f.Type.Scalar == ir.MessageType && f.Type.Ref == typ && single(f) }) != nil
}

// repeated returns the type of the first repeated message field of the
// message at msg, which is where a response keeps its resources.
func (s *shape) repeated(msg ir.Ref) (ir.Ref, bool) {
	f := s.find(msg, func(f *ir.Field) bool {
		return f.Card == ir.Repeated && f.Type.Scalar == ir.MessageType && s.isMessage(f.Type.Ref)
	})
	if f == nil {
		return ir.Ref{}, false
	}
	return f.Type.Ref, true
}

// nameField returns the field of the message at msg that holds the name of
// the resource to act on: the single string field called "name", or else
// the first single string field with a resource_reference type.
func (s *shape) nameField(msg ir.Ref) *ir.Field {
	if f := s.find(msg, func(f *ir.Field) bool { return f.Short() == "name" && f.Type.Scalar == ir.String && single(f) }); f != nil {
		return f
	}
	return s.find(msg, func(f *ir.Field) bool { return f.Type.Scalar == ir.String && single(f) && f.Reference.Type != "" })
}

// reply is what a method returns once a long-running operation is done.
type reply struct {
	ref   ir.Ref // the message, or the zero Ref when empty is true
	empty bool   // the method returns google.protobuf.Empty
	lro   bool   // the method returns an Operation that resolves to this
}

// reply returns what the method returns. For a google.longrunning.Operation
// it is the message that the response_type of operation_info resolves to
// (ir.LongRunning.Response), or for a module built without it, the name
// looked up in the method's own package and then as a full name.
// google.protobuf.Empty counts even when no file imports it. It returns
// false when that type is missing or is not a message of the module.
func (s *shape) reply() (reply, bool) {
	out := s.m.Messages[s.out.Index].Name
	if out != operationName {
		return reply{ref: s.out, empty: out == emptyName}, true
	}
	if s.method.LongRunning == nil {
		return reply{}, false
	}
	lr := s.method.LongRunning
	if r := lr.Response; !r.IsZero() && s.isMessage(r) {
		return reply{ref: r, empty: s.m.Messages[r.Index].Name == emptyName, lro: true}, true
	}
	name := strings.TrimPrefix(lr.ResponseType, ".")
	if name == emptyName {
		return reply{empty: true, lro: true}, true
	}
	for _, full := range []string{s.pkg + "." + name, name} {
		if r, ok := s.m.Lookup(full); ok && s.isMessage(r) {
			return reply{ref: r, lro: true}, true
		}
	}
	return reply{}, false
}

// isResource reports whether the message at r is "the resource itself", as
// the AIPs put it, for a method whose name ends in noun: it is annotated
// with google.api.resource, or it is called noun.
func (s *shape) isResource(r ir.Ref, noun string) bool {
	return !s.m.Messages[r.Index].Resource.IsZero() || s.short(r) == noun
}

// ofMessage returns a Result for the resource message at r.
func (s *shape) ofMessage(r ir.Ref) Result {
	return Result{Message: r, Resource: s.m.Messages[r.Index].Resource}
}

// ofField returns a Result for the resource a name field points at. It
// uses the field's resource_reference type. Failing that, it looks in the
// method's package for a message called one of nouns. f may be nil.
func (s *shape) ofField(f *ir.Field, nouns ...string) Result {
	if f != nil && f.Reference.Type != "" {
		if r, ok := s.m.ResourceFrom(f.Reference.Type, s.pkg); ok {
			return Result{Message: s.m.Resources[r.Index].Message, Resource: r}
		}
	}
	for _, noun := range nouns {
		r, ok := s.m.Lookup(s.pkg + "." + noun)
		if ok && s.isMessage(r) {
			return s.ofMessage(r)
		}
	}
	return Result{}
}
