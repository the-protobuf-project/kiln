package lsp

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDiagnostics(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{})
	c.initialize(dir, nil)
	book := filepath.Join(dir, "acme/library/v1/book.proto")
	text := strings.TrimLeft(library["acme/library/v1/book.proto"], "\n")
	c.open(book, text, 1)
	good := c.diagnostics(fileURI(book), 1)
	if errorsIn(good) != 0 || len(good.Diagnostics) == 0 {
		t.Fatalf("a good file: %+v", good.Diagnostics)
	}
	// An error that is not on disk, then its fix.
	broken := strings.Replace(text, "Cover cover = 2;", "Covers cover = 2;", 1)
	c.change(book, broken, 2)
	p := c.diagnostics(fileURI(book), 2)
	if errorsIn(p) != 1 || p.Diagnostics[0].Code != "proto::link" || p.Diagnostics[0].Range.Start != at(broken, "Covers", 0) {
		t.Fatalf("%+v", p.Diagnostics)
	}
	c.change(book, text, 3)
	if p := c.diagnostics(fileURI(book), 3); !slices.Equal(codesOf(p), codesOf(good)) {
		t.Fatalf("fixed, yet %+v", p.Diagnostics)
	}
	// A file that is only in the editor.
	fresh := filepath.Join(dir, "acme/library/v1/new.proto")
	c.open(fresh, "syntax = \"proto3\";\npackage acme.library.v1;\nimport \"acme/library/v1/book.proto\";\nmessage Shelf { Book book = 1; Nope nope = 2; }\n", 1)
	p = c.diagnostics(fileURI(fresh), 1)
	if errorsIn(p) != 1 || !strings.Contains(p.Diagnostics[0].Message, "Nope") {
		t.Fatalf("%+v", p.Diagnostics)
	}
	c.notify("textDocument/didClose", map[string]any{"textDocument": map[string]any{"uri": fileURI(fresh)}})
	c.wait(func(m message) bool {
		var p publishParams
		json.Unmarshal(m.Params, &p)
		return m.Method == "textDocument/publishDiagnostics" && p.URI == fileURI(fresh) && len(p.Diagnostics) == 0
	})
	// The configuration, unsaved.
	yaml := filepath.Join(dir, "kiln.yaml")
	c.open(yaml, "lint:\n  core::nope: deny\n", 1)
	p = c.diagnostics(fileURI(yaml), 1)
	if len(p.Diagnostics) != 1 || p.Diagnostics[0].Range.Start != (Position{1, 2}) {
		t.Fatalf("%+v", p.Diagnostics)
	}
	c.change(yaml, "lint:\n  core::0123: deny\n", 2)
	if p := c.diagnostics(fileURI(yaml), 2); len(p.Diagnostics) != 0 {
		t.Fatalf("%+v", p.Diagnostics)
	}
	c.stop()
}

func TestActions(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{})
	c.initialize(dir, map[string]any{"workspace": map[string]any{"workspaceEdit": map[string]any{"documentChanges": true}}})
	book := filepath.Join(dir, "acme/library/v1/book.proto")
	text := strings.Replace(strings.TrimLeft(library["acme/library/v1/book.proto"], "\n"), "    singular: \"book\"\n    plural: \"books\"\n", "", 1)
	c.open(book, text, 7)
	codes := codesOf(c.diagnostics(fileURI(book), 7))
	if !slices.Contains(codes, "core::0123::resource-singular") || !slices.Contains(codes, "core::0123::resource-plural") {
		t.Fatalf("%v", codes)
	}
	whole := Range{End: Position{100, 0}}
	var got []Action
	if err := c.call("textDocument/codeAction", map[string]any{"textDocument": map[string]any{"uri": fileURI(book)}, "range": whole, "context": map[string]any{"diagnostics": []any{}}}, &got); err != nil {
		t.Fatal(err)
	}
	byCode := map[string]Action{}
	for _, a := range got {
		byCode[a.Diagnostics[0].Code] = a
	}
	singular, plural := byCode["core::0123::resource-singular"], byCode["core::0123::resource-plural"]
	if !singular.Preferred || plural.Preferred || singular.Kind != quickFix {
		t.Fatalf("preferred: %+v\n%+v", singular, plural)
	}
	edits := singular.Edit.DocumentChanges
	if len(edits) != 1 || edits[0].TextDocument.Version == nil || *edits[0].TextDocument.Version != 7 || !strings.Contains(edits[0].Edits[0].NewText, "singular: \"book\"") {
		t.Fatalf("%+v", edits)
	}
	// Nothing for a range without problems, and nothing of another kind.
	if err := c.call("textDocument/codeAction", map[string]any{"textDocument": map[string]any{"uri": fileURI(book)}, "range": Range{}, "context": map[string]any{}}, &got); err != nil || len(got) != 0 {
		t.Errorf("%+v %v", got, err)
	}
	if err := c.call("textDocument/codeAction", map[string]any{"textDocument": map[string]any{"uri": fileURI(book)}, "range": whole, "context": map[string]any{"only": []string{"refactor"}}}, &got); err != nil || len(got) != 0 {
		t.Errorf("%+v %v", got, err)
	}
	c.stop()
}

// errorsIn returns how many of the problems in p are errors.
func errorsIn(p publishParams) int {
	n := 0
	for _, d := range p.Diagnostics {
		if d.Severity == 1 {
			n++
		}
	}
	return n
}

// codesOf returns the codes of the problems in p.
func codesOf(p publishParams) []string {
	var out []string
	for _, d := range p.Diagnostics {
		out = append(out, d.Code)
	}
	return out
}
