package aip

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Limits says what the value of a field may be, as far as buf.validate
// bounds it. The zero Limits bounds nothing.
type Limits struct {
	// Length bounds the characters of a string.
	Length Count
	// Bytes bounds the bytes of a string or of a bytes value.
	Bytes Count
	// Items bounds the elements of a list or the entries of a map.
	Items Count
	// Value bounds a number.
	Value Interval
	// Each bounds every element of a list or every value of a map. It is
	// nil when they have no bounds.
	Each *Limits
}

// Count bounds how many of something there are.
type Count struct {
	Min uint64
	// Max is the most allowed. It means something only when Bounded.
	Max     uint64
	Bounded bool
}

// Interval bounds a number. Min and Max are decimal text, which is exact for
// every number type, or "" for no bound.
type Interval struct {
	Min, Max string
	// MinOpen and MaxOpen say the bound itself is not allowed.
	MinOpen, MaxOpen bool
}

// MarshalJSON writes the bounds that are set, such as {"min":2,"max":10}. A
// max of 0 is written, since it is not the same as no max.
func (c Count) MarshalJSON() ([]byte, error) {
	out := map[string]uint64{}
	if c.Min > 0 {
		out["min"] = c.Min
	}
	if c.Bounded {
		out["max"] = c.Max
	}
	return json.Marshal(out)
}

// String returns c as "2..10", "2.." or "..10", or "" when it bounds nothing.
func (c Count) String() string {
	var lo, hi string
	if c.Min > 0 {
		lo = strconv.FormatUint(c.Min, 10)
	}
	if c.Bounded {
		hi = strconv.FormatUint(c.Max, 10)
	}
	if lo == "" && hi == "" {
		return ""
	}
	return lo + ".." + hi
}

// String returns i as ">= 0, < 10", or "" when it bounds nothing.
func (i Interval) String() string {
	var out []string
	add := func(op, v string, open bool) {
		if v == "" {
			return
		}
		if !open {
			op += "="
		}
		out = append(out, op+" "+v)
	}
	add(">", i.Min, i.MinOpen)
	add("<", i.Max, i.MaxOpen)
	return strings.Join(out, ", ")
}

// String returns the bounds that are set, such as "length 1..128", or "none".
func (l Limits) String() string {
	var out []string
	add := func(name, v string) {
		if v != "" {
			out = append(out, name+" "+v)
		}
	}
	add("length", l.Length.String())
	add("bytes", l.Bytes.String())
	add("items", l.Items.String())
	add("value", l.Value.String())
	if l.Each != nil {
		add("each", "("+l.Each.String()+")")
	}
	if len(out) == 0 {
		return "none"
	}
	return strings.Join(out, ", ")
}

// Bounds is how long, how many or how large the value of a field may be:
// what its buf.validate.field option says. A field without one is not
// bounded. Rules that bound nothing, such as patterns, are not here.
var Bounds = &fact.Key[Limits]{
	ID: "aip.bounds", Kind: ir.KindField,
	Annotation: func(m *ir.Module, r ir.Ref) (Limits, source.Span, bool) {
		o, ok := option(m, r, "buf.validate.field")
		if !ok {
			return Limits{}, source.Span{}, false
		}
		l, ok := limits(o.Raw)
		return l, o.Span, ok && l != Limits{}
	},
}
