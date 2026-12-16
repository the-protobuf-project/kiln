package patch

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// compile links files, a map from path to text, in the order of paths.
func compile(t *testing.T, files map[string]string) []*File {
	t.Helper()
	set := source.NewSet()
	var paths []string
	for path, text := range files {
		paths = append(paths, path)
		set.Add(source.NewFile(path, []byte(text)))
	}
	sort.Strings(paths)
	c := protocompile.Compiler{
		Resolver:       protocompile.WithStandardImports(&protocompile.SourceResolver{Accessor: protocompile.SourceAccessorFromMap(files)}),
		SourceInfoMode: protocompile.SourceInfoStandard,
	}
	linked, err := c.Compile(context.Background(), paths...)
	if err != nil {
		t.Fatal(err)
	}
	var out []*File
	for _, fd := range linked {
		out = append(out, New(fd, set))
	}
	return out
}

// edited returns the text of f after edits.
func edited(f *File, edits []diag.Edit) string {
	sort.Slice(edits, func(i, j int) bool { return edits[i].Span.Start.Offset > edits[j].Span.Start.Offset })
	text := string(f.Text.Content)
	for _, e := range edits {
		if e.Span.File == f.Text.Path {
			text = text[:e.Span.Start.Offset] + e.NewText + text[e.Span.End.Offset:]
		}
	}
	return text
}

const head = "syntax = \"proto3\";\n"

func TestStatements(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"after the syntax", head + "message M {}\n", head + "\nIMPORT\nmessage M {}\n"},
		{"after the package", head + "package p;\nmessage M {}\n", head + "package p;\n\nIMPORT\nmessage M {}\n"},
		{"after the last import", head + "import \"google/protobuf/any.proto\"; // why\nmessage M { google.protobuf.Any a = 1; }\n",
			head + "import \"google/protobuf/any.proto\"; // why\nIMPORT\nmessage M { google.protobuf.Any a = 1; }\n"},
		{"at the end of the file", head + "package p;", head + "package p;\n\nIMPORT"},
	} {
		f := compile(t, map[string]string{"a.proto": tc.in})[0]
		want := strings.Replace(tc.want, "IMPORT", "import \"b.proto\";", 1)
		if got := edited(f, f.Import("b.proto")); got != want {
			t.Errorf("%s: got\n%s", tc.name, got)
		}
	}
	f := compile(t, map[string]string{"a.proto": head + "import \"google/protobuf/any.proto\";\nmessage M { google.protobuf.Any a = 1; }"})[0]
	if edits := f.Import("google/protobuf/any.proto"); edits != nil {
		t.Errorf("a file that is imported is imported again: %v", edits)
	}
}

func TestMethodOption(t *testing.T) {
	const stmt = "option deprecated = true;"
	for in, want := range map[string]string{
		"rpc A(M) returns (M);":    "rpc A(M) returns (M) {\n    " + stmt + "\n  }",
		"rpc A(M) returns (M) {}":  "rpc A(M) returns (M) {\n    " + stmt + "\n  }",
		"rpc A(M) returns (M) { }": "rpc A(M) returns (M) {\n    " + stmt + "\n  }",
		"rpc A(M) returns (M) { option idempotency_level = IDEMPOTENT; }":         "rpc A(M) returns (M) { option idempotency_level = IDEMPOTENT; " + stmt + " }",
		"rpc A(M) returns (M) {\n    option idempotency_level = IDEMPOTENT;\n  }": "rpc A(M) returns (M) {\n    option idempotency_level = IDEMPOTENT;\n    " + stmt + "\n  }",
	} {
		wrap := func(s string) string { return head + "message M {}\nservice S {\n  " + s + "\n}\n" }
		f := compile(t, map[string]string{"a.proto": wrap(in)})[0]
		if got := edited(f, f.MethodOption(f.Desc.Services().Get(0).Methods().Get(0), stmt)); got != wrap(want) {
			t.Errorf("%s: got\n%s", in, got)
		}
	}
}

func TestDelete(t *testing.T) {
	for in, want := range map[string]string{
		"string a = 1 [deprecated = true];":                                   "string a = 1;",
		"string a = 1 [deprecated = true, json_name = \"b\"];":                "string a = 1 [json_name = \"b\"];",
		"string a = 1 [json_name = \"b\", deprecated = true];":                "string a = 1 [json_name = \"b\"];",
		"string a = 1 [\n    json_name = \"b\",\n    deprecated = true\n  ];": "string a = 1 [\n    json_name = \"b\"\n  ];",
		"option deprecated = true;\n  string a = 1;":                          "string a = 1;",
	} {
		wrap := func(s string) string { return head + "message M {\n  " + s + "\n}\n" }
		f := compile(t, map[string]string{"a.proto": wrap(in)})[0]
		m := f.Desc.Messages().Get(0)
		path := append(f.PathOf(m.Fields().Get(0)), tagFieldOption, 3)
		if strings.HasPrefix(in, "option") {
			path = protoreflect.SourcePath{4, 0, 7, 3}
		}
		if got := edited(f, f.Delete(f.Path(path))); got != wrap(want) {
			t.Errorf("%s: got\n%s", in, got)
		}
	}
}
