package openapi

import (
	"slices"
	"strings"
	"testing"
)

// bomDoc is a document that uses two things of OpenAPI 3.2: a parameter in the
// querystring, and the QUERY method. VERSION is its version.
const bomDoc = `openapi: VERSION
info: {title: Bom, version: '1.0.0'}
paths:
  /boms:
    get:
      operationId: listBoms
      parameters:
        - name: filters
          in: querystring
          content: {application/x-www-form-urlencoded: {schema: {type: object, properties: {limit: {type: integer}}}}}
      responses:
        '204': {description: ok}
    query:
      operationId: queryBoms
      responses:
        '204': {description: ok}
`

// said returns what compiling text reports, as "code: message" lines.
func said(t *testing.T, text string) []string {
	t.Helper()
	_, diags, _ := compileText(t, "api.yaml", text)
	var out []string
	for _, d := range diags {
		out = append(out, d.Code+": "+d.Message)
	}
	return out
}

// TestOlderDocumentsReportAsBefore checks that a 3.0 or 3.1 document that uses
// what only 3.2 has is reported as it was before 3.2 was read: the words are
// those of an unknown key and of a parameter that is in no known place.
func TestOlderDocumentsReportAsBefore(t *testing.T) {
	for _, v := range []string{"3.0.3", "3.1.0"} {
		want := []string{
			"openapi::invalid: a parameter needs a name, and in, which is one of path, query, header, cookie",
			"openapi::dropped: the API graph has no place for description of a response",
			"openapi::dropped: the API graph has no place for query of a path",
		}
		if got := said(t, strings.Replace(bomDoc, "VERSION", v, 1)); !slices.Equal(got, want) {
			t.Errorf("%s:\n got %q\nwant %q", v, got, want)
		}
	}
}

// TestV32ReportsItsOwn checks that the same document as 3.2 has the
// querystring, and says that the QUERY method has no place.
func TestV32ReportsItsOwn(t *testing.T) {
	want := []string{
		"openapi::dropped: the API graph has no place for description of a response",
		"openapi::dropped: the API graph has no place for the QUERY method of a path",
	}
	if got := said(t, strings.Replace(bomDoc, "VERSION", "3.2.0", 1)); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestOlderDocumentsKeepToWhatTheyHad checks that the other things of 3.2 stay
// what they were for an older document: a key that is not known, and a media
// type that is a $ref, which is not followed.
func TestOlderDocumentsKeepToWhatTheyHad(t *testing.T) {
	const doc = `openapi: VERSION
info: {title: T, version: '1'}
paths:
  /a:
    additionalOperations:
      COPY: {operationId: cp, responses: {}}
    post:
      operationId: p
      requestBody:
        content:
          application/json: {$ref: '#/components/mediaTypes/J'}
      responses: {}
components:
  mediaTypes:
    J: {schema: {type: object, properties: {a: {type: string}}}}
`
	older := []string{
		"openapi::dropped: the API graph has no place for additionalOperations of a path",
		"openapi::dropped: the API graph has no place for $ref of a media type",
		"openapi::dropped: the API graph has no place for mediaTypes of components",
	}
	for _, v := range []string{"3.0.3", "3.1.0"} {
		if got := said(t, strings.Replace(doc, "VERSION", v, 1)); !slices.Equal(got, older) {
			t.Errorf("%s:\n got %q\nwant %q", v, got, older)
		}
	}
	got := said(t, strings.Replace(doc, "VERSION", "3.2.0", 1))
	if want := "openapi::dropped: the API graph has no place for additionalOperations of a path"; !slices.Contains(got, want) {
		t.Errorf("3.2: got %q, want %q among them", got, want)
	}
	if slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "media type") || strings.Contains(s, "mediaTypes") }) {
		t.Errorf("3.2 follows the media type, got %q", got)
	}
}
