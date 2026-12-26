package proto

import (
	"path/filepath"
	"slices"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// inBuiltinTree reports whether findBuiltin may serve path.
func inBuiltinTree(path string) bool {
	return strings.HasPrefix(path, "google/") || strings.HasPrefix(path, "buf/validate/")
}

// isBuiltin reports whether input, a path that is not on disk, is the import
// path of a built-in file, such as google/protobuf/timestamp.proto. Such an
// input is compiled from the built-in copy, as protoc compiles one from its
// include directory.
func isBuiltin(input string) bool {
	name := filepath.ToSlash(filepath.Clean(input))
	if filepath.IsAbs(input) || !inBuiltinTree(name) {
		return false
	}
	_, err := protoregistry.GlobalFiles.FindFileByPath(name)
	return err == nil
}

// BuiltinPaths returns the paths of the built-in files that this program
// serves, sorted: every file below google/ and buf/validate/ that is linked in.
// cmd/builtinsgen makes the data of their comments from it.
func BuiltinPaths() []string {
	var out []string
	protoregistry.GlobalFiles.RangeFiles(func(f protoreflect.FileDescriptor) bool {
		if inBuiltinTree(f.Path()) {
			out = append(out, f.Path())
		}
		return true
	})
	slices.Sort(out)
	return out
}
