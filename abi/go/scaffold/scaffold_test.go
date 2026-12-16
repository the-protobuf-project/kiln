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

func TestBadOptions(t *testing.T) {
	for _, o := range []Options{
		{Name: "", ABIVersion: "v1.0.0"},
		{Name: "Docs", ABIVersion: "v1.0.0"},
		{Name: "a/b", ABIVersion: "v1.0.0"},
		{Name: "docs"},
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
