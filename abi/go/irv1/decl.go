// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package irv1

// Message is a message and what is declared in it.
type Message struct {
	Node
	// Local is set for a message that is only visible in its file.
	Local bool `json:"local,omitempty"`
	// JSONFormat is set when features.json_format of the message is not
	// that of its File: "allow" or "legacy_best_effort".
	JSONFormat    string    `json:"json_format,omitempty"`
	Resource      *Resource `json:"resource,omitempty"`
	Fields        []Field   `json:"fields,omitempty"`
	Oneofs        []Oneof   `json:"oneofs,omitempty"`
	Messages      []Message `json:"messages,omitempty"`
	Enums         []Enum    `json:"enums,omitempty"`
	Extensions    []Field   `json:"extensions,omitempty"`
	Extendable    []Numbers `json:"extendable,omitempty"`
	Reserved      []Numbers `json:"reserved,omitempty"`
	ReservedNames []string  `json:"reserved_names,omitempty"`
	// Synthetic is set for a message that kiln made for a request or a
	// response: it is not in the source.
	Synthetic bool `json:"synthetic,omitempty"`
	// SourceKind is the kind of a GraphQL type: "object", "interface",
	// "input" or "union".
	SourceKind string `json:"source_kind,omitempty"`
	// Implements are the full names of the interfaces a GraphQL type
	// implements.
	Implements []string `json:"implements,omitempty"`
}

// Oneof is a oneof of a message. Synthetic is set for the one that a proto3
// optional field makes.
type Oneof struct {
	Name      string `json:"name"`
	Synthetic bool   `json:"synthetic,omitempty"`
	// Discriminator is set for a oneof of OpenAPI that has one.
	Discriminator *Discriminator `json:"discriminator,omitempty"`
	// Comment, Options, Span and NameSpan are those of a Node.
	Comment  string   `json:"comment,omitempty"`
	Options  []Option `json:"options,omitempty"`
	Span     *Span    `json:"span,omitempty"`
	NameSpan *Span    `json:"name_span,omitempty"`
}

// Numbers is a range of field or value numbers, both ends included.
type Numbers struct {
	First int32 `json:"first"`
	Last  int32 `json:"last"`
}

// Field is a field of a message, or an extension.
type Field struct {
	Node
	// Extends is the message an extension extends.
	Extends string `json:"extends,omitempty"`
	Number  int32  `json:"number"`
	// Type is the scalar type, or "message" or "enum".
	Type string `json:"type"`
	// TypeName is the full name of the message or enum.
	TypeName string `json:"type_name,omitempty"`
	// Cardinality is "singular", "optional", "repeated" or "map".
	Cardinality string  `json:"cardinality"`
	MapKey      string  `json:"map_key,omitempty"`
	JSONName    string  `json:"json_name,omitempty"`
	Oneof       string  `json:"oneof,omitempty"`
	Default     *string `json:"default,omitempty"`
	// Behavior holds the google.api.field_behavior values, such as "required".
	Behavior  []string   `json:"behavior,omitempty"`
	Reference *Reference `json:"reference,omitempty"`
	Required  bool       `json:"required,omitempty"`
	Expanded  bool       `json:"expanded,omitempty"`
	Delimited bool       `json:"delimited,omitempty"`
	// Unverified is set for a string, or a map with strings as keys or
	// values, that parsers do not check to be UTF-8: every string of proto2,
	// and features.utf8_validation = NONE in an edition.
	Unverified bool `json:"unverified,omitempty"`
	// Location is where an OpenAPI parameter is: "path", "query", "header",
	// "cookie" or "querystring".
	Location string `json:"location,omitempty"`
	// Format is the OpenAPI "format" as written, also when kiln maps it to a
	// type.
	Format string `json:"format,omitempty"`
	// Nullable is set when OpenAPI allows null for it.
	Nullable bool `json:"nullable,omitempty"`
	// ScalarName is the full name of the GraphQL custom scalar it is
	// declared with.
	ScalarName string `json:"scalar_name,omitempty"`
	// Arguments are the arguments of a GraphQL field below the root.
	Arguments []Field `json:"arguments,omitempty"`
}

