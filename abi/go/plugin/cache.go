// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

// CacheEnv is the environment variable that says where Contexts that kiln
// made under protoc or buf are kept, so that a run on the same files, with
// the same kiln and kiln.yaml, does not run kiln again. "off" turns the
// cache off. When it is empty, the cache is kiln/plugin-context in the
// user's cache directory, such as ~/.cache or ~/Library/Caches.
const CacheEnv = "KILN_PLUGIN_CACHE"

// CacheLimit is the most bytes the cache holds. A run that writes to it
// removes the entries used longest ago until it holds no more.
const CacheLimit = 256 << 20

// cacheMagic starts every entry, and names its layout.
const cacheMagic = "KILNCTX1"

// cache is the entry for one key. A nil cache keeps nothing.
type cache struct {
	dir, path string
	key       []byte
}

// openCache returns the entry for the descriptor set set as kiln at path,
// with the kiln.yaml of the working directory, makes it; or nil when the
// cache is off or the key cannot be known.
func openCache(path string, set []byte) *cache {
	dir := cacheDir()
	if dir == "" {
		return nil
	}
	key, ok := cacheKey(path, set)
	if !ok {
		return nil
	}
	h := fnv.New64a()
	h.Write(key)
	return &cache{dir: dir, path: filepath.Join(dir, fmt.Sprintf("%016x.ctx", h.Sum64())), key: key}
}

// cacheDir returns the directory of the cache, or "" when it is off.
func cacheDir() string {
	switch dir := os.Getenv(CacheEnv); dir {
	case "off":
		return ""
	case "":
		base, err := os.UserCacheDir()
		if err != nil {
			return ""
		}
		return filepath.Join(base, "kiln", "plugin-context")
	default:
		return dir
	}
}

// cacheKey returns everything that the Context depends on: which kiln it is
// (its path, size and time of change, which a new version changes),
// kiln.yaml in the working directory, and the set.
func cacheKey(path string, set []byte) ([]byte, bool) {
	// KILN may name a program on PATH; the key has where it is, as in Rust
	// and C.
	path, err := exec.LookPath(path)
	if err != nil {
		return nil, false
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, false
	}
	config, err := os.ReadFile("kiln.yaml")
	size := len(config)
	if os.IsNotExist(err) {
		size = -1
	} else if err != nil {
		return nil, false
	}
	var key bytes.Buffer
	fmt.Fprintf(&key, "kiln-plugin-context 1\nkiln %s\nsize %d\nmtime %d\nkiln.yaml %d\n", path, info.Size(), info.ModTime().UnixNano(), size)
	key.Write(config)
	fmt.Fprintf(&key, "\nset %d\n", len(set))
	key.Write(set)
	return key.Bytes(), true
}

// get returns the encoded Context of the entry, or nil when there is none.
// An entry that is not whole, or not for this key, is not used.
func (c *cache) get() []byte {
	if c == nil {
		return nil
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil
	}
	key, value, ok := decodeEntry(data)
	if !ok {
		c.drop()
		return nil
	}
	if !bytes.Equal(key, c.key) {
		return nil
	}
	now := time.Now()
	os.Chtimes(c.path, now, now)
	return value
}

// put keeps value as the entry, written whole or not at all, and keeps the
// cache under CacheLimit. It fails quietly: a cache only saves time.
func (c *cache) put(value []byte) {
	if c == nil || os.MkdirAll(c.dir, 0o700) != nil {
		return
	}
	f, err := os.CreateTemp(c.dir, "tmp-")
	if err != nil {
		return
	}
	_, err = f.Write(encodeEntry(c.key, value))
	if err = errorsJoin(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), c.path)
	}
	if err != nil {
		os.Remove(f.Name())
		return
	}
	trim(c.dir, CacheLimit)
}

// drop removes the entry.
func (c *cache) drop() {
	if c != nil {
		os.Remove(c.path)
	}
}

// errorsJoin returns the first error that is not nil.
func errorsJoin(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

// trim removes the entries of dir used longest ago until the rest hold at
// most limit bytes, and files that a run left half written an hour ago.
func trim(dir string, limit int64) {
	entries, _ := os.ReadDir(dir)
	var kept []fs.FileInfo
	var total int64
	for _, e := range entries {
		info, err := e.Info()
		switch {
		case err != nil:
		case filepath.Ext(e.Name()) == ".ctx":
			kept = append(kept, info)
			total += info.Size()
		case time.Since(info.ModTime()) > time.Hour:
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
