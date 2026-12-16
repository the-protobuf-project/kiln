package build

import (
	"sort"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// order collects roots and every file they import into b.files, sorted by
// depth and then by path. The depth of a file is zero when it imports
// nothing and otherwise one more than the greatest depth of its imports,
// so an import always sorts before its importer.
func (b *builder) order(roots []protoreflect.FileDescriptor) {
	index := map[string]int{}
	var all []protoreflect.FileDescriptor
	stack := append([]protoreflect.FileDescriptor(nil), roots...)
	for len(stack) > 0 {
		fd := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !usable(fd) {
			continue
		}
		if _, seen := index[fd.Path()]; seen {
			continue
		}
		index[fd.Path()] = len(all)
		all = append(all, fd)
		imported(fd, func(imp protoreflect.FileDescriptor) { stack = append(stack, imp) })
	}
	// The stack pops in an order that depends on roots. Sorting by path
	// first makes everything that follows independent of it.
	sort.SliceStable(all, func(i, j int) bool { return all[i].Path() < all[j].Path() })
	for i, fd := range all {
		index[fd.Path()] = i
	}
	depth := make([]int, len(all))
	for i := range depth {
		depth[i] = -1
	}
	order := make([]int, len(all))
	for i := range all {
		order[i] = i
		depthOf(i, all, index, depth)
	}
	sort.SliceStable(order, func(i, j int) bool { return depth[order[i]] < depth[order[j]] })
	b.files = make([]protoreflect.FileDescriptor, len(all))
	b.fileIDs = make(map[string]ir.FileID, len(all))
	for at, i := range order {
		b.files[at] = all[i]
		b.fileIDs[all[i].Path()] = ir.FileID(at)
	}
}

// usable reports whether fd is a real file: not nil and not the
// placeholder a linker leaves for an import it could not find.
func usable(fd protoreflect.FileDescriptor) bool {
	return fd != nil && !fd.IsPlaceholder()
}

// visiting marks a file whose depth is being computed. Linked descriptors
// have no import cycles; the mark keeps a broken set from recursing forever.
const visiting = -2

// depthOf returns the depth of file i and stores it in depth.
func depthOf(i int, all []protoreflect.FileDescriptor, index map[string]int, depth []int) int {
	if depth[i] == visiting {
		return 0
	}
	if depth[i] >= 0 {
		return depth[i]
	}
	depth[i] = visiting
	d := 0
	imported(all[i], func(imp protoreflect.FileDescriptor) {
		if !usable(imp) {
			return
		}
		if j, ok := index[imp.Path()]; ok {
			d = max(d, depthOf(j, all, index, depth)+1)
		}
	})
	depth[i] = d
	return d
}

// imports sets the files fd imports on f, in the order written. An import
// that is not in the module is reported and left out.
func (b *builder) imports(f *ir.File, fd protoreflect.FileDescriptor) {
	options := optionImports(fd)
	for i := range options.Len() {
		// One that is not there is allowed: only its options are unknown.
		if id, ok := b.fileIDs[options.Get(i).Path()]; ok {
			f.OptionImports = append(f.OptionImports, id)
		}
	}
	imports := fd.Imports()
	if imports.Len() == 0 {
		return
	}
	out := b.takeFiles(imports.Len())
	for i := range imports.Len() {
		imp := imports.Get(i).FileDescriptor
		if imp == nil {
			b.errorf(CodeUnresolved, "import %d of %s has no descriptor", i, b.path)
			continue
		}
		id, ok := b.fileIDs[imp.Path()]
		if !ok || !usable(imp) {
			b.errorf(CodeUnresolved, "%s imports %s, which was not compiled", b.path, imp.Path())
			continue
		}
		out = append(out, id)
		if imports.Get(i).IsPublic {
			f.Public = append(f.Public, id)
		}
	}
	f.Imports = out
}
