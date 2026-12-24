// Package classify says which kind of method an RPC is, in the terms of
// the API Improvement Proposals: a standard Get, List, Create, Update or
// Delete, an Undelete, one of the four batch methods, or a custom method.
//
// A method is standard only when both its name and its shape are what the
// AIP asks for. The name must begin with the AIP's word, such as "Get",
// followed by a noun. The shape is the request and response messages: what
// they are called and which fields they hold. When the method has a
// google.api.http rule, the HTTP method of its first rule must also be the
// one the AIP names. A streaming method is never standard. Everything else
// is Custom (AIP-136), and so is a method with a standard name and the
// wrong shape, such as a GetBook that returns a GetBookResponse.
//
// The paths and bodies of HTTP rules, method signatures and field
// behaviour are not looked at: a lint rule checks those, and getting one
// wrong does not change what the method does.
//
// The functions are pure: they read a Module and nothing else.
package classify

import "github.com/the-protobuf-project/kiln/compiler/ir"

// Class is the kind of a method.
type Class uint8

const (
	// Unknown is the zero Class: the node is not a method.
	Unknown Class = iota
	// Get returns one resource (AIP-131).
	Get
	// List returns a page of the resources of a collection (AIP-132).
	List
	// Create adds a resource to a collection (AIP-133).
	Create
	// Update changes a resource (AIP-134).
	Update
	// Delete removes a resource, or marks it deleted (AIP-135).
	Delete
	// Undelete restores a resource that was marked deleted (AIP-164).
	Undelete
	// BatchGet returns several resources by name (AIP-231).
	BatchGet
	// BatchCreate adds several resources (AIP-233).
	BatchCreate
	// BatchUpdate changes several resources (AIP-234).
	BatchUpdate
	// BatchDelete removes several resources (AIP-235).
	BatchDelete
	// Custom is every other method (AIP-136).
	Custom
)

// classes holds the name and the AIP number of each Class.
var classes = [...]struct {
	name string
	aip  int
}{
	{"unknown", 0}, {"get", 131}, {"list", 132}, {"create", 133}, {"update", 134},
	{"delete", 135}, {"undelete", 164}, {"batch_get", 231}, {"batch_create", 233},
	{"batch_update", 234}, {"batch_delete", 235}, {"custom", 136},
}

// String returns the lower-case name of c, such as "get" or "batch_create".
func (c Class) String() string {
	if int(c) < len(classes) {
		return classes[c].name
	}
	return "unknown"
}

// MarshalText returns String, so JSON shows a class by name.
func (c Class) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

// AIP returns the number of the AIP that defines c, or 0 for Unknown.
func (c Class) AIP() int {
	if int(c) < len(classes) {
		return classes[c].aip
	}
	return 0
}

// Standard reports whether c is one of the classes with a fixed shape:
// every class but Custom and Unknown.
func (c Class) Standard() bool { return c > Unknown && c < Custom }

// Result is the classification of one method.
type Result struct {
	// Class is the kind of the method.
	Class Class
	// Verb is the custom verb of a Custom method: the part of its HTTP
	// path after the colon, or else NameVerb of its name. It is "" for
	// every other class.
	Verb string
	// Message is the resource message the method operates on, or the zero
	// Ref when that cannot be determined.
	Message ir.Ref
	// Resource is the google.api.resource the method operates on, or the
	// zero Ref when that cannot be determined. It can be set when Message
	// is not, for a resource declared with a file-level resource_definition.
	Resource ir.Ref
}

// Method classifies the method at r. It returns the zero Result when r is
// not a method of m.
//
// The resource of a standard method is the message its shape names: the
// response of a Get, the repeated field of a List response, and so on. The
// resource of a Custom method is the one the resource_reference of its
// request's name field names, or else the one whose pattern its HTTP path
// binds to that field, or else the one the child_type of its request's
// parent field names.
func Method(m *ir.Module, r ir.Ref) Result {
	if r.Kind != ir.KindMethod || !m.Has(r) {
		return Result{}
	}
	s := newShape(m, &m.Methods[r.Index])
	if !s.valid {
		return Result{Class: Custom, Verb: s.customVerb()}
	}
	if !s.method.ClientStreaming && !s.method.ServerStreaming {
		for _, std := range standards {
			noun, ok := cutWord(s.name, std.prefix)
			if !ok {
				continue
			}
			if res, ok := std.match(s, noun); ok && s.served(std.verbs) {
				res.Class = std.class
				return res
			}
			break
		}
	}
	name := s.nameField(s.in)
	res := s.ofField(name)
	if res.Resource.IsZero() {
		res = s.ofPath(name)
	}
	if res.Resource.IsZero() {
		res = s.ofChildren()
	}
	res.Class, res.Verb = Custom, s.customVerb()
	return res
}
