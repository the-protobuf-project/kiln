package openapi

import (
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// TestSpans checks that the name of every field and message of the documents
// points at exactly the key that names it, in YAML and in JSON.
func TestSpans(t *testing.T) {
	for _, path := range []string{"testdata/json/api.json", "testdata/allof/api.yaml", "testdata/unions/api.yaml"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		name := path[strings.LastIndexByte(path, '/')+1:]
		res, diags, err := compileText(t, name, string(data))
		if err != nil {
			t.Fatalf("%s: %v %v", path, err, diags)
		}
		m := res.Module
		at := func(s source.Span) string {
			f := res.Sources.Get(s.File)
			if f == nil || !s.IsValid() || s.End.Offset > len(f.Content) || s.Start.Offset > s.End.Offset {
				t.Fatalf("%s: span %v is outside the file", path, s)
			}
			return strings.Trim(string(f.Content[s.Start.Offset:s.End.Offset]), "\"'")
		}
		checked := 0
		for i := range m.Fields {
			f := &m.Fields[i]
			if m.Files[f.File].Syntax != Syntax || f.JSONName == "" {
				continue
			}
			if got := at(f.NameSpan); got != f.JSONName {
				t.Errorf("%s: field %s points at %q", path, f.Name, got)
			}
			if !f.Span.Contains(f.NameSpan) {
				t.Errorf("%s: field %s is not around its name", path, f.Name)
			}
			checked++
		}
		for i := range m.Messages {
			msg := &m.Messages[i]
			if m.Files[msg.File].Syntax != Syntax || msg.Parent != (ir.Ref{}) || !msg.NameSpan.IsValid() || strings.HasSuffix(msg.Name, "Request") {
				continue
			}
			if got := at(msg.NameSpan); got != msg.Short() {
				t.Errorf("%s: message %s points at %q", path, msg.Name, got)
			}
			checked++
		}
		if checked < 5 {
			t.Errorf("%s: only %d names checked", path, checked)
		}
	}
}

// TestJSONIsYAML compiles a JSON document once as JSON and once as YAML, which
// it also is. The graphs must be the same.
func TestJSONIsYAML(t *testing.T) {
	data, err := os.ReadFile("testdata/json/api.json")
	if err != nil {
		t.Fatal(err)
	}
	asJSON, _, err1 := compileText(t, "api.json", string(data))
	asYAML, _, err2 := compileText(t, "api.yaml", string(data))
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	a, b := &asJSON.Module.Fields, &asYAML.Module.Fields
	if len(*a) != len(*b) || len(*a) == 0 {
		t.Fatalf("%d fields and %d", len(*a), len(*b))
	}
	for i := range *a {
		x, y := (*a)[i], (*b)[i]
		if x.Name != y.Name || x.Number != y.Number || x.Span.Start != y.Span.Start || x.Span.End != y.Span.End || x.NameSpan.Start != y.NameSpan.Start {
			t.Errorf("field %d: %s %v and %s %v", i, x.Name, x.Span, y.Name, y.Span)
		}
	}
}
