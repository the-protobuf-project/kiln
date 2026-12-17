// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	dir := fake(t)
	cache := t.TempDir()
	t.Setenv(CacheEnv, cache)
	t.Chdir(t.TempDir())
	want := "fallback 2024 EDITION_2024 1 M"
	again := func(why string, kilnRuns int) {
		t.Helper()
		resp := serve(t, Options{}, request(t, nil), summary)
		if resp.Error != nil || len(resp.File) != 1 || resp.File[0].GetContent() != want {
			t.Fatalf("%s: error %q, files %v", why, resp.GetError(), resp.File)
		}
		if got := len(runs(t, dir)); got != kilnRuns {
			t.Errorf("%s: kiln ran %d times in all, want %d", why, got, kilnRuns)
		}
	}
	again("first run", 1)
	again("same files", 1)
	os.WriteFile("kiln.yaml", []byte("edition: 2026\n"), 0o644)
	again("a kiln.yaml", 2)
	again("the same kiln.yaml", 2)
	entries, _ := filepath.Glob(filepath.Join(cache, "*.ctx"))
	if len(entries) != 2 {
		t.Fatalf("entries %v", entries)
	}
	for _, e := range entries {
		data, _ := os.ReadFile(e)
		data[len(data)/2] ^= 1
		os.WriteFile(e, data, 0o600)
	}
	again("a corrupt entry", 3)
	t.Setenv(CacheEnv, "off")
	again("the cache off", 4)
}

func TestCacheEntry(t *testing.T) {
	entry := encodeEntry([]byte("key"), []byte("value"))
	if key, value, ok := decodeEntry(entry); !ok || string(key) != "key" || string(value) != "value" {
		t.Errorf("decodes to %q %q %v", key, value, ok)
	}
	for i := range entry {
		bad := bytes.Clone(entry)
		bad[i] ^= 0x20
		if _, _, ok := decodeEntry(bad); ok {
			t.Errorf("a change at byte %d is not seen", i)
		}
	}
	if _, _, ok := decodeEntry(entry[:len(entry)-1]); ok {
		t.Error("a short entry is whole")
	}
	h := fnv.New64a()
	h.Write([]byte("key"))
	name := fmt.Sprintf("%016x\n", h.Sum64())
	// The Rust and C helpers read and write the same entries.
	for file, data := range map[string][]byte{"entry.bin": entry, "name.txt": []byte(name)} {
		path := filepath.Join(shared, "..", "cache", file)
		if *update {
			os.MkdirAll(filepath.Dir(path), 0o755)
			os.WriteFile(path, data, 0o644)
		}
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(data, want) {
			t.Errorf("%s is not what this code writes (run go test ./plugin -update): %v", path, err)
		}
	}
}

func TestTrim(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-2 * time.Hour)
	for i, name := range []string{"a.ctx", "b.ctx", "c.ctx", "tmp-1", "tmp-2"} {
		path := filepath.Join(dir, name)
		os.WriteFile(path, make([]byte, 100), 0o600)
		at := old.Add(time.Duration(i) * time.Minute)
		if name == "tmp-2" {
			at = time.Now()
		}
		os.Chtimes(path, at, at)
	}
	trim(dir, 200)
	var left []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if fmt.Sprint(left) != "[b.ctx c.ctx tmp-2]" {
		t.Errorf("left %v", left)
	}
}
