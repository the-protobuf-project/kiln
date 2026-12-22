package proto

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bufbuild/protocompile"
	"github.com/bufbuild/protocompile/parser"
	"github.com/bufbuild/protocompile/reporter"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// resolver finds an imported file for the compiler. It looks under the
// import roots first, and parses what it finds there itself, so that parse
// errors get their own codes and do not stop the compiler from linking
// other files.
type resolver struct {
	roots   []string
	replace map[string][]byte
	rep     *report
	cache   *Cache // may be nil
	round   int    // of the compile, for cache
	// comments says that built-in files carry their comments.
	comments bool
}

// FindFileByPath implements protocompile.Resolver.
func (r *resolver) FindFileByPath(path string) (protocompile.SearchResult, error) {
	file, err := r.read(path)
	if err != nil {
		return protocompile.SearchResult{}, err
	}
	if file == nil {
		return findBuiltin(path, r.comments)
	}
	tree, err := r.cache.parse(path, file.Content, r.rep, r.round)
	if err != nil {
		return protocompile.SearchResult{}, err
	}
	invalid := reporter.NewHandler(r.rep.reporter(fixed(CodeInvalid)))
	parsed, err := parser.ResultFromAST(tree, true, invalid)
	if err != nil {
		return protocompile.SearchResult{}, errReported
	}
	return protocompile.SearchResult{ParseResult: parsed}, nil
}

// read returns the file at path under the first root that has it, adding it
// to the source set. It returns nil when no root has the file. A file that
// was read before is not read again.
func (r *resolver) read(path string) (*source.File, error) {
	if f := r.rep.set.Get(path); f != nil {
		return f, nil
	}
	if path == "" || !fs.ValidPath(path) {
		return nil, nil // not a path below a root, for example "../x.proto"
	}
	for _, root := range r.roots {
		disk := filepath.Join(root, filepath.FromSlash(path))
		content, ok := r.replace[disk]
		if !ok {
			var err error
			content, err = os.ReadFile(disk)
			if errors.Is(err, fs.ErrNotExist) || isDir(err) {
				continue
			}
			if err != nil {
				return nil, unwrapPath(err)
			}
			if text, ok := r.replace[path]; ok {
				content = text
			}
		}
		f := source.NewFile(path, content)
		f.Disk = disk
		r.rep.set.Add(f)
		return f, nil
	}
	return nil, nil
}

// isDir reports whether err is the failure to read a directory as a file.
func isDir(err error) bool {
	var pe *fs.PathError
	return errors.As(err, &pe) && strings.Contains(pe.Err.Error(), "is a directory")
}

// findBuiltin serves the googleapis common protos and protovalidate from the
// descriptors linked into this binary by builtin.go. Only paths under google/
// and buf/validate/ are served, so what resolves does not depend on which
// other generated packages a program happens to link in. The google/protobuf
// files are added by protocompile.WithStandardImports. With comments, the
// files come with the comments of their .proto text, see builtin_comments.go.
func findBuiltin(path string, comments bool) (protocompile.SearchResult, error) {
	if !inBuiltinTree(path) {
		return protocompile.SearchResult{}, protoregistry.NotFound
	}
	fd, err := protoregistry.GlobalFiles.FindFileByPath(path)
	if err != nil {
		return protocompile.SearchResult{}, protoregistry.NotFound
	}
	if comments {
		fd = commented(fd)
	}
	return protocompile.SearchResult{Desc: fd}, nil
}
