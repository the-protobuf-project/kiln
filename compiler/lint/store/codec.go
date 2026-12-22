package store

import (
	"errors"
	"fmt"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// errShort is returned for a value that ends before it should, or that
// counts more than it holds.
var errShort = errors.New("the value is cut short")

// writer builds the bytes of a value. Numbers are varints and text is its
// length and then its bytes, so any bytes survive, which JSON would not keep.
type writer struct{ b []byte }

// uvarint adds n.
func (w *writer) uvarint(n uint64) {
	for n >= 0x80 {
		w.b = append(w.b, byte(n)|0x80)
		n >>= 7
	}
	w.b = append(w.b, byte(n))
}

// int adds n, which may be negative.
func (w *writer) int(n int) { w.uvarint(uint64(n)<<1 ^ uint64(n>>63)) }

// str adds s.
func (w *writer) str(s string) {
	w.uvarint(uint64(len(s)))
	w.b = append(w.b, s...)
}

// reader takes values from bytes that a writer made. After the first fault
// it returns zero values and keeps err.
type reader struct {
	b   []byte
	err error
}

// uvarint takes a number.
func (r *reader) uvarint() uint64 {
	var n uint64
	for shift := uint(0); shift < 64; shift += 7 {
		if len(r.b) == 0 {
			r.err = errShort
			return 0
		}
		c := r.b[0]
		r.b = r.b[1:]
		n |= uint64(c&0x7f) << shift
		if c < 0x80 {
			return n
		}
	}
	r.err = errShort
	return 0
}

// int takes a number that may be negative.
func (r *reader) int() int {
	n := r.uvarint()
	return int(n>>1) ^ -int(n&1)
}

// str takes text.
func (r *reader) str() string {
	n := r.uvarint()
	if r.err != nil || n > uint64(len(r.b)) {
		r.err = errShort
		return ""
	}
	s := string(r.b[:n])
	r.b = r.b[n:]
	return s
}

// putList adds a list. A nil list and an empty one stay apart.
func putList[T any](w *writer, list []T, one func(*writer, T)) {
	if list == nil {
		w.uvarint(0)
		return
	}
	w.uvarint(uint64(len(list)) + 1)
	for _, v := range list {
		one(w, v)
	}
}

// getList takes a list. Each element takes at least a byte, which bounds
// what a bad count can allocate.
func getList[T any](r *reader, one func(*reader) T) []T {
	n := r.uvarint()
	if r.err != nil || n == 0 {
		return nil
	}
	if n-1 > uint64(len(r.b)) {
		r.err = errShort
		return nil
	}
	list := make([]T, n-1)
	for i := range list {
		list[i] = one(r)
	}
	return list
}

// Encode returns ds as bytes that Decode turns back into the same value.
func Encode(ds []diag.Diagnostic) []byte {
	var w writer
	putList(&w, ds, putDiagnostic)
	return w.b
}

// Decode returns the diagnostics that Encode made data from.
func Decode(data []byte) ([]diag.Diagnostic, error) {
	r := reader{b: data}
	ds := getList(&r, getDiagnostic)
	switch {
	case r.err != nil:
		return nil, fmt.Errorf("store: %w", r.err)
	case len(r.b) != 0:
		return nil, errors.New("store: the value has bytes after its end")
	}
	return ds, nil
}

// putSpan adds s.
func putSpan(w *writer, s source.Span) {
	w.str(s.File)
	for _, p := range [...]source.Pos{s.Start, s.End} {
		w.int(p.Line)
		w.int(p.Col)
		w.int(p.Offset)
	}
}

// getSpan takes a span.
func getSpan(r *reader) (s source.Span) {
	s.File = r.str()
	for _, p := range [...]*source.Pos{&s.Start, &s.End} {
		p.Line, p.Col, p.Offset = r.int(), r.int(), r.int()
	}
	return s
}

// putDiagnostic adds d.
func putDiagnostic(w *writer, d diag.Diagnostic) {
	w.str(d.Code)
	w.uvarint(uint64(d.Severity))
	w.str(d.Message)
	putSpan(w, d.Span)
	putList(w, d.Labels, func(w *writer, l diag.Label) { putSpan(w, l.Span); w.str(l.Message) })
	putList(w, d.Notes, (*writer).str)
	w.str(d.Help)
	w.str(d.URL)
	putList(w, d.Suggestions, func(w *writer, s diag.Suggestion) {
		w.str(s.Message)
		putList(w, s.Edits, func(w *writer, e diag.Edit) { putSpan(w, e.Span); w.str(e.NewText) })
		w.uvarint(uint64(s.Applicability))
	})
}

// getDiagnostic takes a diagnostic.
func getDiagnostic(r *reader) (d diag.Diagnostic) {
	d.Code = r.str()
	d.Severity = diag.Severity(r.uvarint())
	d.Message = r.str()
	d.Span = getSpan(r)
	d.Labels = getList(r, func(r *reader) diag.Label { return diag.Label{Span: getSpan(r), Message: r.str()} })
	d.Notes = getList(r, (*reader).str)
	d.Help = r.str()
	d.URL = r.str()
	d.Suggestions = getList(r, func(r *reader) (s diag.Suggestion) {
		s.Message = r.str()
		s.Edits = getList(r, func(r *reader) diag.Edit { return diag.Edit{Span: getSpan(r), NewText: r.str()} })
		s.Applicability = diag.Applicability(r.uvarint())
		return s
	})
	return d
}
