// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package irv1

// Message is a message and what is declared in it.
type Message struct {
	Node
	// Local is set for a message that is only visible in its file.
	Local         bool      `json:"local,omitempty"`
	Resource      *Resource `json:"resource,omitempty"`
	Fields        []Field   `json:"fields,omitempty"`
	Oneofs        []Oneof   `json:"oneofs,omitempty"`
	Messages      []Message `json:"messages,omitempty"`
	Enums         []Enum    `json:"enums,omitempty"`
	Extensions    []Field   `json:"extensions,omitempty"`
	Extendable    []Numbers `json:"extendable,omitempty"`
	Reserved      []Numbers `json:"reserved,omitempty"`
	ReservedNames []string  `json:"reserved_names,omitempty"`
}

// Oneof is a oneof of a message. Synthetic is set for the one that a proto3
// optional field makes.
type Oneof struct {
	Name      string `json:"name"`
	Synthetic bool   `json:"synthetic,omitempty"`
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
}

// HTTPRule is one HTTP binding of a method, from google.api.http.
type HTTPRule struct {
	Verb         string `json:"verb"`
	Path         string `json:"path"`
	Body         string `json:"body,omitempty"`
	ResponseBody string `json:"response_body,omitempty"`
}

// LongRunning is the google.longrunning.operation_info of a method.
type LongRunning struct {
	ResponseType string `json:"response_type,omitempty"`
	MetadataType string `json:"metadata_type,omitempty"`
}

// Resource is a google.api.resource, declared on a message or in a file.
type Resource struct {
	Node
	Patterns []string `json:"patterns,omitempty"`
	Singular string   `json:"singular,omitempty"`
	Plural   string   `json:"plural,omitempty"`
}
