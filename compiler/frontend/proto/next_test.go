package proto

import (
	"context"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bufbuild/protocompile/protoutil"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// optionFields are the field numbers of "options" in the descriptors, by the
// message that has them.
var optionFields = map[protoreflect.FullName]int32{
	"google.protobuf.FileDescriptorProto": 8, "google.protobuf.DescriptorProto": 7,
	"google.protobuf.FieldDescriptorProto": 8, "google.protobuf.OneofDescriptorProto": 2,
	"google.protobuf.EnumDescriptorProto": 3, "google.protobuf.EnumValueDescriptorProto": 3,
	"google.protobuf.ServiceDescriptorProto": 3, "google.protobuf.MethodDescriptorProto": 4,
	"google.protobuf.DescriptorProto.ExtensionRange": 3,
}

// inOption reports whether path leads to or into an option. Compilers do not
// agree on which parts of one have a place.
func inOption(path []int32) bool {
	md := (&descriptorpb.FileDescriptorProto{}).ProtoReflect().Descriptor()
	for len(path) > 0 && md != nil {
		if optionFields[md.FullName()] == path[0] {
			return true
		}
		fd := md.Fields().ByNumber(protoreflect.FieldNumber(path[0]))
		path = path[1:]
		if fd == nil {
			return false
		}
		if fd.IsList() && len(path) > 0 {
			path = path[1:]
		}
		md = fd.Message()
	}
	return false
}

// places returns where each declaration of f is, with its comment.
func places(f *descriptorpb.FileDescriptorProto) map[string]string {
	out := map[string]string{}
	for _, loc := range f.GetSourceCodeInfo().GetLocation() {
		if key := fmt.Sprint(loc.Path); !inOption(loc.Path) && out[key] == "" {
			out[key] = fmt.Sprintf("%v %q", loc.Span, loc.GetLeadingComments())
		}
	}
	return out
}

// same fails the test unless a and b, two descriptors of one file, say the
// same and have every declaration in the same place.
func same(t *testing.T, a, b *descriptorpb.FileDescriptorProto) {
	t.Helper()
	was, now := places(a), places(b)
	for _, path := range slices.Sorted(maps.Keys(was)) {
		if was[path] != now[path] {
			t.Errorf("%s: %s is at %s, want %s", a.GetName(), path, now[path], was[path])
		}
	}
	plain := func(f *descriptorpb.FileDescriptorProto) *descriptorpb.FileDescriptorProto {
		data, err := proto.MarshalOptions{Deterministic: true}.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		out := &descriptorpb.FileDescriptorProto{}
		// With no types known, an option is compared as its bytes.
		if err := (proto.UnmarshalOptions{Resolver: new(protoregistry.Types)}).Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
		out.SourceCodeInfo = nil
		return out
	}
	if a, b := plain(a), plain(b); !proto.Equal(a, b) {
		t.Errorf("%s is\n%s\nwant\n%s", a.GetName(), prototext.Format(b), prototext.Format(a))
	}
}

// TestBothCompilers checks that files the first compiler reads come out of
// the second one the same.
func TestBothCompilers(t *testing.T) {
	for _, dir := range []string{"testdata/clean", "testdata/pair", "../../ir/build/testdata/syntaxes", "../../ir/build/testdata/spans", "../../ir/build/testdata/library"} {
		res, diags, err := runIn(dir)
		if err != nil || len(res.Files) == 0 {
			t.Fatalf("%s: %v, %v", dir, err, diags)
		}
		var names []string
		for _, f := range res.Files {
			names = append(names, f.Path())
		}
		rep := newReport(res.Sources)
		files, err := compileNext(context.Background(), names, &resolver{roots: []string{dir}, rep: rep})
		if err != nil || len(files) != len(names) {
			t.Fatalf("%s: %v, %v", dir, err, rep.list)
		}
		for i, f := range files {
			want := protoutil.ProtoFromFileDescriptor(res.Files[i])
			if f.Path() == "two.proto" {
				// Of a group, the second compiler has no place for the word
				// "group", and gives it as the place of the name. kiln uses
				// neither.
				want.SourceCodeInfo.Location = slices.DeleteFunc(want.SourceCodeInfo.Location, func(l *descriptorpb.SourceCodeInfo_Location) bool {
					return slices.Equal(l.Path, []int32{4, 0, 2, 10, 5}) || slices.Equal(l.Path, []int32{4, 0, 2, 10, 6})
				})
			}
			same(t, want, protoutil.ProtoFromFileDescriptor(f))
		}
	}
}

// TestProtoc checks edition 2024 against protoc, which defines it.
func TestProtoc(t *testing.T) {
	program, err := exec.LookPath("protoc")
	if err != nil {
		if os.Getenv("KILN_NEEDS_PROTOC") != "" {
			t.Fatal(err)
		}
		t.Skip("protoc is not installed")
	}
	const dir = "testdata/modern"
	res, diags, err := runIn(dir)
	if err != nil || len(res.Files) != 3 {
		t.Fatalf("%v, %v", err, diags)
	}
	out := filepath.Join(t.TempDir(), "set")
	args := []string{"-I", dir, "--include_source_info", "-o", out}
	for _, f := range res.Files {
		args = append(args, f.Path())
	}
	if text, err := exec.Command(program, args...).CombinedOutput(); err != nil {
		t.Fatalf("protoc, which must be 32 or later: %v\n%s", err, text)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(data, set); err != nil {
		t.Fatal(err)
	}
	for _, want := range set.File {
		i := slices.IndexFunc(res.Files, func(f protoreflect.FileDescriptor) bool { return f.Path() == want.GetName() })
		if i < 0 {
			t.Fatalf("no %s in %s", want.GetName(), strings.Join(args, " "))
		}
		charColumns(want.SourceCodeInfo, res.Sources.Get(want.GetName()))
		same(t, want, protoutil.ProtoFromFileDescriptor(res.Files[i]))
	}
}

// charColumns rewrites the columns of info, where protoc counts the bytes of a
// character, to count characters.
func charColumns(info *descriptorpb.SourceCodeInfo, f *source.File) {
	fix := func(line int32, col *int32) {
		bytes, chars := int32(0), int32(0)
		for _, r := range f.Line(int(line) + 1) {
			switch {
			case bytes >= *col:
				*col = chars
				return
			case r == '\t':
				bytes, chars = bytes+8-bytes%8, chars+8-chars%8
			default:
				bytes, chars = bytes+int32(utf8.RuneLen(r)), chars+1
			}
		}
		*col = chars
	}
	for _, loc := range info.GetLocation() {
		s := loc.Span
		fix(s[0], &s[1])
		fix(s[(len(s)-3)*2], &s[len(s)-1]) // the end is on the first line when there is no other
	}
}
