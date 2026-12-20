package openapi

import (
	"fmt"
	"strings"
	"testing"
)

// TestTagSummary checks that a tag with a summary and no description has the
// summary as the comment of its service, in every version, and that the notes
// are those that v0.2.1 gave: the summary of a tag is reported, as is each of
// parent and kind.
func TestTagSummary(t *testing.T) {
	const doc = `openapi: %s
info: {title: T, version: '1'}
tags:
  - name: rooms
    summary: Rooms of the house.%s
paths:
  /rooms:
    get:
      operationId: listRooms
      tags: [rooms]
      responses:
        '200': {description: ok}
`
	for _, version := range []string{"3.0.3", "3.1.0", "3.2.0"} {
		res, diags, err := compileText(t, "api.yaml", fmt.Sprintf(doc, version, ""))
		if err != nil {
			t.Fatalf("%s: %v", version, err)
		}
		if got := res.Module.Services[0].Comment; got != "Rooms of the house." {
			t.Errorf("%s: comment %q", version, got)
		}
		want := "the API graph has no place for summary of a tag\nthe API graph has no place for description of a response"
		if got := notes(diags); got != want {
			t.Errorf("%s: notes:\n%s\nwant:\n%s", version, got, want)
		}
	}
	both := "\n    description: All rooms.\n    parent: x\n    kind: nav"
	res, diags, _ := compileText(t, "api.yaml", fmt.Sprintf(doc, "3.2.0", both))
	if got := res.Module.Services[0].Comment; got != "All rooms." {
		t.Errorf("comment %q", got)
	}
	for _, key := range []string{"summary", "parent", "kind"} {
		if got := notes(diags); strings.Count(got, key+" of a tag") != 1 {
			t.Errorf("notes for %s:\n%s", key, got)
		}
	}
}
