package lsp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// build is one compile of the workspace.
type build struct {
	change int                  // what the server had counted to
	docs   map[string]*document // the open documents that were compiled
	res    *driver.Result
	found  []diag.Diagnostic
	// facts is held by who asks for facts: a table serves one at a time.
	facts sync.Mutex
}

// touch notes a change of the texts and stops a compile of older ones. what
// makes the change and reports whether there was one; nil stands for a change
// of something on disk.
func (s *server) touch(what func() bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if what != nil && !what() {
		return
	}
	s.change++
	s.changed = time.Now()
	if s.stop != nil {
		s.stop()
	}
	s.wake()
}

// wake tells compileAll to look again.
func (s *server) wake() {
	select {
	case s.work <- struct{}{}:
	default:
	}
}

// compileAll compiles after each change until the server ends. Only one
// compile runs at a time.
func (s *server) compileAll() {
	var pause <-chan time.Time
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.work:
		case <-pause:
		}
		pause = nil
		s.mu.Lock()
		// Without a build yet, a request waits for the first one.
		behind := s.latest == nil || s.latest.change != s.change
		left := s.opts.Delay - time.Since(s.changed)
		hurry := s.hurry
		s.mu.Unlock()
		switch {
		case !behind:
		case left > 0 && !hurry:
			pause = time.After(left)
		default:
			s.compile()
			s.wake() // there may have been a change in the meantime
		}
	}
}

// compile compiles the texts as they are now and shows what it found, unless
// they changed before it was done.
func (s *server) compile() {
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	s.mu.Lock()
	b := &build{change: s.change, docs: map[string]*document{}}
	for path, doc := range s.docs {
		b.docs[path] = doc
	}
	s.stop, s.hurry = cancel, false
	s.mu.Unlock()

	err := s.run(ctx, b)
	if ctx.Err() != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if b.change != s.change {
		return
	}
	s.latest = b
	if b.res != nil && b.res.Module != nil {
		s.good = b
	}
	close(s.ready)
	s.ready = make(chan struct{})
	s.show(b, err)
}

// run fills in what a compile gives. The error is for a failure of kiln
// itself.
func (s *server) run(ctx context.Context, b *build) (err error) {
	defer func() {
		if r := recover(); r != nil {
			s.cache = driver.NewCache() // it may be half written
			b.res, b.found = nil, nil
			err = fmt.Errorf("kiln failed: %v", r)
		}
	}()
	opts := s.opts.Driver
	opts.Cache = s.cache
	opts.Replace = map[string][]byte{}
	for path, doc := range b.docs {
		opts.Replace[path] = doc.text
	}
	opts.Inputs, opts.ImportPaths = s.all(opts.Inputs), s.all(opts.ImportPaths)
	if len(opts.Inputs) == 0 {
		opts.Inputs = []string{s.root.real}
	}
	// The configuration is that of the folder, not of where kiln runs.
	opts.Config = s.configPath()
	if _, err := os.Stat(opts.Config); err != nil && b.docs[opts.Config] == nil && s.opts.Driver.Config == "" {
		opts.Replace[opts.Config] = nil // there is none, which is fine
	}
	var found diag.Collector
	sink := diag.SinkFunc(func(d diag.Diagnostic) {
		if s.opts.DenyWarnings && d.Severity == diag.Warning {
			d.Severity = diag.Error
		}
		found.Report(d)
	})
	b.res, err = driver.Load(ctx, opts, sink)
	if err == nil && ctx.Err() == nil {
		err = driver.Lint(b.res, s.opts.Deny, sink)
	}
	b.found = found.All()
	if errors.Is(err, driver.ErrFailed) {
		return nil // what was found says why
	}
	return err
}

// all returns paths as the server names files.
func (s *server) all(paths []string) []string {
	var out []string
	for _, p := range paths {
		out = append(out, s.abs(p))
	}
	return out
}
