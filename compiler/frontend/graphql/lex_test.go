package graphql

import (
	"strconv"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// tokens returns the tokens of src, and the diagnostics.
func tokens(src string) ([]token, []diag.Diagnostic) {
	var c diag.Collector
	l := &lexer{file: source.NewFile("t.graphql", []byte(src)), src: []byte(src), rep: newReport(&c)}
	var out []token
	for t := l.next(); t.kind != end; t = l.next() {
		out = append(out, t)
	}
	return out, c.All()
}

// TestBlockValue checks the indentation rule of block strings with the cases
// of the spec and of graphql-js.
func TestBlockValue(t *testing.T) {
	for raw, want := range map[string]string{
		"\n    Hello,\n      World!\n\n    Yours,\n      GraphQL.\n  ": "Hello,\n  World!\n\nYours,\n  GraphQL.",
		"  first\n    second\n    third":                               "  first\nsecond\nthird",
		"\n\n  \n  a\n \t \n":                                          "a",
		"a\r\n  b\r  c":                                                "a\nb\nc",
		"   ":                                                          "",
		"\n   x\n     y\n  ":                                           "x\n  y",
	} {
		if got := blockValue(raw); got != want {
			t.Errorf("blockValue(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestStrings(t *testing.T) {
	for src, want := range map[string]string{
		`"a\"b\\c\/d\n"`:                 "a\"b\\c/d\n",
		`"\u00e9\u{1F600}"`:              "\xc3\xa9\xf0\x9f\x98\x80",
		`"\uD83D\uDE00"`:                 "\xf0\x9f\x98\x80",
		`"""a \""" b"""`:                 `a """ b`,
		"\"\"\"\n  one\n    two\n\"\"\"": "one\n  two",
		"\"tab\tin\"":                    "tab\tin",
	} {
		toks, diags := tokens(src)
		if len(diags) > 0 || len(toks) != 1 || toks[0].text != want {
			t.Errorf("%s: got %+v %v, want %q", src, toks, diags, want)
		}
	}
}

func TestLexErrors(t *testing.T) {
	for src, want := range map[string]string{
		`"abc`:              "1:1-1:5",
		"\"ab\ncd\"":        "1:1-1:4",
		`"\q"`:              "1:2-1:4",
		`"\uD83D"`:          "1:2-1:8",
		`"\u{110000}"`:      "1:2-1:12",
		`"\u12"`:            "1:2-1:6",
		`"""abc`:            "1:1-1:4",
		"01":                "1:1-1:3",
		"-x":                "1:1-1:3",
		"1.":                "1:1-1:3",
		"1e":                "1:1-1:3",
		"1.5.2":             "1:1-1:5",
		"12ab":              "1:1-1:4",
		"0x1":               "1:1-1:3",
		"a .. b":            "1:3-1:4",
		"a ~ b":             "1:3-1:4",
		"x \x00":            "1:3-1:4",
		"\xc3\xa9":          "1:1-1:3",
		`"\u{FFFFFFFF}"`:    "1:2-1:14",
		"\"a\x01b\"":        "1:3-1:4",
		"\"\"\"a\x00\"\"\"": "1:5-1:6",
		"# a\x01":           "1:4-1:5",
	} {
		_, diags := tokens(src)
		if len(diags) != 1 || diags[0].Code != CodeSyntax {
			t.Errorf("%q: %v", src, diags)
			continue
		}
		s := diags[0].Span
		got := strings.TrimPrefix(s.String(), "t.graphql:") + "-" + strconv.Itoa(s.End.Line) + ":" + strconv.Itoa(s.End.Col)
		if got != want {
			t.Errorf("%q: error at %s, want %s: %s", src, got, want, diags[0].Message)
		}
	}
}

func TestTokens(t *testing.T) {
	toks, diags := tokens("\xef\xbb\xbf# comment\ntype A{x:[Int!]!,y:-1.5e3 z:0 ...}\r\n@")
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	var got []string
	for _, tok := range toks {
		got = append(got, tok.text)
	}
	if g := strings.Join(got, " "); g != "type A { x : [ Int ! ] ! y : -1.5e3 z : 0 ... } @" {
		t.Errorf("got %s", g)
	}
	if toks[12].kind != real || toks[15].kind != whole {
		t.Errorf("kinds %v %v", toks[12].kind, toks[15].kind)
	}
}
