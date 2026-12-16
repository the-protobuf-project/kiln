package proto

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// run compiles inputs below testdata and returns the result, the sorted
// diagnostics and the error.
func run(t *testing.T, opts Options) (*Result, []diag.Diagnostic, error) {
	t.Helper()
	for i, p := range opts.Inputs {
		opts.Inputs[i] = filepath.Join("testdata", p)
	}
	for i, p := range opts.ImportPaths {
		opts.ImportPaths[i] = filepath.Join("testdata", p)
	}
	var c diag.Collector
	res, err := Compile(context.Background(), opts, &c)
	if res == nil || res.Sources == nil {
		t.Fatal("Compile returned no result")
	}
	return res, c.All(), err
}

// want fails the test unless got has exactly the given "span code" lines.
func want(t *testing.T, got []diag.Diagnostic, lines ...string) {
	t.Helper()
	var have []string
	for _, d := range got {
		have = append(have, d.Span.String()+" "+d.Code)
	}
	if len(have) != len(lines) {
		t.Fatalf("got %d diagnostics, want %d:\n%v", len(have), len(lines), got)
	}
	for i := range lines {
		if have[i] != lines[i] {
			t.Errorf("diagnostic %d = %q, want %q (%s)", i, have[i], lines[i], got[i].Message)
		}
	}
}

func TestClean(t *testing.T) {
	res, diags, err := run(t, Options{Inputs: []string{"clean"}})
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
	want(t, diags)
	if len(res.Files) != 1 || res.Files[0].Path() != "acme/v1/book.proto" {
		t.Fatalf("files = %v", res.Files)
	}
	if got := res.Sources.Paths(); len(got) != 1 || got[0] != "acme/v1/book.proto" {
		t.Fatalf("sources = %v", got)
	}
	fd := res.Files[0]
	book := fd.Messages().ByName("Book")
	loc := fd.SourceLocations().ByDescriptor(book)
	if loc.LeadingComments != " Book is one book.\n" || loc.StartLine != 21 {
		t.Errorf("Book location = %+v", loc)
	}
	price := book.Fields().ByName("price")
	if got := price.Message().FullName(); got != "google.type.Money" {
		t.Errorf("price type = %s", got)
	}
	out := fd.Services().ByName("Library").Methods().ByName("ImportBooks").Output()
	if got := out.FullName(); got != "google.longrunning.Operation" {
		t.Errorf("ImportBooks output = %s", got)
	}
}

func TestSyntaxError(t *testing.T) {
	res, diags, err := run(t, Options{Inputs: []string{"syntax"}})
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("err = %v", err)
	}
	// Line 6 starts with a tab: the column counts it as one byte.
	want(t, diags,
		"bad.proto:6:16 proto::syntax",
		"bad.proto:8:1 proto::syntax",
	)
	at := diags[0].Span.Start.Offset
	if diags[0].Severity != diag.Error || res.Sources.Get("bad.proto").Content[at] != ';' {
		t.Errorf("first diagnostic = %+v, offset %d", diags[0], at)
	}
	// The file without errors still compiles.
	if len(res.Files) != 1 || res.Files[0].Path() != "good.proto" {
		t.Fatalf("files = %v", res.Files)
	}
}

func TestUnresolvedImport(t *testing.T) {
	res, diags, err := run(t, Options{Inputs: []string{"unresolved/b.proto", "unresolved/a.proto"}})
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("err = %v", err)
	}
	want(t, diags,
		"a.proto:5:8 proto::unresolved-import",
		"b.proto:5:8 proto::unresolved-import",
	)
	if got := res.Sources.Get("a.proto").Text(diags[0].Span); got != `"missing/nowhere.proto"` {
		t.Errorf("span text = %q", got)
	}
	if len(res.Files) != 0 {
		t.Errorf("files = %v", res.Files)
	}
}
