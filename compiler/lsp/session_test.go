package lsp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// initialize opens the folder dir and says the client can do what extra says.
func (c *client) initialize(dir string, capabilities map[string]any) map[string]any {
	c.t.Helper()
	var result map[string]any
	if err := c.call("initialize", map[string]any{"rootUri": fileURI(dir), "capabilities": capabilities}, &result); err != nil {
		c.t.Fatal(err)
	}
	c.notify("initialized", map[string]any{})
	return result
}

// stop shuts the server down properly and checks that Serve returned nil.
func (c *client) stop() {
	c.t.Helper()
	if err := c.call("shutdown", nil, nil); err != nil {
		c.t.Fatal(err)
	}
	c.notify("exit", nil)
	select {
	case err := <-c.ended:
		if err != nil {
			c.t.Fatalf("Serve returned %v", err)
		}
	case <-time.After(10 * time.Second):
		c.t.Fatal("the server did not end")
	}
}

// open tells the server that the editor opened the file at path with text.
func (c *client) open(path, text string, version int) {
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
		"uri": fileURI(path), "languageId": "proto", "version": version, "text": text}})
}

// change tells the server the whole new text of the file at path.
func (c *client) change(path, text string, version int) {
	c.notify("textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": fileURI(path), "version": version},
		"contentChanges": []any{map[string]any{"text": text}}})
}

// fileURI returns the URI of a file.
func fileURI(path string) string { return "file://" + filepath.ToSlash(path) }

// workspace makes a directory, without symbolic links in its name, with the
// files given by their path in it.
func workspace(t *testing.T, files map[string]string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.TrimLeft(text, "\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// at returns the position of the first place of mark in text, plus extra
// characters, counted in UTF-16.
func at(text, mark string, extra int) Position {
	i := strings.Index(text, mark)
	if i < 0 {
		panic("no " + mark)
	}
	return newLines([]byte(text), false).position(i + extra)
}
