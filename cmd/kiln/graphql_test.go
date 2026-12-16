package main

import (
	"os"
	"strings"
	"testing"
)

// shopSchema is a small GraphQL schema.
const shopSchema = `type Query {
  pet(id: ID!): Pet
}

type Mutation {
  adopt(id: ID!): Pet
}

type Pet {
  name: String!
  tag: String
}
`

func TestGraphQL(t *testing.T) {
	git, _ := repo(t)
	if err := os.WriteFile("schema.graphql", []byte(shopSchema), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "schema.graphql")
	git("commit", "-q", "-m", "schema")
	code, out, errs := kiln("--emit=ir", "schema.graphql")
	if code != 0 || !strings.Contains(out, ".Pet\n") || !strings.Contains(out, ".QueryService\n") || !strings.Contains(out, ".MutationService\n") {
		t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	code, out, _ = kiln("--explain=aip.read_only@"+pkgOf(out)+".QueryService.Pet", "schema.graphql")
	if code != 0 || !strings.Contains(out, "value   true") {
		t.Errorf("a query: exit %d, %s", code, out)
	}
	fakePlugin(t, "exit 0") // so that a plugin is found and it is the input that is wrong
	for _, args := range [][]string{{"--emit=descriptors"}, {"--emit=fake=gen"}, {"--fix"}} {
		code, _, errs := kiln(append(args, "schema.graphql")...)
		if code != 2 || !strings.Contains(errs, "protos") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errs)
		}
	}
	if code, _, errs := kiln("schema.graphql", "api.yaml"); code != 1 || !strings.Contains(errs, "kiln::input::mixed") {
		t.Errorf("mixed: exit %d, stderr %q", code, errs)
	}
	if code, _, errs := kiln("schema.graphql", "query.graphql"); code != 1 || !strings.Contains(errs, "graphql::input") {
		t.Errorf("a file that is not there: exit %d, stderr %q", code, errs)
	}
	change(t, "schema.graphql", "  name: String!\n", "  weight: Float\n  name: String!\n")
	if code, _, errs := kiln("--against=HEAD", "schema.graphql"); code != 0 {
		t.Errorf("a field added: exit %d, stderr:\n%s", code, errs)
	}
	change(t, "schema.graphql", "  tag: String\n", "")
	code, _, errs = kiln("--against=HEAD", "schema.graphql")
	if code != 1 || !strings.Contains(errs, "error[kiln::breaking::removed]: field tag of Pet was removed") || !strings.Contains(errs, "HEAD:schema.graphql") {
		t.Errorf("a field removed: exit %d, stderr:\n%s", code, errs)
	}
}

// pkgOf returns the package that the text form of a graph names first.
func pkgOf(ir string) string {
	_, rest, _ := strings.Cut(ir, "  package ")
	name, _, _ := strings.Cut(rest, "\n")
	return name
}
