package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemoteInput(t *testing.T) {
	for _, in := range []string{"https://example.com/openapi.yaml", "https://example.com/graphql"} {
		code, out, errs := kiln(in)
		if code != 1 || out != "" || !strings.Contains(errs, "error[kiln::input::remote]: kiln does not fetch "+in) ||
			strings.Contains(errs, "proto::input") || !strings.Contains(errs, "save the document to a file") {
			t.Errorf("%s: exit %d, stdout %q, stderr:\n%s", in, code, out, errs)
		}
	}
}

func TestRemoteAgainst(t *testing.T) {
	code, _, errs := kiln("testdata/library", "--against=https://example.com/old.yaml")
	if code != 1 || !strings.Contains(errs, "kiln::input::remote") {
		t.Errorf("exit %d, stderr:\n%s", code, errs)
	}
}

func TestLocalFileLikeURL(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join("https:", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("https:/x/api.yaml", []byte(petstore), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := kiln("https://x/api.yaml"); strings.Contains(errs, "kiln::input::remote") {
		t.Errorf("exit %d, stderr:\n%s", code, errs)
	}
}
