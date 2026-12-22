package ir

// proto2, proto3 and the editions are ways to write the same things down. The
// IR holds what a file means, not how it says so: a field that is required has
// Encoding.Required set whether the file says "required", as proto2 does, or
// "features.field_presence = LEGACY_REQUIRED", as an edition does. File.Syntax
// tells which it was.

// Encoding is how a field differs on the wire from what proto3 does. The zero
// Encoding is a field like any in proto3.
type Encoding struct {
	// Required says a message without the field is not valid and is refused
	// by parsers: "required" in proto2. It is not google.api.field_behavior,
	// which is Field.Behavior.
	Required bool
	// Expanded says each element of a list of numbers has a tag of its own,
	// and not one tag for all.
	Expanded bool
	// Delimited says a message is written between two tags, as the groups of
	// proto2 are, and not with its length before it.
	Delimited bool
	// Unverified says parsers do not check that a string, or the keys or
	// values of a map that are strings, is UTF-8: every string of proto2,
	// and "features.utf8_validation = NONE" in an edition.
	Unverified bool
}

// Numbers is the numbers from First to Last, both included.
type Numbers struct {
	First, Last int32
}

// Has reports whether n is one of the numbers.
func (r Numbers) Has(n int32) bool { return r.First <= n && n <= r.Last }

// Reserved is the numbers and names that a message or an enum sets aside, so
// that nobody uses again what something removed had.
type Reserved struct {
	Numbers []Numbers
	Names   []string
}

// Extension is a field that is declared outside the message it belongs to.
// Its Name is scoped to where it is declared, such as "acme.hint", and
// Parent is the message it extends. It is in no oneof. An option such as
// (acme.hint) is an extension of a message of google/protobuf/descriptor.proto.
type Extension struct {
	Field
	// Scope is the message it is declared in, or the zero Ref at the top
	// level.
	Scope Ref
}
