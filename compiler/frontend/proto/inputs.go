package proto

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// inputs is the resolved form of Options: the import roots as absolute
// directories, and the requested files as paths relative to a root.
type inputs struct {
	roots []string
	files []string // sorted, unique, slash-separated
	// replace holds text to use instead of what is on disk, by path.
	replace map[string][]byte
	// comments says that built-in files carry their comments.
	comments bool
}

// resolveInputs expands directories, picks the import roots and names every
// requested file relative to a root. Problems are reported to rep under
// CodeInput and the offending input is left out.
func resolveInputs(opts Options, rep *report) inputs {
	in := inputs{replace: opts.Replace, comments: opts.BuiltinComments}
	var found []string    // absolute paths of the requested files
	var builtins []string // built-in files asked for by their import path
	implicit := len(opts.ImportPaths) == 0
	for _, p := range opts.ImportPaths {
		in.addRoot(p)
	}
	for _, p := range opts.Inputs {
		abs, err := filepath.Abs(p)
		if err != nil {
			rep.inputError(p, "cannot resolve path: %v", err)
			continue
		}
		info, err := os.Stat(abs)
		_, given := opts.Replace[abs]
		switch {
		case given:
			if implicit {
				in.addRoot(filepath.Dir(abs))
			}
			found = append(found, abs)
		case err != nil && isBuiltin(p):
			builtins = append(builtins, filepath.ToSlash(filepath.Clean(p)))
		case err != nil:
			rep.inputError(p, "cannot read input: %v", unwrapPath(err))
		case info.IsDir():
			if implicit {
				in.addRoot(abs)
			}
			protos, err := walk(abs)
			if err != nil {
				rep.inputError(p, "cannot read directory: %v", unwrapPath(err))
			}
			found = append(found, protos...)
			for path := range opts.Replace { // some may not be on disk
				if rel, ok := below(abs, path); ok && rel != "." && strings.HasSuffix(path, ".proto") {
					found = append(found, path)
				}
			}
		default:
			if implicit {
				in.addRoot(filepath.Dir(abs))
			}
			found = append(found, abs)
		}
	}
	seen := map[string]bool{}
	for _, abs := range found {
		name, ok := in.relative(abs)
		if !ok {
			rep.inputError(abs, "file is not under any import path")
			continue
		}
		if !seen[name] {
			seen[name] = true
			in.files = append(in.files, name)
		}
	}
	for _, name := range builtins {
		if !seen[name] {
			seen[name] = true
			in.files = append(in.files, name)
		}
	}
	sort.Strings(in.files)
	return in
}

// addRoot appends dir to the roots as an absolute path, once.
func (in *inputs) addRoot(dir string) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	for _, r := range in.roots {
		if r == abs {
			return
		}
	}
	in.roots = append(in.roots, abs)
}

// relative returns abs as a slash-separated path below the first root that
// contains it.
func (in *inputs) relative(abs string) (string, bool) {
	for _, root := range in.roots {
		if rel, ok := below(root, abs); ok {
			return filepath.ToSlash(rel), true
		}
	}
	return "", false
}

// below returns path relative to dir, when dir contains it. dir is absolute.
func below(dir, path string) (string, bool) {
	rel, err := filepath.Rel(dir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// walk returns the .proto files under dir at any depth. It follows a
// symbolic link to a directory, dir itself too, and names the files by the
// link's path. A link to a directory it is already in is not followed again.
func walk(dir string) ([]string, error) {
	var out []string
	inside := map[string]bool{}
	var visit func(dir string) error
	visit = func(dir string) error {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return err
		}
		if inside[real] {
			return nil
		}
		inside[real] = true
		defer delete(inside, real)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			path := filepath.Join(dir, e.Name())
			isDir := e.IsDir()
			if e.Type()&fs.ModeSymlink != 0 {
				info, err := os.Stat(path)
				isDir = err == nil && info.IsDir()
			}
			switch {
			case isDir:
				if err := visit(path); err != nil {
					return err
				}
			case strings.HasSuffix(e.Name(), ".proto"):
				out = append(out, path)
			}
		}
		return nil
	}
	return out, visit(dir)
}

// unwrapPath strips the operation and path from a file system error, since
// the diagnostic already names the file.
func unwrapPath(err error) error {
	if pe, ok := err.(*fs.PathError); ok {
		return pe.Err
	}
	return err
}

// inputError reports a problem with an input that has no position in a file.
func (r *report) inputError(path, format string, args ...any) {
	r.add(diag.New(CodeInput, diag.Error, source.Span{File: filepath.ToSlash(path)}, format, args...))
}
