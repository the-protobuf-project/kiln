package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// needC skips a test that builds C when there is no C compiler or no CMake,
// or when Bazel runs it. It returns the path of cmake, found before tools
// narrows PATH.
func needC(t *testing.T) string {
	t.Helper()
	needGo(t)
	cmake, err := exec.LookPath("cmake")
	if err != nil {
		t.Skip("cmake is not installed")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("no C compiler")
	}
	return cmake
}

// TestCEcho builds the C and C++ echo plugins of abi/c and checks that they
// write the same as the Go echo, under kiln and as protoc runs them, where
// they run kiln themselves.
func TestCEcho(t *testing.T) {
	cmake := needC(t)
	abi, err := filepath.Abs("../../abi/c")
	if err != nil {
		t.Fatal(err)
	}
	build := t.TempDir()
	for _, args := range [][]string{
		{"-S", abi, "-B", build, "-DCMAKE_BUILD_TYPE=Release", "-DKILN_ABI_BUILD_TESTS=ON"},
		{"--build", build, "--target", "protoc-gen-echo", "protoc-gen-echo-cc"},
	} {
		if out, err := exec.Command(cmake, args...).CombinedOutput(); err != nil {
			t.Fatalf("cmake %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	bin, src := tools(t)
	want := t.TempDir()
	t.Setenv("KILN", filepath.Join(bin, "missing")) // so only the attached Context can serve
	if code, _, errs := kiln("--emit=echo="+want, "-C", "echo.greeting=hi", src); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	for _, name := range []string{"protoc-gen-echo", "protoc-gen-echo-cc"} {
		plugin := filepath.Join(build, name)
		lang := strings.TrimPrefix(name, "protoc-gen-echo")
		if err := os.Symlink(plugin, filepath.Join(bin, "protoc-gen-c"+lang+"echo")); err != nil {
			t.Fatal(err)
		}
		t.Setenv("KILN", filepath.Join(bin, "missing"))
		under := t.TempDir()
		emit := "c" + lang + "echo"
		if code, _, errs := kiln("--emit="+emit+"="+under, "-C", emit+".greeting=hi", src); code != 0 {
			t.Fatalf("%s: exit %d, stderr:\n%s", name, code, errs)
		}
		if got := read(t, under)["echo.txt"]; got != read(t, want)["echo.txt"] {
			t.Errorf("%s under kiln:\n%s\nthe Go echo:\n%s", name, got, read(t, want)["echo.txt"])
		}
		t.Setenv("KILN", filepath.Join(bin, "kiln"))
		if got := direct(t, plugin, "greeting=hi", src)["echo.txt"]; got != read(t, want)["echo.txt"] {
			t.Errorf("%s without the Context:\n%s\nthe Go echo:\n%s", name, got, read(t, want)["echo.txt"])
		}
	}
}

// TestPluginNewC writes a new plugin in C, which must build with CMake and
// pass "kiln plugin test" at once, and fail it when a golden file is wrong.
func TestPluginNewC(t *testing.T) {
	needC(t)
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "kiln"), ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	t.Setenv("KILN", filepath.Join(bin, "kiln"))
	abi, err := filepath.Abs("../../abi/go")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "demo")
	if code, out, errs := kiln("plugin", "new", "demo", dir, "--lang=c", "--abi="+abi); code != 0 || errs != "" || !strings.Contains(out, "wrote protoc-gen-demo") {
		t.Fatalf("exit %d, stdout %q, stderr:\n%s", code, out, errs)
	}
	t.Chdir(dir)
	if code, out, errs := kiln("plugin", "test"); code != 0 || !strings.Contains(out, "ok    library") {
		t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	golden := filepath.Join(dir, "testdata", "library", "golden", "book.txt")
	if err := os.WriteFile(golden, []byte("wrong\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := kiln("plugin", "test"); code == 0 || !strings.Contains(out, "FAIL  library") {
		t.Fatalf("a wrong golden file passed: exit %d, stdout:\n%s", code, out)
	}
}
