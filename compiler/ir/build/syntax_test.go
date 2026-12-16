package build

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// TestSyntaxes checks that a file means the same thing in proto2 and in an
// edition: the two print the same, but for what only says how it is written.
func TestSyntaxes(t *testing.T) {
	m := load(t, "syntaxes", "two.proto", "ed.proto")
	printed := func(name string) string {
		r, _ := m.FileByPath(name + ".proto")
		var out []string
		for _, line := range strings.Split(text.PrintFiles(m, []ir.FileID{ir.FileID(r.Index)}), "\n") {
			switch word, rest, _ := strings.Cut(strings.TrimSpace(line), " "); {
			case word == "file", word == "syntax", word == "edition":
			case word == "option" && !strings.HasPrefix(rest, "deprecated "):
			default:
				out = append(out, strings.NewReplacer(" "+name+".", " ", "."+name+".", ".", "="+name+".", "=", "["+name+".", "[", "package "+name, "").Replace(line))
			}
		}
		return strings.Join(out, "\n")
	}
	if two, ed := printed("two"), printed("ed"); two != ed {
		t.Errorf("proto2:\n%s\nedition:\n%s", two, ed)
	}
}

func TestExtensionSpans(t *testing.T) {
	m := load(t, "syntaxes", "two.proto")
	for name, want := range map[string]string{
		"two.friend":     "Another item.",
		"two.Item.inner": "",
	} {
		r, ok := m.Lookup(name)
		if !ok || r.Kind != ir.KindExtension {
			t.Fatalf("%s is %+v", name, r)
		}
		n := m.Node(r)
		if got := m.Sources.Get("two.proto").Text(n.NameSpan); got != n.Short() || n.Comment != want {
			t.Errorf("%s: name %q, comment %q", name, got, n.Comment)
		}
	}
	r, _ := m.Lookup("two.friend")
	if o := m.Extensions[r.Index].Options; len(o) != 1 || m.Sources.Get("two.proto").Text(o[0].Span) != "deprecated = true" {
		t.Errorf("options of friend = %+v", o)
	}
}
