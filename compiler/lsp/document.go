package lsp

import (
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/config"
)

// document is an open document at one version. It does not change; an edit
// makes a new one.
type document struct {
	uri     string
	version *int32
	text    []byte
}

// edit stores what the client says about a document.
func (s *server) edit(method string, p documentParams) {
	path, ok := s.path(p.TextDocument.URI)
	if !ok || !strings.HasSuffix(path, ".proto") && path != s.configPath() {
		return
	}
	s.touch(func() bool {
		old := s.docs[path]
		doc := &document{uri: p.TextDocument.URI, version: p.TextDocument.Version}
		switch {
		case method == "textDocument/didClose":
			delete(s.docs, path)
			return old != nil
		case method == "textDocument/didOpen" && p.TextDocument.Text != nil:
			doc.text = []byte(*p.TextDocument.Text)
		case method == "textDocument/didChange" && old != nil && len(p.ContentChanges) > 0:
			doc.uri, doc.text = old.uri, old.text
			for _, c := range p.ContentChanges {
				if c.Range == nil {
					doc.text = []byte(c.Text)
					continue
				}
				l := newLines(doc.text, s.utf8)
				start, end := l.offset(c.Range.Start), l.offset(c.Range.End)
				doc.text = slices.Concat(doc.text[:start], []byte(c.Text), doc.text[max(start, end):])
			}
		default:
			return false
		}
		s.docs[path] = doc
		return true
	})
}

// folder is the directory the client has open.
type folder struct {
	given string // as the client names it
	real  string // without symbolic links, which is how the server names files
}

// open sets the folder from what the client says, or to the working directory.
func (s *server) open(p initializeParams) error {
	dir := p.RootPath
	if at, ok := fromURI(p.RootURI); ok {
		dir = at
	}
	if len(p.WorkspaceFolders) > 0 {
		if at, ok := fromURI(p.WorkspaceFolders[0].URI); ok {
			dir = at
		}
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	s.root = folder{given: dir, real: real(dir)}
	return nil
}

// abs returns path, which can be relative to the folder, as the server names
// files.
func (s *server) abs(path string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.root.real, path)
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return real(path)
	}
	return filepath.Join(real(filepath.Dir(path)), filepath.Base(path))
}

// configPath returns where the configuration is, or would be.
func (s *server) configPath() string {
	if path := s.opts.Driver.Config; path != "" {
		return s.abs(path)
	}
	return filepath.Join(s.root.real, config.Name)
}

// path returns the file that uri names. ok is false when it is not a file.
func (s *server) path(uri string) (path string, ok bool) {
	path, ok = fromURI(uri)
	if !ok {
		return "", false
	}
	// The name of the file itself stays, as it is what kiln sees.
	return filepath.Join(real(filepath.Dir(path)), filepath.Base(path)), true
}

// uri returns how the client names the file at path.
func (s *server) uri(path string, docs map[string]*document) string {
	if doc := docs[path]; doc != nil {
		return doc.uri
	}
	if rel, err := filepath.Rel(s.root.real, path); err == nil && filepath.IsLocal(rel) {
		path = filepath.Join(s.root.given, rel)
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // C:/ on Windows
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

// fromURI returns the path in a file URI.
func fromURI(uri string) (string, bool) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" || u.Path == "" {
		return "", false
	}
	path := u.Path
	if len(path) > 2 && path[0] == '/' && path[2] == ':' && os.PathSeparator == '\\' {
		path = path[1:]
	}
	return filepath.Clean(filepath.FromSlash(path)), true
}

// real returns path without symbolic links, as far as it is on disk.
func real(path string) string {
	if at, err := filepath.EvalSymlinks(path); err == nil {
		return at
	}
	dir, name := filepath.Split(filepath.Clean(path))
	if name == "" {
		return path
	}
	return filepath.Join(real(filepath.Clean(dir)), name)
}
