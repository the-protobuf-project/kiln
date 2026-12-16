package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// messy copies testdata/messy and returns the directory and the file in it.
func messy(t *testing.T) (dir, path string) {
	t.Helper()
	const name = "acme/library/v1/library.proto"
	data, err := os.ReadFile("testdata/messy/" + name)
	if err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	path = filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

func TestLint(t *testing.T) {
	code, _, errs := kiln("testdata/messy")
	if code != 0 || !strings.Contains(errs, "warning[core::0123::resource-singular]") || !strings.Contains(errs, "see https://linter.aip.dev/123/resource-singular") {
		t.Errorf("exit %d, stderr:\n%s", code, errs)
	}
	code, _, errs = kiln("-D", "core::0123", "testdata/messy")
	if code != 1 || !strings.Contains(errs, "error[core::0123::resource-singular]") || !strings.Contains(errs, "warning[core::0192::has-comments]") {
		t.Errorf("a denied group: exit %d, stderr:\n%s", code, errs)
	}
	code, out, errs := kiln("--deny=warnings", "--emit=ir", "testdata/messy")
	if code != 1 || out != "" || strings.Contains(errs, "warning[") {
		t.Errorf("denied warnings: exit %d, stdout %q, stderr:\n%s", code, out, errs)
	}
	if code, _, errs := kiln("-D", "core::nope", "testdata/library"); code != 1 || !strings.Contains(errs, "error[kiln::lint::unknown-rule]") {
		t.Errorf("a rule that does not exist: exit %d, stderr:\n%s", code, errs)
	}
}

func TestFix(t *testing.T) {
	dir, path := messy(t)
	code, _, errs := kiln("--fix", dir)
	if code != 0 || !strings.HasPrefix(errs, "fixed 1 problem in acme/library/v1/library.proto\n") || strings.Contains(errs, "resource-singular") {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "    singular: \"book\"\n") || strings.Contains(string(data), "plural") {
		t.Errorf("after --fix:\n%s", data)
	}
	if _, _, errs := kiln("--fix", dir); strings.HasPrefix(errs, "fixed") {
		t.Errorf("--fix fixes the same problem twice:\n%s", errs)
	}
	_, out, errs := kiln("--fix=unsafe", "--emit=ir", dir)
	if !strings.HasPrefix(errs, "fixed 5 problems") || !strings.Contains(out, "signature name\n") {
		t.Errorf("what --emit writes was not made from the fixed files; stderr:\n%s\nstdout:\n%s", errs, out)
	}
	if code, _, errs := kiln("--fix=all", dir); code != 2 || !strings.Contains(errs, "--fix takes no value, or unsafe") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("--fix", "testdata/broken"); code != 1 || strings.Count(errs, "error[proto::syntax]") != 1 {
		t.Errorf("input that does not compile: exit %d, stderr:\n%s", code, errs)
	}
}

func TestErrorFormat(t *testing.T) {
	_, _, errs := kiln("--error-format=json", "testdata/messy")
	var files []struct {
		Path     string `json:"file_path"`
		Problems []struct {
			Rule string `json:"rule_id"`
		}
	}
	if err := json.Unmarshal([]byte(errs), &files); err != nil || len(files) != 1 || len(files[0].Problems) != 11 {
		t.Errorf("%v in %+v", err, files)
	}
	_, _, errs = kiln("--error-format=sarif", "testdata/messy")
	if !json.Valid([]byte(errs)) || !strings.Contains(errs, `"uri": "testdata/messy/acme/library/v1/library.proto"`) {
		t.Errorf("sarif:\n%s", errs)
	}
	dir, _ := messy(t)
	if _, _, errs := kiln("--fix", "--error-format=json", dir); !json.Valid([]byte(errs)) {
		t.Errorf("--fix writes more than JSON:\n%s", errs)
	}
	if code, _, errs := kiln("--error-format=xml", "testdata/messy"); code != 2 || !strings.Contains(errs, "it knows: human, json, sarif") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestExplainRule(t *testing.T) {
	code, out, _ := kiln("--explain=core::0131::http-method")
	want := "core::0131::http-method\n  about   AIP-131: http method\n  level   warn by default\n  see     https://linter.aip.dev/131/http-method\n"
	if code != 0 || out != want {
		t.Errorf("exit %d, stdout:\n%s", code, out)
	}
	if _, out, _ := kiln("--explain=core::0215::foreign-type-reference"); !strings.Contains(out, "may be allowed in kiln.yaml, with a reason") {
		t.Errorf("stdout:\n%s", out)
	}
	_, out, _ = kiln("--print=lints")
	for _, want := range []string{"warn   core::0131::http-method\n", "warn   kiln::sensitive-name\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("--print=lints lacks %q", want)
		}
	}
}
