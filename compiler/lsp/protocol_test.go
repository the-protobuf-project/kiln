package lsp

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGarbage(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{})
	if err := c.call("textDocument/hover", map[string]any{}, nil); err == nil || err.Code != notInitialized {
		t.Errorf("before initialize: %v", err)
	}
	for _, tc := range []struct {
		raw  string
		code int
	}{
		{frame("{nope"), parseError},
		{"Content-Length: x\r\n\r\n", parseError},
		{"hello there\r\n\r\n", parseError},
		{frame("[1,2]"), invalidRequest},
		{frame(`{"id":{},"method":"x"}`), invalidRequest},
		{frame(`{"method":7}`), invalidRequest},
		{frame("{}"), invalidRequest},
		{"Content-Length: 99999999999\r\n\r\n", invalidRequest},
	} {
		c.raw(tc.raw)
		m := c.wait(func(m message) bool { return m.Method == "" })
		if m.Error == nil || m.Error.Code != tc.code || string(m.ID) != "null" {
			t.Fatalf("%q: %+v", tc.raw, m)
		}
	}
	// What follows the large message is passed over as its body.
	c.raw(strings.Repeat("x", 100))
	c = start(t, Options{})
	c.raw("Content-Type: application/vscode-jsonrpc; charset=utf-8\r\ncontent-length: 2\r\n\r\n{}")
	c.wait(func(m message) bool { return m.Error != nil })
	c.initialize(dir, nil)
	for method, want := range map[string]int{
		"initialize": invalidRequest, "kiln/nope": methodNotFound, "textDocument/definition": invalidParams,
	} {
		if err := c.call(method, []int{1}, nil); err == nil || err.Code != want {
			t.Errorf("%s: %v, want %d", method, err, want)
		}
	}
	c.notify("textDocument/didOpen", "nonsense")
	c.notify("kiln/unknown", nil)
	c.send(map[string]any{"id": 77, "result": nil}) // an answer to nothing
	var symbols []Symbol
	if err := c.call("textDocument/documentSymbol", docAt(filepath.Join(dir, "acme/library/v1/book.proto"), Position{}), &symbols); err != nil || len(symbols) != 1 {
		t.Fatalf("after the garbage: %v %+v", err, symbols)
	}
	c.stop()
}

func TestPanic(t *testing.T) {
	answers["kiln/panic"] = func(*view, documentParams) any { panic("boom") }
	defer delete(answers, "kiln/panic")
	dir := workspace(t, library)
	c := start(t, Options{})
	c.initialize(dir, nil)
	book := docAt(filepath.Join(dir, "acme/library/v1/book.proto"), Position{})
	if err := c.call("kiln/panic", book, nil); err == nil || err.Code != internalError || !strings.Contains(err.Message, "boom") {
		t.Fatalf("%v", err)
	}
	var symbols []Symbol
	if err := c.call("textDocument/documentSymbol", book, &symbols); err != nil || len(symbols) != 1 {
		t.Fatalf("after a panic: %v %+v", err, symbols)
	}
	c.stop()
}

func TestEnd(t *testing.T) {
	dir := workspace(t, library)
	// The client leaves without shutting down.
	c := start(t, Options{})
	c.initialize(dir, nil)
	c.notify("exit", nil)
	if err := <-c.ended; !errors.Is(err, ErrAborted) {
		t.Errorf("exit without shutdown: %v", err)
	}
	c = start(t, Options{})
	c.initialize(dir, nil)
	c.w.Close()
	if err := <-c.ended; !errors.Is(err, ErrAborted) {
		t.Errorf("end of input: %v", err)
	}
	// After shutdown only exit is possible; a request in flight is cancelled.
	c = start(t, Options{Delay: time.Hour})
	c.initialize(dir, nil)
	c.answer(c.ask("shutdown", nil), nil)
	if err := c.call("textDocument/hover", docAt(filepath.Join(dir, "x.proto"), Position{}), nil); err == nil || err.Code != invalidRequest {
		t.Errorf("after shutdown: %v", err)
	}
	c.notify("exit", nil)
	if err := <-c.ended; err != nil {
		t.Errorf("%v", err)
	}
}

func TestCancel(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{Delay: time.Hour})
	c.initialize(dir, nil)
	path := filepath.Join(dir, "acme/library/v1/book.proto")
	text := strings.TrimLeft(library["acme/library/v1/book.proto"], "\n")
	c.open(path, text, 1)
	id := c.ask("textDocument/hover", docAt(path, at(text, "Book {", 0)))
	c.notify("$/cancelRequest", map[string]any{"id": id})
	if err := c.answer(id, nil); err != nil && err.Code != requestCancelled {
		t.Errorf("%v", err)
	}
	// A request answers at once, without the pause after a change.
	c.change(path, text+"\n", 2)
	var h Hover
	if err := c.call("textDocument/hover", docAt(path, at(text, "Book {", 0)), &h); err != nil || !strings.Contains(h.Contents.Value, "A book on a shelf.") {
		t.Errorf("%v %+v", err, h)
	}
	c.stop()
}

// frame returns body with the header that says its length.
func frame(body string) string { return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body) }
