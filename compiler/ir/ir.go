// Package ir is kiln's level 1 intermediate representation: the API graph.
//
// A Module holds one compiled workspace. Its nodes (files, messages, fields,
// enums, enum values, services, methods, resources and extensions) live in flat slices,
// one per kind, and point at each other by index. A Ref names any node. That
// layout is compact, has no pointer chasing, and maps one to one onto the
// wire schema that external plugins receive.
//
// Level 1 is an API graph, not a syntax tree. Map entry messages are folded
// into their field, and the standard google.api options (HTTP rules, resource
// descriptors, field behaviour, references, method signatures, long-running
// info) are decoded once into typed fields. Every other option stays as
// bytes with the span it was written at.
//
// A Module is immutable once built. A transform returns a new Module that
// shares the slices it did not touch.
package ir

// Kind says which slice of a Module a Ref points into.
type Kind uint8

const (
	// KindInvalid is the kind of the zero Ref, which points at nothing.
	KindInvalid Kind = iota
	// KindFile is a source file.
	KindFile
	// KindMessage is a message.
	KindMessage
	// KindField is a message field.
	KindField
	// KindEnum is an enum.
	KindEnum
	// KindEnumValue is one value of an enum.
	KindEnumValue
	// KindService is a service.
	KindService
	// KindMethod is one method of a service.
	KindMethod
	// KindResource is a google.api.resource declaration.
	KindResource
	// KindExtension is an extension field.
	KindExtension
)

// Kinds returns every kind of node, in order.
func Kinds() []Kind {
	return []Kind{
		KindFile, KindMessage, KindField, KindEnum, KindEnumValue,
		KindService, KindMethod, KindResource, KindExtension,
	}
}

// String returns the lower-case name of k, as the text form prints it.
func (k Kind) String() string {
	names := [...]string{"invalid", "file", "message", "field", "enum", "value", "service", "method", "resource", "extension"}
	if int(k) < len(names) {
		return names[k]
	}
	return "invalid"
}

// MarshalText returns String, so JSON shows a kind by name.
func (k Kind) MarshalText() ([]byte, error) { return []byte(k.String()), nil }

// Ref addresses one node in a Module. The zero Ref points at nothing.
type Ref struct {
	Kind  Kind
	Index uint32
}

// IsZero reports whether r points at nothing.
func (r Ref) IsZero() bool { return r.Kind == KindInvalid }

// FileID is the index of a file in Module.Files.
type FileID uint32

// Range is a run of neighbouring nodes of one kind: the fields of a
// message, the values of an enum, the methods of a service. The builder
// always stores a parent's children next to each other.
type Range struct {
	Start uint32
	Len   uint32
}

// End returns the index one past the last node of r.
func (r Range) End() uint32 { return r.Start + r.Len }

// At returns the index of the i-th node of r.
func (r Range) At(i int) uint32 { return r.Start + uint32(i) }
