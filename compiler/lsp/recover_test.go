package lsp

import (
	"path/filepath"
	"strings"
	"testing"
)

// broken is a workspace where one file does not compile and another has a
// problem with a fix.
var broken = map[string]string{
	"acme/v1/good.proto": "syntax = \"proto3\";\npackage acme.v1;\nimport \"google/protobuf/empty.proto\";\n// A thing.\nmessage Thing {}\n",
	"acme/v1/bad.proto":  "syntax = \"proto3\";\npackage acme.v1;\n// B.\nmessage B { Nope x = 1; }\n",
}

// TestActionsWithErrors asks for the fixes of a file while another file of the
// workspace does not compile, so that there is no module.
func TestActionsWithErrors(t *testing.T) {
	dir := workspace(t, broken)
	c := start(t, Options{})
	c.initialize(dir, nil)
	path := filepath.Join(dir, "acme/v1/good.proto")
	c.open(path, broken["acme/v1/good.proto"], 1)
	if codes := codesOf(c.diagnostics(fileURI(path), 1)); len(codes) != 1 || codes[0] != "proto::unused-import" {
		t.Fatalf("%v", codes)
	}
	var got []Action
	whole := Range{End: Position{100, 0}}
	if err := c.call("textDocument/codeAction", map[string]any{"textDocument": map[string]any{"uri": fileURI(path)}, "range": whole, "context": map[string]any{}}, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Preferred || got[0].Title != "delete it" || len(got[0].Edit.Changes[fileURI(path)]) != 1 {
		t.Fatalf("%+v", got)
	}
	// Without a module there is nothing to hover over, and no answer is wrong.
	var none any = "x"
	if err := c.call("textDocument/hover", docAt(path, at(broken["acme/v1/good.proto"], "Thing", 1)), &none); err != nil || none != nil {
		t.Errorf("%v %v", none, err)
	}
	c.stop()
}

// TestInitializedWithoutParams checks that a client that leaves the params
// out, which JSON-RPC allows, still gets the problems of the workspace.
func TestInitializedWithoutParams(t *testing.T) {
	dir := workspace(t, broken)
	c := start(t, Options{})
	if err := c.call("initialize", map[string]any{"rootUri": fileURI(dir), "capabilities": map[string]any{}}, nil); err != nil {
		t.Fatal(err)
	}
	c.send(map[string]any{"method": "initialized"})
	bad := fileURI(filepath.Join(dir, "acme/v1/bad.proto"))
	c.wait(func(m message) bool {
		return m.Method == "textDocument/publishDiagnostics" && strings.Contains(string(m.Params), bad)
	})
	c.stop()
}

// TestRequestBeforeInitialized asks before the client said initialized: the
// answer comes from a first compile and does not wait for ever.
func TestRequestBeforeInitialized(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{})
	if err := c.call("initialize", map[string]any{"rootUri": fileURI(dir), "capabilities": map[string]any{}}, nil); err != nil {
		t.Fatal(err)
	}
	var symbols []Symbol
	if err := c.call("textDocument/documentSymbol", docAt(filepath.Join(dir, "acme/library/v1/book.proto"), Position{}), &symbols); err != nil || len(symbols) != 1 {
		t.Fatalf("%v %+v", err, symbols)
	}
	c.stop()
}

// TestBadParams checks that parameters that do not decode are named as such,
// not as a missing document.
func TestBadParams(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{})
	c.initialize(dir, nil)
	err := c.call("textDocument/hover", docAt(filepath.Join(dir, "acme/library/v1/book.proto"), Position{}), nil)
	if err != nil {
		t.Fatal(err)
	}
	params := map[string]any{"textDocument": map[string]any{"uri": fileURI(dir)}, "position": map[string]any{"line": -1, "character": 0}}
	if err := c.call("textDocument/hover", params, nil); err == nil || err.Code != invalidParams || strings.Contains(err.Message, "needs a textDocument") {
		t.Errorf("%v", err)
	}
	c.stop()
}
