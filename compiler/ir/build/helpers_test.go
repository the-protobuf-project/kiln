package build

import (
	"bytes"
	"context"
	"flag"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"

	_ "cloud.google.com/go/longrunning/autogen/longrunningpb"
	"github.com/bufbuild/protocompile"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata")

// compile compiles names, which are paths in fsys, the way the proto front
// end does: with comments and option locations kept, and with the
// google/api files served from the Go registry, without source.
func compile(tb testing.TB, fsys fs.FS, names ...string) ([]protoreflect.FileDescriptor, *source.Set) {
	tb.Helper()
	set := source.NewSet()
	disk := &protocompile.SourceResolver{Accessor: func(path string) (io.ReadCloser, error) {
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, err
		}
		set.Add(source.NewFile(path, data))
		return io.NopCloser(bytes.NewReader(data)), nil
	}}
	registry := protocompile.ResolverFunc(func(path string) (protocompile.SearchResult, error) {
		fd, err := protoregistry.GlobalFiles.FindFileByPath(path)
		if err != nil {
			return protocompile.SearchResult{}, err
		}
		return protocompile.SearchResult{Desc: fd}, nil
	})
	c := protocompile.Compiler{
		Resolver:       protocompile.WithStandardImports(protocompile.CompositeResolver{disk, registry}),
		SourceInfoMode: protocompile.SourceInfoExtraComments | protocompile.SourceInfoExtraOptionLocations,
	}
	linked, err := c.Compile(context.Background(), names...)
	if err != nil {
		tb.Fatalf("compile %v: %v", names, err)
	}
	files := make([]protoreflect.FileDescriptor, len(linked))
	for i, f := range linked {
		files[i] = f
	}
	return files, set
}

// fixture compiles names from the directory testdata/dir.
func fixture(tb testing.TB, dir string, names ...string) ([]protoreflect.FileDescriptor, *source.Set) {
	tb.Helper()
	return compile(tb, os.DirFS("testdata/"+dir), names...)
}

// mustBuild builds a module and fails the test when the builder reports
// anything or the module does not verify.
func mustBuild(tb testing.TB, files []protoreflect.FileDescriptor, set *source.Set) *ir.Module {
	tb.Helper()
	var c diag.Collector
	m := Module(files, set, &c)
	if all := c.All(); len(all) != 0 {
		tb.Fatalf("Module reported: %v", all)
	}
	verify(tb, m)
	return m
}

// load compiles a fixture and builds its module.
func load(tb testing.TB, dir string, names ...string) *ir.Module {
	tb.Helper()
	files, set := fixture(tb, dir, names...)
	return mustBuild(tb, files, set)
}

// verify fails the test when m is not well formed.
func verify(tb testing.TB, m *ir.Module) {
	tb.Helper()
	var c diag.Collector
	ir.Verify(m, &c)
	if all := c.All(); len(all) != 0 {
		tb.Fatalf("the module does not verify: %v", all)
	}
}

// own returns the text form of m without the files under google/, which
// come from the registry and would bury what a test is about.
func own(m *ir.Module) string {
	var out strings.Builder
	keep := false
	for _, line := range strings.SplitAfter(text.Print(m), "\n") {
		if rest, ok := strings.CutPrefix(line, "file "); ok {
			keep = !strings.HasPrefix(rest, "google/")
		}
		if keep {
			out.WriteString(line)
		}
	}
	return out.String()
}

// golden compares got with testdata/name, or rewrites the file under
// -update.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := "testdata/" + name
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run go test ./ir/build -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs; got:\n%s", path, got)
	}
}

// lookup returns the node with the given full name.
func lookup(t *testing.T, m *ir.Module, name string) (ir.Ref, *ir.Node) {
	t.Helper()
	r, ok := m.Lookup(name)
	if !ok {
		t.Fatalf("%s is not in the module", name)
	}
	return r, m.Node(r)
}
