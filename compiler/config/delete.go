package config

import (
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// AcceptDeleter returns a function that gives the suggestion that deletes
// entry i of the accept list of f. Its second result is false when the lines of
// the entry cannot go on their own, as in a list written in brackets. The file
// is parsed once, since a long list may be of no use all at once.
//
// The parser does not say where a value ends, so the lines are found by their
// indentation. Whether that was right is then checked: on their own they must
// say what the entry does, and nothing that the rest of the file refers to.
func AcceptDeleter(f *source.File) func(i int) (diag.Suggestion, bool) {
	var doc struct {
		Against struct{ Accept []yaml.Node }
	}
	if yaml.Unmarshal(f.Content, &doc) != nil {
		doc.Against.Accept = nil
	}
	return func(i int) (diag.Suggestion, bool) {
		if i >= len(doc.Against.Accept) {
			return diag.Suggestion{}, false
		}
		return deleteItem(f, &doc.Against.Accept[i])
	}
}

// deleteItem returns the suggestion that deletes item, which is in a list.
func deleteItem(f *source.File, item *yaml.Node) (diag.Suggestion, bool) {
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
	if !alone(f.Text(span), item) {
		return diag.Suggestion{}, false
	}
	sure := diag.MachineApplicable
	if strings.HasPrefix(strings.TrimSpace(f.Line(item.Line-1)), "#") {
		sure = diag.MaybeIncorrect // the comment may be about the entry, and would stay
	}
	return diag.Replace("delete the entry", span, "", sure), true
}

// alone reports whether text is a list of only item, and item has no anchor.
func alone(text string, item *yaml.Node) bool {
	if item.Anchor != "" || slices.ContainsFunc(item.Content, func(n *yaml.Node) bool { return n.Anchor != "" }) {
		return false
	}
	var got []map[string]string
	var want map[string]string
	return yaml.Unmarshal([]byte(text), &got) == nil && item.Decode(&want) == nil &&
		len(got) == 1 && reflect.DeepEqual(got[0], want)
}
