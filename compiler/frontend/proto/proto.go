// Package proto is the proto front end: it compiles .proto files into
// linked descriptors.
//
// Compile takes files or directories and a list of import roots. It reads
// every file it needs into a source.Set, keeps comments and spans on the
// descriptors, and reports every compile error and warning to a diag.Sink
// under a stable code with the prefix "proto::". It never prints and never
// panics on bad input.
//
// A build with a file in edition 2024 goes through another compiler than one
// without; see next.go. The result is the same otherwise.
//
// Imports of google/protobuf, google/api, google/rpc, google/type and
// google/longrunning resolve with nothing configured. A file with the same
// path under an import root takes precedence.
package proto

import (
	"context"
	"errors"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// ErrFailed is returned by Compile when at least one error diagnostic was
// reported. The diagnostics say what went wrong.
var ErrFailed = errors.New("proto: compilation failed")

// Options says what to compile and where imports are found.
type Options struct {
	// Inputs are .proto files, or directories that are searched for
	// .proto files at any depth.
	Inputs []string
	// ImportPaths are the directories import statements are resolved
	// against, in order. When empty, each input directory and the
	// directory of each input file is a root.
	ImportPaths []string
	// Replace holds text to compile instead of what is on disk, keyed by
	// the path of a file relative to an import root. A key can also be the
	// absolute path of a file, and that file need not be on disk.
	Replace map[string][]byte
	// Cache keeps what a compile parsed for the next one with the same
	// Cache, which then parses only the files that changed. It may be nil.
	Cache *Cache
	// BuiltinComments gives the built-in files, such as google/api/http.proto,
	// the comments of their .proto text in the source code info of the
	// descriptors. Without it they have none. Nothing else changes.
	BuiltinComments bool
}

// Result is what Compile produced.
type Result struct {
	// Files holds the descriptors of the requested files that compiled,
	// sorted by path. After ErrFailed it holds only the files that still
	// compiled, and each of them was linked in a separate run, so a file
	// imported by two of them is represented by two descriptor values.
	Files []protoreflect.FileDescriptor
	// Sources holds every file read from disk, keyed by its path relative
	// to an import root. Spans in the diagnostics point into it.
	Sources *source.Set
}

// Compile compiles the inputs in opts and returns their descriptors.
//
// Diagnostics go to sink in a deterministic order: by file, position, code
// and message. The Result is never nil. The error is nil on success,
// ErrFailed when an error diagnostic was reported, or the context's error
// when ctx ended first.
func Compile(ctx context.Context, opts Options, sink diag.Sink) (*Result, error) {
	if sink == nil {
		sink = diag.Discard
	}
	set := source.NewSet()
	rep := newReport(set)
	res := &Result{Sources: set}

	in := resolveInputs(opts, rep)
	if len(in.files) > 0 {
		files, err := compileAll(ctx, in, rep, opts.Cache)
		if err != nil {
			return res, err
		}
		res.Files = files
		checkOpenEnums(files, rep)
	}
	if rep.flush(sink) {
		return res, ErrFailed
	}
	return res, nil
}
