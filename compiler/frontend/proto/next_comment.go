package proto

import (
	"strings"

	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// inlineComments adds the comments that are on the line of what they are
// about, as in
//
//	/* The name. */ string name = 1;
//
// protoc and the first compiler give them to the declaration, and the second
// compiler leaves them out. info has the columns that columns gives it.
func inlineComments(info *descriptorpb.SourceCodeInfo, f *source.File) {
	content := string(f.Content)
	if !strings.Contains(content, "*/") {
		return
	}
	// Parts of a declaration can start where it does. The declaration is the
	// one with the shortest path.
	first := map[[2]int32]*descriptorpb.SourceCodeInfo_Location{}
	for _, loc := range info.GetLocation() {
		if len(loc.Path) == 0 || len(loc.Span) < 3 {
			continue
		}
		at := [2]int32{loc.Span[0], loc.Span[1]}
		if old := first[at]; old == nil || len(loc.Path) < len(old.Path) {
			first[at] = loc
		}
	}
	cols := source.NewColumns(f)
	for at, loc := range first {
		if loc.LeadingComments != nil {
			continue
		}
		start := cols.Span(int(at[0]), int(at[1]), int(at[0]), int(at[1])).Start
		if text, ok := commentBefore(content[:start.Offset]); ok {
			loc.LeadingComments = &text
		}
	}
}

// commentBefore returns the text of the block comment that before ends with,
// as protoc writes it. ok is false when there is none, or when something else
// is on the line the comment starts on: it may then be about that.
func commentBefore(before string) (text string, ok bool) {
	before, ok = strings.CutSuffix(strings.TrimRight(before, " \t"), "*/")
	open := strings.LastIndex(before, "/*")
	if !ok || open < 0 {
		return "", false
	}
	line := before[strings.LastIndexByte(before[:open], '\n')+1 : open]
	if strings.Trim(line, " \t") != "" {
		return "", false
	}
	lines := strings.Split(before[open+2:], "\n")
	for i, l := range lines[1:] {
		lines[i+1] = strings.TrimPrefix(strings.TrimLeft(l, " \t\r\v\f"), "*")
	}
	return strings.Join(lines, "\n"), true
}
