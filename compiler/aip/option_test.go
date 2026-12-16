package aip

import (
	"testing"

	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// num returns field n holding v as a varint.
func num(n protowire.Number, v uint64) []byte {
	return protowire.AppendVarint(protowire.AppendTag(nil, n, protowire.VarintType), v)
}

// msg returns field n holding the fields in parts.
func msg(n protowire.Number, parts ...[]byte) []byte {
	var body []byte
	for _, p := range parts {
		body = append(body, p...)
	}
	return protowire.AppendBytes(protowire.AppendTag(nil, n, protowire.BytesType), body)
}

func TestLimits(t *testing.T) {
	fixed := protowire.AppendFixed64(protowire.AppendTag(nil, 4, protowire.Fixed64Type), 0x3fe0000000000000) // 0.5
	minus := ^uint64(4)                                                                                      // -5
	for _, c := range []struct {
		name string
		raw  []byte
		want string
	}{
		{"string", msg(14, num(2, 1), num(3, 128)), "length 1..128"},
		{"string exact, in bytes too", msg(14, num(19, 8), num(5, 64)), "length 8..8, bytes ..64"},
		{"bytes", msg(15, num(3, 16)), "bytes ..16"},
		{"int32", msg(3, num(5, 0), num(2, 10)), "value >= 0, < 10"},
		{"int64 below zero", msg(4, num(5, minus)), "value >= -5"},
		{"sint32", msg(7, num(4, protowire.EncodeZigZag(-3))), "value > -3"},
		{"double", msg(2, fixed), "value > 0.5"},
		{"const", msg(5, num(1, 7)), "value >= 7, <= 7"},
		{"list", msg(18, num(1, 1), num(2, 10), msg(4, msg(14, num(3, 40)))), "items 1..10, each (length ..40)"},
		{"map values", msg(19, num(2, 3), msg(5, msg(3, num(3, 9)))), "items ..3, each (value <= 9)"},
		{"no bounds", append(num(25, 1), msg(14, msg(6))...), "none"}, // required, and an empty pattern
	} {
		l, ok := limits(c.raw)
		if got := l.String(); !ok || got != c.want {
			t.Errorf("%s: %q (%v), want %q", c.name, got, ok, c.want)
		}
	}
	if _, ok := limits([]byte{0xff}); ok {
		t.Error("bytes that are not wire format were read")
	}
}

// annotate gives a field of f an option.
func (f *fixture) annotate(field, name string, raw []byte) {
	f.t.Helper()
	n := f.m.Node(f.ref(field))
	n.Options = append(n.Options, ir.Option{Name: name, Raw: raw, Span: n.Span})
}

func TestBounds(t *testing.T) {
	f := load(t, 0)
	f.annotate("Book.isbn", "buf.validate.field", msg(14, num(19, 13)))
	f.annotate("Book.shelf", "buf.validate.field", num(25, 1)) // required: no bound
	if v := fact.Get(f.q, Bounds, f.ref("Book.isbn")); v.Source != fact.Annotation || v.V.Length != (Count{13, 13, true}) {
		t.Errorf("isbn: %+v", v)
	}
	if v := fact.Get(f.q, Bounds, f.ref("Book.shelf")); v.Source != fact.Default || v.V != (Limits{}) {
		t.Errorf("shelf: %+v", v)
	}
	f.clean()
}

func TestSensitive(t *testing.T) {
	f := load(t, 0)
	f.annotate("Book.isbn", "debug_redact", []byte{1})
	f.annotate("Book.shelf", "debug_redact", []byte{0})
	for name, want := range map[string]bool{"Book.isbn": true, "Book.shelf": false, "Book.create_time": false} {
		if v := fact.Get(f.q, Sensitive, f.ref(name)); v.V != want {
			t.Errorf("%s: %+v", name, v)
		}
	}
	// ListBooksResponse holds books; GetBookRequest holds only a name.
	for name, want := range map[string]bool{"Book": true, "ListBooksResponse": true, "GetBookRequest": false} {
		if v := fact.Get(f.q, HoldsSensitive, f.ref(name)); v.V != want {
			t.Errorf("%s: %+v", name, v)
		}
	}
	f.clean()
}
