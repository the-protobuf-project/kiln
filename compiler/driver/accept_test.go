package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// accepting writes the two versions and a kiln.yaml that accepts entries,
// each "break node", and returns the options to compile the new one and the
// directory of the old one.
func accepting(t *testing.T, old, now string, entries ...string) (Options, string) {
	t.Helper()
	dir := t.TempDir()
	conf := "# Ours.\nagainst:\n  accept:\n"
	for _, e := range entries {
		code, node, _ := strings.Cut(e, " ")
		conf += "    - break: " + code + "\n      node: " + node + "\n      reason: As agreed.\n"
	}
	for name, text := range map[string]string{"old/a.proto": old, "new/a.proto": now, "kiln.yaml": conf} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Options{Inputs: []string{filepath.Join(dir, "new")}, Config: filepath.Join(dir, "kiln.yaml")}, filepath.Join(dir, "old")
}

// since returns what Against reports for the options.
func since(t *testing.T, opts Options, rev string) []diag.Diagnostic {
	t.Helper()
	var c, found diag.Collector
	res, err := Load(context.Background(), opts, &c)
	if err != nil {
		t.Fatalf("%v: %v", err, c.All())
	}
	if err := Against(context.Background(), opts, res, rev, &found); err != nil {
		t.Fatalf("%v: %v", err, found.All())
	}
	return found.All()
}

func TestAccept(t *testing.T) {
	const extra = "  Extra extra = 6;\n  message Extra { string text = 1; }\n"
	const types, stream = "MakeItem(Item) returns (Item)", "MakeItem(Report) returns (stream Report)"
	for _, tc := range []struct {
		name, old, now string
		accept         string // entries, separated by commas
		want           string // severities and short codes, in order
		help           string // part of the help of the unused entry
		fix            string // how sure its fix is, or "" for none
	}{
		{"accepted", "string note", "string remark", "renamed s.v1.Item.note", "note renamed", "", ""},
		{"the code in full", "string note", "string remark", "kiln::breaking::renamed s.v1.Item.note", "note renamed", "", ""},
		{"two breaks of one code and node", types, stream, "method-type s.v1.Shop.MakeItem", "note method-type, note method-type", "", ""},
		{"another code of the node", "string note = 3", "int32 note = 8", "renumbered s.v1.Item.note",
			"error field-type, note renumbered", "", ""},
		{"another break of the node", "string note", "string remark", "removed s.v1.Item.note", "warning unused, error renamed", "break: renamed, node: s.v1.Item.note", ""},
		{"the new name", "string note", "string remark", "renamed s.v1.Item.remark", "warning unused, error renamed", "node: s.v1.Item.note", ""},
		{"a field of a removed message", "message Report { string text = 1; }\n", "", "removed s.v1.Report.text", "error removed, warning unused", "node: s.v1.Report}", ""},
		{"a removed message and its field", "message Report { string text = 1; }\n", "", "removed s.v1.Report,removed s.v1.Report.text", "note removed, warning unused", "", "machine-applicable"},
		{"a removed message does not cover who used it", extra, "", "removed s.v1.Item.Extra", "note removed, error removed", "", ""},
		{"a value is beside its enum", "BLUE", "NAVY", "renamed s.v1.BLUE", "note renamed", "", ""},
		{"a resource is its message", "items/{item}", "things/{item}", "resource-pattern s.v1.Item", "note resource-pattern", "", ""},
		{"a resource type", "items/{item}", "things/{item}", "resource-pattern a.com/Item", "warning unused, error resource-pattern", "node: s.v1.Item}", ""},
		{"no break", "", "", "renamed s.v1.Item.note", "warning unused", "", "machine-applicable"},
		{"gone before", "", "", "removed s.v1.Item.gone", "warning unused", "", "machine-applicable"},
		{"a field that clients send", "", "", "field-behavior s.v1.Item.note", "warning unused", "", "machine-applicable"},
		// The method that takes it may be in a file that was not compared.
		{"a message that nobody sends", "", "", "field-behavior s.v1.Report", "warning unused", "", "maybe-incorrect"},
		{"a field that nobody sends", "", "", "field-behavior s.v1.Report.text", "warning unused", "", "maybe-incorrect"},
		{"gone with its message", "", "", "removed s.v1.Gone", "warning unused", "", "maybe-incorrect"},
		{"of other files", "", "", "removed other.v1.Book", "warning unused", "", ""},
		{"twice", "string note", "string remark", "renamed s.v1.Item.note,renamed s.v1.Item.note", "warning unused, note renamed", "", "machine-applicable"},
		{"no prefix of a name", "string note", "string remark", "renamed s.v1.Item", "warning unused, error renamed", "", "machine-applicable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := strings.ReplaceAll(base, "PKG", "s.v1")
			opts, rev := accepting(t, old, strings.Replace(old, tc.old, tc.now, 1), strings.Split(tc.accept, ",")...)
			var got []string
			for _, d := range since(t, opts, rev) {
				code := strings.TrimPrefix(d.Code, "kiln::breaking::")
				if d.Severity == diag.Note && !strings.HasSuffix(d.Message, ". Accepted: As agreed.") {
					t.Errorf("no reason in %q", d.Message)
				}
				if code == "kiln::against::unused-accept" {
					code = "unused"
					fix := ""
					if len(d.Suggestions) > 0 {
						fix = d.Suggestions[0].Applicability.String()
					}
					if fix != tc.fix || !strings.Contains(d.Help, tc.help) || d.Span.File != opts.Config {
						t.Errorf("fix %q, help %q at %s", fix, d.Help, d.Span)
					}
				}
				got = append(got, d.Severity.String()+" "+code)
			}
			same := len(got) == len(strings.Split(tc.want, ", "))
			for _, w := range strings.Split(tc.want, ", ") {
				same = same && strings.Count(strings.Join(got, ", "), w) == strings.Count(tc.want, w)
			}
			if !same {
				t.Errorf("got %v, want %s", got, tc.want)
			}
		})
	}
}
