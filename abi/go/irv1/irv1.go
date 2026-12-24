// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package irv1 holds the Go types of kiln.ir.v1, the API graph as JSON that
// "kiln --emit=ir-json" writes and that kiln attaches for its plugins.
// docs/ir.md in the kiln repository describes every member.
//
// kiln writes the format with these same types, so they cannot drift from it.
// Decode it with encoding/json:
//
//	var doc irv1.Document
//	err := json.Unmarshal(data, &doc)
//
// Within one version members are only added, and a reader ignores what it does
// not know. A member that is empty or false is left out of the JSON.
package irv1

// Version names the format.
const Version = "kiln.ir.v1"

// Document is the whole output.
type Document struct {
	// Version is always Version.
	Version string `json:"version"`
	// Files come after the files they import.
	Files []File `json:"files"`
}

// File returns the file with the given path, or nil.
func (d *Document) File(path string) *File {
	for i := range d.Files {
		if d.Files[i].Name == path {
			return &d.Files[i]
		}
	}
	return nil
}

// Node is what every declaration has.
type Node struct {
	// Name is the full name, the type of a resource, or the path of a file.
	Name string `json:"name"`
	// File is the file the node is written in, when that is not the one it
	// is listed under.
	File string `json:"file,omitempty"`
	// Comment is the comment before it, without its markers.
	Comment string `json:"comment,omitempty"`
	// Options are the options that have no member of their own.
	Options []Option `json:"options,omitempty"`
	// Span is the whole declaration, NameSpan only its name.
	Span     *Span `json:"span,omitempty"`
	NameSpan *Span `json:"name_span,omitempty"`
	// SourceName is the name as written in the source, set only when it
	// differs from the last part of Name.
	SourceName string `json:"source_name,omitempty"`
	// SourceExtensions are the "x-" keys of the OpenAPI object the node came
	// from, in the order written.
	SourceExtensions []SourceExtension `json:"source_extensions,omitempty"`
}

// Option is one option, as protobuf encodes its value.
type Option struct {
	// Name is "deprecated", or the full name of an extension.
	Name string `json:"name"`
	// Number is its field number in the options message.
	Number int32 `json:"number"`
	// Value is the value in the protobuf wire format.
	Value []byte `json:"value"`
	Span  *Span  `json:"span,omitempty"`
}

// Span is a place in the file the node is in. End is the place after the last
// character.
type Span struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// Position is a place in a file. Line and Column count from 1, Offset from 0,
// all in bytes.
type Position struct {
	Line   int `json:"line"`
	Column int `json:"column"`
	Offset int `json:"offset"`
}

// File is one file and what it declares.
type File struct {
	Node
	Package string `json:"package,omitempty"`
	// Syntax is "proto2", "proto3", "editions", "openapi" or "graphql".
	Syntax string `json:"syntax"`
	// Edition is set when Syntax is "editions", such as "2023" or "2024",
	// and for OpenAPI it is the version, such as "3.1".
	Edition string `json:"edition,omitempty"`
	// JSONFormat is features.json_format as it holds in a protobuf file,
	// after the defaults of its syntax: "allow" or "legacy_best_effort". A
	// message or an enum for which another holds says so itself.
	JSONFormat string       `json:"json_format,omitempty"`
	Imports    []FileImport `json:"imports,omitempty"`
	Messages   []Message    `json:"messages,omitempty"`
	Enums      []Enum       `json:"enums,omitempty"`
	Services   []Service    `json:"services,omitempty"`
	Extensions []Field      `json:"extensions,omitempty"`
	// Resources are those of google.api.resource_definition.
	Resources []Resource `json:"resources,omitempty"`
	// Info is the OpenAPI info object.
	Info *Info `json:"info,omitempty"`
	// Servers are all the servers of an OpenAPI document, in order.
	Servers         []Server         `json:"servers,omitempty"`
	SecuritySchemes []SecurityScheme `json:"security_schemes,omitempty"`
	// Scalars are the custom scalars of a GraphQL schema.
	Scalars []Scalar `json:"scalars,omitempty"`
}

// FileImport is one import of a file.
type FileImport struct {
	Path   string `json:"path"`
	Public bool   `json:"public,omitempty"`
	// Option is set for "import option", in edition 2024.
	Option bool `json:"option,omitempty"`
}
