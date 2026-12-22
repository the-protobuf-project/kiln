// Package store keeps the lint results of a run on disk, so that the next run
// on the same files, with the same kiln and the same levels, reports them
// again and does not run the rules again.
//
// There is one entry for a whole run, because a rule may read across files.
// The entry is named by a Key, the hash of everything the result depends on,
// and holds that Key again, so an entry for another Key is never used. It is
// written to a temporary file and renamed into place, so a reader sees a
// whole entry or none, and ends in a hash of its bytes. A failure of the
// store, such as a directory that cannot be written or an entry that does not
// decode, is never an error: the caller runs the rules.
//
// It mirrors the cache of the plugin helpers, abi/go/plugin/cache.go.
package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// Limit is the most bytes a Store holds. A write removes the entries used
// longest ago until the rest fit.
const Limit = 256 << 20

// magic starts every entry, and names its layout.
const magic = "KILNLNT1"

// ext ends the name of every entry.
const ext = ".lint"

// Store is a directory of entries. A nil Store keeps nothing.
type Store struct{ dir string }

// Open returns the Store in dir, or nil when dir is empty. The directory is
// made when the first entry is written.
func Open(dir string) *Store {
	if dir == "" {
		return nil
	}
	return &Store{dir: dir}
}

// path returns the file of the entry for k.
func (s *Store) path(k Key) string {
	return filepath.Join(s.dir, hex.EncodeToString(k[:16])+ext)
}

// Get returns the diagnostics kept for k. The second result is false when
// there is no entry, or it is not whole; a broken entry is removed.
func (s *Store) Get(k Key) ([]diag.Diagnostic, bool) {
	if s == nil {
		return nil, false
	}
	path := s.path(k)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	n := len(magic) + len(k)
	sum := sha256.Sum256(data[:max(len(data)-sha256.Size, 0)])
	if len(data) < n+sha256.Size || string(data[:len(magic)]) != magic || !bytes.Equal(sum[:], data[len(data)-sha256.Size:]) {
		os.Remove(path)
		return nil, false
	}
	if !bytes.Equal(data[len(magic):n], k[:]) {
		return nil, false
	}
	ds, err := Decode(data[n : len(data)-sha256.Size])
	if err != nil {
		os.Remove(path)
		return nil, false
	}
	now := time.Now()
	os.Chtimes(path, now, now)
	return ds, true
}

// Put keeps ds as the entry for k, written whole or not at all, and keeps
// the Store under Limit. It fails quietly: a store only saves time.
func (s *Store) Put(k Key, ds []diag.Diagnostic) {
	if s == nil || os.MkdirAll(s.dir, 0o700) != nil {
		return
	}
	data := append([]byte(magic), k[:]...)
	data = append(data, Encode(ds)...)
	sum := sha256.Sum256(data)
	data = append(data, sum[:]...)
	f, err := os.CreateTemp(s.dir, "tmp-")
	if err != nil {
		return
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), s.path(k))
	}
	if err != nil {
		os.Remove(f.Name())
		return
	}
	trim(s.dir, Limit)
}

// isEntry reports whether name is that of an entry: 32 lower-case hex digits
// and ext, as path makes it.
func isEntry(name string) bool {
	hash, ok := strings.CutSuffix(name, ext)
	if _, err := hex.DecodeString(hash); !ok || err != nil || len(hash) != 32 || strings.ToLower(hash) != hash {
		return false
	}
	return true
}

// isTemp reports whether name is that of a temporary file of Put: "tmp-" and
// the digits that os.CreateTemp adds.
func isTemp(name string) bool {
	digits, ok := strings.CutPrefix(name, "tmp-")
	return ok && digits != "" && strings.Trim(digits, "0123456789") == ""
}

// trim removes the entries of dir used longest ago until the rest hold at
// most limit bytes, and temporary files that a run left half written an hour
// ago. It touches nothing else: dir may be shared, and a directory is skipped.
func trim(dir string, limit int64) {
	entries, _ := os.ReadDir(dir)
	var kept []fs.FileInfo
	var total int64
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		switch {
		case err != nil:
		case isEntry(e.Name()):
			kept = append(kept, info)
			total += info.Size()
		case isTemp(e.Name()) && time.Since(info.ModTime()) > time.Hour:
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	slices.SortFunc(kept, func(a, b fs.FileInfo) int { return a.ModTime().Compare(b.ModTime()) })
	for _, info := range kept {
		if total <= limit {
			return
		}
		os.Remove(filepath.Join(dir, info.Name()))
		total -= info.Size()
	}
}
