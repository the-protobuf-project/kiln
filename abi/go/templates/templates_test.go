package templates

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestRender(t *testing.T) {
	fsys := fstest.MapFS{
		"tpl/file.go.tpl": {Data: []byte("package {{.}}\n{{template \"part.tpl\" .}}")},
		"tpl/part.tpl":    {Data: []byte("// part of {{.}}\n")},
	}
	set := MustParse(fsys, "tpl/*.tpl")
	var b strings.Builder
	if err := Render(set, &b, "file.go.tpl", "books"); err != nil {
		t.Fatal(err)
	}
	if want := "package books\n// part of books\n"; b.String() != want {
		t.Errorf("Render = %q, want %q", b.String(), want)
	}
	if err := Render(set, &b, "missing.tpl", nil); err == nil {
		t.Error("Render of a missing template should fail")
	}
}

func TestMustParsePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustParse of a bad template should panic")
		}
	}()
	MustParse(fstest.MapFS{"bad.tpl": {Data: []byte("{{if}}")}}, "*.tpl")
}
