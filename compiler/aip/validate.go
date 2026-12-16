package aip

import (
	"math"
	"strconv"

	"google.golang.org/protobuf/encoding/protowire"
)

// The numbers below are the field numbers of buf/validate/validate.proto.
// They are read by hand so that kiln does not depend on generated code for
// one option.

// rulesOf maps a field of buf.validate.FieldRules to the number type whose
// rules it holds.
var rulesOf = map[protowire.Number]func(v uint64) string{
	1:  func(v uint64) string { return float(float64(math.Float32frombits(uint32(v))), 32) },
	2:  func(v uint64) string { return float(math.Float64frombits(v), 64) },
	3:  signed, // int32
	4:  signed, // int64
	5:  unsigned,
	6:  unsigned,
	7:  zigzag,
	8:  zigzag,
	9:  unsigned,
	10: unsigned,
	11: func(v uint64) string { return signed(uint64(int32(v))) }, // sfixed32
	12: signed,                                                    // sfixed64
}

func float(v float64, bits int) string { return strconv.FormatFloat(v, 'g', -1, bits) }
func signed(v uint64) string           { return strconv.FormatInt(int64(v), 10) }
func unsigned(v uint64) string         { return strconv.FormatUint(v, 10) }
func zigzag(v uint64) string           { return strconv.FormatInt(protowire.DecodeZigZag(v), 10) }

// each calls f with every field of the message in raw: num for a number in
// its wire form, or val for anything with a length. It returns false when
// raw is not wire format.
func each(raw []byte, f func(field protowire.Number, num uint64, val []byte)) bool {
	for len(raw) > 0 {
		field, typ, n := protowire.ConsumeTag(raw)
		if n < 0 {
			return false
		}
		raw = raw[n:]
		var num uint64
		var val []byte
		switch typ {
		case protowire.VarintType:
			num, n = protowire.ConsumeVarint(raw)
		case protowire.Fixed32Type:
			var v uint32
			v, n = protowire.ConsumeFixed32(raw)
			num = uint64(v)
		case protowire.Fixed64Type:
			num, n = protowire.ConsumeFixed64(raw)
		case protowire.BytesType:
			val, n = protowire.ConsumeBytes(raw)
		default:
			return false
		}
		if n < 0 {
			return false
		}
		raw = raw[n:]
		f(field, num, val)
	}
	return true
}

// limits reads the bounds out of an encoded buf.validate.FieldRules.
func limits(raw []byte) (Limits, bool) {
	var l Limits
	ok := true
	good := each(raw, func(field protowire.Number, _ uint64, val []byte) {
		if text := rulesOf[field]; text != nil {
			ok = each(val, func(rule protowire.Number, num uint64, _ []byte) { l.Value.set(rule, text(num)) }) && ok
			return
		}
		switch field {
		case 14: // string
			ok = each(val, func(rule protowire.Number, num uint64, _ []byte) {
				l.Length.set(rule, num, 2, 3, 19)
				l.Bytes.set(rule, num, 4, 5, 20)
			}) && ok
		case 15: // bytes
			ok = each(val, func(rule protowire.Number, num uint64, _ []byte) { l.Bytes.set(rule, num, 2, 3, 13) }) && ok
		case 18, 19: // repeated, map
			ok = each(val, func(rule protowire.Number, num uint64, inner []byte) {
				l.Items.set(rule, num, 1, 2, 0)
				if (field == 18 && rule == 4) || (field == 19 && rule == 5) {
					one, fine := limits(inner)
					if ok = ok && fine; one != (Limits{}) {
						l.Each = &one
					}
				}
			}) && ok
		}
	})
	return l, good && ok
}

// set applies rule to c, given the numbers of the rules that set the least,
// the most, and both at once.
func (c *Count) set(rule protowire.Number, v uint64, least, most, exact protowire.Number) {
	switch rule {
	case least:
		c.Min = v
	case most:
		c.Max, c.Bounded = v, true
	case exact:
		c.Min, c.Max, c.Bounded = v, v, true
	}
}

// set applies a const, lt, lte, gt or gte rule to i.
func (i *Interval) set(rule protowire.Number, v string) {
	switch rule {
	case 1:
		*i = Interval{Min: v, Max: v}
	case 2, 3:
		i.Max, i.MaxOpen = v, rule == 2
	case 4, 5:
		i.Min, i.MinOpen = v, rule == 4
	}
}
