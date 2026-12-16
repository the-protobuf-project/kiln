package config

import (
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// DeleteAccept returns the suggestion that deletes entry i of the accept list
// of f. The second result is false when its lines cannot go on their own, as
// in a list written in brackets.
//
// The parser does not say where a value ends, so the lines are found by their
// indentation. Whether that was right is then checked: without them the file
// must say the same except for the entry.
func DeleteAccept(f *source.File, i int) (diag.Suggestion, bool) {
	var doc struct {
		Against struct{ Accept []yaml.Node }
	}
	if yaml.Unmarshal(f.Content, &doc) != nil || i >= len(doc.Against.Accept) {
		return diag.Suggestion{}, false
	}
	item := doc.Against.Accept[i]
	line := f.Line(item.Line)
	if item.Column > len(line) || strings.TrimSpace(line[:item.Column-1]) != "-" {
		return diag.Suggestion{}, false
	}
	last, indent := item.Line, len(f.Indent(item.Line))
	for n := last + 1; n <= f.LineCount(); n++ {
		if strings.TrimSpace(f.Line(n)) == "" {
			continue // part of the entry only when more of it follows
		}
		if len(f.Indent(n)) <= indent {
			break
		}
		last = n
	}
	span := f.Whole(source.Span{File: f.Path, Start: f.At(item.Line, 1), End: f.At(last, len(f.Line(last))+1)})
	if !lacks(f.Content, slices.Concat(f.Content[:span.Start.Offset], f.Content[span.End.Offset:]), i) {
		return diag.Suggestion{}, false
	}
	sure := diag.MachineApplicable
	if strings.HasPrefix(strings.TrimSpace(f.Line(item.Line-1)), "#") {
		sure = diag.MaybeIncorrect // the comment may be about the entry, and would stay
	}
	return diag.Replace("delete the entry", span, "", sure), true
}

// lacks reports whether after says what before does without entry i.
func lacks(before, after []byte, i int) bool {
	var a, b map[string]any
	if yaml.Unmarshal(before, &a) != nil || yaml.Unmarshal(after, &b) != nil {
		return false
	}
	against, _ := a["against"].(map[string]any)
	list, _ := against["accept"].([]any)
	if i >= len(list) {
		return false
	}
	against["accept"] = nil
	if len(list) > 1 {
		against["accept"] = slices.Delete(list, i, i+1)
	}
	return reflect.DeepEqual(a, b)
}
