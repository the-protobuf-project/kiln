package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite abi/testdata/formats from kiln's output")

// formatsDir is where the Rust and Go types of kiln.ir.v1 and kiln.facts.v1 are
// tested: abi/testdata/formats holds what kiln writes for two APIs, and the
// tests of abi/go and abi/rust decode and encode it again.
const formatsDir = "../../abi/testdata/formats"

// TestFormatsGolden keeps abi/testdata/formats the output of this kiln: the
// library of testdata, and the protos of a new plugin, which have a file in
// each of proto2, proto3, edition 2023 and edition 2024. Run it with -update
// after a change to the graph or the facts.
func TestFormatsGolden(t *testing.T) {
	if os.Getenv("TEST_SRCDIR") != "" {
		t.Skip("reads abi/, a Bazel module of its own, which a test of this one does not see")
	}
	skel := t.TempDir()
	protos, err := filepath.Glob("../../abi/go/scaffold/skel/testdata/library/proto/*.proto.tmpl")
	if err != nil || len(protos) == 0 {
		t.Fatalf("no protos of the scaffold: %v", err)
	}
	for _, p := range protos {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(skel, strings.TrimSuffix(filepath.Base(p), ".tmpl")), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, src := range map[string]string{"library": "testdata/library", "editions": skel} {
		for _, kind := range []string{"ir-json", "facts"} {
			out := filepath.Join(t.TempDir(), "out.json")
			if code, _, errs := kiln("--emit="+kind+"="+out, src); code != 0 {
				t.Fatalf("%s of %s: exit %d, stderr:\n%s", kind, name, code, errs)
			}
			got, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join(formatsDir, name+"."+strings.TrimSuffix(kind, "-json")+".json")
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if want, err := os.ReadFile(golden); err != nil || !bytes.Equal(got, want) {
				t.Errorf("%s is not what kiln writes (run go test ./cmd/kiln -run TestFormatsGolden -update): %v", golden, err)
			}
		}
	}
}
