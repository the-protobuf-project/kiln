package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// needCargo skips a test that runs cargo where Bazel runs it, or where cargo
// is not installed; with KILN_NEEDS_CARGO set, as in CI, a missing cargo
// fails it instead. It gives the test a target directory of its own and
// returns cargo's path.
func needCargo(t *testing.T) string {
	t.Helper()
	needGo(t)
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		if os.Getenv("KILN_NEEDS_CARGO") != "" {
			t.Fatal(err)
		}
		t.Skip("cargo is not installed")
	}
	t.Setenv("CARGO_TARGET_DIR", t.TempDir())
	return cargo
}

// cargoIn runs cargo in dir.
func cargoIn(t *testing.T, cargo, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(cargo, args...)
	cmd.Dir = dir
	// rustc is beside cargo, also when a test has narrowed PATH.
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(cargo)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cargo %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// TestPluginNewRust writes a new Rust plugin, which must be formatted, pass
// clippy, pass its own test and "kiln plugin test" at once; then breaks a
// golden file, which kiln plugin test must find and --update must mend;
// then makes the output under protoc differ from that under kiln.
func TestPluginNewRust(t *testing.T) {
	cargo := needCargo(t)
	dir := newDemo(t, "rust")
	cargoIn(t, cargo, dir, "fmt", "--check")
	cargoIn(t, cargo, dir, "clippy", "--all-targets", "--", "-D", "warnings")
	cargoIn(t, cargo, dir, "test")
	if code, out, errs := kiln("plugin", "test", dir); code != 0 || out != "ok    library\n" {
		t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}

	golden := filepath.Join(dir, "testdata", "library", "golden", "shelf.txt")
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(golden, []byte(strings.Replace(string(want), "repeated", "optional", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := kiln("plugin", "test", dir); code != 1 || !strings.Contains(out, "shelf.txt differs, at line 13:") {
		t.Fatalf("a changed golden file: exit %d, stdout:\n%s", code, out)
	}
	if code, out, _ := kiln("plugin", "test", "--update", dir); code != 0 || out != "ok    library (golden files updated)\n" {
		t.Fatalf("--update: exit %d, stdout:\n%s", code, out)
	}
	if got, _ := os.ReadFile(golden); string(got) != string(want) {
		t.Fatalf("--update wrote:\n%s\nwant:\n%s", got, want)
	}

	source := filepath.Join(dir, "src", "generate.rs")
	text, _ := os.ReadFile(source)
	changed := strings.Replace(string(text), "let name = &f.node.name;", "let name = &format!(\"{}{}\", f.node.name, if g.attached() { \" (kiln)\" } else { \"\" });", 1)
	if changed == string(text) {
		t.Fatal("generate.rs has changed; change this test with it")
	}
	if err := os.WriteFile(source, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	kiln("plugin", "test", "--update", dir)
	if code, out, _ := kiln("plugin", "test", dir); code != 1 || !strings.Contains(out, "imported have no comments") {
		t.Fatalf("output that differs under protoc: exit %d, stdout:\n%s", code, out)
	}
}

// TestRustPluginEverywhere runs protoc-gen-echors, the Rust twin of
// protoc-gen-echo, under kiln, as protoc would so that it runs kiln, and
// under protoc when it is installed. It must write what protoc-gen-echo
// writes under kiln, every time.
func TestRustPluginEverywhere(t *testing.T) {
	cargo := needCargo(t)
	program, noProtoc := exec.LookPath("protoc")
	bin, src := tools(t)
	echors := buildEchors(t, cargo, bin)
	under := t.TempDir()
	if code, _, errs := kiln("--emit=echo="+filepath.Join(under, "go")+",echors="+filepath.Join(under, "rust"), "-C", "echo.greeting=hi", "-C", "echors.greeting=hi", src); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	got := read(t, filepath.Join(under, "go"))["echo.txt"]
	if rust := read(t, filepath.Join(under, "rust"))["echo.txt"]; rust != got || got == "" {
		t.Fatalf("under kiln, Rust:\n%s\nGo:\n%s", rust, got)
	}
	t.Setenv("KILN", filepath.Join(bin, "kiln"))
	if fallback := direct(t, echors, "greeting=hi", src)["echo.txt"]; fallback != got {
		t.Errorf("Rust without the Context:\n%s\nGo under kiln:\n%s", fallback, got)
	}
	if noProtoc != nil {
		if os.Getenv("KILN_NEEDS_PROTOC") != "" {
			t.Fatal(noProtoc)
		}
		t.Skip("protoc is not installed")
	}
	out := t.TempDir()
	cmd := exec.Command(program, "-I", src, "--plugin=protoc-gen-echors="+echors, "--echors_out=greeting=hi:"+out, "e23.proto", "e24.proto", "p2.proto", "p3.proto")
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("protoc: %v\n%s", err, msg)
	}
	if byProtoc := read(t, out)["echo.txt"]; byProtoc != got {
		t.Errorf("Rust under protoc:\n%s\nGo under kiln:\n%s", byProtoc, got)
	}
}

// buildEchors builds testdata/protoc-gen-echo-rs with the abi/rust of this
// repository, from a copy so that cargo writes nothing here, and puts it in
// bin. It returns the program.
func buildEchors(t *testing.T, cargo, bin string) string {
	t.Helper()
	abi, err := filepath.Abs("../../abi/rust")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	manifest, err := os.ReadFile("testdata/protoc-gen-echo-rs/Cargo.toml")
	if err != nil {
		t.Fatal(err)
	}
	manifest = []byte(strings.Replace(string(manifest), `path = "../../../../abi/rust"`, `path = "`+filepath.ToSlash(abi)+`"`, 1))
	main, err := os.ReadFile("testdata/protoc-gen-echo-rs/src/main.rs")
	if err != nil {
		t.Fatal(err)
	}
	lock, err := os.ReadFile(filepath.Join(abi, "Cargo.lock"))
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"Cargo.toml": manifest, "src/main.rs": main, "Cargo.lock": lock} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cargoIn(t, cargo, dir, "build", "--quiet")
	program := filepath.Join(bin, "protoc-gen-echors")
	if err := copyProgram(filepath.Join(os.Getenv("CARGO_TARGET_DIR"), "debug", "protoc-gen-echors"), program); err != nil {
		t.Fatal(err)
	}
	return program
}
