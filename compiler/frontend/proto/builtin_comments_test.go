package proto

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// TestBuiltinDataIsLinkedFiles requires that each embedded file, without its
// source code info, is the descriptor linked into the binary, and that the
// data and the built-in resolver serve the same paths.
func TestBuiltinDataIsLinkedFiles(t *testing.T) {
	files, err := embeddedFiles()
	if err != nil {
		t.Fatal(err)
	}
	var have []string
	for path := range files {
		have = append(have, path)
	}
	slices.Sort(have)
	if want := BuiltinPaths(); !slices.Equal(have, want) {
		t.Errorf("the data holds %v, the resolver serves %v; regenerate with: %s", have, want, regenerate)
	}
	for _, path := range have {
		fd, err := protoregistry.GlobalFiles.FindFileByPath(path)
		if err != nil {
			t.Errorf("%s: %v; regenerate with: %s", path, err, regenerate)
			continue
		}
		got := proto.Clone(files[path]).(*descriptorpb.FileDescriptorProto)
		got.SourceCodeInfo = nil
		if !proto.Equal(got, protodesc.ToFileDescriptorProto(fd)) {
			t.Errorf("%s differs from the file linked into kiln; regenerate with: %s", path, regenerate)
		}
		if files[path].SourceCodeInfo == nil {
			t.Errorf("%s has no source code info; regenerate with: %s", path, regenerate)
		}
		for _, loc := range files[path].GetSourceCodeInfo().GetLocation() {
			if !resolves(files[path].ProtoReflect(), loc.Path) {
				t.Errorf("%s: the location at %v is of nothing in the file; regenerate with: %s", path, loc.Path, regenerate)
				break
			}
		}
	}
}

// resolves reports whether path leads to something that m has.
func resolves(m protoreflect.Message, path []int32) bool {
	for i := 0; i < len(path); i++ {
		fd := m.Descriptor().Fields().ByNumber(protoreflect.FieldNumber(path[i]))
		if fd == nil || !m.Has(fd) {
			return false
		}
		switch v := m.Get(fd); {
		case fd.IsList():
			if i++; i == len(path) {
				return true
			}
			if path[i] < 0 || int(path[i]) >= v.List().Len() {
				return false
			}
			if fd.Message() == nil {
				return i == len(path)-1
			}
			m = v.List().Get(int(path[i])).Message()
		case fd.Message() != nil:
			m = v.Message()
		default:
			return i == len(path)-1
		}
	}
	return true
}
