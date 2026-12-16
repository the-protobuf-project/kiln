package ir

// Scalar is the type of a field's value.
type Scalar uint8

const (
	// ScalarInvalid is the zero Scalar.
	ScalarInvalid Scalar = iota
	// Double is a 64-bit float.
	Double
	// Float is a 32-bit float.
	Float
	// Int32 is a varint-encoded 32-bit integer.
	Int32
	// Int64 is a varint-encoded 64-bit integer.
	Int64
	// Uint32 is an unsigned 32-bit integer.
	Uint32
	// Uint64 is an unsigned 64-bit integer.
	Uint64
	// Sint32 is a zigzag-encoded 32-bit integer.
	Sint32
	// Sint64 is a zigzag-encoded 64-bit integer.
	Sint64
	// Fixed32 is a fixed-width unsigned 32-bit integer.
	Fixed32
	// Fixed64 is a fixed-width unsigned 64-bit integer.
	Fixed64
	// Sfixed32 is a fixed-width signed 32-bit integer.
	Sfixed32
	// Sfixed64 is a fixed-width signed 64-bit integer.
	Sfixed64
	// Bool is a boolean.
	Bool
	// String is UTF-8 text.
	String
	// Bytes is arbitrary bytes.
	Bytes
	// MessageType is a message; Type.Ref says which.
	MessageType
	// EnumType is an enum; Type.Ref says which.
	EnumType
)

var scalarNames = [...]string{
	"invalid", "double", "float", "int32", "int64", "uint32", "uint64",
	"sint32", "sint64", "fixed32", "fixed64", "sfixed32", "sfixed64",
	"bool", "string", "bytes", "message", "enum",
}

// String returns the proto keyword for s, or "message" or "enum".
func (s Scalar) String() string {
	if int(s) < len(scalarNames) {
		return scalarNames[s]
	}
	return "invalid"
}

// MarshalText returns String, so JSON shows a scalar by name.
func (s Scalar) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// Type is the type of a field's value. Ref is set only when Scalar is
// MessageType or EnumType.
type Type struct {
	Scalar Scalar
	Ref    Ref
}

// Cardinality says how many values a field holds.
type Cardinality uint8

const (
	// Singular is one value with no presence: an unset field reads as its
	// zero value.
	Singular Cardinality = iota
	// Optional is one value with presence: unset differs from zero.
	// Message fields, oneof members and fields marked optional are Optional.
	Optional
	// Repeated is a list.
	Repeated
	// Map is a map. Field.MapKey is the key type and Field.Type the value type.
	Map
)

// String returns "singular", "optional", "repeated" or "map".
func (c Cardinality) String() string {
	names := [...]string{"singular", "optional", "repeated", "map"}
	if int(c) < len(names) {
		return names[c]
	}
	return "invalid"
}

// MarshalText returns String, so JSON shows a cardinality by name.
func (c Cardinality) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

// Behavior is the set of google.api.field_behavior values on a field.
type Behavior uint16

const (
	// Required is REQUIRED.
	Required Behavior = 1 << iota
	// OutputOnly is OUTPUT_ONLY.
	OutputOnly
	// InputOnly is INPUT_ONLY.
	InputOnly
	// Immutable is IMMUTABLE.
	Immutable
	// OptionalBehavior is OPTIONAL: the field is explicitly not required.
	OptionalBehavior
	// UnorderedList is UNORDERED_LIST.
	UnorderedList
	// NonEmptyDefault is NON_EMPTY_DEFAULT.
	NonEmptyDefault
	// Identifier is IDENTIFIER.
	Identifier
)

// behaviorNames names each bit of a Behavior, lowest bit first.
var behaviorNames = [...]string{
	"required", "output_only", "input_only", "immutable",
	"optional", "unordered_list", "non_empty_default", "identifier",
}

// Names returns the names of the behaviours in b, such as "output_only".
func (b Behavior) Names() []string {
	var out []string
	for i, name := range behaviorNames {
		if b&(1<<i) != 0 {
			out = append(out, name)
		}
	}
	return out
}

// BehaviorOf returns the behaviour called name, or 0 when there is none.
func BehaviorOf(name string) Behavior {
	for i, n := range behaviorNames {
		if n == name {
			return 1 << i
		}
	}
	return 0
}

// Has reports whether b includes every behaviour in want.
func (b Behavior) Has(want Behavior) bool { return b&want == want }
