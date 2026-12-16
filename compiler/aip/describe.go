package aip

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Description is what a node is for, in the author's words: its leading
// comment (AIP-192), as the IR holds it. It applies to every kind of node
// and is "" for one with no comment.
var Description = &fact.Key[string]{
	ID: "aip.description",
	Rules: rule("aip/description-from-comment", func(q *fact.Query, r ir.Ref) (string, bool) {
		n := q.Module().Node(r)
		if n == nil || n.Comment == "" {
			return "", false
		}
		return n.Comment, true
	}),
}

// Summary is the first sentence of a node's Description, on one line.
// AIP-192 asks that a comment open with a sentence that stands alone. It
// applies to every kind of node and is "" for one with no comment.
var Summary = &fact.Key[string]{
	ID: "aip.summary",
	Rules: rule("aip/summary-from-description", func(q *fact.Query, r ir.Ref) (string, bool) {
		s := firstSentence(fact.Get(q, Description, r).V)
		return s, s != ""
	}),
}

// firstSentence returns the first sentence of s with its line breaks
// turned into spaces. A sentence ends at a full stop, question mark or
// exclamation mark that is followed by a space or by the end of the first
// paragraph. The full stop of "e.g.", "i.e." or "vs." does not end one. A
// paragraph with no such mark is returned whole.
func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "\n\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Join(strings.Fields(s), " ")
	for i := 0; i < len(s); i++ {
		if !strings.Contains(".?!", s[i:i+1]) || (i+1 < len(s) && s[i+1] != ' ') {
			continue
		}
		if head := s[:i+1]; !strings.HasSuffix(head, "e.g.") && !strings.HasSuffix(head, "i.e.") && !strings.HasSuffix(head, "vs.") {
			return head
		}
	}
	return s
}
