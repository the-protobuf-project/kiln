// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

// Package factsv1 holds the Go types of kiln.facts.v1, the facts as JSON that
// "kiln --emit=facts" writes and that kiln attaches for its plugins.
// docs/facts.md in the kiln repository describes the format and every key.
//
// kiln writes the format with these same types. Decode it with encoding/json,
// then find a node with Index and read a fact with Fact.Decode:
//
//	var doc factsv1.Document
//	err := json.Unmarshal(data, &doc)
//	node := doc.Index()[factsv1.Name{Kind: "method", Name: "acme.v1.Library.GetBook", File: "acme/v1/library.proto"}]
//	var readOnly bool
//	err = node.Facts["aip.read_only"].Decode(&readOnly)
//
// Within one version members and keys are only added, and a reader ignores
// what it does not know.
package factsv1

import (
	"encoding/json"
	"errors"
)

// Version names the format.
const Version = "kiln.facts.v1"

// Document is the whole output.
type Document struct {
	// Version is always Version.
	Version string `json:"version"`
	// Nodes are in the order of the module, one kind after the other.
	Nodes []Node `json:"nodes"`
}

// Index returns the nodes by name. The pointers point into d.Nodes.
func (d *Document) Index() map[Name]*Node {
	out := make(map[Name]*Node, len(d.Nodes))
	for i := range d.Nodes {
		out[d.Nodes[i].Name] = &d.Nodes[i]
	}
	return out
}

// Name says which declaration is meant. The file is needed because a resource
// type can be declared in more than one.
type Name struct {
	// Kind is "file", "message", "field", "enum", "value", "service",
	// "method", "resource" or "extension".
	Kind string `json:"kind"`
	// Name is the full name, the type of a resource, or the path of a file.
	Name string `json:"name"`
	// File is the file it is declared in, as it is imported.
	File string `json:"file"`
}

// Node is one declaration and its facts, by key.
type Node struct {
	Name
	Facts map[string]Fact `json:"facts"`
}

// Fact is one answer and where it came from.
type Fact struct {
	// Value is the answer as JSON. A declaration is a Name, and null when
	// there is none. docs/facts.md gives the shape for each key.
	Value json.RawMessage `json:"value"`
	// Source is "default", "derived", "annotation" or "overlay".
	Source string `json:"source"`
	// Rule is the id of the rule that derived the value.
	Rule string `json:"rule,omitempty"`
	// At is where an annotation or an overlay is written.
	At *Position `json:"at,omitempty"`
}

// Decode decodes the value of f into v, as json.Unmarshal does. A fact that
// is not there, the zero Fact, is an error.
func (f Fact) Decode(v any) error {
	if f.Value == nil {
		return errors.New("factsv1: no such fact")
	}
	return json.Unmarshal(f.Value, v)
}

// Position is a place in a file. Line and Column count from 1.
type Position struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}
