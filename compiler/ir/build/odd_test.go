package build

import (
	"strings"
	"testing"
	"testing/fstest"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

func TestEmptyAndNilInput(t *testing.T) {
	for _, files := range [][]protoreflect.FileDescriptor{nil, {nil}, {nil, nil}} {
		m := Module(files, nil, nil)
		if m == nil || len(m.Files) != 0 {
			t.Fatalf("Module(%v) = %+v", files, m)
		}
		verify(t, m)
	}
}

// relink sends files through their descriptor protos and links them again
// with the Go runtime. Extensions that types does not know come back as
// unknown fields; with the global registry the google.api options come
// back as generated types instead.
func relink(t *testing.T, files []protoreflect.FileDescriptor, types proto.UnmarshalOptions) []protoreflect.FileDescriptor {
	t.Helper()
	set := &descriptorpb.FileDescriptorSet{}
	seen := map[string]bool{}
	var walk func(fd protoreflect.FileDescriptor)
	walk = func(fd protoreflect.FileDescriptor) {
		if seen[fd.Path()] {
			return
		}
		seen[fd.Path()] = true
		for i := range fd.Imports().Len() {
			walk(fd.Imports().Get(i).FileDescriptor)
		}
		set.File = append(set.File, protodesc.ToFileDescriptorProto(fd))
	}
	for _, fd := range files {
		walk(fd)
	}
	// Without Deterministic the fields of a dynamic message are written in
	// map order, and the option bytes would change from run to run.
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	fresh := &descriptorpb.FileDescriptorSet{}
	if err := types.Unmarshal(data, fresh); err != nil {
		t.Fatal(err)
	}
	linked, err := protodesc.NewFiles(fresh)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]protoreflect.FileDescriptor, len(files))
	for i, fd := range files {
		if out[i], err = linked.FindFileByPath(fd.Path()); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// TestOptionRepresentations builds each fixture from descriptors that hold
// their extensions in the three ways a front end may: dynamic types (what
// protocompile gives), unknown fields, and generated types.
func TestOptionRepresentations(t *testing.T) {
	ways := map[string]proto.UnmarshalOptions{
		"unknown fields":  {Resolver: (*protoregistry.Types)(nil)},
		"generated types": {Resolver: protoregistry.GlobalTypes},
	}
	for _, tc := range fixtures {
		files, set := fixture(t, tc.dir, tc.files...)
		want := mustBuild(t, files, set)
		for name, types := range ways {
			got := mustBuild(t, relink(t, files, types), set)
			if text.Print(got) != text.Print(want) {
				t.Errorf("%s with %s:\n%s", tc.dir, name, own(got))
			}
			for k := ir.KindFile; k <= ir.KindResource; k++ {
				for i := range want.Count(k) {
					r := ir.Ref{Kind: k, Index: uint32(i)}
					a, b := want.Node(r), got.Node(r)
					if a.Span != b.Span || a.NameSpan != b.NameSpan || a.Comment != b.Comment {
						t.Errorf("%s with %s: %s %s differs in spans or comment", tc.dir, name, k, a.Name)
					}
					for j := range a.Options {
						if a.Options[j].Span != b.Options[j].Span {
							t.Errorf("%s with %s: option %s of %s moved", tc.dir, name, a.Options[j].Name, a.Name)
						}
					}
				}
			}
		}
	}
}

// codes builds files and returns the codes reported, after checking that
// each is an error under kiln::ir-build:: and that the module verifies.
func codes(t *testing.T, fsys fstest.MapFS, names ...string) (*ir.Module, []string) {
	t.Helper()
	files, set := compile(t, fsys, names...)
	var c diag.Collector
	m := Module(files, set, &c)
	var out []string
	for _, d := range c.All() {
		if d.Severity != diag.Error || !strings.HasPrefix(d.Code, "kiln::ir-build::") {
			t.Errorf("unexpected diagnostic %v", d)
		}
		out = append(out, d.Code)
	}
	verify(t, m)
	return m, out
}

func TestDuplicateResource(t *testing.T) {
	const head = "syntax = \"proto3\";\nimport \"google/api/resource.proto\";\n"
	fsys := fstest.MapFS{
		"a.proto": {Data: []byte(head + `package a;
message Book { option (google.api.resource) = {type: "x.com/Book" pattern: "books/{book}"}; }`)},
		"b.proto": {Data: []byte(head + `package b;
option (google.api.resource_definition) = {type: "x.com/Book" pattern: "b/{b}"};
option (google.api.resource_definition) = {type: "x.com/Pen" pattern: "pens/{pen}"};
option (google.api.resource_definition) = {pattern: "no-type"};`)},
	}
	m, got := codes(t, fsys, "a.proto", "b.proto")
	if len(got) != 2 || got[0] != CodeOption || got[1] != CodeDuplicate {
		t.Fatalf("codes = %v", got)
	}
	r, _ := m.Resource("x.com/Book")
	if res := m.Resources[r.Index]; res.Message.IsZero() || res.Patterns[0] != "books/{book}" {
		t.Errorf("the first declaration was not kept: %+v", res)
	}
	pen, _ := m.Resource("x.com/Pen")
	b, _ := m.FileByPath("b.proto")
	if res := m.Files[b.Index].Resources; len(res) != 1 || res[0] != pen.Index {
		t.Errorf("resources of b.proto = %v", res)
	}
	if got := m.Sources.Get("b.proto").Text(m.Node(pen).Span); !strings.Contains(got, "x.com/Pen") || strings.Contains(got, "x.com/Book") {
		t.Errorf("span of the second definition covers %q", got)
	}
}

// TestShadowedNumber checks that an extension which reuses the number of
// a typed option is kept as an ordinary option, not decoded as a resource.
func TestShadowedNumber(t *testing.T) {
	fsys := fstest.MapFS{"a.proto": {Data: []byte(`syntax = "proto3";
package a;
import "google/protobuf/descriptor.proto";
extend google.protobuf.MessageOptions { string label = 1053; }
message M { option (label) = "hello"; }`)}}
	m, got := codes(t, fsys, "a.proto")
	_, n := lookup(t, m, "a.M")
	if len(got) != 0 || len(m.Resources) != 0 || len(n.Options) != 1 || n.Options[0].Name != "a.label" || string(n.Options[0].Raw) != "hello" {
		t.Fatalf("codes = %v, resources = %v, options = %+v", got, m.Resources, n.Options)
	}
}

// TestUnresolved builds a file whose import and types were never linked.
func TestUnresolved(t *testing.T) {
	str, msg := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, ".gone.Thing"
	fdp := &descriptorpb.FileDescriptorProto{
		Name: proto.String("a.proto"), Package: proto.String("a"), Syntax: proto.String("proto3"),
		Dependency: []string{"gone.proto"},
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("M"), Field: []*descriptorpb.FieldDescriptorProto{{
			Name: proto.String("thing"), Number: proto.Int32(1), Type: &str, TypeName: &msg,
			Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
		}}}},
		Service: []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("S"), Method: []*descriptorpb.MethodDescriptorProto{{
			Name: proto.String("Do"), InputType: &msg, OutputType: proto.String(".a.M"),
		}}}},
	}
	fd, err := protodesc.FileOptions{AllowUnresolvable: true}.New(fdp, &protoregistry.Files{})
	if err != nil {
		t.Fatal(err)
	}
	var c diag.Collector
	m := Module([]protoreflect.FileDescriptor{fd}, nil, &c)
	all := c.All()
	if len(all) != 3 || len(m.Files) != 1 || len(m.Fields) != 1 || len(m.Methods) != 1 {
		t.Fatalf("diagnostics = %v, module = %+v", all, m)
	}
	for _, d := range all {
		if d.Code != CodeUnresolved || d.Severity != diag.Error || d.Span.File != "a.proto" {
			t.Errorf("diagnostic = %v", d)
		}
	}
}
