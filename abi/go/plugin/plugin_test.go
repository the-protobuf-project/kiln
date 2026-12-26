// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// canned returns a Context with one file and one fact.
func canned(version string) *pluginv1.Context {
	graph, _ := json.Marshal(irv1.Document{Version: irv1.Version, Files: []irv1.File{{Node: irv1.Node{Name: "a.proto"}, Syntax: "editions", Edition: "2024"}}})
	facts, _ := json.Marshal(factsv1.Document{Version: factsv1.Version, Nodes: []factsv1.Node{{
		Name:  factsv1.Name{Kind: "file", Name: "a.proto", File: "a.proto"},
		Facts: map[string]factsv1.Fact{"t.answer": {Value: json.RawMessage("42"), Source: "derived"}},
	}}})
	return &pluginv1.Context{
		KilnVersion: version, IrFormat: irv1.Version, Ir: graph, FactsFormat: factsv1.Version, Facts: facts,
		Files: []*pluginv1.File{
			{Path: "a.proto", Edition: descriptorpb.Edition_EDITION_2024.Enum()},
			// Not a proto: the edition is set and zero, which a reader must keep.
			{Path: "a.yaml", Edition: descriptorpb.Edition_EDITION_UNKNOWN.Enum()},
		},
	}
}

// request returns a request for a.proto, in edition 2024, with c attached
// when it is not nil.
func request(t *testing.T, c *pluginv1.Context) []byte {
	t.Helper()
	f := &descriptorpb.FileDescriptorProto{
		Name: proto.String("a.proto"), Package: proto.String("a"),
		Syntax: proto.String("editions"), Edition: descriptorpb.Edition_EDITION_2024.Enum(),
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("M")}},
	}
	data, err := proto.Marshal(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"a.proto"}, Parameter: proto.String("a=1,b"),
		ProtoFile: []*descriptorpb.FileDescriptorProto{f}, SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{f},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c != nil {
		more, _ := proto.Marshal(&pluginv1.Attachment{KilnContext: c})
		data = append(data, more...)
	}
	return data
}

// serve runs f on in and returns the response.
func serve(t *testing.T, o Options, in []byte, f func(*Gen) error) *pluginpb.CodeGeneratorResponse {
	t.Helper()
	var out bytes.Buffer
	if err := o.Serve(bytes.NewReader(in), &out, f); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// summary is a plugin that writes what it was given.
func summary(g *Gen) error {
	graph, err := g.IR()
	if err != nil {
		return err
	}
	facts, err := g.Facts()
	if err != nil {
		return err
	}
	c, _ := g.Context()
	var answer int
	if err := facts.Index()[factsv1.Name{Kind: "file", Name: "a.proto", File: "a.proto"}].Facts["t.answer"].Decode(&answer); err != nil {
		return err
	}
	line := strings.Join([]string{c.KilnVersion, graph.Files[0].Edition, g.Edition("a.proto").String(), g.Params()["a"], string(g.Generate[0].Messages().Get(0).Name())}, " ")
	g.Write("out.txt", []byte(line))
	return nil
}

func TestAttached(t *testing.T) {
	t.Setenv(KilnEnv, filepath.Join(t.TempDir(), "no-kiln"))
	resp := serve(t, Options{}, request(t, canned("attached")), summary)
	if resp.Error != nil || len(resp.File) != 1 || resp.File[0].GetContent() != "attached 2024 EDITION_2024 1 M" {
		t.Fatalf("error %q, files %v", resp.GetError(), resp.File)
	}
	if !slices.Equal([]int32{resp.GetMinimumEdition(), resp.GetMaximumEdition()}, []int32{int32(DefaultMinimumEdition), int32(DefaultMaximumEdition)}) {
		t.Errorf("editions %d to %d", resp.GetMinimumEdition(), resp.GetMaximumEdition())
	}
	if resp.GetSupportedFeatures() != uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL|pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS) {
		t.Errorf("features %b", resp.GetSupportedFeatures())
	}
}

func TestNoKiln(t *testing.T) {
	t.Setenv(KilnEnv, "")
	t.Setenv("PATH", t.TempDir())
	resp := serve(t, Options{}, request(t, nil), summary)
	if !strings.Contains(resp.GetError(), ErrNoKiln.Error()) {
		t.Errorf("error %q", resp.GetError())
	}
	t.Setenv(KilnEnv, filepath.Join(t.TempDir(), "kiln"))
	if resp := serve(t, Options{}, request(t, nil), summary); !strings.Contains(resp.GetError(), "KILN is ") || !strings.Contains(resp.GetError(), "which is no program") {
		t.Errorf("KILN names nothing: %q", resp.GetError())
	}
	// A plugin that does not ask for the graph needs no kiln.
	resp = serve(t, Options{}, request(t, nil), func(g *Gen) error { g.Write("a", nil); return nil })
	if resp.Error != nil || len(resp.File) != 1 {
		t.Errorf("error %q", resp.GetError())
	}
}

func TestOptionsAndErrors(t *testing.T) {
	o := Options{MaximumEdition: descriptorpb.Edition_EDITION_2023}
	resp := serve(t, o, request(t, nil), func(*Gen) error { return errors.New("no go_package") })
	if resp.GetError() != "no go_package" || resp.GetMaximumEdition() != int32(descriptorpb.Edition_EDITION_2023) || resp.GetMinimumEdition() != int32(DefaultMinimumEdition) {
		t.Errorf("error %q, editions %d to %d", resp.GetError(), resp.GetMinimumEdition(), resp.GetMaximumEdition())
	}
	resp = serve(t, Options{}, request(t, nil), func(g *Gen) error { g.Write("a", nil); g.Write("a", nil); return nil })
	if !strings.Contains(resp.GetError(), "wrote a twice") || len(resp.File) != 0 {
		t.Errorf("error %q", resp.GetError())
	}
	resp = serve(t, Options{KeepDuplicates: true}, request(t, nil), func(g *Gen) error { g.Write("a", nil); g.Write("a", nil); return nil })
	if resp.Error != nil || len(resp.File) != 2 {
		t.Errorf("KeepDuplicates: error %q, %d files", resp.GetError(), len(resp.File))
	}
	// A plugin without editions answers as one written before them did.
	resp = serve(t, Options{NoEditions: true, MaximumEdition: descriptorpb.Edition_EDITION_2023}, request(t, nil), summary)
	if resp.GetSupportedFeatures() != uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL) || resp.MinimumEdition != nil || resp.MaximumEdition != nil {
		t.Errorf("without editions: features %d, editions %v to %v", resp.GetSupportedFeatures(), resp.MinimumEdition, resp.MaximumEdition)
	}
	if err := (Options{}).Serve(strings.NewReader("garbage"), &bytes.Buffer{}, summary); err == nil {
		t.Error("garbage was read as a request")
	}
	bad := canned("9")
	bad.IrFormat = "kiln.ir.v2"
	if resp := serve(t, Options{}, request(t, bad), summary); !strings.Contains(resp.GetError(), "kiln 9 sent kiln.ir.v2") {
		t.Errorf("error %q", resp.GetError())
	}
}
