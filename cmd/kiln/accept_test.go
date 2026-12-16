package main

import (
	"os"
	"strings"
	"testing"
)

// TestAcceptBreak checks that only kiln.yaml accepts a break, and that an
// accepted one stays visible in every format.
func TestAcceptBreak(t *testing.T) {
	_, path := repo(t)
	change(t, path, "string title = 2", "string heading = 2")
	conf := func(text string) {
		t.Helper()
		if err := os.WriteFile("kiln.yaml", []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const entry = "against:\n  accept:\n    - break: renamed\n      node: acme.library.v1.Book.title\n      reason: Nobody reads it.\n"
	conf(entry)
	for _, format := range []string{"human", "json", "sarif"} {
		code, _, errs := kiln("--against=main", "-Dwarnings", "--error-format="+format, "protos")
		if code != 0 || !strings.Contains(errs, "field title was renamed to heading. Accepted: Nobody reads it.") {
			t.Errorf("%s: exit %d, stderr:\n%s", format, code, errs)
		}
	}
	if code, _, errs := kiln("protos"); code != 0 || errs != "" {
		t.Errorf("without --against: exit %d, stderr:\n%s", code, errs)
	}

	conf(strings.Replace(entry, "renamed", "renmed", 1))
	if code, _, errs := kiln("protos"); code != 1 || !strings.Contains(errs, "error[kiln::against::unknown-break]") || !strings.Contains(errs, "kiln.yaml:3:14") {
		t.Errorf("an unknown break: exit %d, stderr:\n%s", code, errs)
	}
	conf("lint:\n  kiln::breaking::renamed:\n    level: allow\n    reason: Nobody reads it.\n")
	if code, _, _ := kiln("--against=main", "protos"); code != 1 {
		t.Errorf("the lint section accepts a break: exit %d", code)
	}
	conf("")
	change(t, path, "  string heading", "  // (-- api-linter: kiln::breaking::renamed=disabled --)\n  string heading")
	if code, _, errs := kiln("--against=main", "protos"); code != 1 || !strings.Contains(errs, "error[kiln::breaking::renamed]") {
		t.Errorf("a comment accepts a break: exit %d, stderr:\n%s", code, errs)
	}

	conf(entry)
	change(t, path, "string heading = 2", "string title = 2")
	if code, _, errs := kiln("--against=main", "protos"); code != 0 || !strings.Contains(errs, "warning[kiln::against::unused-accept]") {
		t.Errorf("an unused entry: exit %d, stderr:\n%s", code, errs)
	}
	if code, _, errs := kiln("--against=main", "--fix", "protos"); code != 0 || !strings.Contains(errs, "fixed 1 problem in kiln.yaml") {
		t.Errorf("--fix: exit %d, stderr:\n%s", code, errs)
	}
	if got, _ := os.ReadFile("kiln.yaml"); string(got) != "against:\n  accept:\n" {
		t.Errorf("--fix leaves:\n%s", got)
	}
}
