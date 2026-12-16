package lsp

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// show sends the problems of each file that has any, and an empty list for a
// file that had some before. It sends nothing that the client has already. A
// document that is open always gets a list, so that the client knows which
// version was checked. err is a failure of kiln itself. The caller holds mu.
func (s *server) show(b *build, err error) {
	told := ""
	if err != nil {
		told = err.Error()
	}
	if b.res != nil {
		lists := map[string]*publishParams{}
		list := func(path string) *publishParams {
			uri := s.uri(path, b.docs)
			if lists[uri] == nil {
				lists[uri] = &publishParams{URI: uri, Diagnostics: []Diagnostic{}}
			}
			return lists[uri]
		}
		for path, doc := range b.docs {
			list(path).Version = doc.version
		}
		c := s.converter(b)
		for _, d := range b.found {
			path, ok := c.disk(d.Span.File)
			if !ok {
				told += d.Error() + "\n" // it is about no file that there is
				continue
			}
			p := list(path)
			p.Diagnostics = append(p.Diagnostics, c.diagnostic(d))
		}
		// In a fixed order, so that the same texts give the same messages.
		for _, uri := range slices.Sorted(maps.Keys(s.shown)) {
			if lists[uri] == nil {
				s.notify("textDocument/publishDiagnostics", publishParams{URI: uri, Diagnostics: []Diagnostic{}})
				delete(s.shown, uri)
			}
		}
		for _, uri := range slices.Sorted(maps.Keys(lists)) {
			p := lists[uri]
			if now := string(encode(p)); s.shown[uri] != now {
				s.notify("textDocument/publishDiagnostics", p)
				s.shown[uri] = now
			}
		}
	}
	if told = strings.TrimSpace(told); told != "" && told != s.told {
		s.notify("window/showMessage", map[string]any{"type": 1, "message": told})
	}
	s.told = told
}

// converter turns what one build found into the types of the protocol.
type converter struct {
	s     *server
	b     *build
	lines map[string]*lines
}

// converter returns the converter for b.
func (s *server) converter(b *build) *converter {
	return &converter{s: s, b: b, lines: map[string]*lines{}}
}

// file returns the text of a file by the name the compiler has for it, or nil.
func (c *converter) file(name string) *source.File { return c.b.res.Sources.Get(name) }

// disk returns where that file is. ok is false when it is nowhere.
func (c *converter) disk(name string) (path string, ok bool) {
	if f := c.file(name); f != nil {
		return f.Disk, f.Disk != ""
	}
	if path = filepath.FromSlash(name); !filepath.IsAbs(path) {
		return "", false
	}
	info, err := os.Stat(path)
	return path, err == nil && !info.IsDir()
}

// of returns the lines of a file whose text is known.
func (c *converter) of(f *source.File) *lines {
	if c.lines[f.Path] == nil {
		c.lines[f.Path] = newLines(f.Content, c.s.utf8)
	}
	return c.lines[f.Path]
}

// location converts a span. ok is false when the client cannot open its file.
func (c *converter) location(s source.Span) (l Location, ok bool) {
	path, ok := c.disk(s.File)
	if !ok {
		return Location{}, false
	}
	l.URI = c.s.uri(path, c.b.docs)
	if f := c.file(s.File); f != nil {
		l.Range = c.of(f).span(s)
	}
	return l, true
}

// diagnostic converts d. What the protocol has no member for goes into the
// message.
func (c *converter) diagnostic(d diag.Diagnostic) Diagnostic {
	at, _ := c.location(d.Span)
	out := Diagnostic{Range: at.Range, Severity: 3, Code: d.Code, Source: "kiln", Message: d.Message}
	switch d.Severity {
	case diag.Error:
		out.Severity = 1
	case diag.Warning:
		out.Severity = 2
	}
	if d.URL != "" {
		out.Description = &struct {
			Href string `json:"href"`
		}{d.URL}
	}
	for _, note := range d.Notes {
		out.Message += "\nnote: " + note
	}
	if d.Help != "" {
		out.Message += "\nhelp: " + d.Help
	}
	for _, l := range d.Labels {
		if at, ok := c.location(l.Span); ok {
			out.Related = append(out.Related, Related{at, l.Message})
		}
	}
	return out
}
