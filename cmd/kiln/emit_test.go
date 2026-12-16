package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// fakePlugin puts a program named protoc-gen-fake on PATH, alone.
func fakePlugin(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "protoc-gen-fake"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+"/bin"+string(os.PathListSeparator)+"/usr/bin")
}

func TestEmitDescriptors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "made", "api.binpb")
	if code, _, errs := kiln("--emit=descriptors="+path, "testdata/library"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(data, &set); err != nil {
		t.Fatal(err)
	}
	if n := len(set.File); n == 0 || set.File[n-1].GetName() != "acme/library/v1/library.proto" {
		t.Fatalf("the input is not the last of %d files", n)
	}
}

func TestEmitPlugin(t *testing.T) {
	// The answer is a CodeGeneratorResponse: supported_features 1 and one
	// file, a.txt, holding "hi".
	fakePlugin(t, `cat >/dev/null; printf '\020\001\172\013\012\005a.txt\172\002hi'`)
	dir := t.TempDir()
	if code, _, errs := kiln("--emit=fake="+dir, "-C", "fake.k=v", "testdata/library"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "a.txt")); err != nil || string(got) != "hi" {
		t.Fatalf("a.txt is %q, %v", got, err)
	}
	if code, _, errs := kiln("--emit=fake="+dir+",fake="+dir, "testdata/library"); code != 2 || !strings.Contains(errs, "two outputs write") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestEmitPluginFails(t *testing.T) {
	fakePlugin(t, "exit 3")
	path := filepath.Join(t.TempDir(), "api.ir")
	code, _, errs := kiln("--emit=ir="+path, "--emit=fake=gen", "testdata/library")
	if code != 1 || !strings.Contains(errs, "error[kiln::generator-failed]: protoc-gen-fake did not finish: exit status 3") {
		t.Errorf("exit %d, stderr:\n%s", code, errs)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("an output was written although another one failed")
	}
}

func TestEmitUsage(t *testing.T) {
	fakePlugin(t, "")
	for want, args := range map[string][]string{
		"no protoc-gen-nope on PATH":                {"--emit=nope=gen"},
		"needs a directory":                         {"--emit=fake"},
		"-C takes PLUGIN.KEY=VALUE":                 {"--emit=ir", "-C", "paths=x"},
		"is for a plugin that --emit does not name": {"--emit=ir", "-C", "fake.paths=x"},
	} {
		if code, _, errs := kiln(args...); code != 2 || !strings.Contains(errs, want) {
			t.Errorf("%v: exit %d, stderr %q", args, code, errs)
		}
	}
}
