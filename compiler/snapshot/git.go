package snapshot

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// repository is a git work tree.
type repository struct{ root string }

// open returns the repository that dir is in.
func open(ctx context.Context, dir string) (*repository, error) {
	out, err := git(ctx, dir, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	return &repository{filepath.FromSlash(strings.TrimSpace(string(out)))}, nil
}

// git runs git in dir and returns what it prints.
func git(ctx context.Context, dir string, stdin io.Reader, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Stdin = stdin
	var errs bytes.Buffer
	cmd.Stderr = &errs
	out, err := cmd.Output()
	if err != nil {
		if line, _, _ := strings.Cut(strings.TrimSpace(errs.String()), "\n"); line != "" {
			return nil, errors.New(strings.TrimPrefix(line, "fatal: "))
		}
		return nil, err
	}
	return out, nil
}

// commit returns the commit to compare with for rev: the one where the
// current branch left it when rev is a branch, and else rev itself.
func (r *repository) commit(ctx context.Context, rev string) (string, error) {
	out, err := git(ctx, r.root, nil, "rev-parse", "--verify", "--end-of-options", rev+"^{commit}")
	if err != nil {
		return "", err
	}
	tip := strings.TrimSpace(string(out))
	full, err := git(ctx, r.root, nil, "rev-parse", "--symbolic-full-name", "--end-of-options", rev)
	name := strings.TrimSpace(string(full))
	if err != nil || !strings.Contains(name, "refs/heads/") && !strings.Contains(name, "refs/remotes/") {
		return tip, nil
	}
	// There is no common commit in a shallow clone; then the tip has to do.
	if base, err := git(ctx, r.root, nil, "merge-base", "HEAD", tip); err == nil {
		if lines := strings.Fields(string(base)); len(lines) > 0 {
			return lines[0], nil
		}
	}
	return tip, nil
}

// relative returns the path of abs in the repository.
func (r *repository) relative(abs string) (string, bool) {
	rel, err := filepath.Rel(r.root, abs)
	return rel, err == nil && filepath.IsLocal(rel)
}

// export writes every file of commit that keep accepts to the same path below
// dir.
func (r *repository) export(ctx context.Context, commit, dir string, keep func(path string) bool) error {
	list, err := git(ctx, r.root, nil, "ls-tree", "-r", "-z", "--full-tree", commit)
	if err != nil {
		return err
	}
	var paths []string
	var ids bytes.Buffer
	for _, entry := range strings.Split(string(list), "\x00") {
		// An entry is "MODE TYPE ID<tab>PATH". Mode 100 is a file.
		info, path, ok := strings.Cut(entry, "\t")
		parts := strings.Fields(info)
		if !ok || len(parts) != 3 || !strings.HasPrefix(parts[0], "100") || !keep(path) {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(path)) {
			return fmt.Errorf("%s has a file outside the repository: %s", commit, path)
		}
		paths = append(paths, path)
		ids.WriteString(parts[2] + "\n")
	}
	if len(paths) == 0 {
		return nil
	}
	blobs, err := git(ctx, r.root, &ids, "cat-file", "--batch")
	if err != nil {
		return err
	}
	in := bufio.NewReader(bytes.NewReader(blobs))
	for _, path := range paths {
		data, err := blob(in)
		if err != nil {
			return fmt.Errorf("reading %s of %s: %w", path, commit, err)
		}
		to := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(to, data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// blob reads the next object that cat-file --batch prints: a line "ID TYPE
// SIZE", the content, and a newline.
func blob(in *bufio.Reader) ([]byte, error) {
	head, err := in.ReadString('\n')
	if err != nil {
		return nil, err
	}
	var id, kind string
	var size int
	if _, err := fmt.Sscan(head, &id, &kind, &size); err != nil {
		return nil, fmt.Errorf("git says %q", strings.TrimSpace(head))
	}
	data := make([]byte, size+1)
	if _, err := io.ReadFull(in, data); err != nil {
		return nil, err
	}
	return data[:size], nil
}
