package export

import (
	"encoding/json"
	"flag"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

var update = flag.Bool("update", false, "rewrite the golden file")

const library = `file b.proto
  package b
  syntax proto3
  message b.Pen
file a.proto
  package a
  syntax editions
  edition 2024
  import b.proto public
  option x.y 7 0801
  resource a.example/Shelf
    pattern shelves/{shelf}
  message a.Book
    doc "One <book>."
    resource a.example/Book
      pattern books/{book}
    extensions 100 199
    reserved 5 6
    reserved_name old
    oneof kind
    field name 1 string json=name behavior=required,immutable
    field size 2 int32 card=optional json=size default=""
    field pens 3 map<string,.b.Pen> json=pens
    field pen 4 .b.Pen card=optional oneof=kind json=pen
    field shelf 7 string json=shelf ref=a.example/Shelf
    message a.Book.Page local
  enum a.Color closed
    value RED 1
    value BLUE 2 json=blue
    value NONE 3 json=""
  extension a.hint 100 string card=optional extends=a.Book json=hint
  service a.Library
    method GetBook
      input .a.Book
      output .a.Book
      http GET /v1/{name=books/*}
      signature ""
      signature name
`

// load returns the module of library and the file a.proto.
func load(t *testing.T) (*ir.Module, ir.FileID) {
	t.Helper()
	var c diag.Collector
	m := text.Parse("library.kiln", []byte(library), &c)
	if m == nil {
		t.Fatal(c.All())
	}
	r, _ := m.FileByPath("a.proto")
	return m, ir.FileID(r.Index)
}

func TestJSON(t *testing.T) {
	m, id := load(t)
	book, _ := m.Lookup("a.Book")
	m.Node(book).NameSpan = source.Span{File: "a.proto", Start: source.Pos{Line: 2, Col: 9, Offset: 30}, End: source.Pos{Line: 2, Col: 13, Offset: 34}}
	got, err := JSON(m, []ir.FileID{id})
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/library.json")
	if *update {
		err = os.WriteFile("testdata/library.json", got, 0o644)
		want = got
	}
	if err != nil || string(got) != string(want) {
		t.Errorf("%v, -update rewrites the file; got:\n%s", err, got)
	}
	var all irv1.Document
	if data, err := JSON(m, nil); err != nil || json.Unmarshal(data, &all) != nil || len(all.Files) != 2 {
		t.Errorf("without a list of files: %d files, %v", len(all.Files), err)
	}
	if none, err := JSON(m, []ir.FileID{}); err != nil || !strings.Contains(string(none), `"files": []`) {
		t.Errorf("no files gives %s, %v", none, err)
	}
}

// TestDocumented checks that docs/ir.md has every type and member.
func TestDocumented(t *testing.T) {
	data, err := os.ReadFile("../../../docs/ir.md")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[reflect.Type]bool{}
	var visit func(typ reflect.Type)
	visit = func(typ reflect.Type) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		seen[typ] = true
		// docs/ir.md writes HttpRule where Go writes HTTPRule.
		name := strings.Replace(typ.Name(), "HTTP", "Http", 1)
		_, body, ok := strings.Cut(string(data), "\ninterface "+name+" ")
		body, _, _ = strings.Cut(body, "\n}")
		if !ok {
			t.Errorf("docs/ir.md has no interface %s", name)
		}
		for i := range typ.NumField() {
			f := typ.Field(i)
			visit(f.Type)
			tag, optional := strings.CutSuffix(f.Tag.Get("json"), ",omitempty")
			if optional {
				tag += "?"
			}
			if !f.Anonymous && !strings.Contains(body, "\n  "+tag+": ") {
				t.Errorf("interface %s in docs/ir.md has no %s", name, tag)
			}
		}
	}
	visit(reflect.TypeFor[irv1.Document]())
}
