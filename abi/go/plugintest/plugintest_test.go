// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugintest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

func TestCases(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"b/proto", "b/imports", "a/proto", "notacase"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "b", "params"), []byte("x=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Cases(t, root)
	if len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" || got[0].Param != "" || got[1].Param != "x=1" || got[0].Imports != "" || got[1].Imports != filepath.Join(root, "b", "imports") ||
		got[1].Golden != filepath.Join(root, "b", "golden") || got[1].Protos != filepath.Join(root, "b", "proto") {
		t.Fatalf("%+v", got)
	}
}

// request returns an encoded request for one file, with a Context after it
// as kiln sends it.
func request(t *testing.T) []byte {
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"a.proto"},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{{Name: proto.String("a.proto"), Syntax: proto.String("proto3")}},
	}
	data := marshal(t, req)
	return append(data, marshal(t, &pluginv1.Attachment{KilnContext: &pluginv1.Context{KilnVersion: "1"}})...)
}

func TestDetachAndGenerate(t *testing.T) {
	attached := func(g *plugin.Gen) error {
		g.Write(g.Generate[0].Path()+".txt", []byte(map[bool]string{true: "attached", false: "bare"}[g.Attached()]))
		return nil
	}
	req := request(t)
	if got := Generate(t, plugin.Options{}, req, attached); got["a.proto.txt"] != "attached" {
		t.Errorf("with the Context: %v", got)
	}
	if got := Generate(t, plugin.Options{}, Detach(t, req), attached); got["a.proto.txt"] != "bare" {
		t.Errorf("detached: %v", got)
	}
}

func TestEditionOutOfRange(t *testing.T) {
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"a.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name: proto.String("a.proto"), Syntax: proto.String("editions"), Edition: descriptorpb.Edition_EDITION_2024.Enum(),
		}},
	}
	resp := &pluginpb.CodeGeneratorResponse{
		SupportedFeatures: proto.Uint64(uint64(pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS)),
		MinimumEdition:    proto.Int32(int32(descriptorpb.Edition_EDITION_PROTO2)),
		MaximumEdition:    proto.Int32(int32(descriptorpb.Edition_EDITION_2023)),
	}
	if why := supports(marshal(t, req), resp); !strings.Contains(why, "a.proto is in EDITION_2024") {
		t.Errorf("out of range: %q", why)
	}
	resp.MaximumEdition = proto.Int32(int32(descriptorpb.Edition_EDITION_2024))
	if why := supports(marshal(t, req), resp); why != "" {
		t.Errorf("in range: %q", why)
	}
}

// TestRequest runs kiln, when there is one; kiln's own tests run it on a new
// plugin, which uses Request.
func TestRequest(t *testing.T) {
	if _, err := plugin.FindKiln(); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.proto"), []byte("syntax = \"proto3\";\npackage a;\nmessage A {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	req := &pluginpb.CodeGeneratorRequest{}
	data := Request(t, dir, "k=v")
	if err := proto.Unmarshal(data, req); err != nil {
		t.Fatal(err)
	}
	var a pluginv1.Attachment
	if err := proto.Unmarshal(data, &a); err != nil || a.KilnContext == nil || a.KilnContext.KilnVersion != "" {
		t.Fatalf("no Context, or one that names kiln's version: %v, %v", err, a.KilnContext.GetKilnVersion())
	}
	if req.GetParameter() != "k=v" || len(req.FileToGenerate) != 1 || req.FileToGenerate[0] != "a.proto" || len(req.ProtoFile) != 1 {
		t.Fatalf("%v", req)
	}
	// A proto in an imports directory is in the request and is not generated.
	imports := t.TempDir()
	for path, text := range map[string]string{
		filepath.Join(imports, "b.proto"): "syntax = \"proto3\";\npackage b;\nmessage B {}\n",
		filepath.Join(dir, "a.proto"):     "syntax = \"proto3\";\npackage a;\nimport \"b.proto\";\nmessage A { b.B b = 1; }\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	req.Reset()
	if err := proto.Unmarshal(Request(t, dir, "", "", imports), req); err != nil {
		t.Fatal(err)
	}
	if len(req.FileToGenerate) != 1 || req.FileToGenerate[0] != "a.proto" || len(req.ProtoFile) != 2 {
		t.Fatalf("with imports: %v, %d files", req.FileToGenerate, len(req.ProtoFile))
	}
}
