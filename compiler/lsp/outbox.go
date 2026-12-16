package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"
)

// message is any message of JSON-RPC. One with a Method and an ID is a request,
// with only a Method a notification, and with only an ID a response.
type message struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *responseError  `json:"error,omitempty"`
}

// The codes of JSON-RPC and LSP that the server uses.
const (
	parseError       = -32700
	invalidRequest   = -32600
	methodNotFound   = -32601
	invalidParams    = -32602
	internalError    = -32603
	notInitialized   = -32002
	contentModified  = -32801
	requestCancelled = -32800
)

// responseError says why a request has no result.
type responseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error returns the message.
func (e *responseError) Error() string { return e.Message }

// outbox holds messages until the client reads them. Sending never waits.
type outbox struct {
	w      io.Writer
	mu     sync.Mutex
	queue  [][]byte
	ended  bool
	more   chan struct{} // has an element when there may be something to do
	broken chan struct{} // closed when the client cannot be written to
	done   chan struct{} // closed when the last message was written
}

// newOutbox returns an outbox that writes to w.
func newOutbox(w io.Writer) *outbox {
	b := &outbox{w: w, more: make(chan struct{}, 1), broken: make(chan struct{}), done: make(chan struct{})}
	go b.write()
	return b
}

// send queues m, which is always possible to encode.
func (b *outbox) send(m message) {
	m.Version = "2.0"
	body := encode(m)
	var frame bytes.Buffer
	fmt.Fprintf(&frame, "Content-Length: %d\r\n\r\n%s", len(body), body)
	b.mu.Lock()
	b.queue = append(b.queue, frame.Bytes())
	b.mu.Unlock()
	b.wake()
}

// wake tells the writer to look at the queue.
func (b *outbox) wake() {
	select {
	case b.more <- struct{}{}:
	default:
	}
}

// write writes what is queued until close.
func (b *outbox) write() {
	defer close(b.done)
	for range b.more {
		b.mu.Lock()
		queue, ended := b.queue, b.ended
		b.queue = nil
		b.mu.Unlock()
		for _, frame := range queue {
			if _, err := b.w.Write(frame); err != nil {
				close(b.broken)
				return
			}
		}
		if ended {
			return
		}
	}
}

// close waits until everything is written, but not long: the client may have
// stopped reading.
func (b *outbox) close() {
	b.mu.Lock()
	b.ended = true
	b.mu.Unlock()
	b.wake()
	select {
	case <-b.done:
	case <-time.After(time.Second):
	}
}

// encode returns v as JSON. Text is left as it is, not made safe for HTML.
func encode(v any) json.RawMessage {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(err) // the types of this package can all be encoded
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}
