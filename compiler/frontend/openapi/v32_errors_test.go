package openapi

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// TestV32Version checks that every release of 3.2 is read, and the next
// minor version is not.
func TestV32Version(t *testing.T) {
	for _, v := range []string{"3.2.0", "3.2.1", "3.2"} {
		res, diags, err := compileText(t, "api.yaml", "openapi: "+v+"\ninfo: {title: T, version: '1'}\n")
		if err != nil {
			t.Fatalf("%s: %v %v", v, err, diags)
		}
		if f, _ := res.Module.FileByPath("api.yaml"); res.Module.Files[f.Index].Edition != "3.2" {
			t.Errorf("%s: edition %q", v, res.Module.Files[f.Index].Edition)
		}
	}
	if _, diags, err := compileText(t, "api.yaml", "openapi: 3.3.0\ninfo: {title: T}\n"); err != ErrFailed ||
		!strings.Contains(diags[0].Message, "3.0, 3.1 and 3.2, and not version \"3.3.0\"") {
		t.Errorf("3.3: %v %v", err, diags)
	}
}

// TestQuerystringErrors checks the parameters in the querystring that kiln
// cannot read: each error names the parameter.
func TestQuerystringErrors(t *testing.T) {
	const form = "application/x-www-form-urlencoded"
	op := func(params string) string {
		return "paths: {/a: {get: {parameters: [" + params + "], responses: {}}}}\n"
	}
	qs := func(content string) string { return "{name: all, in: querystring, " + content + "}" }
	obj := "{type: object, properties: {a: {type: string}}}"
	for _, tc := range []struct {
		name, edition, text, says string
	}{
		{"with query", "3.2.0", op(qs("content: {"+form+": {schema: "+obj+"}}") + ", {name: page, in: query, schema: {type: string}}"),
			"page is in the query, and all is in the querystring"},
		{"two", "3.2.0", op(qs("content: {"+form+": {schema: "+obj+"}}") + ", {name: more, in: querystring, content: {" + form + ": {schema: " + obj + "}}}"),
			"two parameters in the querystring, all and more"},
		{"json", "3.2.0", op(qs("content: {application/json: {schema: " + obj + "}}")), "all is in the querystring, and kiln reads only content of " + form},
		{"schema", "3.2.0", op(qs("schema: " + obj)), "all is in the querystring, and needs one content"},
		{"no content", "3.2.0", op("{name: all, in: querystring}"), "all is in the querystring, and needs one content"},
		{"no schema", "3.2.0", op(qs("content: {" + form + ": {}}")), "its content has no schema"},
		{"string", "3.2.0", op(qs("content: {" + form + ": {schema: {type: string}}}")), "its schema must be an object with properties"},
		{"no properties", "3.2.0", op(qs("content: {" + form + ": {schema: {type: object, additionalProperties: {type: string}}}}")), "its schema must be an object with properties"},
		{"no name", "3.2.0", op("{in: querystring, content: {" + form + ": {schema: " + obj + "}}}"), "needs a name"},
		{"old", "3.1.0", op(qs("content: {" + form + ": {schema: " + obj + "}}")), "which OpenAPI 3.2 has, and this document is 3.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, diags, err := compileText(t, "api.yaml", "openapi: "+tc.edition+"\ninfo: {title: T, version: '1'}\n"+tc.text)
			if err != ErrFailed || res.Module != nil {
				t.Fatalf("err = %v, diagnostics %v", err, diags)
			}
			for _, d := range diags {
				if d.Severity == diag.Error {
					if d.Code != CodeInvalid || !strings.Contains(d.Message, tc.says) {
						t.Errorf("got %s %q, want %s %q", d.Code, d.Message, CodeInvalid, tc.says)
					}
					return
				}
			}
			t.Errorf("no error in %v", diags)
		})
	}
}
