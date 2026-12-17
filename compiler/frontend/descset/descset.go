// Package descset is the front end for descriptor sets: files that hold an
// encoded google.protobuf.FileDescriptorSet, as "kiln --emit=descriptors",
// "buf build" and "protoc --include_imports --descriptor_set_out" write them.
// Their names end in .binpb or .pb; the input "-" is a set read from stdin.
//
// Nothing is parsed. The descriptors are linked as they are, and the API graph
// is built from them as it is from protos. A set has no source text, so the
// graph has no spans and nothing can be fixed; comments come from the source
// code info, when the set has it.
//
// A set must hold every file that its files import. The files that no other
// file of the sets imports are the ones asked for, as the inputs are for
// protos, and so is every file in the package of one of them: protoc writes
// a set of an API with the files that import each other in it, which are no
// less asked for. The others, such as google/api, are only imported.
package descset

import (
	"context"
	"errors"
	"os"
	"slices"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Codes of the errors this front end reports.
const (
	// CodeRead is reported when an input cannot be read.
	CodeRead = "descriptors::read"
	// CodeDecode is reported when an input is no FileDescriptorSet.
	CodeDecode = "descriptors::decode"
	// CodeConflict is reported when two inputs hold different files with
	// the same path.
	CodeConflict = "descriptors::conflict"
	// CodeMissing is reported when a file imports one that no input holds.
	CodeMissing = "descriptors::missing-import"
	// CodeLink is reported when the descriptors do not link.
	CodeLink = "descriptors::link"
)

// ErrFailed is returned by Compile when an error was reported.
var ErrFailed = errors.New("descset: the descriptor sets do not compile")

// Result is what Compile produced.
type Result struct {
	// Files holds the linked descriptors of the files that were asked for,
	// sorted by path. What they import is reached through them.
	Files []protoreflect.FileDescriptor
}

// Stdin is the input that stands for stdin: its set is given to Compile in
// replace, as the command line read it.
const Stdin = "-"

// stdinName is what a problem with stdin names as its place.
const stdinName = "<stdin>"

// Compile reads and links the descriptor sets at inputs. A set in replace,
// by its input, is used instead of reading the file; that is how Stdin is
// given. The Result is never nil. The error is nil, ErrFailed, or the
// context's.
func Compile(ctx context.Context, inputs []string, replace map[string][]byte, out diag.Sink) (*Result, error) {
	res := &Result{}
	set, ok := read(inputs, replace, out)
	if err := ctx.Err(); err != nil {
		return res, err
	}
	if !ok || !complete(set, out) {
		return res, ErrFailed
	}
	files, err := protodesc.NewFiles(set)
	if err != nil {
		out.Report(diag.New(CodeLink, diag.Error, source.Span{File: display(inputs[0])}, "the descriptors do not link: %v", err))
		return res, ErrFailed
	}
	for _, name := range roots(set) {
		fd, err := files.FindFileByPath(name)
		if err != nil {
			return res, err
		}
		res.Files = append(res.Files, fd)
	}
	return res, nil
}

// display returns how a problem names the input path.
func display(path string) string {
	if path == Stdin {
		return stdinName
	}
	return path
}

// read returns the files of every input, each path once.
func read(inputs []string, replace map[string][]byte, out diag.Sink) (*descriptorpb.FileDescriptorSet, bool) {
	all := &descriptorpb.FileDescriptorSet{}
	from := map[string]int{}
	ok := true
	for _, input := range inputs {
		path := display(input)
		data, given := replace[input]
		var err error
		if !given {
			data, err = os.ReadFile(input)
		}
		if err != nil {
			out.Report(diag.New(CodeRead, diag.Error, source.Span{File: path}, "%v", err))
			ok = false
			continue
		}
		var set descriptorpb.FileDescriptorSet
		if err := proto.Unmarshal(data, &set); err != nil {
			out.Report(diag.New(CodeDecode, diag.Error, source.Span{File: path}, "this is no FileDescriptorSet: %v", err))
			ok = false
			continue
		}
		for _, f := range set.File {
			i, seen := from[f.GetName()]
			switch {
			case !seen:
				from[f.GetName()] = len(all.File)
				all.File = append(all.File, f)
			case !proto.Equal(all.File[i], f):
				out.Report(diag.New(CodeConflict, diag.Error, source.Span{File: path}, "%s is not the same as in an input before it", f.GetName()))
				ok = false
			}
		}
	}
	return all, ok
}

// complete reports every import that set does not hold, and whether there
// was none.
func complete(set *descriptorpb.FileDescriptorSet, out diag.Sink) bool {
	held := map[string]bool{}
	for _, f := range set.File {
		held[f.GetName()] = true
	}
	ok := true
	for _, f := range set.File {
		for _, dep := range slices.Concat(f.Dependency, f.OptionDependency) {
			if !held[dep] {
				out.Report(diag.New(CodeMissing, diag.Error, source.Span{File: f.GetName()}, "%s imports %s, which the descriptor sets do not hold", f.GetName(), dep).
					WithHelp("write the set with the files it imports: protoc --include_imports, or kiln --emit=descriptors"))
				ok = false
			}
		}
	}
	return ok
}

// roots returns the paths of the files of set that no file of it imports,
// and of the files in their packages, sorted.
func roots(set *descriptorpb.FileDescriptorSet) []string {
	imported := map[string]bool{}
	for _, f := range set.File {
		for _, dep := range slices.Concat(f.Dependency, f.OptionDependency) {
			imported[dep] = true
		}
	}
	asked := map[string]bool{}
	for _, f := range set.File {
		if !imported[f.GetName()] {
			asked[f.GetPackage()] = true
		}
	}
	var out []string
	for _, f := range set.File {
		if !imported[f.GetName()] || asked[f.GetPackage()] {
			out = append(out, f.GetName())
		}
	}
	slices.Sort(out)
	return out
}
