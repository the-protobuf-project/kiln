package main

import (
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protopath"
	"google.golang.org/protobuf/reflect/protorange"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// stripSource removes from f what protoc-gen-go leaves out of the descriptor it
// links into a Go package: every field that is marked retention = RETENTION_SOURCE,
// such as the declarations of extension ranges (see stripSourceRetentionFieldsFromMessage
// in protobuf-go's cmd/protoc-gen-go/internal_gengo/reflect.go). The built-in
// files are those descriptors, so the data must hold what they hold. The
// locations of the source code info that name what is gone go too.
func stripSource(f *descriptorpb.FileDescriptorProto) {
	emptied := map[protoreflect.Message]bool{} // messages that lost a field
	protorange.Range(f.ProtoReflect(), func(values protopath.Values) error {
		m, ok := values.Index(-1).Value.Interface().(protoreflect.Message)
		if !ok {
			return nil
		}
		m.Range(func(fd protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
			if o, ok := fd.Options().(*descriptorpb.FieldOptions); ok && o.GetRetention() == descriptorpb.FieldOptions_RETENTION_SOURCE {
				m.Clear(fd)
				emptied[m] = true
			}
			return true
		})
		return nil
	})
	// Options that lost all they had are not there in a linked file.
	protorange.Range(f.ProtoReflect(), func(values protopath.Values) error {
		m, ok := values.Index(-1).Value.Interface().(protoreflect.Message)
		if !ok {
			return nil
		}
		m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
			if fd.Name() == "options" && fd.Message() != nil && !fd.IsList() && emptied[v.Message()] && proto.Size(v.Message().Interface()) == 0 {
				m.Clear(fd)
			}
			return true
		})
		return nil
	})
	info := f.SourceCodeInfo
	if info == nil {
		return
	}
	kept := info.Location[:0]
	for _, loc := range info.Location {
		if resolves(f.ProtoReflect(), loc.Path) {
			kept = append(kept, loc)
		}
	}
	info.Location = kept
}

// resolves reports whether path leads to something that m has: a field that is
// set, and an element of a list that is long enough.
func resolves(m protoreflect.Message, path []int32) bool {
	for i := 0; i < len(path); i++ {
		fd := m.Descriptor().Fields().ByNumber(protoreflect.FieldNumber(path[i]))
		if fd == nil || !m.Has(fd) {
			return false
		}
		v := m.Get(fd)
		switch {
		case fd.IsList():
			i++
			if i == len(path) {
				return true // the list itself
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
