package openapi

import (
	"math"
	"strconv"

	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// The graph holds how long, how many or how large a value may be as the option
// buf.validate.field, which is how protos say it and where the fact aip.bounds
// looks. So minLength becomes the same option that string.min_len is. The
// numbers are the field numbers of buf/validate/validate.proto.
const (
	validateName   = "buf.validate.field"
	validateNumber = 1159
)

// counted lists the keywords for how much of something there is, with the type
// that has it, the field of its rules, and the fields for the least and most.
var counted = []struct {
	min, max string
	fits     func(f *field) bool
	rules    protowire.Number
	least    protowire.Number
}{
	{"minLength", "maxLength", func(f *field) bool { return f.scalar == ir.String && f.card == ir.Optional }, 14, 2},
	{"minItems", "maxItems", func(f *field) bool { return f.card == ir.Repeated }, 18, 1},
	{"minProperties", "maxProperties", func(f *field) bool { return f.card == ir.Map }, 19, 1},
}

// numeric gives the field of the rules of each type of number.
var numeric = map[ir.Scalar]protowire.Number{
	ir.Float: 1, ir.Double: 2, ir.Int32: 3, ir.Int64: 4, ir.Uint32: 5, ir.Uint64: 6,
}

// bounds sets the option for what v says about the size of f, and reports what
// does not apply to its type.
func (c *compiler) bounds(f *field, v *view) {
	var raw []byte
	var first member
	keep := func(m member, rules protowire.Number, rule []byte) {
		if first.val == nil || m.at.Start.Before(first.at.Start) {
			first = m
		}
		// Two encodings of one message are its merged value.
		raw = protowire.AppendTag(raw, rules, protowire.BytesType)
		raw = protowire.AppendBytes(raw, rule)
	}
	for _, k := range counted {
		for i, key := range []string{k.min, k.max} {
			m, ok := v.words[key]
			if !ok {
				continue
			}
			n, whole := wholeNumber(m.val)
			if !whole || n < 0 || !k.fits(f) {
				c.rep.drop(m.at, key+" where it does not apply")
				continue
			}
			rule := protowire.AppendTag(nil, k.least+protowire.Number(i), protowire.VarintType)
			keep(m, k.rules, protowire.AppendVarint(rule, uint64(n)))
		}
	}
	for _, m := range limits(v) {
		rules := numeric[f.scalar]
		value, ok := encode(f.scalar, m.val)
		if rules == 0 || f.card != ir.Optional || !ok {
			c.rep.drop(m.at, m.key+" where it does not apply")
			continue
		}
		number := map[string]protowire.Number{"exclusiveMaximum": 2, "maximum": 3, "exclusiveMinimum": 4, "minimum": 5}[m.key]
		keep(m, rules, append(protowire.AppendTag(nil, number, wireType(f.scalar)), value...))
	}
	if raw != nil {
		f.options = append(f.options, ir.Option{Name: validateName, Number: validateNumber, Raw: raw, Span: first.span})
	}
}

// limits returns the bounds of a number, each with its limit. In OpenAPI 3.0
// exclusiveMinimum is true or false and says how to read minimum; in 3.1 it is
// a limit itself.
func limits(v *view) []member {
	var out []member
	for _, keys := range [][2]string{{"minimum", "exclusiveMinimum"}, {"maximum", "exclusiveMaximum"}} {
		limit, has := v.words[keys[0]]
		open, strict := v.words[keys[1]]
		if strict && open.val.kind != boolean {
			out = append(out, open)
		}
		if has && strict && open.val.text == "true" {
			limit.key = keys[1]
		}
		if has {
			out = append(out, limit)
		}
	}
	return out
}

// wholeNumber returns the value of n when it is a whole number.
func wholeNumber(n *node) (int64, bool) {
	if i, err := strconv.ParseInt(n.text, 10, 64); err == nil {
		return i, n.kind == number
	}
	f, err := strconv.ParseFloat(n.text, 64) // such as 10.0 or 1e3
	return int64(f), err == nil && n.kind == number && f == math.Trunc(f) && math.Abs(f) < 1<<53
}

// wireType returns how a number of type s is encoded.
func wireType(s ir.Scalar) protowire.Type {
	switch s {
	case ir.Float:
		return protowire.Fixed32Type
	case ir.Double:
		return protowire.Fixed64Type
	}
	return protowire.VarintType
}

// encode returns the limit n of a number of type s.
func encode(s ir.Scalar, n *node) ([]byte, bool) {
	switch s {
	case ir.Float, ir.Double:
		f, err := strconv.ParseFloat(n.text, 64)
		if s == ir.Float {
			return protowire.AppendFixed32(nil, math.Float32bits(float32(f))), err == nil
		}
		return protowire.AppendFixed64(nil, math.Float64bits(f)), err == nil
	case ir.Uint32, ir.Uint64:
		if u, err := strconv.ParseUint(n.text, 10, 64); err == nil {
			return protowire.AppendVarint(nil, u), true
		}
	}
	i, ok := wholeNumber(n)
	if i < 0 && (s == ir.Uint32 || s == ir.Uint64) {
		return nil, false
	}
	return protowire.AppendVarint(nil, uint64(i)), ok
}
