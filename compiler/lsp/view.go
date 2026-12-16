package lsp

import (
	"bytes"
	"context"
	"maps"
	"os"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// view is what a request sees: one build, and the text that the client has of
// the document it asks about, which is the text of that file in the build.
type view struct {
	*converter
	m      *ir.Module // nil when the build has none
	file   ir.FileID
	name   string // the document, as the compiler names it
	text   []byte
	at     *lines
	latest *build               // the build of the newest texts
	docs   map[string]*document // the open documents when the request came
}

// view waits for the build of the newest texts and returns what a request
// about the document at path sees. That is the newest build, or the last one
// without errors when the document is the same there, or else the text and
// problems of the newest build alone. It returns nil when ctx ended first, or
// when there is nothing to see.
func (s *server) view(ctx context.Context, path string) *view {
	s.mu.Lock()
	for s.latest == nil || s.latest.change != s.change {
		s.hurry = true
		s.wake()
		ready := s.ready
		s.mu.Unlock()
		select {
		case <-ready:
		case <-ctx.Done():
			return nil
		}
		s.mu.Lock()
	}
	latest, good, docs := s.latest, s.good, maps.Clone(s.docs)
	s.mu.Unlock()
	for _, b := range []*build{latest, good} {
		if v := s.viewOf(b, path, docs); v != nil {
			v.latest = latest
			return v
		}
	}
	// A workspace with an error has no module, but its problems can still
	// have fixes.
	return s.textOf(latest, path, docs)
}

// textOf returns the view of the document at path in b without a module, so
// with only its text and problems. It returns nil when b does not have the
// text that the client has.
func (s *server) textOf(b *build, path string, docs map[string]*document) *view {
	if b.res == nil || b.res.Sources == nil {
		return nil
	}
	for _, name := range b.res.Sources.Paths() {
		f := b.res.Sources.Get(name)
		if f.Disk == path && current(f.Content, path, docs) {
			c := s.converter(b)
			return &view{converter: c, name: name, text: f.Content, at: c.of(f), latest: b, docs: docs}
		}
	}
	return nil
}

// viewOf returns the view of the document at path in b, or nil when b has no
// module or another text of the document.
func (s *server) viewOf(b *build, path string, docs map[string]*document) *view {
	if b == nil || b.res == nil || b.res.Module == nil {
		return nil
	}
	m := b.res.Module
	for _, name := range m.Sources.Paths() {
		f := m.Sources.Get(name)
		id, ok := m.FileByPath(name)
		if f.Disk != path || !ok || !current(f.Content, path, docs) {
			continue
		}
		c := s.converter(b)
		return &view{converter: c, m: m, file: ir.FileID(id.Index), name: name, text: f.Content, at: c.of(f), docs: docs}
	}
	return nil
}

// current reports whether text is what the client has of the file at path.
func current(text []byte, path string, docs map[string]*document) bool {
	if doc := docs[path]; doc != nil {
		return bytes.Equal(doc.text, text)
	}
	now, err := os.ReadFile(path)
	return err == nil && bytes.Equal(now, text)
}

// offset returns the byte offset of p in the document.
func (v *view) offset(p Position) int { return v.at.offset(p) }

// place returns where the node r is declared, when the client has that text.
// A resource on a message is that message.
func (v *view) place(r ir.Ref) (Location, bool) {
	if r.Kind == ir.KindResource && v.m.Has(r) && !v.m.Resources[r.Index].Message.IsZero() {
		r = v.m.Resources[r.Index].Message
	}
	n := v.m.Node(r)
	if n == nil {
		return Location{}, false
	}
	f := v.m.Sources.Get(v.m.Files[n.File].Name)
	if f == nil || f.Disk == "" || !current(f.Content, f.Disk, v.docs) {
		return Location{}, false // part of kiln, or changed since the build
	}
	span := n.NameSpan
	if !span.IsValid() {
		span = n.Span
	}
	if r.Kind == ir.KindFile || !span.IsValid() {
		return Location{URI: v.s.uri(f.Disk, v.docs)}, true
	}
	return v.location(span)
}
