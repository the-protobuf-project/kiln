package aip

import (
	"fmt"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// TestLegacyRequired checks that a required field of proto2 is Required.
func TestLegacyRequired(t *testing.T) {
	var c diag.Collector
	m := text.Parse("legacy.kiln", []byte("file a.proto\n  message Item\n    field name 1 string wire=required\n    field size 2 int32\n"), &c)
	if m == nil {
		t.Fatal(c.All())
	}
	q := fact.NewTable(m, &c, 0).Query()
	for name, want := range map[string]bool{"Item.name": true, "Item.size": false} {
		r, _ := m.Lookup(name)
		if got := fact.Get(q, Required, r).V; got != want {
			t.Errorf("%s is required: %v", name, got)
		}
	}
}

// TestVersions checks that each version of an API is given its own
// declaration of a resource that both have.
func TestVersions(t *testing.T) {
	src := ""
	for _, v := range []string{"v1", "v2"} {
		src += fmt.Sprintf(`file lib/%[1]s.proto
  package lib.%[1]s
  message lib.%[1]s.Shelf
    resource lib.example.com/Shelf
      pattern shelves/{shelf}
    field name 1 string
  message lib.%[1]s.Book
    resource lib.example.com/Book
      pattern shelves/{shelf}/books/{book}
    field name 1 string
  message lib.%[1]s.DeleteBookRequest
    field name 1 string ref=lib.example.com/Book
    field parent 2 string child_ref=lib.example.com/Book
  message lib.%[1]s.Nothing
  service lib.%[1]s.Library
    method DeleteBook
      input .lib.%[1]s.DeleteBookRequest
      output .lib.%[1]s.Nothing
`, v)
	}
	var c diag.Collector
	m := text.Parse("versions.kiln", []byte(src), &c)
	if m == nil || len(c.All()) != 0 {
		t.Fatalf("fixture: %v", c.All())
	}
	q := fact.NewTable(m, &c, 0).Query()
	for _, v := range []string{"v1", "v2"} {
		name, _ := m.Lookup("lib." + v + ".DeleteBookRequest.name")
		parent, _ := m.Lookup("lib." + v + ".DeleteBookRequest.parent")
		book := fact.Get(q, References, name).V
		shelf := fact.Get(q, References, parent).V
		if m.Node(book) == nil || m.Node(shelf) == nil {
			t.Fatalf("%s: book %+v, shelf %+v", v, book, shelf)
		}
		if m.PackageOf(book) != "lib."+v || m.PackageOf(shelf) != "lib."+v {
			t.Errorf("%s: book is of %s, shelf of %s", v, m.PackageOf(book), m.PackageOf(shelf))
		}
	}
}
