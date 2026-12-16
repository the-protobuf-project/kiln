package render

import (
	"bytes"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

func TestSummary(t *testing.T) {
	d := func(s diag.Severity) diag.Diagnostic { return diag.Diagnostic{Severity: s} }
	cases := []struct {
		ds   []diag.Diagnostic
		want string
	}{
		{nil, ""},
		{[]diag.Diagnostic{d(diag.Error)}, "1 error"},
		{[]diag.Diagnostic{d(diag.Warning), d(diag.Error), d(diag.Warning)}, "2 warnings, 1 error"},
		{[]diag.Diagnostic{d(diag.Note), d(diag.Error), d(diag.Error)}, "1 note, 2 errors"},
	}
	for _, c := range cases {
		if got := Summary(c.ds); got != c.want {
			t.Errorf("Summary = %q, want %q", got, c.want)
		}
	}
}

func TestWriteEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, nil, nil, Options{}); err != nil || buf.Len() != 0 {
		t.Errorf("Write(nil) wrote %q, err %v", buf.String(), err)
	}
}

type failing struct{}

func (failing) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestWriteError(t *testing.T) {
	ds := []diag.Diagnostic{diag.New("x", diag.Error, source.Span{}, "boom")}
	if err := Write(failing{}, nil, ds, Options{}); err == nil {
		t.Error("Write did not return the writer's error")
	}
}

// TestColor checks the severity colours and that colour changes nothing
// but the escape codes.
func TestColor(t *testing.T) {
	set := load(t, book)
	span := find(t, set, book, 12, "displayName")
	ds := []diag.Diagnostic{
		diag.New("a", diag.Error, span, "one").WithLabel(find(t, set, book, 8, "name"), "here"),
		diag.New("b", diag.Warning, span, "two").
			WithSuggestion(diag.Replace("rename it", span, "display_name", diag.MaybeIncorrect)),
		diag.New("c", diag.Note, span, "three").WithNote("n"),
	}
	var plain, coloured bytes.Buffer
	if err := Write(&plain, set, ds, Options{}); err != nil {
		t.Fatal(err)
	}
	if err := Write(&coloured, set, ds, Options{Color: true}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.String(), "\x1b") {
		t.Error("plain output has escape codes")
	}
	for _, want := range []string{
		"\x1b[1;31merror[a]\x1b[0m\x1b[1m: one\x1b[0m",
		"\x1b[1;33mwarning[b]\x1b[0m",
		"\x1b[1;34mnote[c]\x1b[0m",
		"\x1b[1;31m^^^^^^^^^^^\x1b[0m",
		"\x1b[1;32m~~~~~~~~~~~~\x1b[0m",
	} {
		if !strings.Contains(coloured.String(), want) {
			t.Errorf("coloured output lacks %q", want)
		}
	}
	stripped := regexp.MustCompile("\x1b\\[[0-9;]*m").ReplaceAllString(coloured.String(), "")
	if stripped != plain.String() {
		t.Errorf("coloured output without its codes differs from plain:\n%s\n%s", stripped, plain.String())
	}
}

func TestUseColor(t *testing.T) {
	file, err := os.Create(t.TempDir() + "/out")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if useColor(file, "", "xterm") {
		t.Error("a regular file gets colour")
	}
	if useColor(&bytes.Buffer{}, "", "xterm") {
		t.Error("a buffer gets colour")
	}
	tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		t.Skip("no terminal to test with:", err)
	}
	defer tty.Close()
	if !useColor(tty, "", "xterm") {
		t.Error("a terminal gets no colour")
	}
	if useColor(tty, "1", "xterm") || useColor(tty, "", "dumb") {
		t.Error("NO_COLOR or TERM=dumb did not turn colour off")
	}
}

func TestExpand(t *testing.T) {
	text, cols := expand("\ta\tö本\x1b[\r", 4)
	if want := "    a   ö本\xef\xbf\xbd["; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
	// Bytes: tab, a, tab, ö (2), 本 (3), ESC, [, CR, end.
	want := []int{0, 4, 5, 8, 8, 9, 9, 9, 11, 12, 13, 13}
	if len(cols) != len(want) {
		t.Fatalf("cols = %v, want %v", cols, want)
	}
	for i := range want {
		if cols[i] != want[i] {
			t.Fatalf("cols = %v, want %v", cols, want)
		}
	}
}

// TestOddSpans checks that spans that do not fit their file are drawn
// without a panic.
func TestOddSpans(t *testing.T) {
	set := load(t, book)
	at := func(l1, c1, l2, c2 int) source.Span {
		return source.Span{File: book, Start: source.Pos{Line: l1, Col: c1}, End: source.Pos{Line: l2, Col: c2}}
	}
	for _, s := range []source.Span{at(12, 900, 12, 950), at(12, 5, 12, 2), at(99, 1, 99, 4), at(2, 1, 2, 1), at(12, -3, 0, 0), at(14, 3, 40, 1)} {
		d := diag.New("x", diag.Error, s, "odd").WithLabel(s, "label").
			WithSuggestion(diag.Replace("fix", s, "new\ntext", diag.Unspecified))
		if err := Write(&bytes.Buffer{}, set, []diag.Diagnostic{d}, Options{}); err != nil {
			t.Error(err)
		}
	}
}
