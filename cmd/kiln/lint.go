package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/the-protobuf-project/kiln/compiler/driver"
)

// The values of --fix.
const (
	fixSafe   = "safe"
	fixUnsafe = "unsafe"
)

// denied splits the values of --deny into names of rules and whether every
// warning is denied.
func denied(names []string) (rules []string, all bool) {
	for _, n := range names {
		if n == "warnings" {
			all = true
			continue
		}
		rules = append(rules, n)
	}
	return rules, all
}

// applyFixes runs --fix: it fixes what it may, writes the files, and says
// what it did. Input that does not compile is left for the compile that
// follows to report.
func applyFixes(cmd *cobra.Command, opts driver.Options, deny []string, o options) error {
	if o.fix != fixSafe && o.fix != fixUnsafe {
		return fmt.Errorf("--fix takes no value, or unsafe; not %q", o.fix)
	}
	res, err := driver.Fix(cmd.Context(), opts, deny, o.against, o.fix == fixUnsafe)
	if errors.Is(err, driver.ErrFailed) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := res.Write(); err != nil {
		return err
	}
	if o.format != "human" {
		return nil // the output is for a program
	}
	w := cmd.ErrOrStderr()
	for _, s := range res.Skipped {
		fmt.Fprintf(w, "not fixed: %s at %s, because %s\n", s.Diagnostic.Code, s.Diagnostic.Span, s.Why)
	}
	if n := len(res.Fixed); n > 0 {
		fmt.Fprintf(w, "fixed %s in %s\n", count(n, "problem"), strings.Join(res.Files(), ", "))
	}
	return nil
}

// count returns n and the word for it.
func count(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// explainRule prints the lint rule called code and returns true, or returns
// false when there is none.
func explainRule(w io.Writer, code string) bool {
	for _, r := range driver.LintRules() {
		if r.Code != code {
			continue
		}
		fmt.Fprintf(w, "%s\n  about   %s\n  level   %s by default\n", r.Code, r.About, r.Default)
		if r.Lowerable {
			fmt.Fprintln(w, "  note    this rule may be allowed in kiln.yaml, with a reason")
		}
		if r.URL != "" {
			fmt.Fprintf(w, "  see     %s\n", r.URL)
		}
		return true
	}
	return false
}
