package lsp

import (
	"bytes"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// declared returns the innermost declaration of the document whose span holds
// offset, and whether offset is on its name. ok is false when there is none.
func (v *view) declared(offset int) (r ir.Ref, onName, ok bool) {
	size := -1
	for _, k := range ir.Kinds() {
		if k == ir.KindFile {
			continue
		}
		for i := range v.m.Count(k) {
			at := ir.Ref{Kind: k, Index: uint32(i)}
			n := v.m.Node(at)
			s := n.Span
			if n.File != v.file || s.File != v.name || !s.IsValid() || offset < s.Start.Offset || offset > s.End.Offset {
				continue
			}
			if size < 0 || s.End.Offset-s.Start.Offset < size {
				size, r, ok = s.End.Offset-s.Start.Offset, at, true
				name := n.NameSpan
				onName = name.IsValid() && name.Start.Offset <= offset && offset <= name.End.Offset
			}
		}
	}
	return r, onName, ok
}

// target returns the node that the text at offset names, and the bytes that
// name it: a declaration's own name, a type name, the path of an import, or a
// resource type in a string.
func (v *view) target(offset int) (r ir.Ref, start, end int, ok bool) {
	if v.m == nil {
		return ir.Ref{}, 0, 0, false
	}
	inner, onName, inside := v.declared(offset)
	if s, e, found := quoted(v.text, offset); found {
		text := string(v.text[s:e])
		line := v.text[bytes.LastIndexByte(v.text[:s], '\n')+1 : s]
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("import")) {
			r, ok = v.m.FileByPath(text)
			return r, s, e, ok
		}
		if pkg := v.m.Files[v.file].Package; len(v.m.ResourcesOf(text)) > 0 {
			r, ok = v.m.ResourceFrom(text, pkg)
			return r, s, e, ok
		}
		return ir.Ref{}, 0, 0, false
	}
	s, e := word(v.text, offset)
	if s == e {
		return ir.Ref{}, 0, 0, false
	}
	if inside && onName {
		return inner, s, e, true
	}
	scope := v.m.Files[v.file].Package
	if inside {
		scope = v.m.Node(inner).Name
	}
	r, ok = v.resolve(string(v.text[s:e]), scope)
	return r, s, e, ok
}

// resolve finds what name means where scope is the full name of the place it
// is written in. As in protobuf, the innermost scope that has the name wins.
func (v *view) resolve(name, scope string) (ir.Ref, bool) {
	if full, ok := strings.CutPrefix(name, "."); ok {
		return v.m.Lookup(full)
	}
	for {
		full := name
		if scope != "" {
			full = scope + "." + name
		}
		if r, ok := v.m.Lookup(full); ok {
			return r, true
		}
		if scope == "" {
			return ir.Ref{}, false
		}
		scope = scope[:max(strings.LastIndexByte(scope, '.'), 0)]
	}
}

// word returns the start and end of the name, which can have dots, around
// offset in text.
func word(text []byte, offset int) (start, end int) {
	isName := func(b byte) bool {
		return b == '_' || b == '.' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	start, end = min(offset, len(text)), min(offset, len(text))
	for start > 0 && isName(text[start-1]) {
		start--
	}
	for end < len(text) && isName(text[end]) {
		end++
	}
	for end > start && text[end-1] == '.' {
		end--
	}
	return start, end
}

// quoted returns the start and end of the text of the string around offset,
// without its quotes. A string ends with its line.
func quoted(text []byte, offset int) (start, end int, ok bool) {
	offset = min(offset, len(text))
	first := bytes.LastIndexByte(text[:offset], '\n') + 1
	last := len(text)
	if i := bytes.IndexByte(text[offset:], '\n'); i >= 0 {
		last = offset + i
	}
	open := -1
	for i := first; i < last; i++ {
		switch c := text[i]; {
		case open >= 0 && c == '\\':
			i++
		case open >= 0 && c == text[open]:
			if open < offset && offset <= i {
				return open + 1, i, true
			}
			open = -1
		case open < 0 && (c == '"' || c == '\''):
			open = i
		case open < 0 && c == '/' && i+1 < last && text[i+1] == '/':
			return 0, 0, false // the rest is a comment
		}
	}
	return 0, 0, false
}
