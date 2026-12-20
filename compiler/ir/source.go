package ir

import "github.com/the-protobuf-project/kiln/compiler/source"

// This file and security.go hold what an OpenAPI document or a GraphQL schema
// says and a proto cannot. They are the same data as the members that
// docs/ir.md lists as source-only. A front end fills them after the module is
// built, finding nodes by full name; export writes them. Nothing here is in
// the text form, and verification, facts and lint do not look at it.

// SourceExtension is one "x-" key of the OpenAPI object a node came from.
type SourceExtension struct {
	// Name is the key as written, such as "x-immutable".
	Name string
	// Value is the value as compact JSON, unchanged.
	Value []byte
	// Span covers the key and its value, or is zero when not known.
	Span source.Span
}

// Info is the OpenAPI info object, as written.
type Info struct {
	Title, Version, Summary, Description, TermsOfService string
	Contact                                              *Contact
	License                                              *License
}

// Contact is the contact of an OpenAPI info object.
type Contact struct {
	Name, URL, Email string
}

// License is the license of an OpenAPI info object.
type License struct {
	Name, Identifier, URL string
}

// Server is one server of an OpenAPI document.
type Server struct {
	URL         string
	Description string
	Variables   []ServerVariable
}

// ServerVariable is a variable of a server URL.
type ServerVariable struct {
	Name        string
	Default     string
	Enum        []string
	Description string
}

// CustomScalar is a custom scalar of a GraphQL schema. Its Node.Name is the full
// name. It is not in Module: only the file lists it.
type CustomScalar struct {
	Node
	// SpecifiedBy is the URL of its @specifiedBy directive.
	SpecifiedBy string
}

// Discriminator tells which member of a oneof a value is.
type Discriminator struct {
	// Property is the name of the property that tells.
	Property string
	Mapping  []DiscriminatorMapping
}

// DiscriminatorMapping maps a value of the discriminator property to the name
// of a field of the oneof.
type DiscriminatorMapping struct {
	Value, Field string
}
