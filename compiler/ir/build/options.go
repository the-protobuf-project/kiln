package build

import (
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// owner says which kind of node an options message belongs to.
type owner uint8

const (
	ownFile owner = iota
	ownMessage
	ownField
	ownExtension
	ownEnum
	ownValue
	ownService
	ownMethod
	// ownOneof is a oneof; idx is its index in its message. None of its
	// options has a typed field in the IR.
	ownOneof
)

// optionsOf names the options message of each owner.
var optionsOf = [...]protoreflect.FullName{
	ownFile:    "google.protobuf.FileOptions",
	ownMessage: "google.protobuf.MessageOptions",
	ownField:   "google.protobuf.FieldOptions",
	// The options of an extension are those of a field, but none of them
	// has a typed field in the IR.
	ownExtension: "google.protobuf.FieldOptions",
	ownEnum:      "google.protobuf.EnumOptions",
	ownValue:     "google.protobuf.EnumValueOptions",
	ownService:   "google.protobuf.ServiceOptions",
	ownMethod:    "google.protobuf.MethodOptions",
	ownOneof:     "google.protobuf.OneofOptions",
}

// reading is the options message being read and the node it belongs to.
type reading struct {
	n    *ir.Node
	own  owner
	idx  uint32
	desc protoreflect.MessageDescriptor
	// unsorted is set when an option arrived after one with a higher number.
	unsorted bool
}

// options reads the options of node n, which is node idx of its kind. The
// typed options go to the typed fields of the node; the others go to
// n.Options, in field-number order.
//
// An options message holds an option in one of two ways: as a field it
// knows, standard or extension, or as an unknown field when the front end
// had no type for the extension. Both are turned into the same thing, a
// number and a value in wire format, and handled by record.
func (b *builder) options(n *ir.Node, opts protoreflect.ProtoMessage, own owner, idx uint32) {
	if opts == nil {
		return
	}
	set := opts.ProtoReflect()
	if !set.IsValid() {
		return
	}
	b.cur = reading{n: n, own: own, idx: idx, desc: set.Descriptor()}
	b.tmp = b.tmp[:0]
	set.Range(b.each)
	w := wire{buf: set.GetUnknown()}
	for w.next() {
		b.record(&w, nil)
	}
	if w.bad {
		b.errorf(CodeOption, "the options of %s hold unknown fields that are not valid wire format", n.Name)
	}
	if b.cur.unsorted {
		sortOptions(b.tmp)
	}
	n.Options = b.keepOptions(b.tmp)
}

// record handles one option value: w.num, w.typ and w.val. fd describes
// the option, or is nil when the value came from an unknown field.
func (b *builder) record(w *wire, fd protoreflect.FieldDescriptor) {
	cur := &b.cur
	if w.num >= firstTyped && b.typed(cur.own, cur.idx, cur.n, w) {
		return
	}
	num := int32(w.num)
	if len(b.tmp) > 0 && b.tmp[len(b.tmp)-1].Number > num {
		cur.unsorted = true
	}
	if fd != nil {
		// The value of a known field is already one element.
		b.tmp = append(b.tmp, ir.Option{Name: optionName(fd), Number: num, Raw: b.keep(w.val)})
		return
	}
	name, width := b.describe(cur.desc, w.num)
	if width == 0 || w.typ != protowire.BytesType {
		b.tmp = append(b.tmp, ir.Option{Name: name, Number: num, Raw: b.keep(w.val)})
		return
	}
	// A packed repeated option becomes one option per element, like an
	// unpacked one.
	for p := w.val; len(p) > 0; {
		n := width
		if width == 1 {
			_, n = protowire.ConsumeVarint(p)
		}
		if n <= 0 || n > len(p) {
			n = len(p)
		}
		b.tmp = append(b.tmp, ir.Option{Name: name, Number: num, Raw: b.keep(p[:n])})
		p = p[n:]
	}
}

// optionName returns the name an option is stored under: the field name
// for a standard option and the full name for an extension.
func optionName(fd protoreflect.FieldDescriptor) string {
	if fd.IsExtension() {
		return string(fd.FullName())
	}
	return string(fd.Name())
}

// describe names option num of the options message desc when it came from
// an unknown field: the full name of the extension when the module
// declares it, and "" otherwise. width is not zero when the option is
// repeated and its values can be packed: 4 or 8 for a fixed-width type and
// 1 for a varint.
func (b *builder) describe(desc protoreflect.MessageDescriptor, num protowire.Number) (name string, width int) {
	fd := b.exts[extKey{desc.FullName(), num}]
	if fd == nil {
		if fd = desc.Fields().ByNumber(num); fd == nil {
			return "", 0
		}
	}
	name = optionName(fd)
	if !fd.IsList() {
		return name, 0
	}
	switch fd.Kind() {
	case protoreflect.StringKind, protoreflect.BytesKind, protoreflect.MessageKind, protoreflect.GroupKind:
		return name, 0
	case protoreflect.Fixed32Kind, protoreflect.Sfixed32Kind, protoreflect.FloatKind:
		return name, 4
	case protoreflect.Fixed64Kind, protoreflect.Sfixed64Kind, protoreflect.DoubleKind:
		return name, 8
	}
	return name, 1
}

// sortOptions sorts list by number and keeps the elements of a repeated
// option in their order. A node has few options, so insertion sort is
// enough.
func sortOptions(list []ir.Option) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j-1].Number > list[j].Number; j-- {
			list[j-1], list[j] = list[j], list[j-1]
		}
	}
}
