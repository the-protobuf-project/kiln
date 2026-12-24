package text

import (
	"slices"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// flags names what can be set in an ir.Encoding, in the order printed.
var flags = []struct {
	name string
	of   func(e *ir.Encoding) *bool
}{
	{"required", func(e *ir.Encoding) *bool { return &e.Required }},
	{"expanded", func(e *ir.Encoding) *bool { return &e.Expanded }},
	{"delimited", func(e *ir.Encoding) *bool { return &e.Delimited }},
	{"unverified", func(e *ir.Encoding) *bool { return &e.Unverified }},
}

// encodingText returns the names of what is set in e, joined by commas.
func encodingText(e ir.Encoding) string {
	var out []string
	for _, f := range flags {
		if *f.of(&e) {
			out = append(out, f.name)
		}
	}
	return strings.Join(out, ",")
}

// encodingOf reverses encodingText.
func encodingOf(v string) (e ir.Encoding, ok bool) {
	for _, name := range strings.Split(v, ",") {
		known := false
		for _, f := range flags {
			if f.name == name {
				*f.of(&e), known = true, true
			}
		}
		if !known {
			return e, false
		}
	}
	return e, true
}

// word returns w when on is set, and "" otherwise.
func word(w string, on bool) string {
	if on {
		return w
	}
	return ""
}

// pair returns "key=value" when value is set, and "" otherwise.
func pair(key, value string) string {
	return word(key+"="+value, value != "")
}

// value returns what follows "key=" in an argument of ln after the first,
// or "" when none starts so.
func (ln *line) value(key string) string {
	for _, arg := range ln.args[min(1, len(ln.args)):] {
		if v, ok := strings.CutPrefix(arg, key+"="); ok {
			return v
		}
	}
	return ""
}

// has reports whether w is an argument of ln after the first.
func (ln *line) has(w string) bool {
	return len(ln.args) > 1 && slices.Contains(ln.args[1:], w)
}

// defaultText returns the default of f as an argument, which can be the
// empty string, or "" when f has none.
func defaultText(f *ir.Field) string {
	if !f.HasDefault {
		return ""
	}
	return "default=" + atom(f.Default)
}

// jsonText returns what v is in JSON as an argument, or "" when that is its
// name.
func jsonText(v *ir.EnumValue) string {
	if !v.HasJSONName {
		return ""
	}
	return "json=" + atom(v.JSONName)
}

// numbers writes one line for each range.
func (p *printer) numbers(depth int, key string, list []ir.Numbers) {
	for _, r := range list {
		p.line(depth, key, strconv.Itoa(int(r.First)), strconv.Itoa(int(r.Last)))
	}
}

// reserved writes what a message or an enum sets aside.
func (p *printer) reserved(depth int, r *ir.Reserved) {
	p.numbers(depth, "reserved", r.Numbers)
	for _, name := range r.Names {
		p.line(depth, "reserved_name", atom(name))
	}
}

// extensions writes the extensions of list, each on one line like a field,
// but with its full name.
func (p *printer) extensions(depth int, list []uint32) {
	for _, i := range list {
		if !p.m.Has(ir.Ref{Kind: ir.KindExtension, Index: i}) {
			continue
		}
		x := &p.m.Extensions[i]
		extends := kv("extends", p.name(ir.Ref{Kind: ir.KindMessage, Index: x.Parent}))
		p.line(depth, append([]string{"extension", atom(x.Name)}, p.fieldWords(&x.Field, extends)...)...)
		p.node(depth+1, &x.Node)
	}
}

// reserved handles the lines that set numbers and names aside, and reports
// whether ln was one of them.
func (b *builder) reserved(r *ir.Reserved, ln *line) bool {
	switch ln.key {
	case "reserved":
		r.Numbers = append(r.Numbers, b.numbers(ln))
	case "reserved_name":
		r.Names = append(r.Names, b.arg(ln, 0))
	default:
		return false
	}
	return true
}

// numbers reads a range.
func (b *builder) numbers(ln *line) ir.Numbers {
	return ir.Numbers{First: b.number(ln, 0), Last: b.number(ln, 1)}
}

// extension builds one extension declared in scope and returns its index.
func (b *builder) extension(ln *line, file int, scope ir.Ref) uint32 {
	idx := uint32(len(b.m.Extensions))
	x := ir.Extension{Scope: scope}
	x.Name, x.File, x.Number = b.arg(ln, 0), ir.FileID(file), b.number(ln, 1)
	b.typ(ln, &x.Field, b.arg(ln, 2), ir.Ref{Kind: ir.KindExtension, Index: idx})
	extends := false
	b.pairs(ln, 3, func(key, v string) bool {
		if key == "extends" {
			b.extends = append(b.extends, pending{index: idx, name: v, at: ln})
			extends = true
			return true
		}
		return b.fieldPair(&x.Field, key, v)
	})
	if !extends {
		b.errf(ln, "extension %s does not say what it extends", x.Name)
	}
	for _, k := range ln.kids {
		if !b.common(&x.Node, k) {
			b.unknown(k, "extension")
		}
	}
	b.m.Extensions = append(b.m.Extensions, x)
	return idx
}
