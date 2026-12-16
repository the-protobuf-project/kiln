package openapi

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// maxDepth is how deep a document may be nested. Everything that walks one
// calls itself, so there has to be an end.
const maxDepth = 1000

// yamlReader turns what the YAML library read into nodes.
type yamlReader struct {
	file *source.File
	src  []byte
	rep  *report
	// lines holds where each line starts. YAML ends a line at a few characters
	// that source.File does not.
	lines []int
	// done holds the node made of each anchor, and nil while it is being made.
	done map[*yaml.Node]*node
	bad  bool
}

// yamlLine finds the line in an error of the YAML library.
var yamlLine = regexp.MustCompile(`line (\d+): `)

// readYAML reads a YAML file. Problems are reported to rep, and then the
// result is nil.
func readYAML(f *source.File, rep *report) *node {
	y := &yamlReader{file: f, src: f.Content, rep: rep, lines: yamlLines(f.Content), done: map[*yaml.Node]*node{}}
	whole := source.Span{File: f.Path}
	if !utf8.Valid(f.Content) {
		rep.errorf(CodeSyntax, whole, "the file is not UTF-8 text")
		return nil
	}
	var top, next yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(f.Content))
	err := decode(dec, &top)
	if errors.Is(err, io.EOF) || err == nil && len(top.Content) == 0 {
		rep.errorf(CodeSyntax, whole, "the file is empty")
		return nil
	}
	if err == nil {
		if err = decode(dec, &next); err == nil {
			rep.errorf(CodeSyntax, y.point(y.offset(next.Line, next.Column)), "the file holds a second YAML document, and only one can be read")
			return nil
		}
	}
	if !errors.Is(err, io.EOF) {
		message := strings.TrimPrefix(err.Error(), "yaml: ")
		if m := yamlLine.FindStringSubmatch(message); m != nil {
			line, _ := strconv.Atoi(m[1])
			whole = y.point(y.offset(line, 1))
			message = strings.Replace(message, m[0], "", 1)
		}
		rep.errorf(CodeSyntax, whole, "this is not valid YAML: %s", message)
		return nil
	}
	n, _ := y.node(top.Content[0], 0)
	if y.bad {
		return nil
	}
	return n
}

// decode reads the next document. The library panics on some broken input.
func decode(dec *yaml.Decoder, into *yaml.Node) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return dec.Decode(into)
}

// The characters besides \r and \n that end a line in YAML, and the mark that
// can start a file.
var (
	nextLine      = []byte("\xc2\x85")
	lineSeparator = []byte("\xe2\x80\xa8")
	paraSeparator = []byte("\xe2\x80\xa9")
	byteOrderMark = []byte("\xef\xbb\xbf")
)

// yamlLines returns the offset of every line as YAML counts them.
func yamlLines(src []byte) []int {
	out := []int{len(src) - len(bytes.TrimPrefix(src, byteOrderMark))}
	for i := 0; i < len(src); i++ {
		switch rest := src[i:]; {
		case bytes.HasPrefix(rest, []byte("\r\n")), bytes.HasPrefix(rest, nextLine):
			i++
		case src[i] == '\r', src[i] == '\n':
		case bytes.HasPrefix(rest, lineSeparator), bytes.HasPrefix(rest, paraSeparator):
			i += 2
		default:
			continue
		}
		out = append(out, i+1)
	}
	return out
}

// offset converts a line and a column of the library, which count characters
// from one, to an offset.
func (y *yamlReader) offset(line, col int) int {
	if line < 1 || line > len(y.lines) {
		return len(y.src)
	}
	at := y.lines[line-1]
	for ; col > 1 && at < len(y.src); col-- {
		_, size := utf8.DecodeRune(y.src[at:])
		at += size
	}
	return at
}

// span returns the span between two offsets.
func (y *yamlReader) span(from, to int) source.Span {
	return source.Span{File: y.file.Path, Start: y.file.Pos(from), End: y.file.Pos(max(from, to))}
}

// point returns the span of the rest of the line after an offset.
func (y *yamlReader) point(from int) source.Span {
	end := from
	for end < len(y.src) && y.src[end] != '\n' {
		end++
	}
	return y.span(from, end)
}

// fail reports an error in the file.
func (y *yamlReader) fail(code string, at source.Span, format string, args ...any) {
	y.bad = true
	y.rep.errorf(code, at, format, args...)
}

// node converts n, and returns where it ends as it is written here: for an
// alias, the end of the alias.
func (y *yamlReader) node(n *yaml.Node, depth int) (*node, int) {
	start := y.offset(n.Line, n.Column)
	if n.Kind == yaml.AliasNode {
		end := min(start+1+len(n.Value), len(y.src))
		to := y.done[n.Alias]
		if to == nil {
			y.fail(CodeCycle, y.span(start, end), "*%s is inside of what it stands for", n.Value)
			return &node{span: y.span(start, end)}, end
		}
		return to, end
	}
	if depth > maxDepth {
		if !y.bad {
			y.fail(CodeSyntax, y.span(start, start), "the file is nested more than %d levels deep", maxDepth)
		}
		return &node{span: y.span(start, start)}, start
	}
	out := y.value(n, start, depth)
	if n.Anchor != "" {
		y.done[n] = out
	}
	return out, out.span.End.Offset
}
