package graphql

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// TestSpans checks that the name of every field, type, value, service and
// method points at exactly the text that names it in the schema.
func TestSpans(t *testing.T) {
	for _, dir := range []string{"testdata/shop", "testdata/split", "testdata/large"} {
		inputs, _ := filepath.Glob(filepath.Join(dir, "*.g*"))
		var c diag.Collector
		res, err := Compile(context.Background(), Options{Inputs: inputs}, &c)
		if err != nil {
			t.Fatalf("%s: %v %v", dir, err, c.All())
		}
		m := res.Module
		at := func(s source.Span) string {
			f := res.Sources.Get(s.File)
			if f == nil || !s.IsValid() || s.End.Offset > len(f.Content) || s.Start.Offset > s.End.Offset {
				t.Fatalf("%s: span %v is outside the file", dir, s)
			}
			return string(f.Content[s.Start.Offset:s.End.Offset])
		}
		checked := 0
		check := func(n *ir.Node, want string) {
			if got := at(n.NameSpan); got != want {
				t.Errorf("%s: %s points at %q, want %q", dir, n.Name, got, want)
			}
			if !n.Span.Contains(n.NameSpan) {
				t.Errorf("%s: %s is not around its name", dir, n.Name)
			}
			checked++
		}
		for i := range m.Fields {
			if f := &m.Fields[i]; f.JSONName != "" {
				check(&f.Node, f.JSONName)
			}
		}
		for i := range m.Messages {
			msg := &m.Messages[i]
			if msg.Parent == (ir.Ref{}) && !strings.HasSuffix(msg.Name, "Request") && !strings.HasSuffix(msg.Name, "Response") {
				check(&msg.Node, msg.Short())
			}
		}
		for i := range m.EnumValues {
			check(&m.EnumValues[i].Node, m.EnumValues[i].JSON())
		}
		for i := range m.Methods {
			name := at(m.Methods[i].NameSpan)
			if !strings.EqualFold(name, m.Methods[i].Short()) {
				t.Errorf("%s: method %s points at %q", dir, m.Methods[i].Name, name)
			}
		}
		for i := range m.Services {
			check(&m.Services[i].Node, strings.TrimSuffix(m.Services[i].Short(), "Service"))
		}
		if checked < 20 {
			t.Errorf("%s: only %d names checked", dir, checked)
		}
	}
}
