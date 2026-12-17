package descset

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// file returns a proto3 file named name that imports deps.
func file(name string, deps ...string) *descriptorpb.FileDescriptorProto {
	pkg := strings.TrimSuffix(name, ".proto")
	return &descriptorpb.FileDescriptorProto{
		Name: proto.String(name), Package: proto.String(pkg), Syntax: proto.String("proto3"), Dependency: deps,
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("M")}},
	}
}

// writeSet writes files as a set and returns its path. A nil file writes
// what is no set.
func writeSet(t *testing.T, name string, files ...*descriptorpb.FileDescriptorProto) string {
	t.Helper()
	data := []byte("not a set")
	if files[0] != nil {
		data, _ = proto.Marshal(&descriptorpb.FileDescriptorSet{File: files})
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// codes returns the code of every diagnostic.
func codes(c *diag.Collector) []string {
	var out []string
	for _, d := range c.All() {
		out = append(out, d.Code)
	}
	return out
}

func TestCompile(t *testing.T) {
	var found diag.Collector
	a, b := writeSet(t, "a.binpb", file("z.proto"), file("a.proto", "z.proto")), writeSet(t, "b.pb", file("z.proto"), file("b.proto"))
	res, err := Compile(context.Background(), []string{a, b}, nil, &found)
	if err != nil {
		t.Fatal(err, found.All())
	}
	var names []string
	for _, f := range res.Files {
		names = append(names, f.Path())
	}
	if !slices.Equal(names, []string{"a.proto", "b.proto"}) {
		t.Errorf("roots %v", names)
	}
	if res.Files[0].Imports().Get(0).Path() != "z.proto" {
		t.Error("a.proto does not import z.proto")
	}
}

// A file that is imported is asked for when it is in the package of a file
// that is asked for: the set is of that API.
func TestRootsByPackage(t *testing.T) {
	a, b := file("a.proto", "b.proto", "z.proto"), file("b.proto")
	b.Package = a.Package
	b.MessageType[0].Name = proto.String("N")
	var found diag.Collector
	res, err := Compile(context.Background(), []string{writeSet(t, "a.binpb", file("z.proto"), b, a)}, nil, &found)
	if err != nil {
		t.Fatal(err, found.All())
	}
	var names []string
	for _, f := range res.Files {
		names = append(names, f.Path())
	}
	if !slices.Equal(names, []string{"a.proto", "b.proto"}) {
		t.Errorf("roots %v", names)
	}
}

func TestProblems(t *testing.T) {
	other := file("z.proto")
	other.Package = proto.String("elsewhere")
	twice := file("a.proto")
	twice.MessageType = append(twice.MessageType, &descriptorpb.DescriptorProto{Name: proto.String("M")})
	for want, inputs := range map[string][]string{
		CodeRead:     {filepath.Join(t.TempDir(), "none.binpb")},
		CodeDecode:   {writeSet(t, "a.binpb", nil)},
		CodeConflict: {writeSet(t, "a.binpb", file("z.proto")), writeSet(t, "b.binpb", other)},
		CodeMissing:  {writeSet(t, "a.binpb", file("a.proto", "z.proto"))},
		CodeLink:     {writeSet(t, "a.binpb", twice)},
	} {
		var found diag.Collector
		if _, err := Compile(context.Background(), inputs, nil, &found); err != ErrFailed || !slices.Equal(codes(&found), []string{want}) {
			t.Errorf("%s: %v, %v", want, err, found.All())
		}
	}
}
