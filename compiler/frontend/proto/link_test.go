package proto

import (
	"errors"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

func TestFilesUsingEachOther(t *testing.T) {
	// The inputs are given as files in reverse order, with the root named.
	res, diags, err := run(t, Options{
		Inputs:      []string{"pair/lib/book.proto", "pair/lib/author.proto"},
		ImportPaths: []string{"pair"},
	})
	if err != nil {
		t.Fatalf("err = %v, diagnostics %v", err, diags)
	}
	want(t, diags)
	if len(res.Files) != 2 || res.Files[0].Path() != "lib/author.proto" || res.Files[1].Path() != "lib/book.proto" {
		t.Fatalf("files = %v", res.Files)
	}
	author, book := res.Files[0], res.Files[1]
	field := book.Messages().ByName("Book").Fields().ByName("author")
	if field.Message() != author.Messages().ByName("Author") {
		t.Error("Book.author does not point at the Author in the result")
	}
	if book.Imports().Get(0).FileDescriptor != author {
		t.Error("book.proto does not import the author.proto in the result")
	}
}

func TestImportCycle(t *testing.T) {
	res, diags, err := run(t, Options{Inputs: []string{"cycle"}})
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("err = %v", err)
	}
	if len(diags) == 0 || len(res.Files) != 0 {
		t.Fatalf("diagnostics %v, files %v", diags, res.Files)
	}
	for _, d := range diags {
		if d.Code != CodeImportCycle || d.Span.Start.Line != 5 {
			t.Errorf("diagnostic = %v", d)
		}
	}
}

func TestLinkErrorsAndWarnings(t *testing.T) {
	res, diags, err := run(t, Options{Inputs: []string{"link"}})
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("err = %v", err)
	}
	want(t, diags,
		"a.proto:6:3 proto::link",
		"a.proto:7:3 proto::link",
		"b.proto:6:3 proto::link",
		"c.proto:1:1 proto::no-syntax",
		"c.proto:3:1 proto::unused-import",
	)
	if diags[3].Severity != diag.Warning || diags[4].Severity != diag.Warning {
		t.Errorf("warnings have the wrong severity: %v", diags)
	}
	if got := res.Sources.Get("a.proto").Text(diags[0].Span); got != "Missing" {
		t.Errorf("span text = %q", got)
	}
	if len(res.Files) != 1 || res.Files[0].Path() != "c.proto" {
		t.Fatalf("files = %v", res.Files)
	}
}

func TestBadInputs(t *testing.T) {
	_, diags, err := run(t, Options{
		Inputs:      []string{"nothing-here", "syntax/good.proto"},
		ImportPaths: []string{"pair"},
	})
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("err = %v", err)
	}
	if len(diags) != 2 || diags[0].Code != CodeInput || diags[1].Code != CodeInput {
		t.Fatalf("diagnostics = %v", diags)
	}
}

func TestDeterministic(t *testing.T) {
	var first []diag.Diagnostic
	for i := 0; i < 20; i++ {
		_, diags, _ := run(t, Options{Inputs: []string{"link", "unresolved"}})
		if i == 0 {
			first = diags
			continue
		}
		if len(diags) != len(first) {
			t.Fatalf("run %d: %d diagnostics, first run had %d", i, len(diags), len(first))
		}
		for j := range diags {
			if diags[j].Error() != first[j].Error() {
				t.Fatalf("run %d: %v, first run had %v", i, diags[j], first[j])
			}
		}
	}
}
