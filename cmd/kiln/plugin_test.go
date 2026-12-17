package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// everyEdition is an API with a file in each syntax and edition that kiln
// reads. Each file has a go_package, for protoc-gen-go.
var everyEdition = map[string]string{
	"p2.proto": `syntax = "proto2"; package p; option go_package = "example.com/p";
// A book.
message Book { optional string name = 1; }`,
	"p3.proto": `syntax = "proto3"; package p; option go_package = "example.com/p"; import "p2.proto";
message GetBookRequest { string name = 1; }`,
	"e23.proto": `edition = "2023"; package p; option go_package = "example.com/p"; import "p2.proto"; import "p3.proto";
service Library { rpc GetBook(GetBookRequest) returns (Book); }`,
	"e24.proto": `edition = "2024"; package p; option go_package = "example.com/p"; import "p2.proto";
message Shelf { repeated Book books = 1; }`,
}

// tools builds kiln, protoc-gen-echo and protoc-gen-go into a directory,
// writes everyEdition into another, and returns the two. PATH is the tools
// and the system, and KILN is unset.
func tools(t *testing.T) (bin, src string) {
	t.Helper()
	needGo(t)
	bin, src = t.TempDir(), t.TempDir()
	for name, pkg := range map[string]string{"kiln": ".", "protoc-gen-echo": "./testdata/protoc-gen-echo", "protoc-gen-go": "google.golang.org/protobuf/cmd/protoc-gen-go"} {
		if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, name), pkg).CombinedOutput(); err != nil {
			t.Fatalf("go build %s: %v\n%s", pkg, err, out)
		}
	}
	for name, text := range everyEdition {
		if err := os.WriteFile(filepath.Join(src, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	t.Setenv("KILN", "")
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	return bin, src
}

// direct runs a plugin as protoc would: on the protos in src, with no
// Context attached.
func direct(t *testing.T, path, param, src string) map[string]string {
	t.Helper()
	var found diag.Collector
	res, err := driver.Load(context.Background(), driver.Options{Inputs: []string{src}}, &found)
	if err != nil {
		t.Fatal(err, found.All())
	}
	files, err := protoc.Generator{Name: filepath.Base(path), Path: path, Param: param}.Run(context.Background(), res.Descriptors, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Name] = string(f.Content)
	}
	return out
}

// read returns the files below dir by their path in it.
func read(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(path)
			rel, _ := filepath.Rel(dir, path)
			out[filepath.ToSlash(rel)] = string(data)
		}
		return err
	})
	return out
}

// TestPluginEverywhere runs a plugin built on abi/go under kiln, which
// attaches the Context; as protoc would, so that the plugin runs kiln; and
// under protoc itself when it is installed. All three must agree.
func TestPluginEverywhere(t *testing.T) {
	program, noProtoc := exec.LookPath("protoc")
	bin, src := tools(t)
	under := t.TempDir()
	t.Setenv("KILN", filepath.Join(bin, "missing")) // so only the attached Context can serve
	if code, _, errs := kiln("--emit=echo="+under, "-C", "echo.greeting=hi", src); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	got := read(t, under)["echo.txt"]
	for _, want := range []string{
		"greeting hi\n", "e23.proto EDITION_2023 syntax=editions edition=2023\n", "e24.proto EDITION_2024 syntax=editions edition=2024\n",
		"p2.proto EDITION_PROTO2 syntax=proto2 edition=\n", "p3.proto EDITION_PROTO3 syntax=proto3 edition=\n",
		"  message p.Book \"A book.\" stored=false\n", "  method p.Library.GetBook class=\"get\" read_only=true\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	t.Setenv("KILN", filepath.Join(bin, "kiln"))
	if fallback := direct(t, filepath.Join(bin, "protoc-gen-echo"), "greeting=hi", src)["echo.txt"]; fallback != got {
		t.Errorf("without the Context:\n%s\nwith it:\n%s", fallback, got)
	}
	if noProtoc != nil {
		if os.Getenv("KILN_NEEDS_PROTOC") != "" {
			t.Fatal(noProtoc)
		}
		t.Skip("protoc is not installed")
	}
	out := t.TempDir()
	cmd := exec.Command(program, "-I", src, "--plugin=protoc-gen-echo="+filepath.Join(bin, "protoc-gen-echo"), "--echo_out=greeting=hi:"+out, "e23.proto", "e24.proto", "p2.proto", "p3.proto")
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("protoc: %v\n%s", err, msg)
	}
	if byProtoc := read(t, out)["echo.txt"]; byProtoc != got {
		t.Errorf("under protoc:\n%s\nunder kiln:\n%s", byProtoc, got)
	}
}

// TestProtocGenGo checks that protoc-gen-go, which does not know kiln, writes
// the same code with the Context attached as without it.
func TestProtocGenGo(t *testing.T) {
	bin, src := tools(t)
	under := t.TempDir()
	if code, _, errs := kiln("--emit=go="+under, "-C", "go.paths=source_relative", src); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	got, want := read(t, under), direct(t, filepath.Join(bin, "protoc-gen-go"), "paths=source_relative", src)
	if len(got) != 4 || len(want) != 4 {
		t.Fatalf("%d files under kiln, %d without the Context", len(got), len(want))
	}
	for name, text := range want {
		if got[name] != text {
			t.Errorf("%s differs:\n%s\nwithout the Context:\n%s", name, got[name], text)
		}
	}
}
