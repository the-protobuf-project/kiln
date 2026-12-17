package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

// run runs args in dir with env added, and stdin from the file stdin when it
// is not "". It returns what the command printed.
func run(dir string, env []string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &said, &said
	err := cmd.Run()
	return said.Bytes(), err
}

// runTimed runs c once and returns how long it took, from start to exit.
func runTimed(c benchCase, work string) (time.Duration, error) {
	var stdin []byte
	if c.stdin != "" {
		var err error
		if stdin, err = os.ReadFile(c.stdin); err != nil {
			return 0, err
		}
	}
	dir := c.dir
	if dir == "" {
		dir = work
	}
	start := time.Now()
	said, err := run(dir, c.env, stdin, c.args...)
	took := time.Since(start)
	if err != nil {
		return 0, &failed{err: err, said: said}
	}
	return took, nil
}

// failed is a command that did not succeed, with what it printed.
type failed struct {
	err  error
	said []byte
}

func (f *failed) Error() string { return f.err.Error() + ": " + string(bytes.TrimSpace(f.said)) }

// sortDurations sorts d in place.
func sortDurations(d []time.Duration) { slices.Sort(d) }

// median returns the middle of sorted.
func median(sorted []time.Duration) time.Duration { return sorted[len(sorted)/2] }

// digestTree returns a short digest of the files under dir: their paths and
// contents, in order.
func digestTree(dir string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		rel, _ := filepath.Rel(dir, path)
		h.Write([]byte(filepath.ToSlash(rel) + "\x00"))
		h.Write(data)
		return err
	})
	return hex.EncodeToString(h.Sum(nil))[:12], err
}

// absProgram returns the absolute path of the program name.
func absProgram(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	return filepath.Abs(path)
}
