// Package snapshot finds an earlier version of the protos being compiled: the
// files as they were in a git revision, or a directory that holds them.
package snapshot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Snapshot is an earlier version of the inputs of a compile.
type Snapshot struct {
	// Name is what the version is called: the revision or the directory.
	Name string
	// Inputs and ImportPaths are for compiling it. Inputs is empty when the
	// version had none of the inputs.
	Inputs      []string
	ImportPaths []string

	temp string
}

// Close removes the files that Take wrote.
func (s *Snapshot) Close() error {
	if s.temp == "" {
		return nil
	}
	return os.RemoveAll(s.temp)
}

// Take returns the version called rev of inputs, which are compiled with
// importPaths. A rev that is a git revision of the repository the inputs are
// in gives the files of that commit, written to a temporary directory. Of a
// branch it is the commit where the current one left it, so that what was
// added to the branch since does not look removed. A rev that is none but
// names a directory gives the protos in it.
func Take(ctx context.Context, rev string, inputs, importPaths []string) (*Snapshot, error) {
	in, roots := absolute(inputs), absolute(importPaths)
	if len(in) == 0 {
		return nil, fmt.Errorf("there is nothing to compare with %s", rev)
	}
	dirs := make([]string, len(in))
	for i, p := range in {
		dirs[i] = p
		if strings.HasSuffix(p, ".proto") {
			dirs[i] = filepath.Dir(p)
		}
	}
	if len(roots) == 0 {
		roots = dirs // as the front end does
	}
	r, gitErr := open(ctx, dirs[0])
	var commit string
	if gitErr == nil {
		commit, gitErr = r.commit(ctx, rev)
	}
	if gitErr != nil {
		if info, err := os.Stat(rev); err == nil && info.IsDir() {
			return &Snapshot{Name: filepath.ToSlash(filepath.Clean(rev)), Inputs: []string{rev}, ImportPaths: append([]string{rev}, roots...)}, nil
		}
		return nil, fmt.Errorf("%s is neither a git revision nor a directory: %w", rev, gitErr)
	}
	temp, err := os.MkdirTemp("", "kiln-against-*")
	if err != nil {
		return nil, err
	}
	s := &Snapshot{Name: rev, temp: temp}
	if err := s.fill(ctx, r, commit, in, roots); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// fill writes the protos of commit and points s at them.
func (s *Snapshot) fill(ctx context.Context, r *repository, commit string, inputs, roots []string) error {
	if err := r.export(ctx, commit, s.temp); err != nil {
		return err
	}
	for _, p := range inputs {
		rel, ok := r.relative(p)
		if !ok {
			return fmt.Errorf("%s is not in the git repository %s", p, r.root)
		}
		then := filepath.Join(s.temp, rel)
		if _, err := os.Stat(then); err == nil {
			s.Inputs = append(s.Inputs, then)
		}
	}
	for _, p := range roots {
		if rel, ok := r.relative(p); ok {
			s.ImportPaths = append(s.ImportPaths, filepath.Join(s.temp, rel))
		}
	}
	// Dependencies are often not in git, so what the commit lacks is looked
	// up where it is now.
	s.ImportPaths = append(s.ImportPaths, roots...)
	return nil
}

// absolute returns paths as absolute ones without symbolic links, which is
// how git names the root of a repository.
func absolute(paths []string) []string {
	var out []string
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			abs = real
		}
		out = append(out, abs)
	}
	return out
}
