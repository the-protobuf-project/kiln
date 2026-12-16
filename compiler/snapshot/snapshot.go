// Package snapshot finds an earlier version of the files being compiled: as they
// were in a git revision, or in a directory that holds them.
package snapshot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

// Inputs says what a compile reads.
type Inputs struct {
	// Paths are the inputs, and ImportPaths the directories that imports are
	// resolved against.
	Paths, ImportPaths []string
	// Ends lists how the names of the files that can be read end.
	Ends []string
	// Tree says a directory can be an input, which stands for all files in it.
	Tree bool
}

// file reports whether path is one that can be read, by its ending.
func (in *Inputs) file(path string) bool {
	return slices.ContainsFunc(in.Ends, func(end string) bool { return strings.HasSuffix(strings.ToLower(path), end) })
}

// Close removes the files that Take wrote.
func (s *Snapshot) Close() error {
	if s.temp == "" {
		return nil
	}
	return os.RemoveAll(s.temp)
}

// Take returns the version called rev of the inputs. A rev that is a git
// revision of the repository the inputs are in gives the files of that commit,
// written to a temporary directory. Of a branch it is the commit where the
// current one left it, so that what was added to the branch since does not look
// removed. A rev that is none but names a directory gives the files in it, and
// one that names a file is the earlier version of the only input.
func Take(ctx context.Context, rev string, inputs Inputs) (*Snapshot, error) {
	in, roots := absolute(inputs.Paths), absolute(inputs.ImportPaths)
	if len(in) == 0 {
		return nil, fmt.Errorf("there is nothing to compare with %s", rev)
	}
	dirs := make([]string, len(in))
	for i, p := range in {
		dirs[i] = p
		if inputs.file(p) {
			dirs[i] = filepath.Dir(p)
		}
	}
	if len(roots) == 0 && inputs.Tree {
		roots = dirs // as the front end does
	}
	r, gitErr := open(ctx, dirs[0])
	var commit string
	if gitErr == nil {
		commit, gitErr = r.commit(ctx, rev)
	}
	if gitErr != nil {
		if s := inputs.onDisk(rev, roots); s != nil {
			return s, nil
		}
		return nil, fmt.Errorf("%s is neither a git revision nor a directory: %w", rev, gitErr)
	}
	temp, err := os.MkdirTemp("", "kiln-against-*")
	if err != nil {
		return nil, err
	}
	s := &Snapshot{Name: rev, temp: temp}
	if err := s.fill(ctx, r, commit, in, roots, inputs.file); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// onDisk returns the version that the directory or the file rev holds, or nil
// when it is neither. Where a directory is no input, each file is looked up in
// rev: by the path it was given with, or else by its name.
func (in *Inputs) onDisk(rev string, roots []string) *Snapshot {
	info, err := os.Stat(rev)
	if err != nil || !info.IsDir() && (in.Tree || len(in.Paths) > 1) {
		return nil
	}
	s := &Snapshot{Name: filepath.ToSlash(filepath.Clean(rev))}
	switch {
	case in.Tree:
		s.Inputs, s.ImportPaths = []string{rev}, append([]string{rev}, roots...)
	case !info.IsDir():
		s.Inputs = []string{rev}
	default:
		for _, p := range in.Paths {
			for _, then := range []string{filepath.Join(rev, p), filepath.Join(rev, filepath.Base(p))} {
				if _, err := os.Stat(then); err == nil {
					s.Inputs = append(s.Inputs, then)
					break
				}
			}
		}
	}
	return s
}

// fill writes the files of commit that keep accepts and points s at them.
func (s *Snapshot) fill(ctx context.Context, r *repository, commit string, inputs, roots []string, keep func(string) bool) error {
	if err := r.export(ctx, commit, s.temp, keep); err != nil {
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
