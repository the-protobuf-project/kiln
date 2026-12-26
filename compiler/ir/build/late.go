package build

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// late runs once every file is built, for what needs the whole module: the
// messages that operation_info names, and the checks of google.api.http.
func (b *builder) late() {
	for i := range b.m.Services {
		s := &b.m.Services[i]
		pkg := b.m.Files[s.File].Package
		b.path = b.m.Files[s.File].Name
		for j := range s.Methods.Len {
			x := &b.m.Methods[s.Methods.At(int(j))]
			if lr := x.LongRunning; lr != nil {
				lr.Response, lr.Metadata = b.lookup(pkg, lr.ResponseType), b.lookup(pkg, lr.MetadataType)
			}
		}
		b.checkHTTP(s)
	}
}

// lookup returns the message that name refers to from package pkg, as
// protobuf resolves a type name: a name with a leading dot is a full name;
// any other is looked for in pkg, then in each package that encloses it,
// and last as written. It returns the zero Ref when there is none.
func (b *builder) lookup(pkg, name string) ir.Ref {
	if name == "" {
		return ir.Ref{}
	}
	if full, ok := strings.CutPrefix(name, "."); ok {
		return b.messageNamed(full)
	}
	for scope := pkg; scope != ""; {
		if r := b.messageNamed(scope + "." + name); !r.IsZero() {
			return r
		}
		dot := strings.LastIndexByte(scope, '.')
		if dot < 0 {
			break
		}
		scope = scope[:dot]
	}
	return b.messageNamed(name)
}

// messageNamed returns the message with full name name, or the zero Ref.
func (b *builder) messageNamed(name string) ir.Ref {
	if idx, ok := b.msgs[protoreflect.FullName(name)]; ok && idx != none {
		return ir.Ref{Kind: ir.KindMessage, Index: idx}
	}
	return ir.Ref{}
}
