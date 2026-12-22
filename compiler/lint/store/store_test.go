package store

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// keyOf returns the key of the values.
func keyOf(vals ...string) Key {
	b := NewBuilder()
	for _, v := range vals {
		b.String(v)
	}
	return b.Key()
}

func TestGetPut(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "new", "dir"))
	k := keyOf("a")
	if _, ok := s.Get(k); ok {
		t.Fatal("an empty store has an entry")
	}
	want := []diag.Diagnostic{full(), {Code: "x"}}
	s.Put(k, want)
	if got, ok := s.Get(k); !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, %v", got, ok)
	}
	if _, ok := s.Get(keyOf("b")); ok {
		t.Error("another key has the entry")
	}
	s.Put(keyOf("none"), nil)
	if got, ok := s.Get(keyOf("none")); !ok || got != nil {
		t.Errorf("a clean run: got %#v, %v", got, ok)
	}
}

func TestKeysDiffer(t *testing.T) {
	if keyOf("a", "b") == keyOf("ab") || keyOf("a", "b") == keyOf("a", "b", "") || keyOf("") == keyOf() {
		t.Error("values run into each other")
	}
	if keyOf("a") != keyOf("a") {
		t.Error("a key is not the same twice")
	}
	b := NewBuilder()
	if !b.Executable() || b.Key() == NewBuilder().Key() {
		t.Error("the program is not in the key")
	}
}

func TestBrokenEntries(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	k := keyOf("a")
	s.Put(k, []diag.Diagnostic{full()})
	path := s.path(k)
	whole, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"empty":    nil,
		"short":    whole[:20],
		"cut":      whole[:len(whole)-1],
		"flipped":  append(append([]byte(nil), whole[:50]...), append([]byte{whole[50] ^ 1}, whole[51:]...)...),
		"not ours": []byte("hello, this is not an entry of the store at all, no"),
		"extended": append(append([]byte(nil), whole...), 0),
	} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := s.Get(k); ok {
			t.Errorf("%s: an entry that is not whole is used", name)
		}
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s: it was not removed", name)
		}
	}
}

func TestFailsQuietly(t *testing.T) {
	var s *Store
	s.Put(keyOf("a"), nil)
	if _, ok := s.Get(keyOf("a")); ok || Open("") != nil {
		t.Error("a nil store has an entry")
	}
	file := filepath.Join(t.TempDir(), "file")
	os.WriteFile(file, nil, 0o600)
	Open(filepath.Join(file, "sub")).Put(keyOf("a"), nil) // a directory that cannot be made
}

// TestTrimLeavesOthers checks that trim removes only what the store wrote: not
// old unrelated files, not a .lint file of another name, not a directory.
func TestTrimLeavesOthers(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	s.Put(keyOf("a"), []diag.Diagnostic{full()})
	old := time.Now().Add(-2 * time.Hour)
	others := []string{"report.txt", "notes.lint", "tmp-abc", "tmp-"}
	for _, name := range others {
		os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600)
	}
	dirs := []string{"tmp-7", "00112233445566778899aabbccddeeff.lint"}
	for _, name := range dirs {
		os.Mkdir(filepath.Join(dir, name), 0o700)
	}
	for _, name := range append(others, dirs...) {
		os.Chtimes(filepath.Join(dir, name), old, old)
	}
	trim(dir, 0)
	if _, ok := s.Get(keyOf("a")); ok {
		t.Error("an entry is kept above the limit")
	}
	for _, name := range append(others, dirs...) {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s is not ours, and was removed: %v", name, err)
		}
	}
}

func TestTrim(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	old := time.Now().Add(-2 * time.Hour)
	for i, name := range []string{"a", "b", "c"} {
		s.Put(keyOf(name), []diag.Diagnostic{full()})
		os.Chtimes(s.path(keyOf(name)), old.Add(time.Duration(i)*time.Minute), old.Add(time.Duration(i)*time.Minute))
	}
	half := filepath.Join(dir, "tmp-1")
	os.WriteFile(half, []byte("x"), 0o600)
	os.Chtimes(half, old, old)
	info, _ := os.Stat(s.path(keyOf("a")))
	trim(dir, 2*info.Size())
	for name, want := range map[string]bool{"a": false, "b": true, "c": true} {
		if _, err := os.Stat(s.path(keyOf(name))); (err == nil) != want {
			t.Errorf("entry %s kept: %v, want %v", name, err == nil, want)
		}
	}
	if _, err := os.Stat(half); err == nil {
		t.Error("a half written file is kept")
	}
}
