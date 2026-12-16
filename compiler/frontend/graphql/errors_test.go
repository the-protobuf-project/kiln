package graphql

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// compileText compiles text as the only file of a schema, called name.
// Nothing is read from disk.
func compileText(t testing.TB, name, text string) (*Result, []diag.Diagnostic, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "in")
	var c diag.Collector
	opts := Options{Inputs: []string{filepath.Join(dir, name)}, Replace: map[string][]byte{name: []byte(text)}}
	res, err := Compile(context.Background(), opts, &c)
	if res == nil || res.Sources == nil {
		t.Fatal("Compile returned no result")
	}
	return res, c.All(), err
}

func TestErrors(t *testing.T) {
	deep := "type A { x: " + strings.Repeat("[", 300) + "Int" + strings.Repeat("]", 300) + " }"
	for _, tc := range []struct {
		name, text string
		want       string // "line:col code" of the first error
		says       string
	}{
		{"query", "query { a }", "1:1 graphql::executable", "an operation"},
		{"short query", "type A { x: Int }\n{ a }", "2:1 graphql::executable", "an operation"},
		{"fragment", "fragment F on A { x }", "1:1 graphql::executable", "a fragment"},
		{"empty", "", "graphql::syntax", "defines nothing"},
		{"comment only", "# nothing\n", "graphql::syntax", "defines nothing"},
		{"not utf-8", "type A { x: Int } \xff", "graphql::syntax", "not UTF-8"},
		{"no fields", "type A", "1:6 graphql::invalid", "has nothing in it"},
		{"empty braces", "type A {}", "1:9 graphql::syntax", "the name of a field must come here, and this is \"}\""},
		{"no colon", "type A { x Int }", "1:12 graphql::syntax", "\":\" must come here"},
		{"unclosed", "type A { x: Int", "1:16 graphql::syntax", "the end of the file"},
		{"undefined", "type A { x: B }", "1:13 graphql::undefined", "there is no type B"},
		{"input as output", "type A { x: I }\ninput I { y: Int }", "1:13 graphql::invalid", "I is an input type"},
		{"output as input", "input I { y: A }\ntype A { x: Int }", "1:14 graphql::invalid", "cannot be the type of an argument"},
		{"output as argument", "type A { x(a: A): Int }", "1:15 graphql::invalid", "cannot be the type of an argument"},
		{"union of inputs", "union U = I\ninput I { a: Int }", "1:11 graphql::invalid", "only hold object types"},
		{"type twice", "type A { x: Int }\ntype A { y: Int }", "2:6 graphql::duplicate", "defined twice"},
		{"field twice", "type A { x: Int x: Int }", "1:17 graphql::duplicate", "the field x is there twice"},
		{"field twice by extension", "type A { x: Int }\nextend type A { x: Int }", "2:17 graphql::duplicate", "the field x is there twice"},
		{"argument twice", "type A { x(a: Int, a: Int): Int }", "1:20 graphql::duplicate", "the argument a"},
		{"value twice", "enum E { A A }", "1:12 graphql::duplicate", "the value A"},
		{"built-in", "type String { x: Int }", "1:6 graphql::duplicate", "built-in scalar"},
		{"extend nothing", "extend type B { x: Int }", "1:13 graphql::undefined", "no type B to extend"},
		{"extend as other", "type A { x: Int }\nextend enum A { B }", "2:13 graphql::invalid", "extends it as an enum"},
		{"extend built-in", "extend scalar Int @specifiedBy(url: \"x\")", "1:15 graphql::invalid", "cannot be extended"},
		{"extends nothing", "type A { x: Int }\nextend type A", "2:1 graphql::syntax", "adds nothing"},
		{"described extension", "type A { x: Int }\n\"d\" extend type A { y: Int }", "2:1 graphql::syntax", "cannot have a description"},
		{"introspection", "type __A { x: Int }", "1:6 graphql::invalid", "introspection"},
		{"introspection field", "type A { __x: Int }", "1:10 graphql::invalid", "introspection"},
		{"true value", "enum E { true }", "1:10 graphql::syntax", "cannot be the name of a value"},
		{"bad default", "type A { x(a: Int = \"s\"): Int }", "1:21 graphql::invalid", "no value of the type Int"},
		{"big int", "input I { a: Int = 3000000000 }", "1:20 graphql::invalid", "no value of the type Int"},
		{"null to non-null", "input I { a: Int! = null }", "1:21 graphql::invalid", "no value of the type Int!"},
		{"unknown enum value", "enum E { A }\ninput I { e: E = B }", "2:18 graphql::invalid", "no value of the type E"},
		{"variable", "input I { a: Int = $v }", "1:20 graphql::syntax", "a variable cannot be in a schema"},
		{"bad reason", "type A { x: Int @deprecated(reason: 1) }", "1:37 graphql::invalid", "no value of the type String"},
		{"unknown argument", "type A { x: Int @deprecated(why: \"x\") }", "1:29 graphql::invalid", "has no argument why"},
		{"wrong place", "type A @deprecated { x: Int }", "1:9 graphql::invalid", "cannot be used on OBJECT"},
		{"twice", "type A { x: Int @deprecated @deprecated }", "1:29 graphql::duplicate", "not repeatable"},
		{"missing argument", "scalar S @specifiedBy", "1:10 graphql::invalid", "needs the argument url"},
		{"executable directive", "type A { x: Int @skip(if: true) }", "1:18 graphql::invalid", "cannot be used on FIELD_DEFINITION"},
		{"no root type", "schema { query: Q }", "1:17 graphql::undefined", "there is no type Q"},
		{"schema twice", "schema { query: A }\nschema { query: A }\ntype A { x: Int }", "2:1 graphql::duplicate", "the schema is defined twice"},
		{"root twice", "schema { query: A query: A }\ntype A { x: Int }", "1:19 graphql::duplicate", "root of query twice"},
		{"enum root", "schema { query: E }\nenum E { A }", "1:17 graphql::invalid", "must be an object type"},
		{"one root for two", "schema { query: A mutation: A }\ntype A { x: Int }", "2:6 graphql::invalid", "root of both"},
		{"bad operation", "schema { read: A }", "1:10 graphql::syntax", "query, mutation or subscription"},
		{"extend no schema", "type Query { x: Int }\nextend schema @deprecated", "2:8 graphql::invalid", "no schema to extend"},
		{"implements a type", "type A implements B { x: Int }\ntype B { x: Int }", "1:19 graphql::invalid", "only an interface"},
		{"directive twice", "directive @d on FIELD\ndirective @d on FIELD", "2:12 graphql::duplicate", "defined twice"},
		{"bad location", "directive @d on FOO", "1:17 graphql::syntax", "no place for a directive"},
		{"no on", "directive @d(a: Int)", "1:21 graphql::syntax", "on and where"},
		{"too deep", deep, "1:269 graphql::syntax", "nested more than 256"},
		{"too deep object", "input I { a: Int = " + strings.Repeat("{a:", 300) + "1" + strings.Repeat("}", 300) + " }", "1:788 graphql::syntax", "lists and objects cannot be nested"},
		{"infinite float", "input I { a: Float = 1e999 }", "1:22 graphql::invalid", "no value of the type Float"},
		{"no query root", "schema { mutation: M }\ntype M { x: Int }", "1:1 graphql::invalid", "names no root of query"},
		{"extend directive", "extend directive @d on FIELD", "1:8 graphql::syntax", "a definition must come here"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, diags, err := compileText(t, "schema.graphql", tc.text)
			if err != ErrFailed || res.Module != nil {
				t.Fatalf("err = %v, module %v, diagnostics %v", err, res.Module != nil, diags)
			}
			for _, d := range diags {
				if d.Severity != diag.Error {
					continue
				}
				got := strings.TrimPrefix(strings.TrimPrefix(d.Span.String(), "schema.graphql"), ":")
				got = strings.TrimSpace(got + " " + d.Code)
				if got != tc.want || !strings.Contains(d.Message, tc.says) {
					t.Errorf("got %s %q, want %s %q", got, d.Message, tc.want, tc.says)
				}
				return
			}
			t.Errorf("no error in %v", diags)
		})
	}
}
