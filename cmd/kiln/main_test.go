package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// kiln runs the command and returns its exit code and both outputs.
func kiln(args ...string) (code int, stdout, stderr string) {
	var out, errs bytes.Buffer
	code = run(args, &out, &errs)
	return code, out.String(), errs.String()
}

func TestIRDumpText(t *testing.T) {
	code, out, errs := kiln("ir", "dump", "testdata/library")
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
	if _, all, _ := kiln("ir", "dump", "--deps", "testdata/library"); !strings.Contains(all, "file google/api/http.proto\n") {
		t.Error("--deps does not print imported files")
	}
	if t.Failed() {
		t.Log(out)
	}
}

func TestIRDumpJSON(t *testing.T) {
	code, out, errs := kiln("ir", "dump", "--format", "json", "testdata/library")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	var got struct {
		Messages []struct{ Name string }
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	names := map[string]bool{}
	for _, m := range got.Messages {
		names[m.Name] = true
	}
	if !names["acme.library.v1.Book"] || !names["google.api.HttpRule"] {
		t.Fatalf("json lacks the input's messages or its imports': %+v", got.Messages)
	}
}

func TestBrokenInput(t *testing.T) {
	code, out, errs := kiln("ir", "dump", "testdata/broken")
	if code != 1 || out != "" {
		t.Fatalf("exit %d, stdout %q", code, out)
	}
	if !strings.Contains(errs, "error[proto::syntax]") || !strings.Contains(errs, "broken.proto:4:17") {
		t.Fatalf("stderr:\n%s", errs)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"ir", "dump", "--format", "xml"},
		{"ir", "dump", "--level", "l2"},
		{"nonsense"},
	} {
		if code, _, errs := kiln(args...); code != 2 || !strings.HasPrefix(errs, "kiln: ") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errs)
		}
	}
}

func TestVersion(t *testing.T) {
	if code, out, _ := kiln("version"); code != 0 || out != "kiln "+version+"\n" {
		t.Fatalf("exit %d, out %q", code, out)
	}
}
