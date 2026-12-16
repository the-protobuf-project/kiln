package lsp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// server is the state of one connection.
type server struct {
	ctx  context.Context
	opts Options
	out  *outbox
	wait sync.WaitGroup // what has to end before Serve returns

	// Only the loop uses these, and they are set before the first compile.
	state    state
	root     folder
	utf8     bool // characters are bytes
	versions bool // an edit can say which version of a document it is for
	watches  bool // the client can tell when a file changes on disk

	mu      sync.Mutex
	docs    map[string]*document // open documents by path
	asked   map[string]context.CancelFunc
	change  int       // counts the changes
	changed time.Time // when the last one was
	stop    context.CancelFunc
	hurry   bool          // a request waits, so compile at once
	work    chan struct{} // has an element after a change or a hurry
	latest  *build        // of the newest texts, or nil when there is none yet
	good    *build        // the last one without errors
	ready   chan struct{} // closed and replaced when latest is set
	shown   map[string]string
	told    string // the last problem shown as a message
	cache   *driver.Cache
}

// state says how far the connection is.
type state int

const (
	started state = iota
	initialized
	stopped
)

// newServer returns a server that sends to out.
func newServer(ctx context.Context, opts Options, out *outbox) *server {
	return &server{
		ctx: ctx, opts: opts, out: out, cache: driver.NewCache(),
		docs: map[string]*document{}, asked: map[string]context.CancelFunc{}, shown: map[string]string{},
		work: make(chan struct{}, 1), ready: make(chan struct{}),
	}
}

// handle acts on one message and reports whether it was the last one. It does
// not wait: whatever takes time is done elsewhere.
func (s *server) handle(m incoming) (done bool) {
	defer func() {
		if r := recover(); r != nil {
			s.fail(m.ID, internalError, "kiln failed on %s: %v", m.Method, r)
		}
	}()
	switch {
	case m.err != nil:
		s.out.send(message{ID: json.RawMessage("null"), Error: m.err})
	case m.Method == "":
		// A response. The server asks only for things it can do without.
	case m.Method == "exit":
		return true
	case len(m.ID) > 0:
		s.request(m.message)
	case s.state == initialized:
		s.notification(m.message)
	}
	return false
}

// request acts on a message that wants an answer.
func (s *server) request(m message) {
	switch {
	case m.Method == "initialize" && s.state == started:
		s.initialize(m)
	case s.state == started:
		s.fail(m.ID, notInitialized, "the first request has to be initialize")
	case s.state == stopped, m.Method == "initialize":
		s.fail(m.ID, invalidRequest, "%s is not possible now", m.Method)
	case m.Method == "shutdown":
		s.state = stopped
		s.mu.Lock()
		for _, cancel := range s.asked {
			cancel()
		}
		s.mu.Unlock()
		s.reply(m.ID, nil)
	case answers[m.Method] != nil:
		s.ask(m, answers[m.Method])
	default:
		s.fail(m.ID, methodNotFound, "kiln does not know %s", m.Method)
	}
}

// notification acts on a message that wants no answer. One that is unknown or
// makes no sense is passed over.
func (s *server) notification(m message) {
	var p documentParams
	// Params may be left out, as for initialized by some clients.
	if len(m.Params) > 0 && json.Unmarshal(m.Params, &p) != nil && m.Method != "$/cancelRequest" {
		return
	}
	switch m.Method {
	case "initialized":
		s.watch()
		s.touch(nil)
	case "textDocument/didOpen", "textDocument/didChange", "textDocument/didClose":
		s.edit(m.Method, p)
	case "textDocument/didSave", "workspace/didChangeWatchedFiles":
		s.touch(nil) // something else on disk can be new
	case "$/cancelRequest":
		var which struct {
			ID json.RawMessage `json:"id"`
		}
		if json.Unmarshal(m.Params, &which) != nil {
			return
		}
		s.mu.Lock()
		if cancel := s.asked[string(which.ID)]; cancel != nil {
			cancel()
		}
		s.mu.Unlock()
	}
}

// reply sends the result of a request.
func (s *server) reply(id json.RawMessage, result any) {
	s.out.send(message{ID: id, Result: encode(result)})
}

// fail sends the error of a request. Without an id there is nobody to tell.
func (s *server) fail(id json.RawMessage, code int, format string, args ...any) {
	if len(id) > 0 {
		s.out.send(message{ID: id, Error: &responseError{Code: code, Message: fmt.Sprintf(format, args...)}})
	}
}

// notify sends a notification.
func (s *server) notify(method string, params any) {
	s.out.send(message{Method: method, Params: encode(params)})
}
