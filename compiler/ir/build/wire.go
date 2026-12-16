package build

import "google.golang.org/protobuf/encoding/protowire"

// wire reads the fields of one encoded message, one after the other:
//
//	for w := (wire{buf: data}); w.next(); {
//		// w.num, w.typ and w.val describe one field
//	}
type wire struct {
	buf []byte
	num protowire.Number
	typ protowire.Type
	// val is the value without its tag: the varint or the fixed-width
	// bytes as encoded, the bytes of a length-delimited value without
	// their length, or the fields of a group without its end tag.
	val []byte
	// bad is set when the bytes are not a valid message. next then
	// returns false.
	bad bool
}

// next moves to the next field and reports whether there is one.
func (w *wire) next() bool {
	if len(w.buf) == 0 || w.bad {
		return false
	}
	num, typ, n := protowire.ConsumeTag(w.buf)
	if n < 0 {
		w.bad = true
		return false
	}
	size := protowire.ConsumeFieldValue(num, typ, w.buf[n:])
	if size < 0 {
		w.bad = true
		return false
	}
	val := w.buf[n : n+size]
	w.buf = w.buf[n+size:]
	switch typ {
	case protowire.BytesType:
		val, _ = protowire.ConsumeBytes(val)
	case protowire.StartGroupType:
		val, _ = protowire.ConsumeGroup(num, val)
	}
	w.num, w.typ, w.val = num, typ, val
	return true
}

// is reports whether the current field has number num and holds a string,
// bytes or a message.
func (w *wire) is(num protowire.Number) bool {
	return w.num == num && w.typ == protowire.BytesType
}

// str returns the current value as a string.
func (w *wire) str() string { return string(w.val) }

// varint returns the current value as a varint.
func (w *wire) varint() uint64 {
	v, n := protowire.ConsumeVarint(w.val)
	if n < 0 {
		return 0
	}
	return v
}
