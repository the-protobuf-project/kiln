package lsp

import (
	"path/filepath"
	"strings"
	"testing"
)

// library is a small API in two files.
var library = map[string]string{
	"acme/library/v1/book.proto": `
syntax = "proto3";

package acme.library.v1;

import "google/api/resource.proto";

// A book on a shelf.
message Book {
  option (google.api.resource) = {
    type: "library.acme.com/Book"
    pattern: "shelves/{shelf}/books/{book}"
    singular: "book"
    plural: "books"
  };

  // The name of the book.
  string name = 1;
  // The cover.
  Cover cover = 2;

  // A picture.
  message Cover {
    // Where it is.
    string uri = 1;
  }
}
`,
	"acme/library/v1/service.proto": `
syntax = "proto3";

package acme.library.v1;

import "acme/library/v1/book.proto";
import "google/api/client.proto";
import "google/api/field_behavior.proto";
import "google/api/resource.proto";

// Lends books.
service LibraryService {
  option (google.api.default_host) = "library.acme.com";

  // Gets a book.
  rpc GetBook(GetBookRequest) returns (Book);
}

// The request of GetBook.
message GetBookRequest {
  // The book to get.
  string name = 1 [
    (google.api.field_behavior) = REQUIRED,
    (google.api.resource_reference).type = "library.acme.com/Book"
  ];
}
`,
}

func TestDefinitionAndHover(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{})
	c.initialize(dir, nil)
	service := filepath.Join(dir, "acme/library/v1/service.proto")
	book := filepath.Join(dir, "acme/library/v1/book.proto")
	text := strings.TrimLeft(library["acme/library/v1/service.proto"], "\n")
	c.open(service, text, 1)
	c.diagnostics(fileURI(service), 1)
	bookText := strings.TrimLeft(library["acme/library/v1/book.proto"], "\n")
	for _, tc := range []struct {
		mark string
		path string
		want Position
	}{
		{"returns (Book", book, at(bookText, "Book {", 0)},
		{"(GetBookRequest", service, at(text, "GetBookRequest {", 0)},
		{"book.proto\"", book, Position{}},
		{"Book\"\n", book, at(bookText, "Book {", 0)},
	} {
		var got Location
		pos := at(text, tc.mark, strings.IndexAny(tc.mark, "B(b")+1)
		if err := c.call("textDocument/definition", docAt(service, pos), &got); err != nil {
			t.Fatalf("%s: %v", tc.mark, err)
		}
		if got.URI != fileURI(tc.path) || got.Range.Start != tc.want {
			t.Errorf("%s: %+v, want %s at %+v", tc.mark, got, tc.path, tc.want)
		}
	}
	var h Hover
	if err := c.call("textDocument/hover", docAt(service, at(text, "GetBook(", 1)), &h); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"rpc acme.library.v1.LibraryService.GetBook(acme.library.v1.GetBookRequest) returns (acme.library.v1.Book)",
		"Gets a book.", "**Facts**", "- `aip.read_only`: `true` *derived by ",
	} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Errorf("the hover lacks %q:\n%s", want, h.Contents.Value)
		}
	}
	if h.Contents.Kind != "markdown" || h.Range.Start != at(text, "GetBook(", 0) || h.Range.End != at(text, "GetBook(", 7) {
		t.Errorf("hover %+v", h)
	}
	var none any = "x"
	if err := c.call("textDocument/hover", docAt(service, Position{0, 0}), &none); err != nil || none != nil {
		t.Errorf("hover on syntax: %v %v", none, err)
	}
	c.stop()
}

func TestSymbols(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{})
	c.initialize(dir, nil)
	book := filepath.Join(dir, "acme/library/v1/book.proto")
	text := strings.TrimLeft(library["acme/library/v1/book.proto"], "\n")
	var got []Symbol
	if err := c.call("textDocument/documentSymbol", docAt(book, Position{}), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "Book" || got[0].Kind != symbolStruct || len(got[0].Children) != 3 {
		t.Fatalf("%+v", got)
	}
	cover := got[0].Children[2]
	if cover.Name != "Cover" || cover.Selection.Start != at(text, "Cover {", 0) || len(cover.Children) != 1 {
		t.Errorf("%+v", cover)
	}
	if f := got[0].Children[0]; f.Name != "name" || f.Kind != symbolField || f.Detail != "string acme.library.v1.Book.name = 1" {
		t.Errorf("%+v", f)
	}
}

// docAt returns the parameters of a request about a place in a document.
func docAt(path string, p Position) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": fileURI(path)}, "position": p}
}
