package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// factsOutput is what a reader of --emit=facts declares.
type factsOutput struct {
	Version string
	Nodes   []struct {
		Kind, Name, File string
		Facts            map[string]struct {
			Value        any
			Source, Rule string
		}
	}
}

func TestEmitFacts(t *testing.T) {
	read := func(args ...string) factsOutput {
		t.Helper()
		code, out, errs := kiln(append(args, "--emit=facts", "testdata/library")...)
		var f factsOutput
		if err := json.Unmarshal([]byte(out), &f); code != 0 || err != nil {
			t.Fatalf("exit %d, %v, stderr:\n%s", code, err, errs)
		}
		return f
	}
	f := read()
	found := false
	for _, n := range f.Nodes {
		if n.File != "acme/library/v1/library.proto" {
			t.Errorf("%s of %s is not from the input", n.Name, n.File)
		}
		if n.Kind == "method" && n.Name == "acme.library.v1.LibraryService.GetBook" {
			found = n.Facts["aip.read_only"].Value == true && n.Facts["aip.method_class"].Value == "get"
		}
	}
	if f.Version != "kiln.facts.v1" || !found {
		t.Errorf("version %q, GetBook has its facts: %v", f.Version, found)
	}
	if all := read("--deps"); len(all.Nodes) <= len(f.Nodes) {
		t.Errorf("--deps gives %d nodes, %d without", len(all.Nodes), len(f.Nodes))
	}
}

// TestFactsDocumented checks that docs/facts.md describes every key.
func TestFactsDocumented(t *testing.T) {
	doc, err := os.ReadFile("../../docs/facts.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range driver.FactKeys() {
		if !strings.Contains(string(doc), "| `"+key+"` |") {
			t.Errorf("docs/facts.md does not describe %s", key)
		}
	}
}
