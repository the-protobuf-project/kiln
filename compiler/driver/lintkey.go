package driver

import (
	"slices"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/lint"
	lintstore "github.com/the-protobuf-project/kiln/compiler/lint/store"
)

// lintKey returns the key of the lint result of res, and false when there is
// none because kiln cannot be found. It holds all that the rules can read:
// which kiln it is, the level of every rule, the edition, the configuration,
// whether built-in files carry their comments (by the flag, else by the
// configuration), the import paths and the roots
// in order, and the path and text of every
// file that was read, which covers the imports and the text that replaced
// a file. A descriptor set has no text, so its descriptors are in the key.
func lintKey(rules []lint.Rule, res *Result, opts Options, levels *lint.Levels) (lintstore.Key, bool) {
	b := lintstore.NewBuilder()
	if !b.Executable() {
		return lintstore.Key{}, false
	}
	for _, r := range rules {
		b.String(r.Code)
		b.Int(int(levels.Of(r)))
	}
	edition := opts.Edition
	if edition == 0 {
		edition = res.Config.Edition
	}
	b.Int(edition)
	if effectiveComments(res, opts) {
		b.Int(1)
	} else {
		b.Int(0)
	}
	b.Int(len(opts.ImportPaths))
	for _, p := range opts.ImportPaths {
		b.String(p)
	}
	b.Int(len(res.Roots))
	for _, r := range res.Roots {
		b.String(res.Module.Files[r].Name)
	}
	paths := res.Sources.Paths()
	b.Int(len(paths))
	for _, p := range paths {
		b.String(p)
		b.Bytes(res.Sources.Get(p).Content)
	}
	if !HasSource(opts.Inputs) {
		addDescriptors(b, res.Descriptors)
	}
	return b.Key(), true
}

// effectiveComments reports whether built-in files carried their comments in
// the build of res: as the flag said, or else as the configuration says.
func effectiveComments(res *Result, opts Options) bool {
	if opts.BuiltinComments != nil {
		return *opts.BuiltinComments
	}
	return res.Config.Builtins.Comments
}

// addDescriptors adds every descriptor of files and of what they import, as
// the encoding of its file, sorted by path.
func addDescriptors(b *lintstore.Builder, files []protoreflect.FileDescriptor) {
	seen := map[string]protoreflect.FileDescriptor{}
	var visit func(protoreflect.FileDescriptor)
	visit = func(f protoreflect.FileDescriptor) {
		if _, ok := seen[f.Path()]; ok {
			return
		}
		seen[f.Path()] = f
		for i := range f.Imports().Len() {
			visit(f.Imports().Get(i).FileDescriptor)
		}
	}
	for _, f := range files {
		visit(f)
	}
	paths := make([]string, 0, len(seen))
	for p := range seen {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	b.Int(len(paths))
	for _, p := range paths {
		data, _ := proto.MarshalOptions{Deterministic: true}.Marshal(protodesc.ToFileDescriptorProto(seen[p]))
		b.String(p)
		b.Bytes(data)
	}
}
