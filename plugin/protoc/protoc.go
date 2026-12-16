// Package protoc runs protoc plugins: programs named protoc-gen-NAME that
// read a CodeGeneratorRequest and write a CodeGeneratorResponse.
//
// This is how kiln uses the official generators for messages and gRPC
// stubs. They get descriptors, level 0 of the IR, exactly as protoc would
// give them. kiln's own plugins never read descriptors; they read the API
// graph and facts.
package protoc

import (
	"fmt"

	"github.com/bufbuild/protocompile/options"
	"github.com/bufbuild/protocompile/protoutil"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// Files returns the descriptors of roots and of every file they import, each
// once, with a file always after the files it imports. Source info is kept
// where the file has it.
func Files(roots []protoreflect.FileDescriptor) []*descriptorpb.FileDescriptorProto {
	var out []*descriptorpb.FileDescriptorProto
	seen := map[string]bool{}
	var visit func(f protoreflect.FileDescriptor)
	visit = func(f protoreflect.FileDescriptor) {
		if f.IsPlaceholder() || seen[f.Path()] {
			return
		}
		seen[f.Path()] = true
		lists := []protoreflect.FileImports{f.Imports()}
		// Files imported with "import option" are sent too, as protoc does.
		// protoreflect.FileDescriptor has no method for them.
		if o, ok := f.(interface {
			OptionImports() protoreflect.FileImports
		}); ok {
			lists = append(lists, o.OptionImports())
		}
		for _, imports := range lists {
			for i := range imports.Len() {
				visit(imports.Get(i).FileDescriptor)
			}
		}
		out = append(out, protoutil.ProtoFromFileDescriptor(f))
	}
	for _, f := range roots {
		visit(f)
	}
	return out
}

// DescriptorSet returns roots and everything they import as an encoded
// google.protobuf.FileDescriptorSet, which buf and protoc can read. The
// same input gives the same bytes.
func DescriptorSet(roots []protoreflect.FileDescriptor) ([]byte, error) {
	return proto.MarshalOptions{Deterministic: true}.Marshal(&descriptorpb.FileDescriptorSet{File: Files(roots)})
}

// Request returns the request that asks a generator for the code of roots.
// param is the generator's parameter string, such as
// "paths=source_relative". As in protoc, options that are declared to be
// kept only in source are left out of proto_file and kept in
// source_file_descriptors.
func Request(roots []protoreflect.FileDescriptor, param string) (*pluginpb.CodeGeneratorRequest, error) {
	req := &pluginpb.CodeGeneratorRequest{}
	if param != "" {
		req.Parameter = proto.String(param)
	}
	wanted := map[string]bool{}
	for _, f := range roots {
		wanted[f.Path()] = true
		req.FileToGenerate = append(req.FileToGenerate, f.Path())
	}
	for _, f := range Files(roots) {
		stripped, err := options.StripSourceRetentionOptionsFromFile(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.GetName(), err)
		}
		req.ProtoFile = append(req.ProtoFile, stripped)
		if wanted[f.GetName()] {
			req.SourceFileDescriptors = append(req.SourceFileDescriptors, f)
		}
	}
	return req, nil
}
