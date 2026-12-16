package main

import (
	"strings"
	"testing"
)

func TestExplain(t *testing.T) {
	code, out, errs := kiln("--explain=aip.read_only@acme.library.v1.LibraryService.GetBook", "testdata/library")
	want := "aip.read_only of method acme.library.v1.LibraryService.GetBook\n" +
		"  value   true\n" +
		"  from    derived, rule aip/read-only-from-class\n" +
		"  reads   aip.method_class of acme.library.v1.LibraryService.GetBook\n"
	if code != 0 || out != want {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s", code, errs, out)
	}
	// A fact whose value is a node prints the node's name.
	_, out, _ = kiln("--explain=aip.primary_key@acme.library.v1.Book", "testdata/library")
	if !strings.Contains(out, "  value   acme.library.v1.Book.name\n") {
		t.Errorf("primary key:\n%s", out)
	}
	// A resource is found by its type.
	_, out, _ = kiln("--explain=aip.classification@acme.library.v1.LibraryService.GetBook", "testdata/library")
	if want := "  value   Class=get, Message=acme.library.v1.Book, Resource=library.acme.com/Book\n"; !strings.Contains(out, want) {
		t.Errorf("a struct does not print as its fields:\n%s", out)
	}
	_, out, _ = kiln("--explain=aip.parent@library.acme.com/Book", "testdata/library")
	if !strings.Contains(out, "  value   none\n") {
		t.Errorf("parent of a resource whose parent is not declared:\n%s", out)
	}
}

func TestExplainErrors(t *testing.T) {
	for q, want := range map[string]string{
		"aip.nope@acme.library.v1.Book": "no fact key",
		"aip.stored@acme.Nope":          "no node named",
		"aip.stored":                    "takes KEY@NODE",
	} {
		if code, _, errs := kiln("--explain="+q, "testdata/library"); code != 2 || !strings.Contains(errs, want) {
			t.Errorf("%s: exit %d, stderr %q", q, code, errs)
		}
	}
}

func TestPrintFactKeys(t *testing.T) {
	code, out, _ := kiln("--print=fact-keys")
	if code != 0 || !strings.Contains(out, "aip.read_only\n") {
		t.Fatalf("exit %d, stdout:\n%s", code, out)
	}
}

func TestOverlay(t *testing.T) {
	const q = "--explain=aip.read_only@acme.library.v1.LibraryService.GetBook"
	code, out, errs := kiln("--config=testdata/overlay.yaml", q, "testdata/library")
	if code != 0 || !strings.Contains(out, "  value   false\n  from    overlay, at testdata/overlay.yaml:4:22\n") {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s", code, errs, out)
	}
	// A rule that cannot be applied fails the build, so nothing is printed.
	code, out, errs = kiln("--config=testdata/overlay-bad.yaml", q, "testdata/library")
	if code != 1 || out != "" {
		t.Errorf("exit %d, stdout %q", code, out)
	}
	for _, want := range []string{"error[kiln::overlay::bad-value]", "note[kiln::overlay-shadowed]", "warning[kiln::overlay::no-match]"} {
		if !strings.Contains(errs, want) {
			t.Errorf("stderr lacks %s:\n%s", want, errs)
		}
	}
}
