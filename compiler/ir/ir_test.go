package ir

import (
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// library returns a small, well-formed module: one file with a Book
// resource, a Genre enum and a service with one method.
func library() *Module {
	src := source.NewSet()
	text := []byte("message Book {\n  string name = 1;\n}\n")
	src.Add(source.NewFile("library.proto", text))
	f := src.Get("library.proto")
	decl := source.Span{File: "library.proto", Start: f.At(1, 1), End: f.At(3, 2)}
	name := source.Span{File: "library.proto", Start: f.At(1, 9), End: f.At(1, 13)}
	book := Ref{Kind: KindMessage, Index: 0}
	return &Module{
		Sources: src,
		Files: []File{{Node: Node{Name: "library.proto"}, Package: "lib", Syntax: "proto3",
			Messages: []uint32{0, 1}, Enums: []uint32{0}, Services: []uint32{0}, Resources: []uint32{0}}},
		Messages: []Message{
			{Node: Node{Name: "lib.Book", Span: decl, NameSpan: name}, Fields: Range{0, 3}, Resource: Ref{Kind: KindResource}},
			{Node: Node{Name: "lib.GetBookRequest"}, Fields: Range{3, 1}},
		},
		Fields: []Field{
			{Node: Node{Name: "lib.Book.name"}, Number: 1, Type: Type{Scalar: String}, Behavior: Identifier},
			{Node: Node{Name: "lib.Book.genre"}, Number: 2, Type: Type{Scalar: EnumType, Ref: Ref{Kind: KindEnum}}},
			{Node: Node{Name: "lib.Book.tags"}, Number: 3, Type: Type{Scalar: String}, Card: Map, MapKey: String},
			{Node: Node{Name: "lib.GetBookRequest.name"}, Parent: 1, Number: 1, Type: Type{Scalar: String},
				Reference: Reference{Type: "lib.example.com/Book"}},
		},
		Enums:      []Enum{{Node: Node{Name: "lib.Genre"}, Values: Range{0, 1}}},
		EnumValues: []EnumValue{{Node: Node{Name: "lib.GENRE_UNSPECIFIED"}}},
		Services:   []Service{{Node: Node{Name: "lib.Library"}, Methods: Range{0, 1}}},
		Methods: []Method{{Node: Node{Name: "lib.Library.GetBook"}, Input: Ref{Kind: KindMessage, Index: 1}, Output: book,
			HTTP: []HTTPRule{{Verb: "GET", Path: "/v1/{name=books/*}"}}}},
		Resources: []Resource{{Node: Node{Name: "lib.example.com/Book"}, Patterns: []string{"books/{book}"}, Message: book}},
	}
}

func TestLookup(t *testing.T) {
	m := library()
	if r, ok := m.Lookup("lib.Book.genre"); !ok || r != (Ref{Kind: KindField, Index: 1}) {
		t.Fatalf("Lookup field = %v, %v", r, ok)
	}
	if r, ok := m.Resource("lib.example.com/Book"); !ok || m.Node(r).Name != "lib.example.com/Book" {
		t.Fatalf("Resource = %v, %v", r, ok)
	}
	if _, ok := m.FileByPath("library.proto"); !ok {
		t.Fatal("FileByPath missed")
	}
	if _, ok := m.Lookup("lib.Missing"); ok {
		t.Fatal("Lookup found a name that is not there")
	}
	if m.Node(Ref{}) != nil || m.Node(Ref{Kind: KindField, Index: 99}) != nil {
		t.Fatal("Node returned something for a ref that points at nothing")
	}
	if got := m.Node(Ref{Kind: KindField, Index: 1}).Short(); got != "genre" {
		t.Fatalf("Short = %q", got)
	}
}

func TestVerify(t *testing.T) {
	cases := []struct {
		name   string
		break_ func(m *Module)
		want   string
	}{
		{"well formed", func(m *Module) {}, ""},
		{"duplicate name", func(m *Module) { m.Messages[1].Name = "lib.Book" }, CodeDuplicateName},
		{"field type out of range", func(m *Module) { m.Fields[1].Type.Ref.Index = 7 }, CodeBadRef},
		{"field type of wrong kind", func(m *Module) { m.Fields[1].Type.Ref.Kind = KindMessage; m.Fields[1].Type.Ref.Index = 9 }, CodeBadRef},
		{"scalar with a ref", func(m *Module) { m.Fields[0].Type.Ref = Ref{Kind: KindEnum} }, CodeBadRef},
		{"field with no type", func(m *Module) { m.Fields[0].Type = Type{} }, CodeBadRef},
		{"map without key", func(m *Module) { m.Fields[2].MapKey = ScalarInvalid }, CodeBadRef},
		{"fields past the end", func(m *Module) { m.Messages[1].Fields.Len = 5 }, CodeBadRef},
		{"field with wrong parent", func(m *Module) { m.Fields[3].Parent = 0 }, CodeBadRef},
		{"oneof out of range", func(m *Module) { m.Fields[0].Oneof = 2 }, CodeBadRef},
		{"method with no response", func(m *Module) { m.Methods[0].Output = Ref{} }, CodeBadRef},
		{"node in a missing file", func(m *Module) { m.Enums[0].File = 3 }, CodeBadRef},
		{"span past the end", func(m *Module) { m.Messages[0].Span.End.Offset = 999 }, CodeBadSpan},
		{"name outside declaration", func(m *Module) { m.Messages[0].NameSpan.Start.Line, m.Messages[0].NameSpan.End.Line = 9, 9 }, CodeBadSpan},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := library()
			tc.break_(m)
			var c diag.Collector
			Verify(m, &c)
			all := c.All()
			if tc.want == "" {
				if len(all) != 0 {
					t.Fatalf("want no diagnostics, got %v", all)
				}
				return
			}
			if len(all) == 0 {
				t.Fatalf("want %s, got nothing", tc.want)
			}
			for _, d := range all {
				if d.Code != tc.want {
					t.Errorf("want only %s, got %v", tc.want, d)
				}
			}
		})
	}
}
