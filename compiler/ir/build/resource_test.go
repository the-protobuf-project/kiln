package build

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestDuplicateResource(t *testing.T) {
	const head = "syntax = \"proto3\";\nimport \"google/api/resource.proto\";\n"
	fsys := fstest.MapFS{
		"a.proto": {Data: []byte(head + `package a;
message Book { option (google.api.resource) = {type: "x.com/Book" pattern: "books/{book}"}; }`)},
		"b.proto": {Data: []byte(head + `package b;
option (google.api.resource_definition) = {type: "x.com/Book" pattern: "b/{b}"};
option (google.api.resource_definition) = {type: "x.com/Pen" pattern: "pens/{pen}"};
option (google.api.resource_definition) = {pattern: "no-type"};`)},
	}
	m, got := codes(t, fsys, "a.proto", "b.proto")
	if len(got) != 1 || got[0] != CodeOption {
		t.Fatalf("codes = %v", got)
	}
	books := m.ResourcesOf("x.com/Book")
	if len(books) != 2 || m.Resources[books[0].Index].Message.IsZero() || m.Resources[books[1].Index].Patterns[0] != "b/{b}" {
		t.Errorf("declarations of Book = %+v", books)
	}
	pen, _ := m.Resource("x.com/Pen")
	b, _ := m.FileByPath("b.proto")
	if res := m.Files[b.Index].Resources; len(res) != 2 || res[0] != books[1].Index || res[1] != pen.Index {
		t.Errorf("resources of b.proto = %v", res)
	}
	if got := m.Sources.Get("b.proto").Text(m.Node(pen).Span); !strings.Contains(got, "x.com/Pen") || strings.Contains(got, "x.com/Book") {
		t.Errorf("span of the second definition covers %q", got)
	}
}

// TestTwoMessagesOneResource checks that two messages of a package cannot be
// the same resource, and that messages of two packages can.
func TestTwoMessagesOneResource(t *testing.T) {
	const book = ` { option (google.api.resource) = {type: "x.com/Book" pattern: "books/{book}"}; }`
	fsys := fstest.MapFS{}
	for name, pkg := range map[string]string{"a": "x.v1", "b": "x.v1", "c": "x.v2"} {
		fsys[name+".proto"] = &fstest.MapFile{Data: []byte("syntax = \"proto3\";\nimport \"google/api/resource.proto\";\npackage " + pkg + ";\nmessage Book" + name + book)}
	}
	m, got := codes(t, fsys, "a.proto", "b.proto", "c.proto")
	if len(got) != 1 || got[0] != CodeDuplicate {
		t.Fatalf("codes = %v", got)
	}
	if all := m.ResourcesOf("x.com/Book"); len(all) != 2 || m.PackageOf(all[1]) != "x.v2" {
		t.Errorf("declarations = %+v", all)
	}
}
