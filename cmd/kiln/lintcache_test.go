package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// lintEntries returns how many lint results dir holds.
func lintEntries(dir string) int {
	found, _ := filepath.Glob(filepath.Join(dir, "*.lint"))
	return len(found)
}

// result is what one run of kiln did.
type result struct {
	code        int
	out, errs   string
	descriptors string // the file that --emit=descriptors wrote, or ""
}

// emitRun runs kiln with args and a descriptor set written to a file of dir.
func emitRun(t *testing.T, dir string, args ...string) result {
	t.Helper()
	file := filepath.Join(dir, "api.binpb")
	os.Remove(file)
	var r result
	r.code, r.out, r.errs = kiln(append([]string{"--emit=descriptors=" + file}, args...)...)
	if data, err := os.ReadFile(file); err == nil {
		r.descriptors = string(data)
	}
	return r
}

// TestLintStoreSameOutput checks that a run that replays the stored lint
// results prints what a run that lints prints, in every format, with and
// without -D warnings, and that both make the same exit code and file.
func TestLintStoreSameOutput(t *testing.T) {
	for _, tree := range []string{"testdata/messy", "testdata/library"} {
		for _, format := range []string{"human", "json", "sarif"} {
			for _, strict := range [][]string{nil, {"-D", "warnings"}, {"--deny=core::0123"}} {
				args := append(append([]string{"--error-format=" + format}, strict...), tree)
				t.Run(tree+"/"+format+"/"+filepath.Join(strict...), func(t *testing.T) {
					off := t.TempDir()
					t.Setenv(lintCacheEnv, "off")
					want := emitRun(t, off, args...)
					cache := t.TempDir()
					t.Setenv(lintCacheEnv, cache)
					cold := emitRun(t, t.TempDir(), args...)
					if lintEntries(cache) != 1 {
						t.Fatalf("a first run keeps %d results", lintEntries(cache))
					}
					warm := emitRun(t, t.TempDir(), args...)
					if lintEntries(cache) != 1 {
						t.Errorf("a second run keeps %d results", lintEntries(cache))
					}
					if cold != want || warm != want {
						t.Errorf("without the store: %+v\ncold: %+v\nwarm: %+v", want, cold, warm)
					}
				})
			}
		}
	}
}

// TestLintStoreStrict checks that -D warnings fails a run with a warning,
// and writes no file, cold and warm, and that the same stored result serves
// a run without it, which writes the file.
func TestLintStoreStrict(t *testing.T) {
	cache := t.TempDir()
	t.Setenv(lintCacheEnv, cache)
	for _, when := range []string{"cold", "warm"} {
		r := emitRun(t, t.TempDir(), "-D", "warnings", "testdata/messy")
		if r.code != 1 || r.descriptors != "" || r.out != "" {
			t.Errorf("%s: exit %d, file %d bytes, stdout %q", when, r.code, len(r.descriptors), r.out)
		}
	}
	r := emitRun(t, t.TempDir(), "testdata/messy")
	if r.code != 0 || r.descriptors == "" {
		t.Errorf("without -D: exit %d, file %d bytes\n%s", r.code, len(r.descriptors), r.errs)
	}
	if n := lintEntries(cache); n != 1 {
		t.Errorf("the runs keep %d results, want one shared by all", n)
	}
}

// TestLintStoreEnv checks where the store is.
func TestLintStoreEnv(t *testing.T) {
	t.Setenv(lintCacheEnv, "off")
	if lintStore() != nil {
		t.Error("the store is on when it is off")
	}
	home := t.TempDir()
	t.Setenv(lintCacheEnv, "")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	if runtime.GOOS == "windows" {
		t.Skip("the cache directory of Windows is not under HOME")
	}
	if lintStore() == nil {
		t.Fatal("no store by default")
	}
	kiln("testdata/messy")
	found, _ := filepath.Glob(filepath.Join(home, "*", "kiln", "lint", "*.lint"))
	more, _ := filepath.Glob(filepath.Join(home, "*", "*", "kiln", "lint", "*.lint"))
	if len(found)+len(more) != 1 {
		t.Errorf("a run keeps %d results in the default directory", len(found)+len(more))
	}
}
