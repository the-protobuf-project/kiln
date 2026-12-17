package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// newDemo builds kiln, sets KILN to it, and writes a new plugin in lang with
// the abi/go or abi/rust of this repository. It returns the plugin's
// directory.
func newDemo(t *testing.T, lang string) string {
	t.Helper()
	needGo(t)
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "kiln"), ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	t.Setenv("KILN", filepath.Join(bin, "kiln"))
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	abi, err := filepath.Abs("../../abi/" + lang)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "demo")
	if code, out, errs := kiln("plugin", "new", "demo", dir, "--lang="+lang, "--abi="+abi); code != 0 || errs != "" || !strings.Contains(out, "wrote protoc-gen-demo") {
		t.Fatalf("exit %d, stdout %q, stderr:\n%s", code, out, errs)
	}
	return dir
}

// needGo skips a test that runs the go command when Bazel runs it: Bazel
// gives a test no go command and no module cache. go test runs it.
func needGo(t *testing.T) {
	t.Helper()
	if os.Getenv("TEST_SRCDIR") != "" {
		t.Skip("runs the go command, which a test under Bazel does not have")
	}
}

// goIn runs the go command in dir.
func goIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// TestPluginNewAndTest writes a new plugin, which must build, pass its own Go
// test and "kiln plugin test" at once; then breaks a golden file, which kiln
// plugin test must find and --update must mend; then makes the output under
// protoc differ from that under kiln, which it must also find.
func TestPluginNewAndTest(t *testing.T) {
	dir := newDemo(t, "go")
	goIn(t, dir, "vet", "./...")
	goIn(t, dir, "test", "./...")
	code, out, errs := kiln("plugin", "test", dir)
	if code != 0 || out != "ok    library\n" {
		t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}

	// Run by kiln, the header names kiln and its version.
	bin, gen := t.TempDir(), t.TempDir()
	goIn(t, dir, "build", "-o", filepath.Join(bin, "protoc-gen-demo"), ".")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if code, _, errs := kiln("--emit=demo="+gen, filepath.Join(dir, "testdata", "library", "proto")); code != 0 {
		t.Fatalf("kiln --emit=demo: exit %d, stderr:\n%s", code, errs)
	}
	if got, _ := os.ReadFile(filepath.Join(gen, "book.txt")); !strings.Contains(string(got), "# \tkiln v"+version+"\n") {
		t.Errorf("the header under kiln:\n%s", got)
	}

	golden := filepath.Join(dir, "testdata", "library", "golden", "shelf.txt")
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(golden, []byte(strings.Replace(string(want), "repeated", "optional", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = kiln("plugin", "test", dir)
	if code != 1 || !strings.Contains(out, "FAIL  library\n") || !strings.Contains(out, "shelf.txt differs, at line 13:") || !strings.Contains(out, "--update") {
		t.Fatalf("a changed golden file: exit %d, stdout:\n%s", code, out)
	}
	if code, out, _ = kiln("plugin", "test", "--update", dir); code != 0 || out != "ok    library (golden files updated)\n" {
		t.Fatalf("--update: exit %d, stdout:\n%s", code, out)
	}
	if got, _ := os.ReadFile(golden); string(got) != string(want) {
		t.Fatalf("--update wrote:\n%s\nwant:\n%s", got, want)
	}

	main := filepath.Join(dir, "generate.go")
	text, _ := os.ReadFile(main)
	changed := strings.Replace(string(text), "Name:    f.Name,", "Name:    f.Name + map[bool]string{true: \" (kiln)\"}[g.Attached()],", 1)
	if changed == string(text) {
		t.Fatal("generate.go has changed; change this test with it")
	}
	if err := os.WriteFile(main, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	kiln("plugin", "test", "--update", dir)
	code, out, _ = kiln("plugin", "test", dir)
	if code != 1 || !strings.Contains(out, "  kiln: \"author.proto (kiln)") || !strings.Contains(out, "imported have no comments") {
		t.Fatalf("output that differs under protoc: exit %d, stdout:\n%s", code, out)
	}
}

func TestPluginNewErrors(t *testing.T) {
	dir := t.TempDir()
	// An abi/go of its own, as the test may run where the repository is not.
	abi := t.TempDir()
	if err := os.WriteFile(filepath.Join(abi, "go.mod"), []byte("module github.com/the-protobuf-project/kiln/abi/go\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := kiln("plugin", "new", "demo", filepath.Join(dir, "x")); code != 2 || !strings.Contains(errs, "--abi") {
		t.Errorf("a kiln built from source, without --abi: exit %d, stderr %q", code, errs)
	}
	if err := os.WriteFile(filepath.Join(dir, "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := kiln("plugin", "new", "demo", dir, "--abi="+abi); code != 2 || !strings.Contains(errs, "not empty") {
		t.Errorf("a directory that is not empty: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("plugin", "new", "Demo!", filepath.Join(dir, "y"), "--abi="+abi); code != 2 || !strings.Contains(errs, "not a plugin name") {
		t.Errorf("a bad name: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("plugin", "new", "demo", filepath.Join(dir, "z"), "--abi="+dir); code != 2 || !strings.Contains(errs, "no go.mod") {
		t.Errorf("--abi elsewhere: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("plugin", "new", "demo", filepath.Join(dir, "r"), "--lang=rust", "--abi="+abi); code != 2 || !strings.Contains(errs, "no Cargo.toml of abi/rust") {
		t.Errorf("--lang=rust with an abi/go: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("plugin", "new", "demo", filepath.Join(dir, "c"), "--lang=cobol", "--abi="+abi); code != 2 || !strings.Contains(errs, "go, rust or c") {
		t.Errorf("--lang=cobol: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("plugin", "new", "demo", filepath.Join(dir, "s"), "--lang=rust"); code != 2 || !strings.Contains(errs, "abi/rust directory") {
		t.Errorf("a kiln built from source, --lang=rust without --abi: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("plugin", "test", dir); code != 2 || !strings.Contains(errs, "no test cases") {
		t.Errorf("no cases: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("plugin", "nonsense"); code != 2 || !strings.Contains(errs, "knows new and test") {
		t.Errorf("kiln plugin nonsense: exit %d, stderr %q", code, errs)
	}
}

// TestEmitPluginRequest checks the request that plugintest.Request reads:
// every input is a file to generate, and the Context comes after it.
func TestEmitPluginRequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "request.binpb")
	if code, _, errs := kiln("--emit=plugin-request="+path, "testdata/library"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var req pluginpb.CodeGeneratorRequest
	var a pluginv1.Attachment
	if err := proto.Unmarshal(data, &req); err != nil {
		t.Fatal(err)
	}
	if err := proto.Unmarshal(data, &a); err != nil || a.KilnContext.GetIrFormat() != "kiln.ir.v1" {
		t.Fatalf("no Context: %v", err)
	}
	if len(req.FileToGenerate) != 1 || req.FileToGenerate[0] != "acme/library/v1/library.proto" || len(req.ProtoFile) < 2 {
		t.Fatalf("files to generate %v, %d files", req.FileToGenerate, len(req.ProtoFile))
	}
}
