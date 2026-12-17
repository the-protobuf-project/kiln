// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package scaffold

import (
	"os"
	"strings"
	"testing"
)

func TestFiles(t *testing.T) {
	files, err := Files(Options{Name: "docs", ABIVersion: "v1.2.3", KilnVersion: "v1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"go.mod", "main.go", "generate.go", "generate_test.go", "templates/file.txt.tpl", "README.md",
		".gitignore", ".gitattributes", ".github/workflows/ci.yaml", "testdata/library/params",
		"testdata/library/proto/author.proto", "testdata/library/proto/book.proto",
		"testdata/library/proto/library.proto", "testdata/library/proto/shelf.proto",
		"testdata/library/golden/library.txt",
	} {
		if files[name] == nil {
			t.Errorf("no %s", name)
		}
	}
	for name, data := range files {
		if strings.Contains(string(data), "@@") {
			t.Errorf("%s keeps a placeholder", name)
		}
		if strings.HasSuffix(name, ".tmpl") {
			t.Errorf("%s keeps .tmpl", name)
		}
	}
	mod := string(files["go.mod"])
	if !strings.Contains(mod, "module example.com/protoc-gen-docs\n") || !strings.Contains(mod, "require "+Module+" v1.2.3\n") || strings.Contains(mod, "replace") {
		t.Errorf("go.mod:\n%s", mod)
	}
	if !strings.Contains(string(files["main.go"]), `header.SetTool("protoc-gen-docs")`) {
		t.Error("main.go does not name the plugin in the header")
	}
}

func TestReplace(t *testing.T) {
	files, err := Files(Options{Name: "docs", Module: "acme.dev/docs", ABIVersion: "v0.0.0", ABIDir: "/src/kiln/abi/go"})
	if err != nil {
		t.Fatal(err)
	}
	mod := string(files["go.mod"])
	if !strings.Contains(mod, "module acme.dev/docs\n") || !strings.Contains(mod, "replace "+Module+" => /src/kiln/abi/go\n") ||
		!strings.Contains(mod, "go get "+Module+"@VERSION") {
		t.Errorf("go.mod:\n%s", mod)
	}
}

func TestRust(t *testing.T) {
	files, err := Files(Options{Name: "docs", Lang: Rust, ABIVersion: "v1.2.3", KilnVersion: "v1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"Cargo.toml", "src/main.rs", "src/generate.rs", "src/tests.rs", "README.md", ".gitignore", ".gitattributes",
		".github/workflows/ci.yaml", "testdata/library/params", "testdata/library/proto/shelf.proto",
		"testdata/library/golden/library.txt",
	} {
		if files[name] == nil {
			t.Errorf("no %s", name)
		}
	}
	for name, data := range files {
		if strings.Contains(string(data), "@@") || strings.HasSuffix(name, ".tmpl") || strings.HasSuffix(name, ".go") || name == "go.mod" {
			t.Errorf("%s does not belong to a Rust plugin, or keeps a placeholder", name)
		}
	}
	if manifest := string(files["Cargo.toml"]); !strings.Contains(manifest, "name = \"protoc-gen-docs\"\n") || !strings.Contains(manifest, "\nkiln-abi = \"1.2.3\"\n") {
		t.Errorf("Cargo.toml:\n%s", manifest)
	}
	if !strings.Contains(string(files["src/main.rs"]), `header::set_tool("protoc-gen-docs")`) {
		t.Error("main.rs does not name the plugin in the header")
	}
	// The test cases are those of a Go plugin.
	goFiles, err := Files(Options{Name: "docs", ABIVersion: "v1.2.3", KilnVersion: "v1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range goFiles {
		if strings.HasPrefix(name, "testdata/") && string(files[name]) != string(data) {
			t.Errorf("%s differs between Go and Rust", name)
		}
	}
	local, err := Files(Options{Name: "docs", Lang: Rust, ABIDir: "/src/kiln/abi/rust"})
	if err != nil {
		t.Fatal(err)
	}
	if manifest := string(local["Cargo.toml"]); !strings.Contains(manifest, `kiln-abi = { path = "/src/kiln/abi/rust" }`) {
		t.Errorf("Cargo.toml with a local abi/rust:\n%s", manifest)
	}
}

func TestBadOptions(t *testing.T) {
	for _, o := range []Options{
		{Name: "", ABIVersion: "v1.0.0"},
		{Name: "Docs", ABIVersion: "v1.0.0"},
		{Name: "a/b", ABIVersion: "v1.0.0"},
		{Name: "docs"},
		{Name: "docs", ABIVersion: "v1.0.0", Lang: "cobol"},
	} {
		if _, err := Files(o); err == nil {
			t.Errorf("%+v: no error", o)
		}
	}
}

// TestGoVersion keeps GoVersion at the go line of abi/go, which a plugin
// requires and so cannot go below.
func TestGoVersion(t *testing.T) {
	data, err := os.ReadFile("../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "\ngo "+GoVersion+"\n") {
		t.Errorf("GoVersion is %s, and abi/go's go.mod says:\n%s", GoVersion, data)
	}
}

func TestCFiles(t *testing.T) {
	files, err := CFiles(Options{Name: "docs", ABIVersion: "v1.2.3", KilnVersion: "v1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"CMakeLists.txt", "MODULE.bazel", "BUILD.bazel", ".bazelversion", "src/main.c", "src/generate.c",
		"src/generate.h", "src/json.c", "src/json.h", "tests/generate_test.c", "README.md", ".gitignore",
		".gitattributes", ".github/workflows/ci.yaml", "testdata/library/params", "testdata/library/proto/shelf.proto",
		"testdata/library/golden/library.txt",
	} {
		if files[name] == nil {
			t.Errorf("no %s", name)
		}
	}
	for name, data := range files {
		if strings.Contains(string(data), "@@") {
			t.Errorf("%s keeps a placeholder", name)
		}
		if strings.HasSuffix(name, ".tmpl") || strings.HasSuffix(name, ".go") || name == "go.mod" {
			t.Errorf("%s is not a file of a C plugin", name)
		}
	}
	if !strings.Contains(string(files["CMakeLists.txt"]), "download/v1.2.3/kiln-abi-1.2.3.tar.gz") {
		t.Errorf("CMakeLists.txt fetches no release:\n%s", files["CMakeLists.txt"])
	}
	if !strings.Contains(string(files["MODULE.bazel"]), `bazel_dep(name = "tpp_kiln.abi", version = "1.2.3")`) {
		t.Errorf("MODULE.bazel:\n%s", files["MODULE.bazel"])
	}
	local, err := CFiles(Options{Name: "docs", ABIVersion: "v0.0.0", ABIDir: "/src/kiln/abi/go"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(local["CMakeLists.txt"]), `"/src/kiln/abi/c"`) ||
		!strings.Contains(string(local["MODULE.bazel"]), `path = "/src/kiln/abi"`) {
		t.Errorf("a local abi is not used:\n%s\n%s", local["CMakeLists.txt"], local["MODULE.bazel"])
	}
}

// TestCFilesJSON keeps the JSON reader of a new C plugin the same as the one
// of abi/c's examples, which abi/c's tests run.
func TestCFilesJSON(t *testing.T) {
	files, err := CFiles(Options{Name: "docs", ABIVersion: "v1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"json.c", "json.h"} {
		want, err := os.ReadFile("../../c/examples/json/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if string(files["src/"+name]) != string(want) {
			t.Errorf("src/%s differs from abi/c/examples/json/%s; copy it", name, name)
		}
	}
}

// TestBazelVersion keeps the Bazel of a new C plugin at the one of abi.
func TestBazelVersion(t *testing.T) {
	want, err := os.ReadFile("../../.bazelversion")
	if err != nil {
		t.Fatal(err)
	}
	files, _ := CFiles(Options{Name: "docs", ABIVersion: "v1.2.3"})
	if string(files[".bazelversion"]) != string(want) {
		t.Errorf(".bazelversion is %q, abi's is %q", files[".bazelversion"], want)
	}
}
