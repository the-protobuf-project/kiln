package protoc_test

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// TestRequestEdition2024 checks that a plugin gets what edition 2024 adds, and
// the files that "import option" names, as protoc gives them.
func TestRequestEdition2024(t *testing.T) {
	req, err := protoc.Request(compile(t, map[string]string{
		"a.proto": `edition = "2024";
package lib;
import option "opts.proto";
message Book {
  option (note) = "for readers of the source";
  export message Page {}
}
local enum Kind { KIND_UNSPECIFIED = 0; }
`,
		"opts.proto": `edition = "2024";
package lib;
import "google/protobuf/descriptor.proto";
extend google.protobuf.MessageOptions {
  string note = 50001 [retention = RETENTION_SOURCE];
}
`,
	}, "a.proto"), "")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range req.ProtoFile {
		names = append(names, f.GetName())
	}
	if !slices.Equal(names, []string{"google/protobuf/descriptor.proto", "opts.proto", "a.proto"}) {
		t.Fatalf("files = %v", names)
	}
	f := req.ProtoFile[2]
	if f.GetEdition() != descriptorpb.Edition_EDITION_2024 || !slices.Equal(f.OptionDependency, []string{"opts.proto"}) || len(f.Dependency) != 0 {
		t.Errorf("a.proto: %v, imports %v and options %v", f.GetEdition(), f.Dependency, f.OptionDependency)
	}
	if v := f.MessageType[0].NestedType[0].GetVisibility(); v != descriptorpb.SymbolVisibility_VISIBILITY_EXPORT {
		t.Errorf("Page is %v", v)
	}
	if v := f.EnumType[0].GetVisibility(); v != descriptorpb.SymbolVisibility_VISIBILITY_LOCAL {
		t.Errorf("Kind is %v", v)
	}
	if proto.Size(f.MessageType[0].GetOptions()) != 0 {
		t.Errorf("proto_file keeps an option declared RETENTION_SOURCE: %v", f.MessageType[0].GetOptions())
	}
}
