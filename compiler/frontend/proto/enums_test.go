package proto

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// compileDir writes files into a new directory and compiles inputs, with
// the directory as the import path.
func compileDir(t *testing.T, files map[string]string, inputs ...string) (*Result, []diag.Diagnostic, error) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for i, in := range inputs {
		if _, err := os.Stat(filepath.Join(dir, in)); err == nil {
			inputs[i] = filepath.Join(dir, in)
		}
	}
	var c diag.Collector
	res, err := Compile(context.Background(), Options{Inputs: inputs, ImportPaths: []string{dir}}, &c)
	return res, c.All(), err
}

// TestClosedEnumInProto3 checks that a proto3 message cannot have a field of
// a closed enum, in protoc's words, and that a proto2 message can.
func TestClosedEnumInProto3(t *testing.T) {
	files := map[string]string{
		"oe.proto":  `syntax = "proto2"; package p; enum Closed { CLOSED_A = 1; } message Two { optional Closed c = 1; }`,
		"oe3.proto": "syntax = \"proto3\"; package p; import \"oe.proto\";\nmessage Holder3 { message In { optional Closed c = 1; } }",
	}
	_, got, err := compileDir(t, files, "oe3.proto", "oe.proto")
	if err != ErrFailed || len(got) != 1 || got[0].Code != CodeLink || got[0].Span.File != "oe3.proto" || got[0].Span.Start.Line != 2 ||
		!strings.Contains(got[0].Message, `Enum type "p.Closed" is not an open enum, but is used in "p.Holder3.In" which is a proto3 message type.`) {
		t.Errorf("err %v, diagnostics %v", err, got)
	}
}

// TestBuiltinInput checks that a built-in file not on disk can be an input,
// by its import path, and that another missing file still cannot.
func TestBuiltinInput(t *testing.T) {
	res, got, err := compileDir(t, map[string]string{"a.proto": "syntax = \"proto3\";"}, "google/protobuf/timestamp.proto", "a.proto")
	if err != nil || len(got) != 0 || len(res.Files) != 2 || res.Files[1].Path() != "google/protobuf/timestamp.proto" {
		t.Fatalf("err %v, diagnostics %v, files %v", err, got, res.Files)
	}
	if _, got, err := compileDir(t, nil, "google/protobuf/nope.proto"); err != ErrFailed || len(got) != 1 || got[0].Code != CodeInput {
		t.Errorf("err %v, diagnostics %v", err, got)
	}
}
