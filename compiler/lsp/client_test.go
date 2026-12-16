package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"testing"
	"time"
)

// client talks to a server through the real protocol, over in-memory pipes.
type client struct {
	t     *testing.T
	w     *io.PipeWriter
	got   chan message
	seen  []message          // notifications and requests from the server, in order
	early map[string]message // responses that came while waiting for another
	next  int
	ended chan error
}

// start runs a server and returns a client of it. The server ends with the
// test.
func start(t *testing.T, opts Options) *client {
	t.Helper()
	serverIn, clientOut := io.Pipe()
	clientIn, serverOut := io.Pipe()
	c := &client{t: t, w: clientOut, got: make(chan message, 100), ended: make(chan error, 1), early: map[string]message{}}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		c.ended <- Serve(ctx, serverIn, serverOut, opts)
		serverOut.Close()
	}()
	go func() {
		defer close(c.got)
		r := &frames{r: bufio.NewReader(clientIn)}
		for {
			body, err := r.next()
			if err != nil {
				return
			}
			var m message
			if err := json.Unmarshal(body, &m); err != nil {
				panic(fmt.Sprintf("the server wrote %q: %v", body, err))
			}
			c.got <- m
		}
	}()
	t.Cleanup(func() {
		cancel()
		clientOut.Close()
		clientIn.Close()
	})
	return c
}

// raw writes bytes as they are.
func (c *client) raw(text string) {
	c.t.Helper()
	if _, err := io.WriteString(c.w, text); err != nil {
		c.t.Fatal(err)
	}
}

// send writes one message.
func (c *client) send(m map[string]any) {
	c.t.Helper()
	m["jsonrpc"] = "2.0"
	body, err := json.Marshal(m)
	if err != nil {
		c.t.Fatal(err)
	}
	c.raw(fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body))
}

// notify sends a notification.
func (c *client) notify(method string, params any) {
	c.t.Helper()
	c.send(map[string]any{"method": method, "params": params})
}

// ask sends a request and does not wait. It returns the id.
func (c *client) ask(method string, params any) int {
	c.t.Helper()
	c.next++
	c.send(map[string]any{"id": c.next, "method": method, "params": params})
	return c.next
}

// call sends a request and waits for its answer, which it decodes into
// result when there is no error.
func (c *client) call(method string, params, result any) *responseError {
	c.t.Helper()
	return c.answer(c.ask(method, params), result)
}

// answer waits for the response with id.
func (c *client) answer(id int, result any) *responseError {
	c.t.Helper()
	m, ok := c.early[fmt.Sprint(id)]
	if !ok {
		m = c.wait(func(m message) bool { return m.Method == "" && string(m.ID) == fmt.Sprint(id) })
	}
	if m.Error != nil {
		return m.Error
	}
	if result != nil {
		if err := json.Unmarshal(m.Result, result); err != nil {
			c.t.Fatalf("%s: %v", m.Result, err)
		}
	}
	return nil
}

// wait returns the next message that want says yes to. What it passes over is
// kept in seen, or in early when it is a response.
func (c *client) wait(want func(message) bool) message {
	c.t.Helper()
	timeout := time.After(20 * time.Second)
	for {
		select {
		case m, ok := <-c.got:
			if !ok {
				c.t.Fatal("the server closed its output")
			}
			if want(m) {
				return m
			}
			if m.Method != "" {
				c.seen = append(c.seen, m)
			} else {
				c.early[string(m.ID)] = m
			}
		case <-timeout:
			c.t.Fatal("no answer in time")
		}
	}
}

// diagnostics waits for the problems of the document at uri, as of version.
func (c *client) diagnostics(uri string, version int32) publishParams {
	c.t.Helper()
	var p publishParams
	want := func(m message) bool {
		if m.Method != "textDocument/publishDiagnostics" {
			return false
		}
		p = publishParams{}
		json.Unmarshal(m.Params, &p)
		return p.URI == uri && p.Version != nil && *p.Version == version
	}
	for _, m := range c.seen {
		if want(m) {
			return p
		}
	}
	c.wait(want)
	return p
}
