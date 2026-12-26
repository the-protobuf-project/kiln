package text

import (
	"encoding/hex"
	"slices"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Print returns the text form of m.
func Print(m *ir.Module) string {
	p := &printer{m: m}
	for i := range m.Files {
		p.file(&m.Files[i])
	}
	return p.b.String()
}

// PrintFiles returns the text form of only the listed files of m, in the
// order given. The result names types from other files, so it can be read
// but not parsed on its own.
func PrintFiles(m *ir.Module, files []ir.FileID) string {
	p := &printer{m: m}
	for _, id := range files {
		if int(id) < len(m.Files) {
			p.file(&m.Files[id])
		}
	}
	return p.b.String()
}

// printer accumulates the text of one module.
type printer struct {
	m *ir.Module
	b strings.Builder
}

// line writes one line at depth. Empty words are left out, so a caller can
// pass an optional argument without a branch.
func (p *printer) line(depth int, words ...string) {
	p.b.WriteString(strings.Repeat("  ", depth))
	first := true
	for _, w := range words {
		if w == "" {
			continue
		}
		if !first {
			p.b.WriteByte(' ')
		}
		p.b.WriteString(w)
		first = false
	}
	p.b.WriteByte('\n')
}

// kv returns key=value, or "" when value is empty.
func kv(key, value string) string {
	if value == "" {
		return ""
	}
	return key + "=" + atom(value)
}

// node writes the lines every kind of node may have: its comment and its
// options.
func (p *printer) node(depth int, n *ir.Node) {
	if n.Comment != "" {
		p.line(depth, "doc", strconv.Quote(n.Comment))
	}
	for _, o := range n.Options {
		raw := "-"
		if len(o.Raw) > 0 {
			raw = hex.EncodeToString(o.Raw)
		}
		p.line(depth, "option", atom(o.Name), strconv.Itoa(int(o.Number)), raw)
	}
}

// name returns the name of the node r points at, or "?" for a Ref that
// points at nothing, so a broken module still prints.
func (p *printer) name(r ir.Ref) string {
	if n := p.m.Node(r); n != nil {
		return n.Name
	}
	return "?"
}

// file writes one file and everything declared in it.
func (p *printer) file(f *ir.File) {
	p.line(0, "file", atom(f.Name))
	if f.Package != "" {
		p.line(1, "package", atom(f.Package))
	}
	if f.Syntax != "" {
		p.line(1, "syntax", atom(f.Syntax))
	}
	if f.Edition != "" {
		p.line(1, "edition", atom(f.Edition))
	}
	if f.JSONFormat != "" {
		p.line(1, "json_format", atom(f.JSONFormat))
	}
	for _, id := range f.Imports {
		public := ""
		if slices.Contains(f.Public, id) {
			public = "public"
		}
		p.line(1, "import", atom(p.name(ir.Ref{Kind: ir.KindFile, Index: uint32(id)})), public)
	}
	for _, id := range f.OptionImports {
		p.line(1, "import", atom(p.name(ir.Ref{Kind: ir.KindFile, Index: uint32(id)})), "option")
	}
	p.node(1, &f.Node)
	for _, i := range f.Resources {
		if p.m.Has(ir.Ref{Kind: ir.KindResource, Index: i}) && p.m.Resources[i].Message.IsZero() {
			p.resource(1, &p.m.Resources[i])
		}
	}
	for _, i := range f.Messages {
		p.message(1, i)
	}
	for _, i := range f.Enums {
		p.enum(1, i)
	}
	for _, i := range f.Services {
		p.service(1, i)
	}
	p.extensions(1, f.Extensions)
}

// resource writes one resource declaration.
func (p *printer) resource(depth int, r *ir.Resource) {
	p.line(depth, "resource", atom(r.Name))
	p.node(depth+1, &r.Node)
	for _, pat := range r.Patterns {
		p.line(depth+1, "pattern", atom(pat))
	}
	if r.Singular != "" {
		p.line(depth+1, "singular", atom(r.Singular))
	}
	if r.Plural != "" {
		p.line(depth+1, "plural", atom(r.Plural))
	}
	if r.NameField != "" {
		p.line(depth+1, "name_field", atom(r.NameField))
	}
	if r.History != "" {
		p.line(depth+1, "history", atom(r.History))
	}
	for _, s := range r.Style {
		p.line(depth+1, "style", atom(s))
	}
}

// service writes one service and its methods.
func (p *printer) service(depth int, i uint32) {
	if !p.m.Has(ir.Ref{Kind: ir.KindService, Index: i}) {
		return
	}
	s := &p.m.Services[i]
	p.line(depth, "service", atom(s.Name))
	p.node(depth+1, &s.Node)
	if s.DefaultHost != "" {
		p.line(depth+1, "host", atom(s.DefaultHost))
	}
	for _, scope := range s.OAuthScopes {
		p.line(depth+1, "scope", atom(scope))
	}
	for j := range int(s.Methods.Len) {
		if at := s.Methods.At(j); int(at) < len(p.m.Methods) {
			p.method(depth+1, &p.m.Methods[at])
		}
	}
}

// method writes one method.
func (p *printer) method(depth int, m *ir.Method) {
	p.line(depth, "method", atom(m.Short()))
	p.node(depth+1, &m.Node)
	stream := func(on bool) string {
		if on {
			return "stream"
		}
		return ""
	}
	p.line(depth+1, "input", stream(m.ClientStreaming), "."+p.name(m.Input))
	p.line(depth+1, "output", stream(m.ServerStreaming), "."+p.name(m.Output))
	for _, h := range m.HTTP {
		p.line(depth+1, "http", atom(h.Verb), atom(h.Path), kv("body", h.Body), kv("response_body", h.ResponseBody))
	}
	for _, sig := range m.Signatures {
		p.line(depth+1, "signature", atom(strings.Join(sig, ",")))
	}
	if l := m.LongRunning; l != nil {
		p.line(depth+1, "lro", kv("response", l.ResponseType), kv("metadata", l.MetadataType))
	}
}
