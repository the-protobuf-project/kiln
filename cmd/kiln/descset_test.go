package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// TestAgainstDescriptorSet compares two descriptor sets, and finds a break in
// a file that the other file of its package imports.
func TestAgainstDescriptorSet(t *testing.T) {
	dir := t.TempDir()
	sets := map[string]string{}
	for name, field := range map[string]string{"old": "title", "new": "heading"} {
		protos := filepath.Join(dir, name)
		os.MkdirAll(protos, 0o755)
		os.WriteFile(filepath.Join(protos, "a.proto"), []byte("syntax = \"proto3\";\npackage p.v1;\nimport \"b.proto\";\nmessage A { B b = 1; }\n"), 0o644)
		os.WriteFile(filepath.Join(protos, "b.proto"), []byte("syntax = \"proto3\";\npackage p.v1;\nmessage B { string "+field+" = 1; }\n"), 0o644)
		sets[name] = protos + ".binpb"
		if code, _, errs := kiln("--emit=descriptors="+sets[name], protos); code != 0 {
			t.Fatalf("exit %d, stderr:\n%s", code, errs)
		}
	}
	code, _, errs := kiln("--against="+sets["old"], sets["new"])
	if code != 1 || !strings.Contains(errs, "error[kiln::breaking::renamed]: field title was renamed to heading\n --> b.proto\n") {
		t.Errorf("exit %d, stderr:\n%s", code, errs)
	}
}

// TestDescriptorSetInput checks that a descriptor set is an input, that it
// cannot be fixed, and that --emit=plugin-context writes a Context of it.
func TestDescriptorSetInput(t *testing.T) {
	dir := t.TempDir()
	set, ctx := filepath.Join(dir, "api.binpb"), filepath.Join(dir, "context.binpb")
	if code, _, errs := kiln("--emit=descriptors="+set, "testdata/library"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	code, out, errs := kiln("--emit=ir", "--emit=plugin-context="+ctx, set)
	if code != 0 || !strings.Contains(out, "  message acme.library.v1.Book\n") {
		t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	data, err := os.ReadFile(ctx)
	var c pluginv1.Context
	if err != nil || proto.Unmarshal(data, &c) != nil || c.KilnVersion != version || len(c.Files) < 2 || len(c.Ir) == 0 || len(c.Facts) == 0 {
		t.Errorf("the Context: %v, %d files", err, len(c.Files))
	}
	if code, _, errs := kiln("--fix", set); code != 2 || !strings.Contains(errs, "a descriptor set has none") {
		t.Errorf("--fix: exit %d, stderr %q", code, errs)
	}
}
