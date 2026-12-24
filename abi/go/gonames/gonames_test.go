// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import (
	"bytes"
	"encoding/json"
	"flag"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/gofeaturespb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/pluginpb"
)

var update = flag.Bool("update", false, "rewrite request.binpb, names.json and refusals.json in abi/testdata/gonames")

const testdata = "../../testdata/gonames"

// request reads request.txtpb and puts the two files it imports before its
// own.
func request(t *testing.T) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(testdata, "request.txtpb"))
	if err != nil {
		t.Fatal(err)
	}
	req := &pluginpb.CodeGeneratorRequest{}
	if err := prototext.Unmarshal(text, req); err != nil {
		t.Fatal(err)
	}
	req.ProtoFile = append([]*descriptorpb.FileDescriptorProto{
		protodesc.ToFileDescriptorProto(descriptorpb.File_google_protobuf_descriptor_proto),
		protodesc.ToFileDescriptorProto(gofeaturespb.File_google_protobuf_go_features_proto),
	}, req.ProtoFile...)
	return req
}

// same fails t for each name that differs between got and want.
func same(t *testing.T, got, want map[string]string) {
	t.Helper()
	keys := map[string]bool{}
	for k := range got {
		keys[k] = true
	}
	for k := range want {
		keys[k] = true
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		if got[k] != want[k] {
			t.Errorf("%s:\n  gonames: %q\n  protogen: %q", k, got[k], want[k])
		}
	}
}

// TestVectors checks the names on the shared request against protogen, and
// both against names.json, which a port to another language can read.
func TestVectors(t *testing.T) {
	req := request(t)
	want := theirs(t, req)
	same(t, ours(t, req), want)
	if len(want) < 60 {
		t.Fatalf("only %d names", len(want))
	}
	binary, err := proto.MarshalOptions{Deterministic: true}.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	names, err := json.MarshalIndent(want, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"request.binpb": binary, "names.json": append(names, '\n')} {
		path := filepath.Join(testdata, name)
		if *update {
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
		} else if on, err := os.ReadFile(path); err != nil || !bytes.Equal(on, data) {
			t.Errorf("%s is not current (run go test ./gonames -update in abi/go): %v", path, err)
		}
	}
}

// TestParameters checks the names under each way to say where the Go code
// goes, and on files of Google that have much in them.
func TestParameters(t *testing.T) {
	const ext = "Mtricky/v1/ext.proto=example.com/tricky/ext"
	for _, param := range []string{
		ext, ext + ";extpb", ext + ",paths=source_relative", "paths=import,module=example.com," + ext,
		"Mtricky/v1/tricky.proto=example.org/moved," + ext, "Mtricky/v1/tricky.proto=;named," + ext,
		"Mtricky/v1/strip.proto=example.org/func;func," + ext, "Mnot/there.proto=example.com/x,,flag," + ext,
	} {
		req := request(t)
		req.Parameter = proto.String(param)
		t.Run(param, func(t *testing.T) { same(t, ours(t, req), theirs(t, req)) })
	}
	req := &pluginpb.CodeGeneratorRequest{}
	seen := map[string]bool{}
	var add func(fd protoreflect.FileDescriptor)
	add = func(fd protoreflect.FileDescriptor) {
		if seen[fd.Path()] {
			return
		}
		seen[fd.Path()] = true
		for i := range fd.Imports().Len() {
			add(fd.Imports().Get(i))
		}
		req.ProtoFile = append(req.ProtoFile, protodesc.ToFileDescriptorProto(fd))
	}
	add(pluginpb.File_google_protobuf_compiler_plugin_proto)
	add(structpb.File_google_protobuf_struct_proto)
	add(apipb.File_google_protobuf_api_proto)
	t.Run("google", func(t *testing.T) { same(t, ours(t, req), theirs(t, req)) })
}

// TestOutput checks where a file that the plugin names is written.
func TestOutput(t *testing.T) {
	n, err := New(request(t))
	if err != nil {
		t.Fatal(err)
	}
	f, _ := n.File("tricky/v1/tricky.proto")
	if got, err := n.Output(f.FilenamePrefix + ".pb.go"); err != nil || got != "example.com/tricky/v1/tricky.pb.go" {
		t.Errorf("Output with no module: %q, %v", got, err)
	}
	req := request(t)
	req.Parameter = proto.String(req.GetParameter() + ",module=example.com/tricky")
	if n, err = New(req); err != nil {
		t.Fatal(err)
	}
	if got, err := n.Output(f.FilenamePrefix + ".pb.go"); err != nil || got != "v1/tricky.pb.go" {
		t.Errorf("Output in the module: %q, %v", got, err)
	}
	if _, err := n.Output("example.org/other/x.pb.go"); err == nil {
		t.Error("Output took a file outside the module")
	}
}

// TestSharedCase checks CamelCase on the go_pb_name cases of
// abi/testdata/naming.json, which the Rust and C tests read too.
func TestSharedCase(t *testing.T) {
	data, err := os.ReadFile("../../testdata/naming.json")
	if err != nil {
		t.Fatal(err)
	}
	var shared struct {
		GoPbName [][2]string `json:"go_pb_name"`
	}
	if err := json.Unmarshal(data, &shared); err != nil || len(shared.GoPbName) == 0 {
		t.Fatalf("naming.json: %v, %d cases", err, len(shared.GoPbName))
	}
	for _, c := range shared.GoPbName {
		if got := CamelCase(c[0]); got != c[1] {
			t.Errorf("CamelCase(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

func TestCase(t *testing.T) {
	for in, want := range map[string]string{"author_id": "AuthorId", "_x": "XX", "foo_2bar": "Foo_2Bar", "Book.detail": "BookDetail", "Book.Inner": "Book_Inner", "a__b": "A_B"} {
		if got := CamelCase(in); got != want {
			t.Errorf("CamelCase(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"my-pkg": "my_pkg", "go": "_go", "v1": "v1", "1x": "_1x"} {
		if got := Sanitized(in); got != want {
			t.Errorf("Sanitized(%q) = %q, want %q", in, got, want)
		}
	}
}
