package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStdinInput checks that - reads a descriptor set from stdin, the same
// as the file, that it can be read once, and that its problems name <stdin>.
func TestStdinInput(t *testing.T) {
	dir := t.TempDir()
	set, ctx := filepath.Join(dir, "api.binpb"), filepath.Join(dir, "context.binpb")
	if code, _, errs := kiln("--emit=descriptors="+set, "testdata/library"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	if code, _, errs := kiln("--emit=plugin-context="+ctx, set); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	data, _ := os.ReadFile(set)
	want, _ := os.ReadFile(ctx)
	code, out, errs := kilnWith(data, "--emit=plugin-context", "-")
	if code != 0 || !bytes.Equal([]byte(out), want) {
		t.Errorf("exit %d, %d bytes and not the %d of the file; stderr:\n%s", code, len(out), len(want), errs)
	}
	if code, _, errs := kilnWith(data, "-", "-"); code != 2 || !strings.Contains(errs, "stdin can be read once") {
		t.Errorf("- -: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kilnWith([]byte("not a set"), "-"); code != 1 || !strings.Contains(errs, "error[descriptors::decode]") || !strings.Contains(errs, "<stdin>") {
		t.Errorf("garbage: exit %d, stderr %q", code, errs)
	}
}

// kilnWith runs the command with stdin as its input.
func kilnWith(stdin []byte, args ...string) (code int, stdout, stderr string) {
	var out, errs bytes.Buffer
	code = run(args, bytes.NewReader(stdin), &out, &errs)
	return code, out.String(), errs.String()
}
