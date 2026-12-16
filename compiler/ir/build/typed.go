package build

import (
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// The typed options, as indexes into typedExts.
const (
	extDefinition = iota
	extResource
	extBehavior
	extReference
	extHost
	extScopes
	extHTTP
	extSignature
	extOperation
)

// firstTyped is the lowest number in typedExts. Standard options are all
// below it, so most options are told apart with one comparison.
const firstTyped = 1049

// typedExts lists the options the IR has typed fields for.
var typedExts = [...]struct {
	own  owner
	num  protowire.Number
	typ  protowire.Type
	name protoreflect.FullName
}{
	extDefinition: {ownFile, 1053, protowire.BytesType, "google.api.resource_definition"},
	extResource:   {ownMessage, 1053, protowire.BytesType, "google.api.resource"},
	extBehavior:   {ownField, 1052, protowire.VarintType, "google.api.field_behavior"},
	extReference:  {ownField, 1055, protowire.BytesType, "google.api.resource_reference"},
	extHost:       {ownService, 1049, protowire.BytesType, "google.api.default_host"},
	extScopes:     {ownService, 1050, protowire.BytesType, "google.api.oauth_scopes"},
	extHTTP:       {ownMethod, 72295728, protowire.BytesType, "google.api.http"},
	extSignature:  {ownMethod, 1051, protowire.BytesType, "google.api.method_signature"},
	extOperation:  {ownMethod, 1049, protowire.BytesType, "google.longrunning.operation_info"},
}

// typedAt returns the index in typedExts of option num of an owner, or -1
// when that option is not typed, or its number belongs to another
// extension in this module.
func (b *builder) typedAt(own owner, num protowire.Number) int {
	for i := range typedExts {
		if t := &typedExts[i]; t.own == own && t.num == num && b.shadowed&(1<<i) == 0 {
			return i
		}
	}
	return -1
}

// typed decodes the option w is at into node idx when it is a typed
// option, and reports whether it was.
func (b *builder) typed(own owner, idx uint32, n *ir.Node, w *wire) bool {
	i := b.typedAt(own, w.num)
	if i < 0 {
		return false
	}
	// A repeated enum may be packed; nothing else may change its type.
	if w.typ != typedExts[i].typ && !(i == extBehavior && w.typ == protowire.BytesType) {
		return false
	}
	m := b.m
	switch i {
	case extDefinition:
		b.defAt = append(b.defAt, b.resource(n.File, ir.Ref{}, w.val))
	case extResource:
		b.resource(n.File, ir.Ref{Kind: ir.KindMessage, Index: idx}, w.val)
	case extBehavior:
		b.behavior(&m.Fields[idx], w)
	case extReference:
		b.reference(&m.Fields[idx], w.val)
	case extHost:
		m.Services[idx].DefaultHost = w.str()
	case extScopes:
		m.Services[idx].OAuthScopes = append(m.Services[idx].OAuthScopes, split(w.str())...)
	case extHTTP:
		b.http(&m.Methods[idx], w.val)
	case extSignature:
		m.Methods[idx].Signatures = append(m.Methods[idx].Signatures, split(w.str()))
	case extOperation:
		b.operation(&m.Methods[idx], w.val)
	}
	return true
}

// resource decodes a google.api.ResourceDescriptor, adds it to the module
// and returns its index. msg is the message it annotates, or the zero Ref.
// A resource with no type, or with a type that another message of the package
// has, is reported and gives none.
func (b *builder) resource(file ir.FileID, msg ir.Ref, val []byte) uint32 {
	patterns := 0
	for w := (wire{buf: val}); w.next(); {
		if w.is(2) {
			patterns++
		}
	}
	r := ir.Resource{Message: msg}
	r.File = file
	if patterns > 0 {
		r.Patterns = make([]string, 0, patterns)
	}
	w := wire{buf: val}
	for w.next() {
		switch {
		case w.is(1):
			r.Name = w.str()
		case w.is(2):
			r.Patterns = append(r.Patterns, w.str())
		case w.is(5):
			r.Plural = w.str()
		case w.is(6):
			r.Singular = w.str()
		}
	}
	// Another package may declare the type too, as each version of an API
	// does, and so may a resource_definition.
	claim := b.m.Files[file].Package + "\x00" + r.Name
	_, taken := b.types[claim]
	switch {
	case w.bad:
		b.errorf(CodeOption, "a resource descriptor in %s is not valid wire format", b.path)
	case r.Name == "":
		b.errorf(CodeOption, "a resource descriptor in %s has no type", b.path)
	case taken && !msg.IsZero():
		b.errorf(CodeDuplicate, "two messages of package %s are the resource %s; the first is kept", b.m.Files[file].Package, r.Name)
	default:
		idx := uint32(len(b.m.Resources))
		b.m.Resources = append(b.m.Resources, r)
		if !msg.IsZero() {
			b.types[claim] = struct{}{}
			b.m.Messages[msg.Index].Resource = ir.Ref{Kind: ir.KindResource, Index: idx}
		}
		return idx
	}
	return none
}

// behaviors maps a google.api.FieldBehavior number to its bit.
var behaviors = [...]ir.Behavior{
	1: ir.OptionalBehavior, 2: ir.Required, 3: ir.OutputOnly, 4: ir.InputOnly,
	5: ir.Immutable, 6: ir.UnorderedList, 7: ir.NonEmptyDefault, 8: ir.Identifier,
}

// behavior adds the google.api.field_behavior values w is at to f. They
// are one varint, or several when the option is packed.
func (b *builder) behavior(f *ir.Field, w *wire) {
	p := w.val
	for len(p) > 0 {
		v, n := protowire.ConsumeVarint(p)
		if n < 0 {
			b.errorf(CodeOption, "google.api.field_behavior of %s is not valid wire format", f.Name)
			return
		}
		p = p[n:]
		switch {
		case v == 0: // FIELD_BEHAVIOR_UNSPECIFIED says nothing
		case v < uint64(len(behaviors)):
			f.Behavior |= behaviors[v]
		default:
			b.errorf(CodeOption, "google.api.field_behavior value %d of %s is not one the IR knows", v, f.Name)
		}
	}
}

// reference decodes a google.api.ResourceReference into f.
func (b *builder) reference(f *ir.Field, val []byte) {
	w := wire{buf: val}
	for w.next() {
		switch {
		case w.is(1):
			f.Reference.Type = w.str()
		case w.is(2):
			f.Reference.ChildType = w.str()
		}
	}
	if w.bad {
		b.errorf(CodeOption, "google.api.resource_reference of %s is not valid wire format", f.Name)
	}
	if f.Reference.Type != "" && f.Reference.ChildType != "" {
		b.errorf(CodeOption, "google.api.resource_reference of %s sets both type and child_type; type is kept", f.Name)
		f.Reference.ChildType = ""
	}
}
