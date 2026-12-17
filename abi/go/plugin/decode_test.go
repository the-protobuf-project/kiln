// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	jsonv1 "encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// indexed returns c with each file's ranges, as kiln writes them, made by
// writing its graph and facts again, an item at a time.
func indexed(t *testing.T, c *pluginv1.Context) *pluginv1.Context {
	t.Helper()
	var graph irv1.Document
	var facts factsv1.Document
	if jsonv1.Unmarshal(c.Ir, &graph) != nil || jsonv1.Unmarshal(c.Facts, &facts) != nil {
		t.Fatal("the canned Context does not decode")
	}
	files := map[string]*pluginv1.File{}
	for _, f := range c.Files {
		files[f.Path] = f
	}
	var ir, out bytes.Buffer
	ir.WriteString(`{"version":"kiln.ir.v1","files":[`)
	for i, f := range graph.Files {
		data, _ := jsonv1.Marshal(f)
		if i > 0 {
			ir.WriteString(",")
		}
		files[f.Name].Ir = &pluginv1.Range{Offset: uint64(ir.Len()), Length: uint64(len(data))}
		ir.Write(data)
	}
	ir.WriteString("]}")
	out.WriteString(`{"version":"kiln.facts.v1","nodes":[`)
	for i, n := range facts.Nodes {
		data, _ := jsonv1.Marshal(n)
		if i > 0 {
			out.WriteString(",")
		}
		files[n.File].Facts = append(files[n.File].Facts, &pluginv1.Range{Offset: uint64(out.Len()), Length: uint64(len(data))})
		out.Write(data)
	}
	out.WriteString("]}")
	c.Ir, c.Facts = ir.Bytes(), out.Bytes()
	for _, f := range c.Files {
		if f.Ir == nil {
			f.Ir = &pluginv1.Range{}
		}
	}
	return c
}

// TestFile checks that IRFile and FactsFile give what IR and Facts hold of a
// file, with ranges and without.
func TestFile(t *testing.T) {
	t.Setenv(KilnEnv, "no-kiln-is-run")
	for _, c := range []*pluginv1.Context{canned("plain"), indexed(t, canned("indexed"))} {
		serve(t, Options{}, request(t, c), func(g *Gen) error {
			f, err := g.IRFile("a.proto")
			none, _ := g.IRFile("b.proto")
			facts, ferr := g.FactsFile("a.proto")
			graph, _ := g.IR()
			all, _ := g.Facts()
			if err != nil || ferr != nil || none != nil || !reflect.DeepEqual(f, graph.File("a.proto")) || !reflect.DeepEqual(facts, all) {
				t.Errorf("%s: %+v %v, %+v %v", c.KilnVersion, f, err, facts, ferr)
			}
			return nil
		})
	}
	bad := indexed(t, canned("bad"))
	bad.Files[0].Ir.Length = 1 << 40
	resp := serve(t, Options{}, request(t, bad), func(g *Gen) error { _, err := g.IRFile("a.proto"); return err })
	if !strings.HasPrefix(resp.GetError(), "kiln sent an API graph that does not decode: ") {
		t.Errorf("a range out of bounds: %q", resp.GetError())
	}
}

// TestDecodeAsV1 checks that the graph and the facts that kiln writes decode
// with encoding/json/v2 and decodeOptions as with encoding/json.
func TestDecodeAsV1(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(shared, "..", "formats", "*.json"))
	if len(paths) == 0 {
		t.Fatal("no formats")
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		c := &pluginv1.Context{IrFormat: irv1.Version, FactsFormat: factsv1.Version, Ir: data, Facts: data}
		g := &Gen{loaded: true, kiln: c}
		var got, want any
		if strings.HasSuffix(path, ".ir.json") {
			want, got = &irv1.Document{}, must(g.IR())
		} else {
			want, got = &factsv1.Document{}, must(g.Facts())
		}
		if err := jsonv1.Unmarshal(data, want); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: encoding/json gives another value: %v", path, err)
		}
	}
}

// must returns v, which is there when err is nil.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
