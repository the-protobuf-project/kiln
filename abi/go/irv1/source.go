// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package irv1

import "encoding/json"

// The types of this file and of security.go are for what an OpenAPI document
// or a GraphQL schema says and a proto cannot. A proto input has none of them,
// and they are in the JSON only, not in the text form of the graph.

// SourceExtension is one "x-" key of the OpenAPI object a node came from.
type SourceExtension struct {
	// Name is the key as written, such as "x-immutable".
	Name string `json:"name"`
	// Value is the value as JSON, unchanged.
	Value json.RawMessage `json:"value"`
	Span  *Span           `json:"span,omitempty"`
}

// Info is the OpenAPI info object, as written.
type Info struct {
	Title          string   `json:"title,omitempty"`
	Version        string   `json:"version,omitempty"`
	Summary        string   `json:"summary,omitempty"`
	Description    string   `json:"description,omitempty"`
	TermsOfService string   `json:"terms_of_service,omitempty"`
	Contact        *Contact `json:"contact,omitempty"`
	License        *License `json:"license,omitempty"`
}

// Contact is the contact of an OpenAPI info object.
type Contact struct {
	Name  string `json:"name,omitempty"`
	URL   string `json:"url,omitempty"`
	Email string `json:"email,omitempty"`
}

// License is the license of an OpenAPI info object.
type License struct {
	Name       string `json:"name,omitempty"`
	Identifier string `json:"identifier,omitempty"`
	URL        string `json:"url,omitempty"`
}

// Server is one server of an OpenAPI document.
type Server struct {
	URL         string           `json:"url"`
	Description string           `json:"description,omitempty"`
	Variables   []ServerVariable `json:"variables,omitempty"`
}

// ServerVariable is a variable of a server URL.
type ServerVariable struct {
	Name        string   `json:"name"`
	Default     string   `json:"default,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Description string   `json:"description,omitempty"`
}

// Scalar is a custom scalar of a GraphQL schema. Its name is the full name.
type Scalar struct {
	Node
	// SpecifiedBy is the URL of its @specifiedBy directive.
	SpecifiedBy string `json:"specified_by,omitempty"`
}

// Discriminator tells which member of a oneof a value is, as OpenAPI does.
type Discriminator struct {
	// Property is the name of the property that tells.
	Property string                 `json:"property"`
	Mapping  []DiscriminatorMapping `json:"mapping,omitempty"`
}

// DiscriminatorMapping maps a value of the discriminator property to a member.
type DiscriminatorMapping struct {
	Value string `json:"value"`
	// Field is the name of the field of the oneof that the value selects.
	Field string `json:"field"`
}
