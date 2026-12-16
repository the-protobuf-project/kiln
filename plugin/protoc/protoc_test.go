package protoc_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	front "github.com/the-protobuf-project/kiln/compiler/frontend/proto"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// compile compiles files, a map from path to source, and returns the
// descriptors of the ones named by roots, or of all of them.
func compile(t *testing.T, files map[string]string, roots ...string) []protoreflect.FileDescriptor {
	t.Helper()
	dir := t.TempDir()
	var inputs []string
	for name, src := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if len(roots) == 0 || slices.Contains(roots, name) {
			inputs = append(inputs, path)
		}
	}
	var found diag.Collector
	res, err := front.Compile(context.Background(), front.Options{Inputs: inputs, ImportPaths: []string{dir}}, &found)
	if err != nil {
		t.Fatalf("compile: %v: %v", err, found.All())
	}
	return res.Files
}

// library is two files, where a.proto imports z.proto.
var library = map[string]string{
	"a.proto": `syntax = "proto3";
package lib;
import "z.proto";
import "google/protobuf/descriptor.proto";
extend google.protobuf.MessageOptions {
  string note = 50001 [retention = RETENTION_SOURCE];
}
message Book {
  option (note) = "for readers of the source";
  Shelf shelf = 1;
}
`,
	"z.proto": `syntax = "proto3";
package lib;
message Shelf { string name = 1; }
`,
}

func TestDescriptorSet(t *testing.T) {
	roots := compile(t, library)
	data, err := protoc.DescriptorSet(roots)
	if err != nil {
		t.Fatal(err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(data, &set); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range set.File {
		names = append(names, f.GetName())
		if f.SourceCodeInfo == nil && f.GetPackage() == "lib" {
			t.Errorf("%s lost its source info", f.GetName())
		}
	}
	if want := []string{"z.proto", "google/protobuf/descriptor.proto", "a.proto"}; !slices.Equal(names, want) {
		t.Errorf("files are %v, want imports first: %v", names, want)
	}
	again, err := protoc.DescriptorSet(compile(t, library))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, again) {
		t.Error("the same input gave different bytes")
	}
}

func TestRequest(t *testing.T) {
	req, err := protoc.Request(compile(t, library, "a.proto"), "paths=source_relative")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(req.FileToGenerate, []string{"a.proto"}) || req.GetParameter() != "paths=source_relative" {
		t.Errorf("asks for %v with %q", req.FileToGenerate, req.GetParameter())
	}
	if len(req.ProtoFile) != 3 || len(req.SourceFileDescriptors) != 1 {
		t.Fatalf("%d files and %d source files, want 3 and 1", len(req.ProtoFile), len(req.SourceFileDescriptors))
	}
	options := func(f *descriptorpb.FileDescriptorProto) int { return proto.Size(f.MessageType[0].GetOptions()) }
	if options(req.ProtoFile[2]) != 0 {
		t.Error("proto_file keeps an option declared RETENTION_SOURCE")
	}
	if options(req.SourceFileDescriptors[0]) == 0 {
		t.Error("source_file_descriptors lost an option declared RETENTION_SOURCE")
	}
}
