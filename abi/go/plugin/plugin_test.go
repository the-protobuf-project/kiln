// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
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

// fakeKiln is the environment variable that turns the test binary into a
// stand-in for kiln, which writes a Context and records its arguments.
const fakeKiln = "ABI_TEST_FAKE_KILN"

func TestMain(m *testing.M) {
	if dir := os.Getenv(fakeKiln); dir != "" {
		os.Exit(pretendKiln(dir))
	}
	os.Exit(m.Run())
}

// pretendKiln does what kiln does for --emit=plugin-context=FILE, with a
// canned Context, and keeps the input in dir. "fail" in dir makes it fail.
func pretendKiln(dir string) int {
	if _, err := os.Stat(filepath.Join(dir, "fail")); err == nil {
		os.Stderr.WriteString("error[proto::link]: no such type\n")
		return 1
	}
	out, ok := strings.CutPrefix(os.Args[1], "--emit=plugin-context=")
	data, err := os.ReadFile(os.Args[2])
	if !ok || err != nil || os.WriteFile(filepath.Join(dir, "input.binpb"), data, 0o644) != nil {
		return 2
	}
	c, _ := proto.Marshal(canned("fallback"))
	if os.WriteFile(out, c, 0o644) != nil {
		return 2
	}
	return 0
}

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

func TestFallback(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(KilnEnv, os.Args[0])
	t.Setenv(fakeKiln, dir)
	resp := serve(t, Options{}, request(t, nil), summary)
	if resp.Error != nil || len(resp.File) != 1 || resp.File[0].GetContent() != "fallback 2024 EDITION_2024 1 M" {
		t.Fatalf("error %q, files %v", resp.GetError(), resp.File)
	}
	data, err := os.ReadFile(filepath.Join(dir, "input.binpb"))
	var set descriptorpb.FileDescriptorSet
	if err != nil || proto.Unmarshal(data, &set) != nil || len(set.File) != 1 || set.File[0].GetName() != "a.proto" {
		t.Errorf("kiln was given %v, %v", &set, err)
	}
	os.WriteFile(filepath.Join(dir, "fail"), nil, 0o644)
	if resp := serve(t, Options{}, request(t, nil), summary); !strings.Contains(resp.GetError(), "no such type") {
		t.Errorf("when kiln fails: %q", resp.GetError())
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
	if err := (Options{}).Serve(strings.NewReader("garbage"), &bytes.Buffer{}, summary); err == nil {
		t.Error("garbage was read as a request")
	}
	bad := canned("9")
	bad.IrFormat = "kiln.ir.v2"
	if resp := serve(t, Options{}, request(t, bad), summary); !strings.Contains(resp.GetError(), "kiln 9 sent kiln.ir.v2") {
		t.Errorf("error %q", resp.GetError())
	}
}
