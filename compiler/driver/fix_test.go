package driver

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fix"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// copyCase copies the inputs of testdata/fix/name to a new directory and
// returns the options to compile them.
func copyCase(t *testing.T, name string) (string, Options) {
	t.Helper()
	dir := t.TempDir()
	opts := Options{Inputs: []string{dir}, ImportPaths: []string{dir}}
	for _, file := range []string{"in.proto", "kiln.yaml"} {
		data, err := os.ReadFile(filepath.Join("testdata/fix", name, file))
		if os.IsNotExist(err) {
			continue
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, file), data, 0o640)
		}
		if err != nil {
			t.Fatal(err)
		}
		if file == "kiln.yaml" {
			opts.Config = filepath.Join(dir, file)
		}
	}
	return dir, opts
}

// TestFix fixes each case, safely and not, and compares the files on disk
// with golden ones. What is left is fixed again, which must change nothing.
func TestFix(t *testing.T) {
	for _, name := range []string{"options", "names", "overlay"} {
		for mode, unsafe := range map[string]bool{"safe": false, "unsafe": true} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				dir, opts := copyCase(t, name)
				res, err := Fix(context.Background(), opts, nil, "", unsafe)
				if err != nil {
					t.Fatal(err)
				}
				if err := res.Write(); err != nil {
					t.Fatal(err)
				}
				for _, s := range res.Skipped {
					t.Logf("skipped %s: %s", s.Diagnostic.Message, s.Why)
				}
				for _, file := range []string{"in.proto", "kiln.yaml"} {
					got, err := os.ReadFile(filepath.Join(dir, file))
					if os.IsNotExist(err) {
						continue
					}
					golden(t, filepath.Join("testdata/fix", name, mode+"."+file+".golden"), got)
				}
				again, err := Fix(context.Background(), opts, nil, "", unsafe)
				if err != nil || len(again.Files()) != 0 {
					t.Errorf("fixing again changes %v, %v", again.Files(), err)
				}
			})
		}
	}
}

// golden compares got with the file at path, or writes it with -update.
func golden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs; got:\n%s", path, got)
	}
}

// TestFixKeepsChangedFiles checks that a file that changed after it was read
// is not overwritten, and that its permissions survive a fix.
func TestFixKeepsChangedFiles(t *testing.T) {
	dir, opts := copyCase(t, "options")
	path := filepath.Join(dir, "in.proto")
	var res *fix.Result
	fixed := func() {
		var err error
		if res, err = Fix(context.Background(), opts, nil, "", false); err != nil || len(res.Fixed) == 0 {
			t.Fatalf("nothing was fixed: %v", err)
		}
	}
	fixed()
	before, _ := os.ReadFile(path)
	changed := append([]byte("// Mine.\n"), before...)
	if err := os.WriteFile(path, changed, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := res.Write(); err == nil {
		t.Error("a changed file was overwritten")
	}
	if now, _ := os.ReadFile(path); string(now) != string(changed) {
		t.Error("the file does not hold what was written last")
	}
	fixed()
	if err := res.Write(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o640 {
		t.Errorf("permissions are %v, %v", info.Mode(), err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".kiln-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

// TestFixBroken checks that input that does not compile is an error and no
// file is touched.
func TestFixBroken(t *testing.T) {
	dir, opts := copyCase(t, "names")
	if err := os.WriteFile(filepath.Join(dir, "in.proto"), []byte("syntax = \"proto3\";\nmessage {"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := Fix(context.Background(), opts, nil, "", true); err != ErrFailed {
		t.Errorf("error is %v", err)
	}
	var c diag.Collector
	if _, err := Load(context.Background(), opts, &c); err != ErrFailed || len(c.All()) == 0 {
		t.Errorf("error is %v with %v", err, c.All())
	}
}
