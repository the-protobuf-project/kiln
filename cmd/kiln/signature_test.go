package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEmptySignature checks that method_signature = "", a signature with no
// fields, is [] in the graph as JSON. It was null, which the kiln-abi crate
// cannot decode, so a Rust plugin failed on the file.
func TestEmptySignature(t *testing.T) {
	dir := t.TempDir()
	proto := `syntax = "proto3";
package acme.v1;
import "google/api/client.proto";
service S {
  rpc GetX(X) returns (X) {
    option (google.api.method_signature) = "";
    option (google.api.method_signature) = "name";
  }
}
message X {
  string name = 1;
}
`
	if err := os.WriteFile(filepath.Join(dir, "a.proto"), []byte(proto), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "ir.json")
	if code, _, errs := kiln("--emit=ir-json="+out, dir); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errs)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	_, sigs, _ := strings.Cut(string(data), `"signatures": `)
	sigs, _, _ = strings.Cut(sigs, "]\n            }")
	if flat := strings.Join(strings.Fields(sigs), ""); flat != `[[],["name"]` {
		t.Errorf("signatures are %s; want [[],[\"name\"]]", flat)
	}
}
