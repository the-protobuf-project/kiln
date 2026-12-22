package store

import (
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"os"
)

// formatVersion starts every key, so a change to the layout of an entry or
// of what a key holds makes every older entry miss.
const formatVersion = "kiln-lint-store 1"

// Key names one lint result: it is the hash of everything the result
// depends on.
type Key [sha256.Size]byte

// Builder collects what a Key is made of. Each value is written with its
// length, so two lists of values never give the same bytes.
type Builder struct{ h hash.Hash }

// NewBuilder returns a Builder that holds the format version.
func NewBuilder() *Builder {
	b := &Builder{h: sha256.New()}
	b.String(formatVersion)
	return b
}

// Int adds n.
func (b *Builder) Int(n int) {
	b.h.Write(binary.AppendVarint(nil, int64(n)))
}

// String adds s.
func (b *Builder) String(s string) {
	b.Int(len(s))
	b.h.Write([]byte(s))
}

// Bytes adds p.
func (b *Builder) Bytes(p []byte) {
	b.Int(len(p))
	b.h.Write(p)
}

// Executable adds which kiln is running: the path, the size and the time of
// change of the program, which a new build changes. It returns false when
// the program cannot be found, and then there is no key.
func (b *Builder) Executable() bool {
	path, err := os.Executable()
	if err != nil {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	b.String(path)
	b.Int(int(info.Size()))
	b.Int(int(info.ModTime().UnixNano()))
	return true
}

// Key returns the key of everything added so far.
func (b *Builder) Key() Key {
	var k Key
	b.h.Sum(k[:0])
	return k
}
