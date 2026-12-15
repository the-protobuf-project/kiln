package main

import (
	"strings"
	"testing"
)

func TestExplainFact(t *testing.T) {
	code, out, errs := kiln("explain", "fact", "aip.read_only", "acme.library.v1.LibraryService.GetBook", "testdata/library")
	want := "aip.read_only of method acme.library.v1.LibraryService.GetBook\n" +
		"  value   true\n" +
		"  from    derived, rule aip/read-only-from-class\n" +
		"  reads   aip.method_class of acme.library.v1.LibraryService.GetBook\n"
	if code != 0 || out != want {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s", code, errs, out)
	}
	// A fact whose value is a node prints the node's name.
	_, out, _ = kiln("explain", "fact", "aip.primary_key", "acme.library.v1.Book", "testdata/library")
	if !strings.Contains(out, "  value   acme.library.v1.Book.name\n") {
		t.Errorf("primary key:\n%s", out)
	}
	// A resource is found by its type.
	_, out, _ = kiln("explain", "fact", "aip.parent", "library.acme.com/Book", "testdata/library")
	if !strings.Contains(out, "  value   none\n") {
		t.Errorf("parent of a resource whose parent is not declared:\n%s", out)
	}
}

func TestExplainFactErrors(t *testing.T) {
	cases := map[string][]string{
		"no fact key":   {"explain", "fact", "aip.nope", "acme.library.v1.Book", "testdata/library"},
		"no node named": {"explain", "fact", "aip.stored", "acme.Nope", "testdata/library"},
		"arg":           {"explain", "fact", "aip.stored"},
	}
	for want, args := range cases {
		if code, _, errs := kiln(args...); code != 2 || !strings.Contains(errs, want) {
			t.Errorf("%v: exit %d, stderr %q", args, code, errs)
		}
	}
}
