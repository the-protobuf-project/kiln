package proto

import (
	"io/fs"
	"strings"
	"unicode/utf8"

	next "github.com/bufbuild/protocompile/experimental/source"
	"github.com/bufbuild/protocompile/experimental/source/length"
	"github.com/jhump/protoreflect/v2/protoprint"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// opener gives the second compiler the text of files. It finds them where the
// resolver does.
type opener struct{ r *resolver }

// Open implements the Opener of the second compiler. That one reads only
// text, so a file that is linked into this binary as a descriptor is printed.
func (o *opener) Open(path string) (*next.File, error) {
	file, err := o.r.read(path)
	if err != nil {
		return nil, err
	}
	if file != nil {
		return next.NewFile(path, string(file.Content)), nil
	}
	if f, err := next.WKTs().Open(path); err == nil {
		return f, nil
	}
	found, err := findBuiltin(path, false)
	if err != nil {
		return nil, fs.ErrNotExist
	}
	text, err := (&protoprint.Printer{}).PrintProtoToString(found.Desc)
	if err != nil {
		return nil, err
	}
	return next.NewFile(path, text), nil
}

// columns rewrites the columns of info to what the first compiler counts: a
// tab goes to the next multiple of eight, and every other character is one
// column. The second compiler has a tab go to a multiple of four, and counts how wide a
// terminal shows a character, so that a Chinese one is two.
func columns(info *descriptorpb.SourceCodeInfo, f *source.File) {
	content := string(f.Content)
	if isPlain(content) {
		return
	}
	file := next.NewFile(f.Path, content)
	lines := map[int32]map[int32]int32{}
	fix := func(line int32, col *int32) {
		known, ok := lines[line]
		if !ok {
			known = lineColumns(file, f, int(line)+1)
			lines[line] = known
		}
		if c, ok := known[*col]; ok {
			*col = c
		}
	}
	for _, loc := range info.GetLocation() {
		s := loc.Span
		if len(s) < 3 {
			continue
		}
		fix(s[0], &s[1])
		if len(s) == 3 {
			fix(s[0], &s[2])
		} else {
			fix(s[2], &s[3])
		}
	}
}

// lineColumns maps the columns the second compiler gives to line n, which
// counts from 1, to those of protoc. Both count from zero. It is nil for a
// line where they are the same.
func lineColumns(file *next.File, f *source.File, n int) map[int32]int32 {
	line := f.Line(n)
	if isPlain(line) {
		return nil
	}
	out := map[int32]int32{}
	start, col := f.At(n, 1).Offset, int32(0)
	for i, r := range line + "\n" {
		out[int32(file.Location(start+i, length.TermWidth).Column-1)] = col
		if r == '\t' {
			col += 8 - col%8
		} else {
			col++
		}
	}
	return out
}

// isPlain reports whether s holds only ASCII and no tab, so that every byte is
// one column.
func isPlain(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r == '\t' || r >= utf8.RuneSelf }) < 0
}
