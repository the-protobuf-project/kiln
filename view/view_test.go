package view_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/driver"
	"github.com/the-protobuf-project/kiln/view"
)

// library compiles the library in testdata and fails if it has a problem.
func library(t *testing.T) (*driver.Result, *diag.Collector) {
	t.Helper()
	var found diag.Collector
	res, err := driver.Load(context.Background(), driver.Options{Inputs: []string{"testdata/library"}}, &found)
	if err != nil {
		t.Fatalf("%v: %v", err, found.All())
	}
	return res, &found
}

// graph returns the graph of the library and its boxes by id.
func graph(t *testing.T) (*view.Graph, map[string]view.Node) {
	t.Helper()
	res, found := library(t)
	g := view.New(res.Facts, res.Roots)
	if ds := found.All(); len(ds) > 0 {
		t.Errorf("asking for the facts reported: %v", ds)
	}
	nodes := map[string]view.Node{}
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	return g, nodes
}

func TestRoles(t *testing.T) {
	g, nodes := graph(t)
	if g.Title != "acme.library.v1" {
		t.Errorf("title %q", g.Title)
	}
	for id, want := range map[string]string{
		"service:acme.library.v1.LibraryService":    "service",
		"message:acme.library.v1.Book":              "resource",
		"message:acme.library.v1.Author":            "message",
		"message:acme.library.v1.GetBookRequest":    "envelope",
		"message:acme.library.v1.ListBooksResponse": "envelope",
		"enum:acme.library.v1.Book.State":           "enum",
		"message:google.protobuf.Timestamp":         "", // only imported
	} {
		if got := nodes[id].Role; got != want {
			t.Errorf("%s is %q, want %q", id, got, want)
		}
	}
}

func TestEdges(t *testing.T) {
	g, nodes := graph(t)
	got := map[string]bool{}
	for _, e := range g.Edges {
		from, to := nodes[e.From], nodes[e.To]
		if from.ID == "" || to.ID == "" {
			t.Fatalf("%+v has an end that is not a node", e)
		}
		got[from.Name+"."+from.Rows[e.Row].Name+" "+e.Kind+" "+to.Name] = true
	}
	for _, want := range []string{
		"LibraryService.ListBooks acts Book",
		"LibraryService.DeleteBook acts Book",
		"LibraryService.ListBooks carries ListBooksResponse",
		"LibraryService.GetBook carries GetBookRequest",
		"Book.authors type Author",
		"Book.reader reference Reader",
		"Author.teacher type Author",
		"ListBooksRequest.parent reference Shelf",
	} {
		if !got[want] {
			t.Errorf("no line %q", want)
		}
	}
	if t.Failed() {
		t.Log(got)
	}
}

func TestDetail(t *testing.T) {
	_, nodes := graph(t)
	get := nodes["service:acme.library.v1.LibraryService"].Rows[0]
	if get.Tag != "GET" || get.Type != "Book" || get.Comment != "Retrieves one book." {
		t.Errorf("GetBook: %+v", get)
	}
	if !strings.HasPrefix(get.Source, "rpc GetBook(") || !strings.Contains(get.Source, "\n  option (google.api.http)") || !strings.HasSuffix(get.Source, "\n}") {
		t.Errorf("source keeps its indentation:\n%s", get.Source)
	}
	facts := map[string]view.Fact{}
	for _, f := range append(get.Facts, nodes["message:acme.library.v1.Book"].Facts...) {
		facts[f.Key] = f
	}
	if f := facts["aip.read_only"]; f.Value != "true" || f.From != "derived" || f.Rule != "aip/read-only-from-class" || f.Reads[0] != "aip.method_class" {
		t.Errorf("aip.read_only: %+v", f)
	}
	if f := facts["aip.parent"]; f.Value != "library.acme.com/Shelf" {
		t.Errorf("a resource's facts are not on its message: %+v", f)
	}
}

func TestPage(t *testing.T) {
	res, _ := library(t)
	page, err := view.Page(res.Facts, res.Roots)
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if strings.Contains(html, "{{title}}") || strings.Contains(html, "{{graph}}") {
		t.Error("a placeholder is left in the page")
	}
	for _, outside := range []string{`href="/`, `href="./`, `src="/`, `src="./`, `src="http`, `href="http`} {
		if strings.Contains(html, outside) {
			t.Errorf("the page loads something: %s", outside)
		}
	}
	_, data, _ := strings.Cut(html, `id="graph">`)
	data, _, _ = strings.Cut(data, "</script>")
	var g view.Graph
	if err := json.Unmarshal([]byte(data), &g); err != nil || len(g.Nodes) == 0 {
		t.Errorf("the page holds no graph, or the text of a proto has ended it: %v", err)
	}
}
