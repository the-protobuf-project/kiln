// Package lsp is a language server: it tells an editor what kiln knows about
// the protos that are open in it, while the user types.
//
// It speaks the Language Server Protocol, which is JSON-RPC over a pair of
// streams. The server compiles the whole workspace the way the command line
// does, with the text of the editor in place of what is on disk, and every
// answer comes from such a compile:
//
//   - one goroutine reads messages and never waits for anything else;
//   - one compiles, a moment after the last change. A change stops a compile
//     that has begun, and what a stopped compile found is never shown;
//   - each request has its own, and waits for the compile of the text the
//     editor had when it asked. When that text is gone, the answer is the
//     error ContentModified and never one about the old text;
//   - one writes, so that a slow editor holds up nobody.
package lsp

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// ErrAborted is returned by Serve when the client left without asking the
// server to shut down.
var ErrAborted = errors.New("the editor left without shutting the server down")

// Options says what the server compiles and how.
type Options struct {
	// Driver says what to compile, as for the command line. Relative paths
	// are below the folder the editor has open. Replace and Cache are set by
	// the server.
	Driver driver.Options
	// Deny names lint rules whose problems are errors.
	Deny []string
	// DenyWarnings makes every warning an error.
	DenyWarnings bool
	// Version is the version of kiln to tell the client.
	Version string
	// Delay is how long to wait after a change for the next one before
	// compiling. Zero means a tenth of a second. A request does not wait.
	Delay time.Duration
}

// Serve answers the client that writes to in and reads from out until it says
// exit, in ends, or ctx does. It returns nil when the client shut the server
// down properly.
func Serve(ctx context.Context, in io.Reader, out io.Writer, opts Options) error {
	if opts.Delay == 0 {
		opts.Delay = 100 * time.Millisecond
	}
	ctx, cancel := context.WithCancel(ctx)
	s := newServer(ctx, opts, newOutbox(out))
	s.wait.Go(s.compileAll)
	messages := make(chan incoming)
	go receive(ctx, in, messages)
	err := s.loop(messages)
	cancel()
	s.wait.Wait()
	s.out.close()
	return err
}

// loop handles messages in the order they come.
func (s *server) loop(messages <-chan incoming) error {
	for {
		select {
		case <-s.ctx.Done():
			return s.ctx.Err()
		case <-s.out.broken:
			return ErrAborted
		case m, ok := <-messages:
			if !ok {
				return ErrAborted
			}
			if done := s.handle(m); done && s.state == stopped {
				return nil
			} else if done {
				return ErrAborted
			}
		}
	}
}
