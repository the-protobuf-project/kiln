package proto

import (
	"slices"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// inBuiltinTree reports whether findBuiltin may serve path.
func inBuiltinTree(path string) bool {
	return strings.HasPrefix(path, "google/") || strings.HasPrefix(path, "buf/validate/")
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
