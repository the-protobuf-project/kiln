package export

import (
	"encoding/json"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// shape is a struct value with each sort of member.
type shape struct {
	MinOpen bool
	Book    ir.Ref
	Inner   *shape
	Names   []string
}

const library = `file a.proto
  package a
  message a.Book
    field name 1 string
file b.proto
  package b
  message b.Pen
`

func TestJSON(t *testing.T) {
	var c diag.Collector
	m := text.Parse("library.kiln", []byte(library), &c)
	if m == nil {
		t.Fatal(c.All())
	}
	book, _ := m.Lookup("a.Book")
	field, _ := m.Lookup("a.Book.name")
	table := fact.NewTable(m, &c, 0)
	table.Register(
		&fact.Key[shape]{ID: "t.shape", Kind: ir.KindMessage, Rules: []fact.Rule[shape]{{ID: "t/shape", Derive: func(*fact.Query, ir.Ref) (shape, bool) {
			return shape{MinOpen: true, Book: book, Inner: &shape{Names: []string{"<x>"}}}, true
		}}}},
		&fact.Key[ir.Ref]{ID: "t.node", Kind: ir.KindField},
		&fact.Key[int]{ID: "t.size", Kind: ir.KindField},
		&fact.Key[bool]{ID: "t.required", Kind: ir.KindFile, Required: true},
	)
	table.Override("t.size", field, 3, source.Span{File: "kiln.yaml", Start: source.Pos{Line: 4, Col: 2}, End: source.Pos{Line: 4, Col: 3}})
	file, _ := m.FileByPath("a.proto")
	got, err := JSON(table, []ir.FileID{ir.FileID(file.Index)})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"version":"kiln.facts.v1","nodes":[` +
		`{"kind":"file","name":"a.proto","file":"a.proto","facts":{}},` +
		`{"kind":"message","name":"a.Book","file":"a.proto","facts":{"t.shape":{"value":{"book":{"kind":"message","name":"a.Book","file":"a.proto"},"inner":{"names":["<x>"]},"min_open":true},"source":"derived","rule":"t/shape"}}},` +
		`{"kind":"field","name":"a.Book.name","file":"a.proto","facts":{"t.node":{"value":null,"source":"default"},"t.size":{"value":3,"source":"overlay","at":{"file":"kiln.yaml","line":4,"column":2}}}}]}`
	if !sameJSON(t, got, []byte(want)) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if doc, _, _ := document(table, nil); len(doc.Nodes) != 5 {
		t.Errorf("%d nodes without a list of files, want 5", len(doc.Nodes))
	}
}

// sameJSON compares two texts without their layout.
func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var out [2]string
	for i, text := range [][]byte{a, b} {
		var v any
		if err := json.Unmarshal(text, &v); err != nil {
			t.Fatalf("%v in %s", err, text)
		}
		flat, _ := json.Marshal(v)
		out[i] = string(flat)
	}
	return out[0] == out[1]
}
