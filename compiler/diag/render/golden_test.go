package render

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

const (
	book  = "library/v1/book.proto"
	shelf = "library/v1/shelf.proto"
)

// load returns a set holding the named files from testdata/src.
func load(t *testing.T, paths ...string) *source.Set {
	t.Helper()
	set := source.NewSet()
	for _, p := range paths {
		data, err := os.ReadFile(filepath.Join("testdata", "src", filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		set.Add(source.NewFile(p, data))
	}
	return set
}

// find returns the span of the first occurrence of text on a line.
func find(t *testing.T, set *source.Set, path string, line int, text string) source.Span {
	t.Helper()
	f := set.Get(path)
	i := strings.Index(f.Line(line), text)
	if i < 0 {
		t.Fatalf("%s:%d: no %q", path, line, text)
	}
	return source.Span{File: path, Start: f.At(line, i+1), End: f.At(line, i+1+len(text))}
}

func TestGolden(t *testing.T) {
	set := load(t, book, shelf)
	display := find(t, set, book, 12, "displayName")
	alias := find(t, set, book, 14, "1")
	whole := source.Span{File: book, Start: set.Get(book).At(6, 1), End: set.Get(book).At(15, 2)}
	shelfName := find(t, set, shelf, 4, "shelfName")
	insert := source.Span{File: book, Start: set.Get(book).At(14, 1), End: set.Get(book).At(14, 1)}

	lowerSnake := diag.New("core::0140::lower-snake", diag.Warning, display,
		"field %q should be lower_snake_case", "displayName").
		WithNote("field names are lower_snake_case so every language can map them").
		WithHelp("see https://google.aip.dev/140").
		WithSuggestion(diag.Replace("rename it", display, "display_name", diag.MachineApplicable))
	cases := map[string][]diag.Diagnostic{
		"warning_suggestion": {lowerSnake},
		"error_label_note": {diag.New("kiln::duplicate-field-number", diag.Error, alias,
			"field number 1 is used twice in message %q", "Book").
			WithLabel(find(t, set, book, 8, "1"), "first used here").
			WithNote("every field of a message needs its own number")},
		"missing_file": {diag.New("kiln::unused-import", diag.Warning,
			source.Span{File: "library/v1/gone.proto", Start: source.Pos{Line: 3, Col: 8}},
			"import %q is not used", "google/api/resource.proto").
			WithLabel(source.Span{File: "library/v1/gone.proto", Start: source.Pos{Line: 9, Col: 3}}, "last use was removed here").
			WithNote("the file was not read, so there is no line to show")},
		"tab_indent": {diag.New("core::0140::lower-snake", diag.Warning, shelfName,
			"field %q should be lower_snake_case", "shelfName").
			WithSuggestion(diag.Replace("rename it", shelfName, "shelf_name", diag.MachineApplicable))},
		"multi_line": {diag.New("core::0123::resource-annotation", diag.Error, whole,
			"message %q has a name field but no google.api.resource annotation", "Book").
			WithLabel(find(t, set, book, 8, "name"), "the name field")},
		"non_ascii": {diag.New("kiln::field-number-gap", diag.Note,
			find(t, set, shelf, 5, "= 2"), "field number 2 follows %q", "größe").
			WithLabel(find(t, set, shelf, 5, "größe"), "this field").
			WithLabel(find(t, set, shelf, 5, "size"), "after two wide characters")},
		"review_and_summary": {
			lowerSnake,
			diag.New("core::0192::has-comments", diag.Warning, find(t, set, book, 14, "name_alias"),
				"field %q has no comment", "name_alias").
				WithSuggestion(diag.Suggestion{Message: "add a comment", Applicability: diag.HasPlaceholders,
					Edits: []diag.Edit{{Span: insert, NewText: "  // TODO: describe name_alias.\n"}}}),
			diag.New("kiln::parse", diag.Error, source.Span{}, "no input files"),
		},
	}
	for name, ds := range cases {
		t.Run(name, func(t *testing.T) {
			var got bytes.Buffer
			if err := Write(&got, set, ds, Options{}); err != nil {
				t.Fatal(err)
			}
			golden(t, name+".golden", got.Bytes())
		})
	}
}

// golden compares got with testdata/name, or writes it with -update.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("output differs from %s\n--- got ---\n%s--- want ---\n%s", path, got, want)
	}
}
