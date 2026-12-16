package build

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// span converts a location to a span, or to the zero span when the text
// of the file is not known or the location does not fit it.
func (s *spanner) span(loc *protoreflect.SourceLocation) source.Span {
	if s.cols == nil {
		return source.Span{}
	}
	return s.cols.Span(loc.StartLine, loc.StartColumn, loc.EndLine, loc.EndColumn)
}

// comment returns a leading comment as the IR holds it: without the one
// space that follows the comment marker on each line, and without the
// newline at the end.
func comment(c string) string {
	c = strings.TrimSuffix(c, "\n")
	if !strings.Contains(c, "\n ") {
		return strings.TrimPrefix(c, " ")
	}
	var out strings.Builder
	out.Grow(len(c))
	for c != "" {
		line, rest, more := strings.Cut(c, "\n")
		out.WriteString(strings.TrimPrefix(line, " "))
		if more {
			out.WriteByte('\n')
		}
		c = rest
	}
	return out.String()
}
