package openapi

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	irtext "github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// printed compiles text as the only document and returns its graph as text.
func printed(t *testing.T, name, doc string) string {
	t.Helper()
	res, diags, err := compileText(t, name, doc)
	if err != nil {
		t.Fatalf("%v %v", err, diags)
	}
	f, _ := res.Module.FileByPath(name)
	return irtext.PrintFiles(res.Module, []ir.FileID{ir.FileID(f.Index)})
}

// TestByteOrderMark reads a JSON file that starts with the mark that editors
// on Windows write, as YAML is read.
func TestByteOrderMark(t *testing.T) {
	got := printed(t, "api.json", "\xef\xbb\xbf"+`{"openapi": "3.1.0", "info": {"title": "T", "version": "1"}}`)
	if !strings.Contains(got, "package t.v1") {
		t.Errorf("got\n%s", got)
	}
	_, diags, _ := compileText(t, "api.json", "\xef\xbb\xbf{,}")
	if len(diags) != 1 || diags[0].Span.Start.Offset != 4 {
		t.Errorf("the error is not at the comma: %v", diags)
	}
}

// TestMixedEnum checks that a list of values of several types puts each value
// in the branch of its type: the number 1 is no value of the enum of strings.
func TestMixedEnum(t *testing.T) {
	got := printed(t, "api.yaml", "openapi: 3.1.0\ninfo: {title: T, version: '1'}\ncomponents:\n  schemas:\n"+
		"    A: {type: object, properties: {m: {enum: [a, 1, true]}, c: {type: [string, integer], const: 5}}}\n")
	if !strings.Contains(got, "value STRING_VALUE_A") || strings.Contains(got, "STRING_VALUE_1") || strings.Contains(got, "STRING_VALUE_TRUE") || strings.Contains(got, "STRING_VALUE_5") {
		t.Errorf("got\n%s", got)
	}
}

// TestServerVariables checks that a variable in the URL of a server is its
// default, and no variable of the HTTP rule that names no field.
func TestServerVariables(t *testing.T) {
	head := "openapi: 3.0.3\ninfo: {title: T, version: '1'}\npaths: {/a: {get: {responses: {}}}}\n"
	got := printed(t, "api.yaml", head+"servers:\n  - url: '{scheme}://{region}.x.org/{base}/api'\n"+
		"    variables: {scheme: {default: https}, region: {default: eu}, base: {default: v2}}\n")
	if !strings.Contains(got, "host eu.x.org\n") || !strings.Contains(got, "http GET /v2/api/a\n") {
		t.Errorf("got\n%s", got)
	}
	got = printed(t, "api.yaml", head+"servers: [{url: '/{base}/api'}]\n")
	if !strings.Contains(got, "http GET /a\n") {
		t.Errorf("a variable without a default: got\n%s", got)
	}
}

// TestStructName checks what is said of the name of an object without
// properties, which is a Struct: it is an object, so the note must not say
// that it is none.
func TestStructName(t *testing.T) {
	_, diags, err := compileText(t, "api.yaml", "openapi: 3.1.0\ninfo: {title: T, version: '1'}\ncomponents: {schemas: {Bag: {type: object}}}\n")
	if err != nil || len(diags) != 1 || !strings.Contains(diags[0].Message, "becomes no message and no enum") {
		t.Errorf("%v %v", err, diags)
	}
}

// TestLongChain compiles schemas that each stand for the next. Following the
// chain anew from each of them took minutes.
func TestLongChain(t *testing.T) {
	var doc strings.Builder
	doc.WriteString("openapi: 3.1.0\ninfo: {title: T, version: '1'}\ncomponents:\n  schemas:\n")
	const n = 10000
	for i := range n {
		fmt.Fprintf(&doc, "    S%d: {$ref: '#/components/schemas/S%d'}\n", i, i+1)
	}
	fmt.Fprintf(&doc, "    S%d: {type: object, properties: {a: {type: string}}}\n", n)
	start := time.Now()
	if got := printed(t, "api.yaml", doc.String()); !strings.Contains(got, "message t.v1.S10000") {
		t.Errorf("got\n%s", got)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("took %v", took)
	}
}
