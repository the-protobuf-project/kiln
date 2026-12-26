package text

import (
	"encoding/hex"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// common handles the lines any node may have, doc and option, and reports
// whether ln was one of them. n must not be kept past the call.
func (b *builder) common(n *ir.Node, ln *line) bool {
	switch ln.key {
	case "doc":
		n.Comment = b.arg(ln, 0)
	case "option":
		o := ir.Option{Name: b.arg(ln, 0), Number: b.number(ln, 1)}
		if h := b.arg(ln, 2); h != "-" {
			raw, err := hex.DecodeString(h)
			if err != nil {
				b.errf(ln, "option value %q is not hex", h)
			}
			o.Raw = raw
		}
		n.Options = append(n.Options, o)
	default:
		return false
	}
	return true
}

// unknown reports a line that does not belong where it is.
func (b *builder) unknown(ln *line, in string) {
	b.errf(ln, "%q does not belong in a %s", ln.key, in)
}

// file builds one file and everything declared in it.
func (b *builder) file(ln *line) {
	id := len(b.m.Files)
	b.m.Files = append(b.m.Files, ir.File{Node: ir.Node{Name: b.arg(ln, 0), File: ir.FileID(id)}})
	for _, k := range ln.kids {
		f := &b.m.Files[id]
		switch k.key {
		case "package":
			f.Package = b.arg(k, 0)
		case "syntax":
			f.Syntax = b.arg(k, 0)
		case "edition":
			f.Edition = b.arg(k, 0)
		case "json_format":
			f.JSONFormat = b.arg(k, 0)
		case "import":
			b.imports = append(b.imports, pending{index: uint32(id), name: b.arg(k, 0), at: k})
		case "resource":
			b.resource(k, id, ir.Ref{})
		case "message":
			f.Messages = append(f.Messages, b.message(k, id, ir.Ref{}))
		case "enum":
			f.Enums = append(f.Enums, b.enum(k, id, ir.Ref{}))
		case "service":
			f.Services = append(f.Services, b.service(k, id))
		case "extension":
			f.Extensions = append(f.Extensions, b.extension(k, id, ir.Ref{}))
		default:
			if !b.common(&f.Node, k) {
				b.unknown(k, "file")
			}
		}
	}
}

// resource builds one resource, lists it in its file and returns its index.
// msg is the message it annotates, or the zero Ref.
func (b *builder) resource(ln *line, file int, msg ir.Ref) uint32 {
	r := ir.Resource{Node: ir.Node{Name: b.arg(ln, 0), File: ir.FileID(file)}, Message: msg}
	for _, k := range ln.kids {
		switch k.key {
		case "pattern":
			r.Patterns = append(r.Patterns, b.arg(k, 0))
		case "singular":
			r.Singular = b.arg(k, 0)
		case "plural":
			r.Plural = b.arg(k, 0)
		case "name_field":
			r.NameField = b.arg(k, 0)
		case "history":
			r.History = b.arg(k, 0)
		case "style":
			r.Style = append(r.Style, b.arg(k, 0))
		default:
			if !b.common(&r.Node, k) {
				b.unknown(k, "resource")
			}
		}
	}
	idx := uint32(len(b.m.Resources))
	b.m.Resources = append(b.m.Resources, r)
	b.m.Files[file].Resources = append(b.m.Files[file].Resources, idx)
	return idx
}

// service builds one service and its methods and returns its index.
func (b *builder) service(ln *line, file int) uint32 {
	idx := uint32(len(b.m.Services))
	s := ir.Service{Node: ir.Node{Name: b.arg(ln, 0), File: ir.FileID(file)}}
	s.Methods.Start = uint32(len(b.m.Methods))
	for _, k := range ln.kids {
		switch k.key {
		case "host":
			s.DefaultHost = b.arg(k, 0)
		case "scope":
			s.OAuthScopes = append(s.OAuthScopes, b.arg(k, 0))
		case "method":
			b.method(k, file, idx, s.Name)
			s.Methods.Len++
		default:
			if !b.common(&s.Node, k) {
				b.unknown(k, "service")
			}
		}
	}
	b.m.Services = append(b.m.Services, s)
	return idx
}

// method builds one method of the service at index parent.
func (b *builder) method(ln *line, file int, parent uint32, service string) {
	idx := uint32(len(b.m.Methods))
	m := ir.Method{Node: ir.Node{Name: join(service, b.arg(ln, 0)), File: ir.FileID(file)}, Parent: parent}
	for _, k := range ln.kids {
		switch k.key {
		case "input":
			m.ClientStreaming = b.message_(k, idx, &b.inputs)
		case "output":
			m.ServerStreaming = b.message_(k, idx, &b.outputs)
		case "http":
			h := ir.HTTPRule{Verb: b.arg(k, 0), Path: b.arg(k, 1)}
			b.pairs(k, 2, func(key, v string) bool {
				switch key {
				case "body":
					h.Body = v
				case "response_body":
					h.ResponseBody = v
				default:
					return false
				}
				return true
			})
			m.HTTP = append(m.HTTP, h)
		case "signature":
			sig := []string{}
			if s := b.arg(k, 0); s != "" {
				sig = strings.Split(s, ",")
			}
			m.Signatures = append(m.Signatures, sig)
		case "lro":
			l := &ir.LongRunning{}
			b.pairs(k, 0, func(key, v string) bool {
				switch key {
				case "response":
					l.ResponseType = v
				case "metadata":
					l.MetadataType = v
				default:
					return false
				}
				return true
			})
			m.LongRunning = l
		default:
			if !b.common(&m.Node, k) {
				b.unknown(k, "method")
			}
		}
	}
	b.m.Methods = append(b.m.Methods, m)
}

// message_ reads an input or output line, "[stream] .name", queues the
// name for resolving and reports whether the side streams.
func (b *builder) message_(ln *line, method uint32, queue *[]pending) bool {
	stream := len(ln.args) == 2 && ln.args[0] == "stream"
	name := b.arg(ln, len(ln.args)-1)
	if len(ln.args) == 0 || len(ln.args) > 2 || (len(ln.args) == 2 && !stream) || !strings.HasPrefix(name, ".") {
		b.errf(ln, "%s is written as \"%s [stream] .full.Name\"", ln.key, ln.key)
		return stream
	}
	*queue = append(*queue, pending{index: method, name: name[1:], at: ln})
	return stream
}
