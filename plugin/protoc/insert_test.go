package protoc_test

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

func TestInsert(t *testing.T) {
	const target = "package a\n\n// @@protoc_insertion_point(imports)\nfunc f() {\n\t// @@protoc_insertion_point(body)\n}\nvar x = 1 /* @@protoc_insertion_point(inline) */\n"
	for _, c := range []struct{ point, content, want string }{
		{"imports", "import \"b\"\n", "package a\n\nimport \"b\"\n// @@protoc_insertion_point(imports)\n"},
		{"body", "a()\n\nb()\n", "func f() {\n\ta()\n\t\n\tb()\n\t// @@protoc_insertion_point(body)\n}"},
		{"body", "a()", "func f() {\n\ta()\t// @@protoc_insertion_point(body)\n}"},
		{"inline", "+ 2 ", "var x = 1 + 2 /* @@protoc_insertion_point(inline) */\n"},
	} {
		got, err := protoc.Insert([]byte(target), c.point, []byte(c.content))
		if err != nil || !strings.Contains(string(got), c.want) || len(got) != len(target)+len(c.content)+strings.Count(c.want, "\ta()")+strings.Count(c.want, "\t\n")+strings.Count(c.want, "\tb()") {
			t.Errorf("%s %q: %v\n%s", c.point, c.content, err, got)
		}
	}
	if _, err := protoc.Insert([]byte(target), "none", nil); err == nil || !strings.Contains(err.Error(), `no insertion point "none"`) {
		t.Errorf("a point that is not there: %v", err)
	}
}

func TestMerge(t *testing.T) {
	files := []protoc.File{
		{Name: "a.txt", Content: []byte("top\n# @@protoc_insertion_point(mods)\n")},
		{Name: "a.txt", Content: []byte("one\n"), InsertionPoint: "mods"},
		{Name: "b.txt", Content: []byte("b")},
		{Name: "a.txt", Content: []byte("two\n"), InsertionPoint: "mods"},
	}
	got, err := protoc.Merge(files)
	if err != nil || len(got) != 2 || string(got[0].Content) != "top\none\ntwo\n# @@protoc_insertion_point(mods)\n" || got[1].Name != "b.txt" {
		t.Fatalf("%v: %q", err, got)
	}
	for want, files := range map[string][]protoc.File{
		"inserts into a.txt, which it did not write before":             {{Name: "a.txt", InsertionPoint: "mods"}},
		`inserts into a.txt, where there is no insertion point "other"`: {files[0], {Name: "a.txt", InsertionPoint: "other"}},
	} {
		if _, err := protoc.Merge(files); err == nil || err.Error() != want {
			t.Errorf("error %v, want %q", err, want)
		}
	}
}

// TestRunInsertion checks that Run hands an insertion over as it came, and
// that a name can have several.
func TestRunInsertion(t *testing.T) {
	files, _, err := generate(t, "insert", optional)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 || files[1].InsertionPoint != "imports" || files[2].InsertionPoint != "imports" || string(files[2].Content) != "y z\n" {
		t.Fatalf("files: %+v", files)
	}
	if got, err := protoc.Merge(files); err != nil || len(got) != 1 || string(got[0].Content) != "x\ny z\n// @@protoc_insertion_point(imports)" {
		t.Fatalf("merged: %v, %q", err, got)
	}
}
