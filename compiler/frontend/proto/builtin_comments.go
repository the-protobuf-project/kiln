package proto

import (
	"bytes"
	"compress/gzip"
	_ "embed" // for the data of the built-in comments
	"fmt"
	"io"
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// builtinData is a gzip-compressed FileDescriptorSet of the built-in files,
// with their source code info. Only the source code info is used, and only
// when a compile asks for the comments of built-in files; nothing is decoded
// at start. The test of this package checks that each file in it is the file
// linked into the binary, and says how to make the data again.
//
//go:embed data/builtins.binpb.gz
var builtinData []byte

// regenerate says how to make builtinData again; the test prints it.
const regenerate = "go run ./cmd/builtinsgen -googleapis DIR -protovalidate DIR -protobuf DIR (see cmd/builtinsgen)"

// embedded is what builtinData holds, decoded on first use.
var embedded struct {
	once  sync.Once
	files map[string]*descriptorpb.FileDescriptorProto
	err   error
}

// embeddedFiles returns the files of builtinData by path. They are shared:
// nobody may change them.
func embeddedFiles() (map[string]*descriptorpb.FileDescriptorProto, error) {
	embedded.once.Do(func() {
		set, err := decodeBuiltins(builtinData)
		if err != nil {
			embedded.err = fmt.Errorf("proto: the data of the built-in comments: %w", err)
			return
		}
		embedded.files = make(map[string]*descriptorpb.FileDescriptorProto, len(set.File))
		for _, f := range set.File {
			embedded.files[f.GetName()] = f
		}
	})
	return embedded.files, embedded.err
}

// decodeBuiltins reads the data of the built-in comments.
func decodeBuiltins(data []byte) (*descriptorpb.FileDescriptorSet, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	set := &descriptorpb.FileDescriptorSet{}
	return set, proto.Unmarshal(raw, set)
}

// withComments holds the linked built-in files that carry their comments, made
// when first asked for.
var withComments struct {
	mu    sync.Mutex
	files map[string]protoreflect.FileDescriptor
}

// commented returns fd with the comments of the file at its path, and the
// files it imports with theirs. It returns fd itself when the data has no file
// at that path, or cannot be read: the comments are only a gain.
func commented(fd protoreflect.FileDescriptor) protoreflect.FileDescriptor {
	files, err := embeddedFiles()
	if err != nil {
		return fd
	}
	withComments.mu.Lock()
	defer withComments.mu.Unlock()
	return commentedLocked(fd, files)
}

// commentedLocked is commented with the lock held.
func commentedLocked(fd protoreflect.FileDescriptor, files map[string]*descriptorpb.FileDescriptorProto) protoreflect.FileDescriptor {
	if got, ok := withComments.files[fd.Path()]; ok {
		return got
	}
	f := files[fd.Path()]
	if f == nil || f.SourceCodeInfo == nil {
		return fd
	}
	if withComments.files == nil {
		withComments.files = map[string]protoreflect.FileDescriptor{}
	}
	out := &commentedFile{FileDescriptor: fd, locs: newLocations(fd, f.SourceCodeInfo)}
	withComments.files[fd.Path()] = out
	imports := fd.Imports()
	out.imports = fileImports{FileImports: imports, list: make([]protoreflect.FileImport, imports.Len())}
	for i := range out.imports.list {
		imp := imports.Get(i)
		imp.FileDescriptor = commentedLocked(imp.FileDescriptor, files)
		out.imports.list[i] = imp
	}
	return out
}

// sourceInfo returns the source code info of the built-in file at path, or nil
// when there is none. It is shared: nobody may change it.
func sourceInfo(path string) *descriptorpb.SourceCodeInfo {
	files, err := embeddedFiles()
	if err != nil || files[path] == nil {
		return nil
	}
	return files[path].SourceCodeInfo
}
