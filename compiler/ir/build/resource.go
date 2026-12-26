package build

import (
	"strconv"

	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// resource decodes a google.api.ResourceDescriptor, adds it to the module
// and returns its index. msg is the message it annotates, or the zero Ref.
// A resource with no type, or with a type that another message of the package
// has, is reported and gives none.
func (b *builder) resource(file ir.FileID, msg ir.Ref, val []byte) uint32 {
	patterns := 0
	for w := (wire{buf: val}); w.next(); {
		if w.is(2) {
			patterns++
		}
	}
	r := ir.Resource{Message: msg}
	r.File = file
	if patterns > 0 {
		r.Patterns = make([]string, 0, patterns)
	}
	w := wire{buf: val}
	for w.next() {
		switch {
		case w.is(1):
			r.Name = w.str()
		case w.is(2):
			r.Patterns = append(r.Patterns, w.str())
		case w.is(5):
			r.Plural = w.str()
		case w.is(6):
			r.Singular = w.str()
		case w.is(3):
			r.NameField = w.str()
		case w.num == 4 && w.typ == protowire.VarintType:
			r.History = enumName(histories[:], w.varint())
		case w.num == 10:
			r.Style = appendStyles(r.Style, w)
		}
	}
	// Another package may declare the type too, as each version of an API
	// does, and so may a resource_definition.
	claim := b.m.Files[file].Package + "\x00" + r.Name
	_, taken := b.types[claim]
	switch {
	case w.bad:
		b.errorf(CodeOption, "a resource descriptor in %s is not valid wire format", b.path)
	case r.Name == "":
		b.errorf(CodeOption, "a resource descriptor in %s has no type", b.path)
	case taken && !msg.IsZero():
		b.errorf(CodeDuplicate, "two messages of package %s are the resource %s; the first is kept", b.m.Files[file].Package, r.Name)
	default:
		idx := uint32(len(b.m.Resources))
		b.m.Resources = append(b.m.Resources, r)
		if !msg.IsZero() {
			b.types[claim] = struct{}{}
			b.m.Messages[msg.Index].Resource = ir.Ref{Kind: ir.KindResource, Index: idx}
		}
		return idx
	}
	return none
}

// histories and styles name the values of google.api.ResourceDescriptor's
// enums History and Style by number.
var (
	histories = [...]string{"HISTORY_UNSPECIFIED", "ORIGINALLY_SINGLE_PATTERN", "FUTURE_MULTI_PATTERN"}
	styles    = [...]string{"STYLE_UNSPECIFIED", "DECLARATIVE_FRIENDLY"}
)

// enumName returns the name of value v, or its number for a value that
// google/api/resource.proto does not have.
func enumName(names []string, v uint64) string {
	if v < uint64(len(names)) {
		return names[v]
	}
	return strconv.FormatInt(int64(v), 10) // a negative int32 is sign-extended
}

// appendStyles adds the styles w is at, one varint or a packed list, to out.
func appendStyles(out []string, w wire) []string {
	switch w.typ {
	case protowire.VarintType:
		return append(out, enumName(styles[:], w.varint()))
	case protowire.BytesType:
		for b := w.val; len(b) > 0; {
			v, n := protowire.ConsumeVarint(b)
			if n < 0 {
				return out
			}
			out, b = append(out, enumName(styles[:], v)), b[n:]
		}
	}
	return out
}
