package graphql_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/aip"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/frontend/graphql"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// TestLarge compiles a realistic schema in three files, in the manner of the
// APIs of code hosts: Relay connections, interfaces, unions, mutations with
// inputs and payloads, and subscriptions. It must give a graph without a
// warning, and facts that say what each operation does.
func TestLarge(t *testing.T) {
	res, diags, err := compile(t, filepath.Join("testdata", "large"))
	if err != nil {
		t.Fatal(err, diags)
	}
	for _, d := range diags {
		if d.Severity != diag.Note {
			t.Errorf("%v", d)
		}
	}
	m := res.Module
	if len(m.Files) != 3 || len(m.Messages) != 109 || len(m.Enums) != 14 || len(m.Services) != 3 || len(m.Methods) != 28 {
		t.Errorf("%d files, %d messages, %d enums, %d services, %d methods", len(m.Files), len(m.Messages), len(m.Enums), len(m.Services), len(m.Methods))
	}
	var found diag.Collector
	table := fact.NewTable(m, &found, aip.Edition)
	aip.Register(table)
	q := table.Query()
	for i := range m.Methods {
		r := ir.Ref{Kind: ir.KindMethod, Index: uint32(i)}
		service := m.Services[m.Methods[i].Parent].Short()
		reads := fact.Get(q, aip.ReadOnly, r).V
		if want := service != "MutationService"; reads != want {
			t.Errorf("%s: read_only is %v", m.Methods[i].Name, reads)
		}
		if again := fact.Get(q, aip.Idempotent, r).V; again != reads {
			t.Errorf("%s: idempotent is %v", m.Methods[i].Name, again)
		}
		if m.Methods[i].ServerStreaming != (service == "SubscriptionService") {
			t.Errorf("%s: streaming is %v", m.Methods[i].Name, m.Methods[i].ServerStreaming)
		}
	}
	issue, _ := m.Lookup("large.Issue")
	if got := fact.Get(q, aip.Summary, issue).V; got != "An issue, which tracks work, a question or a bug." {
		t.Errorf("summary of Issue: %q", got)
	}
	if all := found.All(); len(all) > 0 {
		t.Errorf("the facts reported %v", all)
	}
}

// TestMany compiles a schema of thousands of types that refer to each other,
// as the largest public schemas have, within a few seconds.
func TestMany(t *testing.T) {
	var b strings.Builder
	const n = 3000
	b.WriteString("type Query {\n")
	for i := range n {
		fmt.Fprintf(&b, "  thing%d(id: ID!, first: Int = 10): Thing%d\n", i, i)
	}
	b.WriteString("}\n")
	for i := range n {
		fmt.Fprintf(&b, "\"Thing %d.\"\ntype Thing%d {\n  id: ID!\n  next: Thing%d\n  list: [Thing%d!]!\n  state: State\n}\n", i, i, (i+1)%n, (i*7)%n)
	}
	b.WriteString("enum State { ON OFF }\n")
	dir := t.TempDir()
	path := filepath.Join(dir, "schema.graphql")
	start := time.Now()
	res, err := graphql.Compile(context.Background(), graphql.Options{Inputs: []string{path}, Replace: map[string][]byte{"schema.graphql": []byte(b.String())}}, nil)
	if err != nil || len(res.Module.Methods) != n || len(res.Module.Messages) != 2*n {
		t.Fatalf("err %v, %d methods", err, len(res.Module.Methods))
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("took %v", took)
	}
}
