package lower

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Read returns the content of a regular file. An input can name any path,
// and reading a device might never end. The error does not repeat the path,
// since the diagnostic already names the file.
func Read(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		err = fs.ErrInvalid
	}
	if err != nil {
		return nil, unwrap(err)
	}
	data, err := os.ReadFile(path)
	return data, unwrap(err)
}

// unwrap strips the operation and path from a file system error.
func unwrap(err error) error {
	if pe, ok := err.(*fs.PathError); ok {
		return pe.Err
	}
	return err
}

// Common returns the deepest directory that all paths are in. There must be
// at least one.
func Common(paths []string) string {
	dir := filepath.Dir(paths[0])
	for _, p := range paths[1:] {
		for dir != filepath.Dir(dir) && !Within(dir, p) {
			dir = filepath.Dir(dir)
		}
	}
	return dir
}

// Within reports whether path is in dir.
func Within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}
