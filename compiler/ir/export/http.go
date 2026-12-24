package export

import (
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// httpRule writes one HTTP rule, with the variables its path binds.
func httpRule(h ir.HTTPRule) irv1.HTTPRule {
	return irv1.HTTPRule{Verb: h.Verb, Path: h.Path, Body: h.Body, ResponseBody: h.ResponseBody, Variables: variables(h.Path)}
}

// variables returns the variables of a path template of google.api.http, in
// the order written: for "/v1/{name=shelves/*/books/*}:archive" the field
// "name" with the template "shelves/*/books/*". A variable with no "=" has
// the template "*", as google/api/http.proto says. It returns none for a
// path with a brace that is not closed.
func variables(path string) []irv1.PathVariable {
	var out []irv1.PathVariable
	for {
		open := strings.IndexByte(path, '{')
		if open < 0 {
			return out
		}
		end := strings.IndexByte(path[open:], '}')
		if end < 0 {
			return nil
		}
		field, template, ok := strings.Cut(path[open+1:open+end], "=")
		if !ok {
			template = "*"
		}
		out = append(out, irv1.PathVariable{Field: field, Template: template})
		path = path[open+end+1:]
	}
}
