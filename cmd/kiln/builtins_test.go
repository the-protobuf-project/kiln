package main

import (
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

const builtinRepro = `syntax = "proto3";
package acme.v1;
import "google/api/field_behavior.proto";
// A thing.
message Thing {
  // The name.
  string name = 1 [(google.api.field_behavior) = REQUIRED];
}
`

// TestBuiltinComments checks that the flag and the key of kiln.yaml give the
// built-in files their comments, that neither means none, and that the flag
// wins over the key.
func TestBuiltinComments(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "acme/v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("acme/v1/a.proto", builtinRepro)
	on := write("on.yaml", "builtins:\n  comments: true\n")
	off := write("off.yaml", "builtins:\n  comments: false\n")
	for _, c := range []struct {
		name string
		args []string
		want bool
	}{
		{"neither", nil, false},
		{"flag", []string{"--builtin-comments"}, true},
		{"key", []string{"--config", on}, true},
		{"key off", []string{"--config", off}, false},
		{"flag over key off", []string{"--config", off, "--builtin-comments"}, true},
		{"flag off over key", []string{"--config", on, "--builtin-comments=false"}, false},
	} {
		out := filepath.Join(dir, "out.binpb")
		args := append([]string{"-I", dir, "--emit=descriptors=" + out, dir}, c.args...)
		if code, _, errs := kiln(args...); code != 0 {
			t.Fatalf("%s: exit %d, stderr:\n%s", c.name, code, errs)
		}
		data, _ := os.ReadFile(out)
		set := &descriptorpb.FileDescriptorSet{}
		if err := proto.Unmarshal(data, set); err != nil {
			t.Fatal(err)
		}
		got, mine := map[string]bool{}, false
		for _, f := range set.File {
			got[f.GetName()] = f.SourceCodeInfo != nil
			mine = mine || f.GetName() == "acme/v1/a.proto"
		}
		if !mine || !got["acme/v1/a.proto"] || got["google/api/field_behavior.proto"] != c.want {
			t.Errorf("%s: source info of the files = %v, want the built-in with it: %v", c.name, got, c.want)
		}
	}
}
