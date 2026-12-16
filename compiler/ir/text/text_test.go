package text

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

const library = `file google/api/resource.proto
  package google.api
file acme/library/v1/library.proto
  package acme.library.v1
  syntax proto3
  import google/api/resource.proto
  option java_package 1 0a03666f6f
  resource library.acme.com/Shelf
    pattern shelves/{shelf}
  message acme.library.v1.Book
    doc "A book.\nIt has \"pages\"."
    resource library.acme.com/Book
      pattern shelves/{shelf}/books/{book}
      singular book
      plural books
    oneof kind
    oneof _subtitle synthetic
    field name 1 string json=name behavior=identifier
    field title 2 string json=title behavior=required
      doc "The title."
    field genre 3 .acme.library.v1.Genre json=genre
    field tags 4 map<string,string> json=tags
    field cover 5 .acme.library.v1.Book.Cover card=optional oneof=kind json=cover
    field subtitle 6 string card=optional oneof=_subtitle json=subtitle
    field authors 7 string card=repeated json=authors behavior=output_only,unordered_list
      option mcp.v1.hint 50001 -
    message acme.library.v1.Book.Cover
      field url 1 string json=url
    enum acme.library.v1.Book.Format
      value FORMAT_UNSPECIFIED 0
  message acme.library.v1.GetBookRequest
    field name 1 string json=name behavior=required ref=library.acme.com/Book
  message acme.library.v1.ListBooksRequest
    field parent 1 string json=parent child_ref=library.acme.com/Book
  enum acme.library.v1.Genre
    value GENRE_UNSPECIFIED 0
    value FICTION 1 json=fiction
      doc "Made up."
    value NO_GENRE 2 json=""
  service acme.library.v1.LibraryService
    host library.acme.com
    scope https://example.com/auth/library
    method GetBook
      doc "Retrieves one book."
      input .acme.library.v1.GetBookRequest
      output .acme.library.v1.Book
      http GET /v1/{name=shelves/*/books/*}
      http POST /v1/books:get body=* response_body=book
      signature name
      signature ""
    method WatchBooks
      input stream .acme.library.v1.ListBooksRequest
      output stream .acme.library.v1.Book
      lro response=Book metadata="Watch Metadata"
`

func parse(t *testing.T, src string) *ir.Module {
	t.Helper()
	var c diag.Collector
	m := Parse("library.kiln", []byte(src), &c)
	if m == nil {
		t.Fatalf("Parse failed: %v", c.All())
	}
	return m
}

func TestRoundTrip(t *testing.T) {
	m := parse(t, library)
	got := Print(m)
	if got != library {
		t.Fatalf("print differs from source:\n%s", got)
	}
	if again := Print(parse(t, got)); again != got {
		t.Fatal("print, parse, print is not stable")
	}
	var c diag.Collector
	ir.Verify(m, &c)
	if all := c.All(); len(all) != 0 {
		t.Fatalf("parsed module does not verify: %v", all)
	}
}

func TestParsedShape(t *testing.T) {
	m := parse(t, library)
	cover, _ := m.Lookup("acme.library.v1.Book.cover")
	f := m.Fields[cover.Index]
	if f.Card != ir.Optional || f.Oneof != 1 || f.Type.Scalar != ir.MessageType || m.Node(f.Type.Ref).Name != "acme.library.v1.Book.Cover" {
		t.Fatalf("cover = %+v", f)
	}
	tags, _ := m.Lookup("acme.library.v1.Book.tags")
	if f := m.Fields[tags.Index]; f.Card != ir.Map || f.MapKey != ir.String || f.Type.Scalar != ir.String {
		t.Fatalf("tags = %+v", f)
	}
	if _, ok := m.Lookup("acme.library.v1.FICTION"); !ok {
		t.Fatal("an enum value is named beside its enum, not inside it")
	}
	book, _ := m.Resource("library.acme.com/Book")
	if r := m.Resources[book.Index]; m.Node(r.Message).Name != "acme.library.v1.Book" || r.Plural != "books" {
		t.Fatalf("resource = %+v", r)
	}
	watch, _ := m.Lookup("acme.library.v1.LibraryService.WatchBooks")
	if w := m.Methods[watch.Index]; !w.ClientStreaming || !w.ServerStreaming || w.LongRunning.MetadataType != "Watch Metadata" {
		t.Fatalf("WatchBooks = %+v", w)
	}
	if f := m.Files[1]; len(f.Imports) != 1 || f.Imports[0] != 0 || len(f.Resources) != 2 {
		t.Fatalf("file = %+v", f)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"not a file", "message a.B\n", "top level"},
		{"odd indent", "file a.proto\n   package a\n", "indentation"},
		{"skipped level", "file a.proto\n    package a\n", "indentation"},
		{"unknown line", "file a.proto\n  colour red\n", "does not belong"},
		{"unknown type", "file a.proto\n  message a.B\n    field x 1 text\n", "not a type"},
		{"unresolved type", "file a.proto\n  message a.B\n    field x 1 .a.C\n", "not a message or enum"},
		{"bad number", "file a.proto\n  message a.B\n    field x one string\n", "not a number"},
		{"missing argument", "file a.proto\n  message a.B\n    field x\n", "needs at least"},
		{"unknown pair", "file a.proto\n  message a.B\n    field x 1 string colour=red\n", "does not take"},
		{"unknown behaviour", "file a.proto\n  message a.B\n    field x 1 string behavior=shiny\n", "does not take"},
		{"unknown oneof", "file a.proto\n  message a.B\n    field x 1 string oneof=k\n", "does not take"},
		{"open quote", "file a.proto\n  package \"a\n", "syntax"},
		{"missing import", "file a.proto\n  import b.proto\n", "not in this module"},
		{"bad output", "file a.proto\n  service a.S\n    method M\n      input a.B\n", "is written as"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var c diag.Collector
			if m := Parse("x.kiln", []byte(tc.src), &c); m != nil {
				t.Fatal("Parse returned a module for bad input")
			}
			all := c.All()
			if len(all) == 0 || all[0].Code != CodeSyntax || !strings.Contains(all[0].Message, tc.want) {
				t.Fatalf("want an error containing %q, got %v", tc.want, all)
			}
		})
	}
}
