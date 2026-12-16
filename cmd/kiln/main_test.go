package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// kiln runs the command and returns its exit code and both outputs.
func kiln(args ...string) (code int, stdout, stderr string) {
	var out, errs bytes.Buffer
	code = run(args, strings.NewReader(""), &out, &errs)
	return code, out.String(), errs.String()
}

func TestEmitIRText(t *testing.T) {
	code, out, errs := kiln("--emit=ir", "testdata/library")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	for _, want := range []string{
		"file acme/library/v1/library.proto",
		"  message acme.library.v1.Book",
		"    resource library.acme.com/Book",
		"      pattern shelves/{shelf}/books/{book}",
		"    field title 2 string json=title behavior=required",
		"    field name 1 string json=name behavior=required ref=library.acme.com/Book",
		"      http GET /v1/{name=shelves/*/books/*}",
		`      doc "Retrieves one book."`,
	} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("output lacks %q", want)
		}
	}
	if strings.Contains(out, "file google/") {
		t.Error("imported files are printed without --deps")
	}
	if _, all, _ := kiln("--emit=ir", "--deps", "testdata/library"); !strings.Contains(all, "file google/api/http.proto\n") {
		t.Error("--deps does not print imported files")
	}
	if t.Failed() {
		t.Log(out)
	}
}

func TestEmitIRJSON(t *testing.T) {
	code, out, errs := kiln("--emit=ir-json", "testdata/library")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	var got struct {
		Version string
		Files   []struct {
			Name     string
			Messages []struct{ Name string }
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	if got.Version != "kiln.ir.v1" || len(got.Files) != 1 || !strings.Contains(out, `"name": "acme.library.v1.Book"`) {
		t.Fatalf("version %q, %d files", got.Version, len(got.Files))
	}
	if _, all, _ := kiln("--emit=ir-json", "--deps", "testdata/library"); !strings.Contains(all, `"name": "google.api.HttpRule"`) {
		t.Error("--deps does not write imported files")
	}
}

func TestBrokenInput(t *testing.T) {
	code, out, errs := kiln("--emit=ir", "testdata/broken")
	if code != 1 || out != "" {
		t.Fatalf("exit %d, stdout %q", code, out)
	}
	if !strings.Contains(errs, "error[proto::syntax]") || !strings.Contains(errs, "broken.proto:4:17") {
		t.Fatalf("stderr:\n%s", errs)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--emit=llvm"},
		{"--emit=ir="},
		{"--print=nonsense"},
		{"--explain=aip.read_only"},
		{"--nonsense"},
	} {
		if code, _, errs := kiln(args...); code != 2 || !strings.HasPrefix(errs, "kiln: ") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errs)
		}
	}
}

func TestVersion(t *testing.T) {
	if code, out, _ := kiln("--version"); code != 0 || out != "kiln "+version+"\n" {
		t.Fatalf("exit %d, out %q", code, out)
	}
}

func TestCheckIsQuiet(t *testing.T) {
	if code, out, errs := kiln("testdata/library"); code != 0 || out != "" || errs != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
	if code, _, errs := kiln("testdata/missing"); code != 1 || !strings.Contains(errs, "error[proto::input]") {
		t.Fatalf("a path that does not exist: exit %d, stderr %q", code, errs)
	}
}

func TestEmitToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "api.ir")
	code, out, errs := kiln("--emit=ir="+path, "testdata/library")
	if code != 0 || out != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
	_, want, _ := kiln("--emit=ir", "testdata/library")
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Fatalf("the file differs from stdout: %v\n%s", err, got)
	}
}
