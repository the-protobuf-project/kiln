package render

import (
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// object is a JSON object. encoding/json sorts its keys.
type object = map[string]any

// WriteSARIF writes ds to w as SARIF 2.1.0, the format code scanning reads.
// version is the version of kiln.
//
// A file is named by its path on disk, relative to the working directory when
// it is below it: code scanning wants paths from the root of the repository.
func WriteSARIF(w io.Writer, set *source.Set, ds []diag.Diagnostic, version string) error {
	results, rules := []object{}, []object{}
	seen := map[string]bool{}
	for _, d := range ds {
		if !seen[d.Code] {
			seen[d.Code] = true
			rule := object{"id": d.Code}
			if d.URL != "" {
				rule["helpUri"] = d.URL
			}
			rules = append(rules, rule)
		}
		result := object{"ruleId": d.Code, "level": d.Severity.String(), "message": object{"text": d.Message}}
		if d.Span.File != "" {
			result["locations"] = []object{{"physicalLocation": location(set, d.Span)}}
		}
		if fixes := sarifFixes(set, d); len(fixes) > 0 {
			result["fixes"] = fixes
		}
		results = append(results, result)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(object{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []object{{
			"tool":       object{"driver": object{"name": "kiln", "version": version, "rules": rules}},
			"columnKind": "unicodeCodePoints",
			"results":    results,
		}},
	})
}

// location returns the SARIF physicalLocation of s.
func location(set *source.Set, s source.Span) object {
	out := object{"artifactLocation": object{"uri": uri(set, s.File)}}
	if s.IsValid() {
		out["region"] = region(set, s)
	}
	return out
}

// uri returns how SARIF names the file that diagnostics call path.
func uri(set *source.Set, path string) string {
	if f := set.Get(path); f != nil && f.Disk != "" {
		path = f.Disk
		if dir, err := os.Getwd(); err == nil && filepath.IsAbs(path) {
			if rel, err := filepath.Rel(dir, path); err == nil && filepath.IsLocal(rel) {
				path = rel
			}
		}
	}
	return (&url.URL{Path: filepath.ToSlash(filepath.Clean(path))}).String()
}

// region returns the SARIF region of s, whose columns count characters.
func region(set *source.Set, s source.Span) object {
	col := func(p source.Pos) int {
		if f := set.Get(s.File); f != nil {
			if line := f.Line(p.Line); p.Col-1 <= len(line) {
				return len([]rune(line[:p.Col-1])) + 1
			}
		}
		return p.Col
	}
	out := object{"startLine": s.Start.Line, "startColumn": col(s.Start)}
	if s.End.IsValid() {
		out["endLine"], out["endColumn"] = s.End.Line, col(s.End)
	}
	return out
}

// sarifFixes returns the suggestions of d that need no more than a check.
func sarifFixes(set *source.Set, d diag.Diagnostic) []object {
	var out []object
	for _, s := range d.Suggestions {
		if s.Applicability > diag.MaybeIncorrect {
			continue
		}
		var changes []object
		for _, e := range s.Edits {
			changes = append(changes, object{
				"artifactLocation": object{"uri": uri(set, e.Span.File)},
				"replacements":     []object{{"deletedRegion": region(set, e.Span), "insertedContent": object{"text": e.NewText}}},
			})
		}
		out = append(out, object{"description": object{"text": s.Message}, "artifactChanges": changes})
	}
	return out
}
