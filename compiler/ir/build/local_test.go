package build

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
)

// TestLocal checks what is local when nothing says so, for each edition and
// each default a file can choose.
func TestLocal(t *testing.T) {
	type features = descriptorpb.FeatureSet_VisibilityFeature_DefaultSymbolVisibility
	for _, tc := range []struct {
		edition     descriptorpb.Edition
		chosen      features
		top, nested bool
	}{
		{descriptorpb.Edition_EDITION_2023, 0, false, false},
		{descriptorpb.Edition_EDITION_2024, 0, false, true},
		{descriptorpb.Edition_EDITION_2024, descriptorpb.FeatureSet_VisibilityFeature_EXPORT_ALL, false, false},
		{descriptorpb.Edition_EDITION_2024, descriptorpb.FeatureSet_VisibilityFeature_EXPORT_TOP_LEVEL, false, true},
		{descriptorpb.Edition_EDITION_2024, descriptorpb.FeatureSet_VisibilityFeature_LOCAL_ALL, true, true},
		{descriptorpb.Edition_EDITION_2024, descriptorpb.FeatureSet_VisibilityFeature_STRICT, true, true},
	} {
		file := &descriptorpb.FileDescriptorProto{
			Name: proto.String("a.proto"), Syntax: proto.String("editions"), Edition: tc.edition.Enum(),
			MessageType: []*descriptorpb.DescriptorProto{{
				Name: proto.String("Top"),
				NestedType: []*descriptorpb.DescriptorProto{
					{Name: proto.String("Unset")},
					{Name: proto.String("Exported"), Visibility: descriptorpb.SymbolVisibility_VISIBILITY_EXPORT.Enum()},
					{Name: proto.String("Local"), Visibility: descriptorpb.SymbolVisibility_VISIBILITY_LOCAL.Enum()},
				},
			}},
		}
		if tc.chosen != 0 {
			file.Options = &descriptorpb.FileOptions{Features: &descriptorpb.FeatureSet{DefaultSymbolVisibility: tc.chosen.Enum()}}
		}
		fd, err := protodesc.NewFile(file, nil)
		if err != nil {
			t.Fatal(err)
		}
		top := fd.Messages().Get(0)
		in := top.Messages()
		if local(top) != tc.top || local(in.Get(0)) != tc.nested || local(in.Get(1)) || !local(in.Get(2)) {
			t.Errorf("%v %v: top %t, nested %t, exported %t, local %t", tc.edition, tc.chosen, local(top), local(in.Get(0)), local(in.Get(1)), local(in.Get(2)))
		}
	}
}
