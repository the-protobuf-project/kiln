// Package view turns the API graph into a page a person can explore: the
// services, resources and messages as boxes, the references between them as
// lines, and every fact with where it came from.
//
// The page is one HTML file with its data, style and code inside. It loads
// nothing from the network, so it can be opened from disk, attached to a
// review or served as it is. It is written in web, with SvelteKit and ui-sdk;
// "npm run build" there writes dist/index.html.
package view

import (
	_ "embed"
	"encoding/json"
	"html"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

//go:embed dist/index.html
var page string

// Page returns the HTML page for the declarations of files. Asking for the
// facts may report diagnostics to the sink facts was made with.
func Page(facts *fact.Table, files []ir.FileID) ([]byte, error) {
	g := New(facts, files)
	data, err := json.Marshal(g) // escapes <, > and &, so it cannot end its script element
	if err != nil {
		return nil, err
	}
	return []byte(strings.NewReplacer(
		"{{title}}", html.EscapeString(g.Title),
		"{{graph}}", string(data),
	).Replace(page)), nil
}
