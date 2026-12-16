package pattern

import (
	"reflect"
	"testing"
)

func TestParseTemplate(t *testing.T) {
	tests := []struct {
		in   string
		vars []Variable
		verb string
	}{
		{"/v1/{name=shelves/*/books/*}", []Variable{{"name", "shelves/*/books/*"}}, ""},
		{"/v1/{name=shelves/*/books/*}:archive", []Variable{{"name", "shelves/*/books/*"}}, "archive"},
		{"/v1/{parent=shelves/*}/books", []Variable{{"parent", "shelves/*"}}, ""},
		{"/v1/{parent=shelves/*}/books:batchGet", []Variable{{"parent", "shelves/*"}}, "batchGet"},
		{"/v1/{book.name=shelves/*/books/*}", []Variable{{"book.name", "shelves/*/books/*"}}, ""},
		{"/v1/shelves/{shelf}/books/{book}", []Variable{{"shelf", "*"}, {"book", "*"}}, ""},
		{"/v1/{name=**}", []Variable{{"name", "**"}}, ""},
		{"/v1/books:search", nil, "search"},
		{"/v1/shelves/*/books", nil, ""},
		{"/v1:translateText", nil, "translateText"},
	}
	for _, tt := range tests {
		got, err := ParseTemplate(tt.in)
		if err != nil {
			t.Errorf("ParseTemplate(%q): %v", tt.in, err)
			continue
		}
		if !reflect.DeepEqual(got.Variables, tt.vars) || got.Verb != tt.verb {
			t.Errorf("ParseTemplate(%q) = %+v, want %v and verb %q", tt.in, got, tt.vars, tt.verb)
		}
	}
}

func TestParseTemplateRejects(t *testing.T) {
	bad := []string{
		"", "v1/books", "/", "//", "/v1/", "/v1//books", "/v1/{name", "/v1/name}",
		"/v1/{}", "/v1/{=shelves/*}", "/v1/{name=}", "/v1/{name=shelves//books}",
		"/v1/{name=shelves/{shelf}}", "/v1/{1name}", "/v1/{a..b}", "/v1/{name}books",
		"/v1/books:", "/v1/books:a:b", "/v1/{name=a:b}", "/v1/bo oks", "/:verb", "/v1/{a b}",
	}
	for _, in := range bad {
		if got, err := ParseTemplate(in); err == nil {
			t.Errorf("ParseTemplate(%q) = %+v, want an error", in, got)
		}
	}
}
