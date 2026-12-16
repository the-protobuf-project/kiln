package text

import (
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// CodeSyntax is the code of every diagnostic Parse reports.
const CodeSyntax = "kiln::ir-text::syntax"

// Parse reads the text form in data and returns the Module it describes.
// name is the file name diagnostics point at. Every problem is reported to
// out as an error with the line it is on; if there is any, Parse returns
// nil.
func Parse(name string, data []byte, out diag.Sink) *ir.Module {
	b := &builder{m: &ir.Module{}, name: name, out: out, ok: true}
	for _, ln := range b.tree(data).kids {
		if ln.key != "file" {
			b.errf(ln, "want \"file\" at the top level, found %q", ln.key)
			continue
		}
		b.file(ln)
	}
	b.resolve()
	if !b.ok {
		return nil
	}
	return b.m
}

// line is one line of the text form and the lines indented under it.
type line struct {
	num  int      // 1-based line number
	key  string   // the keyword
	args []string // the arguments, still quoted as written
	kids []*line
}

// tree splits data into lines and nests them by indentation.
func (b *builder) tree(data []byte) *line {
	root := &line{}
	stack := []*line{root}
	for i, raw := range strings.Split(string(data), "\n") {
		text := strings.TrimLeft(raw, " ")
		if strings.TrimSpace(text) == "" || text[0] == '#' {
			continue
		}
		ln := &line{num: i + 1}
		indent := len(raw) - len(text)
		depth := indent / 2
		if indent%2 != 0 || depth > len(stack)-1 {
			b.errf(ln, "bad indentation: each level is two spaces, one level at a time")
			continue
		}
		ws, err := words(text)
		if err != nil {
			b.errf(ln, "%v", err)
			continue
		}
		ln.key, ln.args = ws[0], ws[1:]
		stack = stack[:depth+1]
		stack[depth].kids = append(stack[depth].kids, ln)
		stack = append(stack, ln)
	}
	return root
}

// words splits s at spaces, keeping a quoted string in one word.
func words(s string) ([]string, error) {
	var out []string
	for i := 0; i < len(s); {
		if s[i] == ' ' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] != ' ' {
			if s[j] != '"' {
				j++
				continue
			}
			q, err := strconv.QuotedPrefix(s[j:])
			if err != nil {
				return nil, strconv.ErrSyntax
			}
			j += len(q)
		}
		out = append(out, s[i:j])
		i = j
	}
	return out, nil
}

// builder turns the line tree into a Module. References by name are kept
// as pending and resolved once every node exists.
type builder struct {
	m    *ir.Module
	name string
	out  diag.Sink
	ok   bool

	imports []pending // file index, imported path
	types   []pending // field or extension index, type name
	extends []pending // extension index, extended message
	inputs  []pending // method index, request name
	outputs []pending // method index, response name
}

// pending is a reference to resolve later.
type pending struct {
	index uint32
	name  string
	at    *line
	// kind is the kind of node index is of, where there can be two.
	kind ir.Kind
}

// errf reports a problem on ln and marks the parse as failed.
func (b *builder) errf(ln *line, format string, args ...any) {
	b.ok = false
	span := source.Span{File: b.name, Start: source.Pos{Line: ln.num, Col: 1}}
	b.out.Report(diag.New(CodeSyntax, diag.Error, span, format, args...))
}

// arg returns argument i of ln, unquoted. A missing argument is reported.
func (b *builder) arg(ln *line, i int) string {
	if i >= len(ln.args) {
		b.errf(ln, "%s needs at least %d arguments", ln.key, i+1)
		return ""
	}
	return unquote(ln.args[i])
}

// number returns argument i of ln as a 32-bit integer.
func (b *builder) number(ln *line, i int) int32 {
	n, err := strconv.ParseInt(b.arg(ln, i), 10, 32)
	if err != nil && i < len(ln.args) {
		b.errf(ln, "%q is not a number", ln.args[i])
	}
	return int32(n)
}

// pairs calls set for each key=value argument of ln from position from on.
// set returns false for a key it does not know, which is reported.
func (b *builder) pairs(ln *line, from int, set func(key, value string) bool) {
	for i := from; i < len(ln.args); i++ {
		key, value, found := strings.Cut(ln.args[i], "=")
		if !found || !set(key, unquote(value)) {
			b.errf(ln, "%s does not take %q", ln.key, ln.args[i])
		}
	}
}
