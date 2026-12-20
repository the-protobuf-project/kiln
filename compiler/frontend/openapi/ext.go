package openapi

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// keeper is an object whose "x-" keys the graph may keep, and what it is
// called in a note.
type keeper struct {
	n    *node
	what string
}

// attach returns the "x-" keys of n for the node of the graph that n is the
// source of, in the order written, and remembers that they have a place. n may
// be nil. An object that is never attached keeps the note that its "x-" keys
// are dropped; see stray.
func (c *compiler) attach(n *node) []ir.SourceExtension {
	if n == nil || n.kind != object {
		return nil
	}
	c.attached[n] = true
	var out []ir.SourceExtension
	for _, m := range n.keys {
		if strings.HasPrefix(m.key, "x-") {
			out = append(out, ir.SourceExtension{Name: m.key, Value: compact(m.val), Span: m.span})
		}
	}
	return out
}

// stray reports the "x-" keys of the objects that scanned them and gave them
// to no node: those of a schema that is no message, no enum and no property,
// or of a tag that no operation uses.
func (c *compiler) stray() {
	for _, k := range c.keepers {
		if c.attached[k.n] {
			continue
		}
		for _, m := range k.n.members() {
			if strings.HasPrefix(m.key, "x-") {
				c.rep.Drop(m.at, m.key+" of "+k.what)
			}
		}
	}
}

// compact writes the value n as compact JSON, the one rule for every
// document. Text is a JSON string, true and false are themselves, and a key
// with no value is null. A number is written as it is when JSON allows it,
// else as the decimal that it stands for (0x1F is 31, .5 is 0.5, 1_000 is
// 1000); a number that has no decimal, such as .inf, is text. A list and an
// object keep the order written. An alias is the value it stands for, and one
// that holds itself is null where it comes round.
func compact(n *node) []byte {
	var b bytes.Buffer
	writeJSON(&b, n, map[*node]bool{})
	return b.Bytes()
}

// writeJSON adds the JSON of n to b. open holds the lists and objects that are
// being written.
func writeJSON(b *bytes.Buffer, n *node, open map[*node]bool) {
	switch n.kind {
	case null:
		b.WriteString("null")
	case boolean:
		b.WriteString(n.text)
	case number:
		b.WriteString(decimal(n.text))
	case text:
		b.Write(quote(n.text))
	case list, object:
		if open[n] {
			b.WriteString("null")
			return
		}
		open[n] = true
		defer delete(open, n)
		if n.kind == list {
			b.WriteByte('[')
			for i, one := range n.list {
				if i > 0 {
					b.WriteByte(',')
				}
				writeJSON(b, one, open)
			}
			b.WriteByte(']')
			return
		}
		b.WriteByte('{')
		for i, m := range n.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.Write(quote(m.key))
			b.WriteByte(':')
			writeJSON(b, m.val, open)
		}
		b.WriteByte('}')
	}
}

// quote returns s as a JSON string, with no escape for < > and &.
func quote(s string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return bytes.TrimRight(b.Bytes(), "\n")
}

// decimal returns the number written as s in JSON, or the string of s.
func decimal(s string) string {
	if json.Valid([]byte(s)) {
		return s
	}
	plain := strings.ReplaceAll(s, "_", "")
	if i, err := strconv.ParseInt(plain, 0, 64); err == nil {
		return strconv.FormatInt(i, 10)
	}
	if f, err := strconv.ParseFloat(plain, 64); err == nil && f-f == 0 {
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	return string(quote(s))
}
