package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// canned writes a plugin protoc-gen-NAME into bin that answers every request
// with files: a shell script, as the answer does not depend on the request.
func canned(t *testing.T, bin, name string, files ...*pluginpb.CodeGeneratorResponse_File) {
	t.Helper()
	resp, err := proto.Marshal(&pluginpb.CodeGeneratorResponse{
		SupportedFeatures: proto.Uint64(uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)), File: files,
	})
	if err != nil {
		t.Fatal(err)
	}
	answer := filepath.Join(bin, name+".binpb")
	script := "#!/bin/sh\ncat >/dev/null\ncat '" + answer + "'\n"
	if err := os.WriteFile(answer, resp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "protoc-gen-"+name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestInsertionPoints runs two plugins into one directory: the second puts
// lines into a file of the first, as protoc-gen-tonic does with the file of
// protoc-gen-prost.
func TestInsertionPoints(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the plugins of this test are shell scripts")
	}
	bin, src, out := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.proto"), []byte("syntax = \"proto3\";\npackage a;\n// M.\nmessage M {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	file := func(name, point, content string) *pluginpb.CodeGeneratorResponse_File {
		f := &pluginpb.CodeGeneratorResponse_File{Name: proto.String(name), Content: proto.String(content)}
		if point != "" {
			f.InsertionPoint = proto.String(point)
		}
		return f
	}
	canned(t, bin, "base", file("a/a.rs", "", "mod a {\n    // @@protoc_insertion_point(module)\n}\n"))
	canned(t, bin, "more", file("a/a.rs", "module", "include!(\"a.more.rs\");\n"), file("a/a.more.rs", "", "more\n"), file("a/a.rs", "module", "// end\n"))
	canned(t, bin, "lost", file("a/a.rs", "nowhere", "x"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	if code, _, errs := kiln("--emit=base="+out, "--emit=more="+out, src); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	got := read(t, out)
	if want := "mod a {\n    include!(\"a.more.rs\");\n    // end\n    // @@protoc_insertion_point(module)\n}\n"; got["a/a.rs"] != want || got["a/a.more.rs"] != "more\n" || len(got) != 2 {
		t.Fatalf("files: %q", got)
	}
	for want, args := range map[string][]string{
		"protoc-gen-more inserts into " + filepath.Join(out, "a", "a.rs") + ", which no plugin before it in this run wrote":   {"--emit=more=" + out, "--emit=base=" + out},
		"which no plugin before it in this run wrote: put the plugin that writes that file first":                             {"--emit=base=" + t.TempDir(), "--emit=more=" + out},
		"protoc-gen-lost inserts into " + filepath.Join(out, "a", "a.rs") + ", where there is no insertion point \"nowhere\"": {"--emit=base=" + out, "--emit=lost=" + out},
	} {
		if code, _, errs := kiln(append(args, src)...); code != 1 || !strings.Contains(errs, "error[kiln::generator-failed]") || !strings.Contains(errs, want) {
			t.Errorf("%v: exit %d, want %q in:\n%s", args, code, want, errs)
		}
	}
}

// TestPluginTestLinkedProtos gives a second case the protos of the first
// through a symbolic link, and an empty case, which is reported as such.
func TestPluginTestLinkedProtos(t *testing.T) {
	dir := newDemo(t, "go")
	linked, empty := filepath.Join(dir, "testdata", "linked"), filepath.Join(dir, "testdata", "none", "proto")
	if err := os.MkdirAll(linked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "library", "proto"), filepath.Join(linked, "proto")); err != nil {
		t.Skip(err)
	}
	if params, err := os.ReadFile(filepath.Join(dir, "testdata", "library", "params")); err == nil {
		os.WriteFile(filepath.Join(linked, "params"), params, 0o644)
	}
	if code, out, errs := kiln("plugin", "test", "--update", dir); code != 0 || !strings.Contains(out, "ok    linked (golden files updated)\n") {
		t.Fatalf("--update: exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	a, b := readGolden(filepath.Join(dir, "testdata", "library", "golden")), readGolden(filepath.Join(linked, "golden"))
	if len(a) == 0 || len(compareFiles(a, b, "library", "linked", "")) != 0 {
		t.Fatalf("the linked case differs from the case it links to: %v", compareFiles(a, b, "library", "linked", ""))
	}
	goIn(t, dir, "test", "./...")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := kiln("plugin", "test", dir); code != 1 || !strings.Contains(out, "FAIL  none\n      there is no .proto file in") {
		t.Fatalf("an empty case: exit %d, stdout:\n%s", code, out)
	}
}
