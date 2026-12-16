package lint

import (
	"crypto/sha256"
	"strings"
	"sync"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Memo keeps what rules found in single files, so that the next Run with the
// same Memo checks only the files that changed. A file counts as the same when
// its text and the texts of all it imports, at any depth, are the same, because
// that is all its descriptor is made of. A nil Memo keeps nothing. Runs that
// share a Memo take turns.
type Memo struct {
	mu sync.Mutex // held for a whole Run
	// files names the files of the last Run. What a rule finds can depend on
	// which other files were asked for, so another set starts afresh.
	files string
	found map[[sha256.Size]byte]found
}

// found holds what each rule found in one file, by the code of the rule.
type found map[string][]diag.Diagnostic

// begin readies m for a Run over files and returns what is known about each.
// The caller calls end when the Run is over.
func (m *Memo) begin(files []protoreflect.FileDescriptor, set *source.Set) []found {
	var names strings.Builder
	keys := make([][sha256.Size]byte, len(files))
	made := map[string][sha256.Size]byte{}
	for i, fd := range files {
		names.WriteString(fd.Path() + "\x00")
		keys[i] = fileKey(fd, set, made)
	}
	m.mu.Lock()
	if m.files != names.String() {
		m.files, m.found = names.String(), nil
	}
	// Only the files of this Run are kept, so the Memo does not grow with
	// every edit.
	now := make(map[[sha256.Size]byte]found, len(files))
	out := make([]found, len(files))
	for i, k := range keys {
		if now[k] == nil {
			now[k] = m.found[k]
		}
		if now[k] == nil {
			now[k] = found{}
		}
		out[i] = now[k]
	}
	m.found = now
	return out
}

// end lets the next Run begin.
func (m *Memo) end() { m.mu.Unlock() }

// fileKey returns the hash of the path and text of fd and the keys of what it
// imports, in order. made holds the keys made so far. A file without text is
// one built into kiln, which only another kiln changes.
func fileKey(fd protoreflect.FileDescriptor, set *source.Set, made map[string][sha256.Size]byte) [sha256.Size]byte {
	if k, ok := made[fd.Path()]; ok {
		return k
	}
	h := sha256.New()
	h.Write([]byte(fd.Path() + "\x00"))
	if f := set.Get(fd.Path()); f != nil {
		h.Write([]byte{1})
		h.Write(f.Content)
	}
	imports := fd.Imports()
	for i := range imports.Len() {
		k := fileKey(imports.Get(i).FileDescriptor, set, made)
		h.Write(k[:])
	}
	var k [sha256.Size]byte
	h.Sum(k[:0])
	made[fd.Path()] = k
	return k
}

// Known returns what the rule called code found in file i of p.Files in an
// earlier Run, when that file and all it imports are the same.
func (p *Pass) Known(code string, i int) ([]diag.Diagnostic, bool) {
	if p.known == nil {
		return nil, false
	}
	ds, ok := p.known[i][code]
	return ds, ok
}

// Keep stores what the rule called code found in file i of p.Files, for a
// later Run. What is stored may depend only on that file and what it imports.
func (p *Pass) Keep(code string, i int, ds []diag.Diagnostic) {
	if p.known != nil {
		p.known[i][code] = ds
	}
}
