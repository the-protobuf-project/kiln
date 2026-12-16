package lint

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Diagnostic codes for a setting that cannot be used.
const (
	// CodeUnknownRule is reported when a setting names no rule.
	CodeUnknownRule = "kiln::lint::unknown-rule"
	// CodeUnknownLevel is reported for a level other than the three.
	CodeUnknownLevel = "kiln::lint::unknown-level"
	// CodeCannotAllow is reported when a setting allows a rule that has to
	// be followed.
	CodeCannotAllow = "kiln::lint::cannot-allow"
	// CodeNoReason is reported when a rule is allowed without saying why.
	CodeNoReason = "kiln::lint::no-reason"
)

// Setting gives a level to a rule, or to a group of rules.
type Setting struct {
	// Rule is the code of a rule, or the start of one that ends where "::"
	// follows: "core::0131" is every rule about AIP-131.
	Rule  string
	Level string
	// Reason says why a rule is allowed. Only Allow needs it.
	Reason string
	// Span is where the setting was written.
	Span source.Span
}

// Levels holds the levels that were set. The zero Levels sets none.
type Levels struct{ set map[string]Level }

// Of returns the level of r: the one set for the longest name that covers
// it, or its default.
func (l *Levels) Of(r Rule) Level {
	for name := r.Code; l != nil && name != ""; {
		if level, ok := l.set[name]; ok {
			return level
		}
		cut := strings.LastIndex(name, "::")
		name = name[:max(cut, 0)]
	}
	return r.Default
}

// covers reports whether name is the code or a group of it.
func covers(name, code string) bool {
	return name == code || strings.HasPrefix(code, name+"::")
}

// Configure turns settings into Levels for rules. A later setting for the
// same name wins. Settings that cannot be used are reported to out, and then
// the second result is false.
func Configure(rules []Rule, settings []Setting, out diag.Sink) (*Levels, bool) {
	l, ok := &Levels{set: map[string]Level{}}, true
	fail := func(s Setting, code, help, format string, args ...any) {
		ok = false
		out.Report(diag.New(code, diag.Error, s.Span, format, args...).WithHelp("%s", help))
	}
	for _, s := range settings {
		level, known := parseLevel(s.Level)
		if !known {
			fail(s, CodeUnknownLevel, "a level is one of: "+strings.Join(levels[:], ", "), "no level is called %q", s.Level)
			continue
		}
		found, must := false, ""
		for _, r := range rules {
			if covers(s.Rule, r.Code) {
				found = true
				if !r.Lowerable && r.Default != Allow {
					must = r.Code
				}
			}
		}
		switch {
		case !found:
			fail(s, CodeUnknownRule, "kiln --print=lints lists the rules", "no rule is called %q", s.Rule)
		case level == Allow && must != "":
			fail(s, CodeCannotAllow, "change the API so that it follows the rule", "%s cannot be allowed", must)
		case level == Allow && strings.TrimSpace(s.Reason) == "":
			fail(s, CodeNoReason, "write it as {level: allow, reason: why}", "allowing %s needs a reason", s.Rule)
		default:
			l.set[s.Rule] = level
		}
	}
	return l, ok
}

// parseLevel returns the level called name.
func parseLevel(name string) (Level, bool) {
	for i, n := range levels {
		if n == name {
			return Level(i), true
		}
	}
	return Allow, false
}
