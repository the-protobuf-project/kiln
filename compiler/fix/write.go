package fix

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Files returns the paths of the files that changed, sorted.
func (r *Result) Files() []string {
	var out []string
	for path, text := range r.after {
		if !bytes.Equal(text, r.before.Get(path).Content) {
			out = append(out, path)
		}
	}
	sort.Strings(out)
	return out
}

// Write puts the changed files on disk. It writes none of them when one was
// changed by somebody else since it was read. Each file is replaced whole.
func (r *Result) Write() error {
	files := r.Files()
	for _, path := range files {
		f := r.before.Get(path)
		if f.Disk == "" {
			return fmt.Errorf("%s was not read from disk", path)
		}
		now, err := os.ReadFile(f.Disk)
		if err != nil {
			return err
		}
		if !bytes.Equal(now, f.Content) {
			return fmt.Errorf("%s changed while it was being fixed; nothing was written", f.Disk)
		}
	}
	for _, path := range files {
		if err := replace(r.before.Get(path).Disk, r.after[path]); err != nil {
			return err
		}
	}
	return nil
}

// replace writes data next to path and moves it into place, keeping the
// permissions of the file that was there.
func replace(path string, data []byte) error {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(real)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(real), ".kiln-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // does nothing once it was moved
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), info.Mode().Perm())
	}
	if err == nil {
		err = os.Rename(tmp.Name(), real)
	}
	return err
}
