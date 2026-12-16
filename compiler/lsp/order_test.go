package lsp

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

// TestPublishOrder checks that the problems of many files come in the order
// of their URIs, so that the same texts give the same messages.
func TestPublishOrder(t *testing.T) {
	files := map[string]string{}
	for i := range 12 {
		files[fmt.Sprintf("acme/v1/f%02d.proto", i)] = fmt.Sprintf("syntax = \"proto3\";\npackage acme.v1;\nmessage M%d { Nope n = 1; }\n", i)
	}
	dir := workspace(t, files)
	c := start(t, Options{})
	c.initialize(dir, nil)
	var uris []string
	for range files {
		m := c.wait(func(m message) bool { return m.Method == "textDocument/publishDiagnostics" })
		var p publishParams
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		uris = append(uris, p.URI)
	}
	if !slices.IsSorted(uris) {
		t.Errorf("not in order: %v", uris)
	}
	c.stop()
}
