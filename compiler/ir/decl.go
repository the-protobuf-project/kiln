package ir

// File is one source file: a proto, or a file of an OpenAPI document or of a
// GraphQL schema. Its Node.Name is the import path and its Node.File is its
// own ID.
type File struct {
	Node
	// Package is the proto package.
	Package string
	// Syntax is "proto2", "proto3" or "editions", or "openapi" or "graphql".
	Syntax string
	// JSONFormat is features.json_format as it holds in the file, after the
	// defaults of its syntax: "allow", or "legacy_best_effort" (every file
	// of proto2 and proto3), where JSON names need not be unique. It is ""
	// for a file that is not protobuf.
	JSONFormat string
	// Edition is the edition, such as "2023", when Syntax is "editions", and
	// the version, such as "3.1", when it is "openapi".
	Edition string
	// Imports lists the files this one imports, in the order written.
	Imports []FileID
	// Public lists those of Imports that are public: who imports this file
	// can use what they declare.
	Public []FileID
	// OptionImports lists the files imported only to set the options they
	// declare, with "import option". They are not in Imports.
	OptionImports []FileID
	// Messages, Enums and Services index the top-level declarations, in
	// the order written.
	Messages []uint32
	Enums    []uint32
	Services []uint32
	// Extensions indexes the extensions declared at the top level.
	Extensions []uint32
	// Resources indexes the resources this file declares, on a message or
	// with a file-level resource_definition.
	Resources []uint32
	// Info, Servers and SecuritySchemes are those of an OpenAPI document, as
	// written. Scalars are the custom scalars of a GraphQL schema.
	Info            *Info
	Servers         []Server
	SecuritySchemes []SecurityScheme
	Scalars         []CustomScalar
}

// Message is a message. Map entry messages are not stored; see Field.
type Message struct {
	Node
	// Parent is the enclosing message, or the zero Ref at the top level.
	Parent Ref
	// JSONFormat is features.json_format as it holds for the message, when
	// that is not what its file has, and "" otherwise.
	JSONFormat string
	// Fields is the message's fields in the order written.
	Fields Range
	// Oneofs lists the message's oneofs, real and synthetic.
	Oneofs []Oneof
	// Nested and Enums index the declarations nested in this message.
	Nested []uint32
	Enums  []uint32
	// Extensions indexes the extensions declared inside this message, which
	// may extend any message.
	Extensions []uint32
	// Extendable lists the field numbers left for extensions.
	Extendable []Numbers
	// Reserved is what no field of the message may use.
	Reserved Reserved
	// Local says other files cannot use the message. See Enum.Local.
	Local bool
	// Resource is the resource this message is annotated as, or the zero Ref.
	Resource Ref
	// Synthetic says kiln made the message for a request or a response: it
	// is not in the source.
	Synthetic bool
	// SourceKind is the kind of a GraphQL type: "object", "interface",
	// "input" or "union".
	SourceKind string
	// Implements lists the full names of the interfaces a GraphQL type
	// implements.
	Implements []string
}

// Oneof is one oneof of a message. Its Node.Name is its short name, such as
// "shape", and its Node.File is not set; its span, comment and options are
// those of the oneof as written.
type Oneof struct {
	Node
	// Synthetic is true for the oneof the compiler makes for a proto3
	// optional field. Nobody wrote it.
	Synthetic bool
	// Discriminator is the discriminator of an OpenAPI oneof, or nil.
	Discriminator *Discriminator
}

// Field is one field of a message.
type Field struct {
	Node
	// Parent is the index of the message the field belongs to.
	Parent uint32
	// Number is the field number.
	Number int32
	// Type is the type of the value. For a map it is the type of the map's
	// values.
	Type Type
	// Card says whether the field is singular, optional, repeated or a map.
	Card Cardinality
	// MapKey is the key type when Card is Map.
	MapKey Scalar
	Encoding
	// HasDefault says the field has a default of its own, and Default is
	// that value as a descriptor writes it: a decimal number, true or false,
	// the text of a string, bytes with C escapes, or the name of an enum
	// value.
	HasDefault bool
	Default    string
	// Oneof is 1 plus the index into the parent's Oneofs, or 0 when the
	// field is in no oneof.
	Oneof uint32
	// JSONName is the field's name in the JSON mapping. A field that does not
	// come from a proto can have none: then its value is not under a key, but
	// stands where its message does. docs/openapi.md says when.
	JSONName string
	// Behavior is the field's google.api.field_behavior.
	Behavior Behavior
	// Reference is the field's google.api.resource_reference, if it has one.
	Reference Reference
	// Location is the place of an OpenAPI parameter: "path", "query",
	// "header", "cookie" or "querystring".
	Location string
	// Format is the OpenAPI "format" as written.
	Format string
	// Nullable says OpenAPI allows null.
	Nullable bool
	// ScalarName is the full name of the GraphQL custom scalar the field is
	// declared with.
	ScalarName string
	// Arguments are the arguments of a GraphQL field below the root. They
	// are not in Module.Fields: no index, Verify, fact or lint sees them.
	Arguments []Field
}

// Reference is a google.api.resource_reference: the field holds the name
// of a resource. At most one of Type and ChildType is set.
type Reference struct {
	// Type is the referenced resource type, or "*" for any.
	Type string
	// ChildType means the field names a parent of resources of this type.
	ChildType string
}

// IsZero reports whether r is no reference.
func (r Reference) IsZero() bool { return r.Type == "" && r.ChildType == "" }

// Enum is an enum.
type Enum struct {
	Node
	// Parent is the enclosing message, or the zero Ref at the top level.
	Parent Ref
	// JSONFormat is as that of a Message.
	JSONFormat string
	// Values is the enum's values in the order written.
	Values Range
	// Closed says a number that is not one of the values is not accepted,
	// as in proto2. The enums of proto3 are open.
	Closed bool
	// Local says other files cannot use the enum: it is marked local, or is
	// so by default, as what is nested in a message is from edition 2024 on.
	Local bool
	// Reserved is what no value of the enum may use.
	Reserved Reserved
}

// EnumValue is one value of an enum.
type EnumValue struct {
	Node
	// Parent is the index of the enum the value belongs to.
	Parent uint32
	// Number is the value's number.
	Number int32
	// HasJSONName says the value is not its name in JSON but JSONName, which
	// can be "". Only a value that does not come from a proto has one.
	HasJSONName bool
	JSONName    string
}

// JSON returns what the value is in JSON.
func (v *EnumValue) JSON() string {
	if v.HasJSONName {
		return v.JSONName
	}
	return v.Short()
}
