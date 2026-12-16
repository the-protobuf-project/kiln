package golden

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// recorder is a testing.TB that keeps the failures instead of failing.
type recorder struct {
	testing.TB
	errors []string
}

// fatal is what recorder panics with on Fatalf.
type fatal string

func (r *recorder) Helper()             {}
func (r *recorder) Logf(string, ...any) {}
func (r *recorder) Errorf(f string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(f, args...))
}
func (r *recorder) Fatalf(f string, args ...any) { panic(fatal(fmt.Sprintf(f, args...))) }
func (r *recorder) text() string                 { return strings.Join(r.errors, "\n") }
func (r *recorder) has(s string) bool            { return strings.Contains(r.text(), s) }
func (r *recorder) none(t *testing.T, what string) {
	t.Helper()
	if len(r.errors) > 0 {
		t.Errorf("%s: unexpected failures:\n%s", what, r.text())
	}
}

// update sets the -update flag for one test.
func update(t *testing.T, on bool) {
	old := *Update
	*Update = on
	t.Cleanup(func() { *Update = old })
}

func TestCheckUpdateThenCompare(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "golden")
	files := map[string]string{"a.go": "package a\n", "sub/b.txt": "b\n"}

	update(t, true)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "stale.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &recorder{TB: t}
	Check(r, dir, files)
	r.none(t, "update")
	if _, err := os.Stat(filepath.Join(dir, "stale.txt")); !os.IsNotExist(err) {
		t.Error("-update should remove files that are no longer written")
	}

	update(t, false)
	r = &recorder{TB: t}
	Check(r, dir, files)
	r.none(t, "compare")
}

func TestCheckFindsDifferences(t *testing.T) {
	dir := t.TempDir()
	update(t, true)
	Check(&recorder{TB: t}, dir, map[string]string{"same": "x", "changed": "one\ntwo\n", "gone": "g"})
	update(t, false)

	r := &recorder{TB: t}
	Check(r, dir, map[string]string{"same": "x", "changed": "one\nTWO\n", "new": "n"})
	for _, want := range []string{
		"output differs for changed", "line 2:", "unexpected output file new", "missing output file gone",
	} {
		if !r.has(want) {
			t.Errorf("failures miss %q:\n%s", want, r.text())
		}
	}
	if r.has("same") {
		t.Errorf("an equal file was reported:\n%s", r.text())
	}
}

func TestCheckNoGoldenDir(t *testing.T) {
	update(t, false)
	defer func() {
		msg, ok := recover().(fatal)
		if !ok || !strings.Contains(string(msg), "run with -update") {
			t.Errorf("want a fatal error that says to run with -update, got %v", msg)
		}
	}()
	Check(&recorder{TB: t}, filepath.Join(t.TempDir(), "none"), map[string]string{"a": "a"})
}
