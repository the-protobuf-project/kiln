package store

import (
	"reflect"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// span returns a span in file with every number set.
func span(file string, n int) source.Span {
	return source.Span{File: file, Start: source.Pos{Line: n, Col: n + 1, Offset: n + 2}, End: source.Pos{Line: n, Col: n + 9, Offset: n + 10}}
}

// full returns a diagnostic with every part set, including text that is not
// UTF-8.
func full() diag.Diagnostic {
	d := diag.New("core::0131::x", diag.Error, span("a.proto", 3), "bad \xff %d", 7).
		WithLabel(span("b.proto", 4), "here").WithLabel(source.Span{}, "").
		WithNote("one").WithNote("").WithHelp("do %s", "this").
		WithSuggestion(diag.Replace("fix", span("a.proto", 5), "new\x00text", diag.MaybeIncorrect)).
		WithSuggestion(diag.Suggestion{Message: "none", Edits: []diag.Edit{}, Applicability: diag.HasPlaceholders})
	d.URL = "https://linter.aip.dev/131"
	return d
}

func TestRoundTrip(t *testing.T) {
	neg := diag.New("kiln::x", diag.Note, source.Span{Start: source.Pos{Line: -1, Col: -300, Offset: 1 << 40}}, "")
	for name, in := range map[string][]diag.Diagnostic{
		"nil":    nil,
		"empty":  {},
		"one":    {full()},
		"many":   {full(), {}, neg, full()},
		"parts":  {{Labels: []diag.Label{}, Notes: []string{}, Suggestions: []diag.Suggestion{}}, {Notes: []string{"a"}}},
		"severe": {{Severity: diag.Warning}, {Severity: diag.Error}},
	} {
		out, err := Decode(Encode(in))
		if err != nil || !reflect.DeepEqual(in, out) {
			t.Errorf("%s: got %#v, %v; want %#v", name, out, err, in)
		}
	}
}

// TestFields fails when a diagnostic gains a field, so that the codec is
// changed with it.
func TestFields(t *testing.T) {
	for typ, n := range map[reflect.Type]int{
		reflect.TypeFor[diag.Diagnostic](): 9,
		reflect.TypeFor[diag.Label]():      2,
		reflect.TypeFor[diag.Suggestion](): 3,
		reflect.TypeFor[diag.Edit]():       2,
		reflect.TypeFor[source.Span]():     3,
		reflect.TypeFor[source.Pos]():      3,
	} {
		if typ.NumField() != n {
			t.Errorf("%s has %d fields, the codec has %d: change codec.go and this test", typ, typ.NumField(), n)
		}
	}
}

func TestDecodeBad(t *testing.T) {
	data := Encode([]diag.Diagnostic{full(), full()})
	for n := range len(data) {
		if _, err := Decode(data[:n]); err == nil {
			t.Fatalf("a value cut at %d of %d decodes", n, len(data))
		}
	}
	if _, err := Decode(append(data, 0)); err == nil {
		t.Error("a value with bytes after its end decodes")
	}
	if _, err := Decode([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f}); err == nil {
		t.Error("a count larger than the value decodes")
	}
}
