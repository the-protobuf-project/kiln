package graphql

import (
	"bytes"
	"encoding/json"
	"unicode/utf8"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// An introspection result is JSON. This file reads JSON into a tree whose
// nodes know their place in the text, which encoding/json does not give.

// jkind is what a JSON value is.
type jkind uint8

const (
	jNull jkind = iota
	jBool
	jNumber
	jString
	jArray
	jObject
)

// jnode is one JSON value. Its place is from start to end, in bytes.
type jnode struct {
	kind jkind
	// text is the string, with its escapes resolved, or the bool or the
	// number as written.
	text  string
	items []*jnode // of an array
	keys  []jmember
	start int
	end   int
}

// jmember is one member of an object.
type jmember struct {
	name string
	val  *jnode
}

// get returns the member key of an object: the last one, when it is there
// twice. It is nil for anything else, so that a missing step of a path is
// not an error.
func (n *jnode) get(key string) *jnode {
	if n == nil || n.kind != jObject {
		return nil
	}
	for i := len(n.keys) - 1; i >= 0; i-- {
		if n.keys[i].name == key {
			return n.keys[i].val
		}
	}
	return nil
}

// jparser reads one JSON document. After the first error it stops.
type jparser struct {
	file   *source.File
	src    []byte
	pos    int
	depth  int
	rep    *report
	failed bool
}

// parseJSON returns the tree of the document f, or nil after an error, which
// it reports.
func parseJSON(f *source.File, rep *report) *jnode {
	p := &jparser{file: f, src: f.Content, rep: rep}
	p.pos = len(bom) * btoi(bytes.HasPrefix(p.src, []byte(bom)))
	n := p.value()
	if n == nil {
		return nil
	}
	if p.skip(); p.pos < len(p.src) {
		return p.fail(p.pos, p.pos+1, "nothing can come after the JSON value")
	}
	return n
}

// btoi returns 1 for true and 0 for false.
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// fail reports a syntax error from a to b, and returns nil. Nothing is read
// after it.
func (p *jparser) fail(a, b int, format string, args ...any) *jnode {
	if !p.failed {
		sp := source.Span{File: p.file.Path, Start: p.file.Pos(a), End: p.file.Pos(min(b, len(p.src)))}
		p.rep.Errorf(CodeSyntax, sp, format, args...)
	}
	p.failed, p.pos = true, len(p.src)
	return nil
}

// skip moves past white space.
func (p *jparser) skip() {
	for p.pos < len(p.src) && bytes.IndexByte([]byte(" \t\r\n"), p.src[p.pos]) >= 0 {
		p.pos++
	}
}

// peek returns the byte at the position, or 0 at the end.
func (p *jparser) peek() byte {
	if p.pos < len(p.src) {
		return p.src[p.pos]
	}
	return 0
}

// value reads one value.
func (p *jparser) value() *jnode {
	p.skip()
	start := p.pos
	switch c := p.peek(); {
	case p.pos >= len(p.src):
		return p.fail(start, start, "a JSON value must come here, and this is the end of the file")
	case c == '{':
		return p.object()
	case c == '[':
		return p.array()
	case c == '"':
		return p.str()
	}
	for _, lit := range []string{"true", "false", "null"} {
		if bytes.HasPrefix(p.src[start:], []byte(lit)) {
			p.pos += len(lit)
			kind := jBool
			if lit == "null" {
				kind = jNull
			}
			return &jnode{kind: kind, text: lit, start: start, end: p.pos}
		}
	}
	for p.pos < len(p.src) && bytes.IndexByte([]byte("-+.eE0123456789"), p.src[p.pos]) >= 0 {
		p.pos++
	}
	if p.pos > start && json.Valid(p.src[start:p.pos]) {
		return &jnode{kind: jNumber, text: string(p.src[start:p.pos]), start: start, end: p.pos}
	}
	r, size := utf8.DecodeRune(p.src[start:])
	return p.fail(start, start+size, "a JSON value must come here, and this is %q", r)
}

// str reads a string.
func (p *jparser) str() *jnode {
	start := p.pos
	for p.pos++; ; p.pos++ {
		switch {
		case p.pos >= len(p.src):
			return p.fail(start, start+1, "this string is never closed")
		case p.src[p.pos] == '\\':
			p.pos++
		case p.src[p.pos] < 0x20:
			return p.fail(p.pos, p.pos+1, "a string cannot hold a line end or another control character")
		case p.src[p.pos] == '"':
			p.pos++
			var s string
			if err := json.Unmarshal(p.src[start:p.pos], &s); err != nil {
				return p.fail(start, p.pos, "this string is no JSON: %v", err)
			}
			return &jnode{kind: jString, text: s, start: start, end: p.pos}
		}
	}
}