// Reference is the google.api.resource_reference of a field.
type Reference struct {
	Type      string `json:"type,omitempty"`
	ChildType string `json:"child_type,omitempty"`
}

// Enum is an enum and its values.
type Enum struct {
	Node
	Local         bool        `json:"local,omitempty"`
	Closed        bool        `json:"closed,omitempty"`
	JSONFormat    string      `json:"json_format,omitempty"` // as that of a Message
	Values        []EnumValue `json:"values,omitempty"`
	Reserved      []Numbers   `json:"reserved,omitempty"`
	ReservedNames []string    `json:"reserved_names,omitempty"`
}

// EnumValue is one value of an enum.
type EnumValue struct {
	Node
	Number   int32   `json:"number"`
	JSONName *string `json:"json_name,omitempty"`
}

// Service is a service and its methods.
type Service struct {
	Node
	DefaultHost string   `json:"default_host,omitempty"`
	OAuthScopes []string `json:"oauth_scopes,omitempty"`
	Methods     []Method `json:"methods,omitempty"`
}

// Method is one method of a service.
type Method struct {
	Node
	// Input and Output are full names of messages.
	Input           string       `json:"input"`
	Output          string       `json:"output"`
	ClientStreaming bool         `json:"client_streaming,omitempty"`
	ServerStreaming bool         `json:"server_streaming,omitempty"`
	HTTP            []HTTPRule   `json:"http,omitempty"`
	Signatures      [][]string   `json:"signatures,omitempty"`
	LongRunning     *LongRunning `json:"long_running,omitempty"`
	// SourcePath is the path as written under "paths" in OpenAPI.
	SourcePath string `json:"source_path,omitempty"`
	// Tags are all the tags of the operation, as written.
	Tags []string `json:"tags,omitempty"`
	// Summary and Description are as written.
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
	// Security are the alternatives in effect: the operation's own, else the
	// document's.
	Security []SecurityRequirement `json:"security,omitempty"`
	// Upgrade is the 101 response of the operation, as written.
	Upgrade *Upgrade `json:"upgrade,omitempty"`
}

// HTTPRule is one HTTP binding of a method, from google.api.http.
type HTTPRule struct {
	Verb         string `json:"verb"`
	Path         string `json:"path"`
	Body         string `json:"body,omitempty"`
	ResponseBody string `json:"response_body,omitempty"`
	// Variables is what the path binds, in the order written.
	Variables []PathVariable `json:"variables,omitempty"`
}

// PathVariable is one variable of the path of an HTTPRule.
type PathVariable struct {
	// Field is the request field it binds, "book.name" for a nested one.
	Field string `json:"field"`
	// Template is what it matches, as written after "=": "shelves/*/books/*".
	// It is "*" for a variable with no "=".
	Template string `json:"template"`
}

// LongRunning is the google.longrunning.operation_info of a method.
// ResponseType and MetadataType are as written, relative to the method's
// package unless fully qualified; the Name members are the full names of
// the messages they resolve to, left out when none does.
type LongRunning struct {
	ResponseType     string `json:"response_type,omitempty"`
	MetadataType     string `json:"metadata_type,omitempty"`
	ResponseTypeName string `json:"response_type_name,omitempty"`
	MetadataTypeName string `json:"metadata_type_name,omitempty"`
}

// Resource is a google.api.resource, declared on a message or in a file.
type Resource struct {
	Node
	Patterns []string `json:"patterns,omitempty"`
	Singular string   `json:"singular,omitempty"`
	Plural   string   `json:"plural,omitempty"`
	// NameField is as written, left out when not set: then it is "name".
	NameField string `json:"name_field,omitempty"`
	// History and Style are the enum names as written.
	History string   `json:"history,omitempty"`
	Style   []string `json:"style,omitempty"`
}
