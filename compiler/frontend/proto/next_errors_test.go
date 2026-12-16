package proto

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// runIn compiles dir, with dir as the import root.
func runIn(dir string) (*Result, []diag.Diagnostic, error) {
	var c diag.Collector
	res, err := Compile(context.Background(), Options{Inputs: []string{dir}, ImportPaths: []string{dir}}, &c)
	return res, c.All(), err
}

// runNext compiles files, a map from path to text, with the second compiler.
func runNext(t *testing.T, files map[string]string) (*Result, []diag.Diagnostic, error) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return runIn(dir)
}

func TestNextErrors(t *testing.T) {
	const head = "edition = \"2024\";\npackage a;\n"
	res, diags, err := runNext(t, map[string]string{
		"good.proto":   head + "message Good { message In { int32 n = 1; } }\n",
		"syntax.proto": head + "message M {\n\tstring s = ;\n}\n",
		"import.proto": head + "import \"nowhere.proto\";\n",
		"link.proto":   head + "message L {\n  Unknown u = 1;\n}\n",
		"local.proto":  head + "import \"good.proto\";\nmessage U {\n  Good.In in = 1;\n}\n",
		"one.proto":    head + "import \"two.proto\";\n",
		"two.proto":    head + "import \"one.proto\";\n",
		"old.proto":    "syntax = \"proto3\";\npackage a;\nmessage Old {}\n",
		"unused.proto": head + "import \"old.proto\";\n",
	})
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("err = %v", err)
	}
	codes := map[string]bool{}
	for _, d := range diags {
		codes[d.Span.String()+" "+d.Code] = true
		if strings.HasPrefix(d.Span.File, "unused") && (len(d.Suggestions) != 1 || d.Suggestions[0].Applicability != diag.MachineApplicable) {
			t.Errorf("an unused import has the suggestions %v", d.Suggestions)
		}
	}
	for _, want := range []string{
		"syntax.proto:4:13 " + CodeSyntax,
		"import.proto:3:1 " + CodeUnresolvedImport,
		"link.proto:4:3 " + CodeLink,
		"local.proto:5:3 " + CodeLink,
		"one.proto:3:1 " + CodeImportCycle,
		"two.proto:3:1 " + CodeImportCycle,
		"unused.proto:3:1 " + CodeUnusedImport,
	} {
		if !codes[want] {
			t.Errorf("no %s in %v", want, diags)
		}
	}
	// The files without errors still compile.
	var names []string
	for _, f := range res.Files {
		names = append(names, f.Path())
	}
	if got := strings.Join(names, " "); got != "good.proto old.proto unused.proto" {
		t.Errorf("files = %s", got)
	}
}

// TestNextBuiltin checks the files that are part of kiln. The second
// compiler reads only text, so they are printed for it.
func TestNextBuiltin(t *testing.T) {
	files := map[string]string{"a.proto": `edition = "2024";
package a;
message M {}
`}
	var paths []string
	protoregistry.GlobalFiles.RangeFiles(func(f protoreflect.FileDescriptor) bool {
		if strings.HasPrefix(f.Path(), "google/") {
			paths = append(paths, f.Path())
		}
		return true
	})
	slices.Sort(paths)
	for i, path := range paths {
		files[fmt.Sprintf("x%d.proto", i)] = fmt.Sprintf("edition = \"2024\";\npackage a;\nimport %q;\n", path)
	}
	if len(files) < 30 {
		t.Fatalf("only %d files are part of kiln", len(files)-1)
	}
	if _, diags, err := runNext(t, files); err != nil {
		t.Fatalf("%v: %v", err, diags)
	}
}

// TestNeedsNext checks that only a build with an edition 2024 file in it goes
// through the second compiler.
func TestNeedsNext(t *testing.T) {
	for dir, want := range map[string]bool{"clean": false, "pair": false, "modern": true} {
		res, _, err := runIn("testdata/" + dir)
		if err != nil {
			t.Fatal(err)
		}
		r := &resolver{roots: []string{"testdata/" + dir}, rep: newReport(res.Sources)}
		if got := r.needsNext(res.Sources.Paths()); got != want {
			t.Errorf("%s: %t, want %t", dir, got, want)
		}
	}
}
