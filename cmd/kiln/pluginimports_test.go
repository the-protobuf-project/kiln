package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPluginTestImports gives a case a proto that imports one from the
// case's imports directory: it compiles, the imported file is in the request
// and is not generated, and the plugin's own Go test reads the same case.
func TestPluginTestImports(t *testing.T) {
	dir := newDemo(t, "go")
	library := filepath.Join(dir, "testdata", "library")
	for path, text := range map[string]string{
		"proto/loan.proto": "syntax = \"proto3\";\npackage library;\nimport \"tenancy/v1/tenant.proto\";\n" +
			"// A loan.\nmessage Loan {\n  // Who borrows.\n  tenancy.v1.Tenant tenant = 1;\n}\n",
		"imports/tenancy/v1/tenant.proto": "syntax = \"proto3\";\npackage tenancy.v1;\n// A tenant.\nmessage Tenant {\n  // Its name.\n  string name = 1;\n}\n",
	} {
		full := filepath.Join(library, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if code, out, errs := kiln("plugin", "test", "--update", dir); code != 0 || out != "ok    library (golden files updated)\n" {
		t.Fatalf("--update: exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	golden := readGolden(filepath.Join(library, "golden"))
	if _, ok := golden["loan.txt"]; !ok || len(golden) == 0 {
		t.Fatalf("no loan.txt in the golden files: %v", keys(golden))
	}
	for name := range golden {
		if strings.Contains(name, "tenant") {
			t.Errorf("%s was generated for a file that is only imported", name)
		}
	}
	if code, out, errs := kiln("plugin", "test", dir); code != 0 {
		t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	goIn(t, dir, "test", "./...")

	// Without the directory the import is not found.
	if err := os.Rename(filepath.Join(library, "imports"), filepath.Join(dir, "elsewhere")); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := kiln("plugin", "test", dir); code != 1 || !strings.Contains(out, "do not compile") || !strings.Contains(errs, "proto::unresolved-import") {
		t.Fatalf("with no imports directory: exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
}
