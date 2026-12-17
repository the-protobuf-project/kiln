package protoc_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"

	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
	"github.com/the-protobuf-project/kiln/compiler/aip"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir/build"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// TestNewContext checks that the Context holds the graph and the facts of
// every file, and the edition of each.
func TestNewContext(t *testing.T) {
	var found diag.Collector
	m := build.Module(compile(t, map[string]string{
		"two.proto":   `syntax = "proto2"; package p; message Two {}`,
		"three.proto": `syntax = "proto3"; package p; import "two.proto"; message Three { Two two = 1; }`,
		"e23.proto":   `edition = "2023"; package p; import "three.proto"; message E23 { Three three = 1; }`,
		"e24.proto":   `edition = "2024"; package p; import "e23.proto"; message E24 { E23 e = 1; }`,
	}, "e24.proto"), nil, &found)
	table := fact.NewTable(m, &found, 0)
	aip.Register(table)
	c, err := protoc.NewContext("1.2.3", table)
	if err != nil || found.HasErrors() {
		t.Fatal(err, found.All())
	}
	editions := map[string]descriptorpb.Edition{}
	for _, f := range c.Files {
		editions[f.Path] = f.GetEdition()
	}
	want := map[string]descriptorpb.Edition{
		"two.proto": descriptorpb.Edition_EDITION_PROTO2, "three.proto": descriptorpb.Edition_EDITION_PROTO3,
		"e23.proto": descriptorpb.Edition_EDITION_2023, "e24.proto": descriptorpb.Edition_EDITION_2024,
	}
	for path, e := range want {
		if editions[path] != e {
			t.Errorf("%s is %v, want %v", path, editions[path], e)
		}
	}
	var graph irv1.Document
	var facts factsv1.Document
	if json.Unmarshal(c.Ir, &graph) != nil || json.Unmarshal(c.Facts, &facts) != nil {
		t.Fatal("the graph or the facts do not decode")
	}
	if c.KilnVersion != "1.2.3" || c.IrFormat != irv1.Version || c.FactsFormat != factsv1.Version || len(graph.Files) != 4 {
		t.Errorf("version %q, formats %q %q, %d files", c.KilnVersion, c.IrFormat, c.FactsFormat, len(graph.Files))
	}
	if f := graph.File("e24.proto"); f == nil || f.Edition != "2024" {
		t.Errorf("e24.proto in the graph: %+v", f)
	}
	if n := facts.Index()[factsv1.Name{Kind: "message", Name: "p.Two", File: "two.proto"}]; n == nil || n.Facts["aip.stored"].Source == "" {
		t.Errorf("the facts lack p.Two: %+v", n)
	}
	checkRanges(t, c, graph, facts)
}

// TestAttach checks that a plugin that knows kiln finds the Context, and one
// that does not gives the same output with it as without it.
func TestAttach(t *testing.T) {
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	roots := compile(t, map[string]string{"a.proto": optional})
	c := &pluginv1.Context{KilnVersion: "1.2.3", IrFormat: irv1.Version, Files: []*pluginv1.File{{Path: "a.proto"}}}
	run := func(how string, c *pluginv1.Context) []protoc.File {
		t.Setenv(behave, how)
		g := protoc.Generator{Name: "fake", Path: os.Args[0], Param: "k=v", Context: c}
		files, err := g.Run(context.Background(), roots, &bytes.Buffer{})
		if err != nil || len(files) != 1 {
			t.Fatalf("%s: %v, %d files", how, err, len(files))
		}
		return files
	}
	if got := string(run("attached", c)[0].Content); got != "1.2.3 kiln.ir.v1 1" {
		t.Errorf("the plugin got %q", got)
	}
	if a, b := run("good", c)[0], run("good", nil)[0]; !bytes.Equal(a.Content, b.Content) {
		t.Errorf("with the Context %q, without %q", a.Content, b.Content)
	}
}
