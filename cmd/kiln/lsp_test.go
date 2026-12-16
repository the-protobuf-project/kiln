package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLSP(t *testing.T) {
	var in strings.Builder
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"capabilities":{}}}`,
		`{"jsonrpc":"2.0","method":"initialized","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"shutdown"}`,
		`{"jsonrpc":"2.0","method":"exit"}`,
	} {
		fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(body), body)
	}
	t.Chdir(t.TempDir())
	var out, errs bytes.Buffer
	code := run([]string{"lsp", "-I", ".", "-D", "warnings", "--edition", "2026"}, strings.NewReader(in.String()), &out, &errs)
	if code != 0 || !strings.Contains(out.String(), `"serverInfo":{"name":"kiln"`) || !strings.Contains(out.String(), `"id":2,"result":null`) {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errs.String())
	}
	// Without shutdown, the editor went away; the protocol asks for exit 1.
	code = run([]string{"lsp"}, strings.NewReader(""), &out, &errs)
	if code != 1 || !strings.Contains(errs.String(), "without shutting the server down") {
		t.Errorf("exit %d, stderr %q", code, errs.String())
	}
	if code, _, errs := kiln("lsp", "extra"); code != 2 || !strings.Contains(errs, "unknown command") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestDirectoryCalledLSP(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("lsp", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("lsp", "x.proto"), []byte("syntax = \"proto3\";\nmessage X {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := kiln("./lsp"); code != 1 || !strings.Contains(errs, "error[proto::syntax]") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}
