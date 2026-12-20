package ir

import "github.com/the-protobuf-project/kiln/compiler/source"

// Node is what every kind of node shares.
type Node struct {
	// Name is fully qualified: "acme.library.v1.Book" for a message,
	// "acme.library.v1.Book.title" for a field, the import path for a file,
	// and the resource type ("library.acme.com/Book") for a resource.
	Name string
	// File is the file the node was declared in.
	File FileID
	// Span covers the whole declaration.
	Span source.Span
	// NameSpan covers only the name, which is what a rename fix rewrites.
	NameSpan source.Span
	// Comment is the leading comment with its markers removed.
	Comment string
	// Options holds every option that has no typed field at level 1, in
	// the order written.
	Options []Option
	// SourceName is the name as written in the source, set only when it
	// differs from Short. Messages that kiln made have none.
	SourceName string
	// SourceExtensions are the "x-" keys of the OpenAPI object the node came
	// from, in the order written.
	SourceExtensions []SourceExtension
}

// Option is one option as written.
type Option struct {
	// Name is the option's name: "deprecated" for a standard option, or
	// the fully qualified extension name, such as "mcp.v1.tool".
	Name string
	// Number is the option's field number in its options message.
	Number int32
	// Raw is the value in protobuf wire format, with no tag and no length
	// prefix: the bytes of a string, the varint of a number, or the encoded
	// fields of a message, which a plugin unmarshals into its own type.
	Raw []byte
	// Span covers the option where it was set, which is what a fix deletes.
	Span source.Span
}

// Short returns the last element of n's name: "title" for
// "acme.library.v1.Book.title". A name with no dot is returned whole.
func (n *Node) Short() string {
	for i := len(n.Name) - 1; i >= 0; i-- {
		if n.Name[i] == '.' {
			return n.Name[i+1:]
		}
	}
	return n.Name
}
