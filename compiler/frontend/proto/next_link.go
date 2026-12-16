package proto

import (
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// descriptors turns set, which the second compiler made, into the linked
// descriptors of the requested files.
func (c *nextCompiler) descriptors(set *descriptorpb.FileDescriptorSet, files []string) ([]protoreflect.FileDescriptor, error) {
	for _, f := range set.File {
		if text := c.rep.set.Get(f.GetName()); text != nil {
			columns(f.GetSourceCodeInfo(), text)
			inlineComments(f.GetSourceCodeInfo(), text)
		} else {
			f.SourceCodeInfo = nil // a file that is part of kiln
		}
	}
	// Every option is an unknown field so far. Linking needs the features.
	set, err := reread(set, protoregistry.GlobalTypes)
	if err != nil {
		return nil, err
	}
	linked, err := protodesc.NewFiles(set)
	if err != nil {
		return nil, err
	}
	// Now the options that the files themselves declare are known as well.
	if set, err = reread(set, types{dynamicpb.NewTypes(linked)}); err != nil {
		return nil, err
	}
	if linked, err = protodesc.NewFiles(set); err != nil {
		return nil, err
	}
	out := make([]protoreflect.FileDescriptor, len(files))
	for i, path := range files {
		if out[i], err = linked.FindFileByPath(path); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// optionTypes finds the type of an option.
type optionTypes interface {
	protoregistry.ExtensionTypeResolver
	protoregistry.MessageTypeResolver
}

// types finds the type of an option among those of this program, which is
// what readers of a descriptor expect, and then among those of the files.
type types struct{ *dynamicpb.Types }

// FindExtensionByNumber implements protoregistry.ExtensionTypeResolver.
func (t types) FindExtensionByNumber(message protoreflect.FullName, n protoreflect.FieldNumber) (protoreflect.ExtensionType, error) {
	if x, err := protoregistry.GlobalTypes.FindExtensionByNumber(message, n); err == nil {
		return x, nil
	}
	return t.Types.FindExtensionByNumber(message, n)
}

// reread encodes set and decodes it again with the options that known has.
func reread(set *descriptorpb.FileDescriptorSet, known optionTypes) (*descriptorpb.FileDescriptorSet, error) {
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(set)
	if err != nil {
		return nil, err
	}
	out := &descriptorpb.FileDescriptorSet{}
	return out, proto.UnmarshalOptions{Resolver: known}.Unmarshal(data, out)
}
