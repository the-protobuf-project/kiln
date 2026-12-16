package graphql

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	irtext "github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// printed compiles text as the only file and returns its graph as text and
// the diagnostics.
func printed(t *testing.T, text string) (string, []diag.Diagnostic) {
	t.Helper()
	res, diags, err := compileText(t, "schema.graphql", text)
	if err != nil {
		t.Fatalf("%v %v", err, diags)
	}
	return irtext.PrintFiles(res.Module, []ir.FileID{0}), diags
}

// TestNumbersKeep checks that the number of a field depends on its name and
// not on what else the type has, or in which order.
func TestNumbersKeep(t *testing.T) {
	numbers := func(fields ...string) map[string]int32 {
		res, diags, err := compileText(t, "schema.graphql", "type A {\n"+strings.Join(fields, "\n")+"\n}")
		if err != nil {
			t.Fatal(err, diags)
		}
		out := map[string]int32{}
		for _, f := range res.Module.Fields {
			out[f.Short()] = f.Number
		}
		return out
	}
	first := numbers("name: String", "size: Int", "color: String")
	later := numbers("weight: Float", "color: String", "name: String!", "aaa: ID", "size: [Int]")
	for name, n := range first {
		if later[name] != n {
			t.Errorf("%s was %d and is %d", name, n, later[name])
		}
	}
}

// TestUndefinedDirective checks that a directive that the schema does not
// define, as federation's @key often is not, only warns.
func TestUndefinedDirective(t *testing.T) {
	got, diags := printed(t, "type A @key(fields: \"id\") @key(fields: \"sku\") { id: ID! @external }")
	if !strings.Contains(got, "message in.A") || len(diags) != 2 {
		t.Fatalf("got\n%s\n%v", got, diags)
	}
	for _, d := range diags {
		if d.Severity != diag.Warning || d.Code != CodeUnsupported || !strings.Contains(d.Message, "defined nowhere") {
			t.Errorf("%v", d)
		}
	}
	if !strings.Contains(diags[0].Message, "@key") || len(diags[0].Notes) != 1 || !strings.Contains(diags[0].Notes[0], "2 places") {
		t.Errorf("%v", diags[0])
	}
}

// TestTakenNames checks that a request that would take the name of a type
// gets another one, and that this is said.
func TestTakenNames(t *testing.T) {
	got, diags := printed(t, "type Query { product(id: ID!): ProductRequest }\ntype ProductRequest { id: ID! }")
	if !strings.Contains(got, "message in.ProductRequest\n") || !strings.Contains(got, "message in.ProductRequest_2\n") ||
		!strings.Contains(got, "input .in.ProductRequest_2\n      output .in.ProductRequest\n") {
		t.Errorf("got\n%s", got)
	}
	if len(diags) != 1 || diags[0].Code != CodeRenamed || diags[0].Span.Start.Col != 14 {
		t.Errorf("%v", diags)
	}
}

// TestImplicitRoots checks that without a schema definition, the object types
// called Query, Mutation and Subscription are the roots, and nothing else.
func TestImplicitRoots(t *testing.T) {
	got, _ := printed(t, "type Query { a: Int }\nenum Mutation { A }\ntype Other { b: Int }")
	if !strings.Contains(got, "service in.QueryService") || strings.Contains(got, "MutationService") || !strings.Contains(got, "enum in.Mutation") {
		t.Errorf("got\n%s", got)
	}
	if got, _ = printed(t, "type Other { b: Int }"); strings.Contains(got, "service") {
		t.Errorf("a schema without roots has a service:\n%s", got)
	}
}

// TestExtendImplicitSchema checks that an extension of a schema that is not
// defined extends the one of the default roots, as a subgraph of Apollo
// Federation 2 does, and can name another root.
func TestExtendImplicitSchema(t *testing.T) {
	got, diags := printed(t, "extend schema @link(url: \"https://specs.apollo.dev/federation/v2.0\") { mutation: Change }\n"+
		"type Query { a: Int }\ntype Change { b: Int }\ntype Mutation { c: Int }")
	if !strings.Contains(got, "service in.QueryService") || !strings.Contains(got, "service in.ChangeService") || strings.Contains(got, "MutationService") {
		t.Errorf("got\n%s", got)
	}
	if len(diags) != 1 || diags[0].Code != CodeUnsupported || !strings.Contains(diags[0].Message, "@link") {
		t.Errorf("%v", diags)
	}
}

// TestComments checks the descriptions: a block string loses the
// indentation that its lines have in common, and the reason of @deprecated
// is a paragraph of its own.
func TestComments(t *testing.T) {
	got, _ := printed(t, "type A {\n  \"\"\"\n  First line.\n\n    Indented.\n  \"\"\"\n  x: Int @deprecated(reason: \"Use y.\")\n  \"Short.\" y: Int\n}")
	if !strings.Contains(got, `doc "First line.\n\n  Indented.\n\nDeprecated: Use y."`) || !strings.Contains(got, `doc "Short."`) {
		t.Errorf("got\n%s", got)
	}
}

// TestRootAsType checks that a root type is a message too when a field holds
// it, as the payloads of Relay's mutations do.
func TestRootAsType(t *testing.T) {
	got, diags := printed(t, "type Query { a(x: Int): Int }\ntype Mutation { m: Payload }\ntype Payload { query: Query }")
	if !strings.Contains(got, "message in.Query\n    field a ") || !strings.Contains(got, "service in.QueryService") {
		t.Errorf("got\n%s", got)
	}
	if len(diags) != 0 {
		t.Errorf("the arguments of a root field are in its request, and dropped is nothing: %v", diags)
	}
}
