package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// TestFormats writes the same problems in each format for programs.
func TestFormats(t *testing.T) {
	set := load(t, book, shelf)
	set.Get(shelf).Disk = "protos/" + shelf
	display := find(t, set, book, 12, "displayName")
	wide := find(t, set, shelf, 5, "size")
	linked := diag.New("core::0140::lower-snake", diag.Warning, display, "field %q should be lower_snake_case", "displayName").
		WithSuggestion(diag.Replace("rename it", display, "display_name", diag.MachineApplicable))
	linked.URL = "https://linter.aip.dev/140/lower-snake"
	ds := []diag.Diagnostic{
		linked,
		diag.New("kiln::after-wide", diag.Error, wide, "a column after <wide> characters").WithNote("a note").WithHelp("some help").
			WithSuggestion(diag.Suggestion{Message: "fill this in", Applicability: diag.HasPlaceholders, Edits: []diag.Edit{{Span: wide, NewText: "TODO"}}}),
		diag.New("kiln::nowhere", diag.Error, source.Span{}, "no input files"),
	}
	var json, sarif, none bytes.Buffer
	if err := WriteJSON(&json, set, ds); err != nil {
		t.Fatal(err)
	}
	golden(t, "format.json.golden", json.Bytes())
	if err := WriteSARIF(&sarif, set, ds, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	golden(t, "format.sarif.golden", sarif.Bytes())
	if err := WriteJSON(&none, set, nil); err != nil || none.String() != "[]\n" {
		t.Errorf("no problems are written as %q, %v", &none, err)
	}
}

// TestURLOnce checks that the page of a rule is named once per run.
func TestURLOnce(t *testing.T) {
	set := load(t, book)
	d := diag.New("core::0140::lower-snake", diag.Warning, find(t, set, book, 12, "displayName"), "wrong")
	d.URL = "https://linter.aip.dev/140/lower-snake"
	var out bytes.Buffer
	if err := Write(&out, set, []diag.Diagnostic{d, d}, Options{}); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(out.String(), "= help: see "+d.URL); n != 1 {
		t.Errorf("the page is named %d times:\n%s", n, &out)
	}
}
