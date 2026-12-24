// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// TestStripContext checks that only kiln's Context leaves the request.
func TestStripContext(t *testing.T) {
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"a.proto"},
		Parameter:      proto.String("x=1"),
		ProtoFile:      []*descriptorpb.FileDescriptorProto{{Name: proto.String("a.proto"), Syntax: proto.String("proto3")}},
	}
	other := protowire.AppendString(protowire.AppendTag(nil, 99999, protowire.BytesType), "kept")
	sent := protowire.AppendString(protowire.AppendTag(nil, contextField, protowire.BytesType), "the context")
	req.ProtoReflect().SetUnknown(append(append([]byte{}, sent...), other...))

	data, err := StripContext(req)
	if err != nil {
		t.Fatal(err)
	}
	got := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(data, got); err != nil {
		t.Fatal(err)
	}
	if string(got.ProtoReflect().GetUnknown()) != string(other) {
		t.Errorf("unknown fields = %q, want %q", got.ProtoReflect().GetUnknown(), other)
	}
	if got.GetParameter() != "x=1" || len(got.GetProtoFile()) != 1 || got.GetFileToGenerate()[0] != "a.proto" {
		t.Errorf("the request changed: %v", got)
	}
	if len(req.ProtoReflect().GetUnknown()) != len(sent)+len(other) {
		t.Error("StripContext changed its argument")
	}

	g, err := NewGen(req)
	if err != nil {
		t.Fatal(err)
	}
	if g.Attached() || len(g.Generate) != 1 {
		t.Errorf("NewGen: attached %v, %d files to generate", g.Attached(), len(g.Generate))
	}
	req.FileToGenerate = []string{"missing.proto"}
	if _, err := NewGen(req); err == nil {
		t.Error("NewGen took a request that asks for a file it does not hold")
	}
}

// TestStripContextGroup: an unknown group stays, as any unknown field does.
func TestStripContextGroup(t *testing.T) {
	data := []byte{0x12, 0x01, 'x', 0xa3, 0x01, 0xa4, 0x01} // parameter "x", then group 20
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(data, req); err != nil {
		t.Fatal(err)
	}
	if got, err := StripContext(req); err != nil || string(got) != string(data) {
		t.Errorf("StripContext = %x, %v; want %x", got, err, data)
	}
}
