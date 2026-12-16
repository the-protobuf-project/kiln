// Package golden compares what a plugin writes with golden files kept in
// a directory, for Go tests. Run the tests with -update to rewrite the
// golden files from the current output instead.
//
// The comparison is byte for byte, so stop git from changing line endings
// in the golden directory, and in the input protos, whose comments often
// reach the output. Add to .gitattributes:
//
//	testdata/** text eol=lf
package golden

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Update is the -update test flag. When it is set, Check rewrites the
// golden files instead of comparing with them.
var Update = flag.Bool("update", false, "rewrite golden files with current output")

// Check compares files, a map from a slash-separated path to its content,
// with the files under dir, and fails t for each file that differs, is
// missing, or is extra. With -update it makes dir hold exactly files.
func Check(t testing.TB, dir string, files map[string]string) {
	t.Helper()
	if *Update {
		write(t, dir, files)
		return
	}
	want := read(t, dir)
	for _, name := range sorted(files) {
		w, ok := want[name]
		switch {
		case !ok:
			t.Errorf("unexpected output file %s (run with -update if it is right)", name)
		case files[name] != w:
			t.Errorf("output differs for %s (run with -update if it is right):\n%s",
				name, firstDiff(w, files[name]))
		}
	}
	for _, name := range sorted(want) {
		if _, ok := files[name]; !ok {
			t.Errorf("missing output file %s (the golden file exists, nothing was written)", name)
		}
	}
}

// write replaces dir with files.
func write(t testing.TB, dir string, files map[string]string) {
	t.Helper()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("clean golden: %v", err)
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	t.Logf("updated %d golden files in %s", len(files), dir)
}

// read returns every file under dir by its slash-separated path.
func read(t testing.TB, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatalf("read golden files in %s (run with -update to make them): %v", dir, err)
	}
	return files
}

// firstDiff shows the first line that differs between want and got.
func firstDiff(want, got string) string {
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(wl) || i < len(gl); i++ {
		w, g := line(wl, i), line(gl, i)
		if w != g {
			return fmt.Sprintf("line %d:\n  want: %q\n  got:  %q", i+1, w, g)
		}
	}
	return "contents differ"
}

// line returns line i of lines, or "<EOF>" past the end.
func line(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return "<EOF>"
}
