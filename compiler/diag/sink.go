package diag

import (
	"sort"
	"sync"
)

// Sink receives diagnostics. Implementations must be safe for concurrent use.
type Sink interface {
	Report(d Diagnostic)
}

// SinkFunc adapts a function to a Sink.
type SinkFunc func(Diagnostic)

// Report calls f(d).
func (f SinkFunc) Report(d Diagnostic) { f(d) }

// Discard is a Sink that drops everything.
var Discard Sink = SinkFunc(func(Diagnostic) {})

// Collector is a Sink that keeps every diagnostic in memory.
// The zero value is ready to use.
type Collector struct {
	mu   sync.Mutex
	list []Diagnostic
}

// Report stores d.
func (c *Collector) Report(d Diagnostic) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.list = append(c.list, d)
}

// All returns the diagnostics sorted by file, position and code, so output
// is deterministic whatever order passes ran in.
func (c *Collector) All() []Diagnostic {
	c.mu.Lock()
	out := append([]Diagnostic(nil), c.list...)
	c.mu.Unlock()
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Span.File != b.Span.File {
			return a.Span.File < b.Span.File
		}
		if a.Span.Start != b.Span.Start {
			return a.Span.Start.Before(b.Span.Start)
		}
		return a.Code < b.Code
	})
	return out
}

// Count returns how many diagnostics have severity s.
func (c *Collector) Count(s Severity) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, d := range c.list {
		if d.Severity == s {
			n++
		}
	}
	return n
}

// HasErrors reports whether any diagnostic is an Error.
func (c *Collector) HasErrors() bool { return c.Count(Error) > 0 }
