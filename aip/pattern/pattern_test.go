package pattern

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in          string
		collections []string
		variables   []string
		singleton   bool
		parent      string // "" for a top-level pattern
	}{
		{"shelves/{shelf}", []string{"shelves"}, []string{"shelf"}, false, ""},
		{"shelves/{shelf}/books/{book}", []string{"shelves", "books"}, []string{"shelf", "book"}, false, "shelves/{shelf}"},
		{"users/{user}/settings", []string{"users", "settings"}, []string{"user"}, true, "users/{user}"},
		{"settings", []string{"settings"}, nil, true, ""},
		{"a/{a}/b/{b}/c/{c}", []string{"a", "b", "c"}, []string{"a", "b", "c"}, false, "a/{a}/b/{b}"},
		{"a/{a}/b/{b}/config", []string{"a", "b", "config"}, []string{"a", "b"}, true, "a/{a}/b/{b}"},
		{"projects/{project}/global/networks/{network}", []string{"projects", "global", "networks"}, []string{"project", "network"}, false, "projects/{project}"},
		{"users/{user}/blurbs/{legacy_user}~{blurb}", []string{"users", "blurbs"}, []string{"user", "legacy_user", "blurb"}, false, "users/{user}"},
	}
	for _, tt := range tests {
		p, err := Parse(tt.in)
		if err != nil {
			t.Errorf("Parse(%q): %v", tt.in, err)
			continue
		}
		if got := p.String(); got != tt.in {
			t.Errorf("%q: String = %q", tt.in, got)
		}
		if got := p.CollectionIDs(); !reflect.DeepEqual(got, tt.collections) {
			t.Errorf("%q: CollectionIDs = %v, want %v", tt.in, got, tt.collections)
		}
		if got := p.Variables(); !reflect.DeepEqual(got, tt.variables) {
			t.Errorf("%q: Variables = %v, want %v", tt.in, got, tt.variables)
		}
		if got := p.Singleton(); got != tt.singleton {
			t.Errorf("%q: Singleton = %v", tt.in, got)
		}
		parent, ok := p.Parent()
		if ok != (tt.parent != "") || parent.String() != tt.parent {
			t.Errorf("%q: Parent = %q, %v, want %q", tt.in, parent, ok, tt.parent)
		}
	}
}

func TestParseRejects(t *testing.T) {
	bad := []string{
		"", "/", "/shelves", "shelves/", "shelves//books", "shelves/{shelf",
		"shelves/shelf}", "shelves/{}", "shelves/{1x}", "shelves/{a b}",
		"shelves/{shelf}x", "shelves/x{shelf}", "shelves/{a}{b}", "shelves/{a}~",
		"shelves/{a}/books/{a}", "shelves/*", "shelves/{name=*}", "she lves/{s}",
		"shelves/{shelf}:archive", "shelves/{{shelf}}", "{", "}", "{}~{}",
	}
	for _, in := range bad {
		if p, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %v, want an error", in, p)
		}
	}
}

func TestRelations(t *testing.T) {
	tests := []struct {
		parent, child string
		want          bool
	}{
		{"shelves/{shelf}", "shelves/{shelf}/books/{book}", true},
		{"shelves/{shelf_id}", "shelves/{shelf}/books/{book}", true},
		{"users/{user}", "users/{user}/settings", true},
		{"shelves/{shelf}/books/{book}", "shelves/{shelf}/books/{book}/pages/{page}", true},
		{"shelves/{shelf}", "shelves/{shelf}/books/{book}/pages/{page}", false},
		{"publishers/{publisher}", "shelves/{shelf}/books/{book}", false},
		{"shelves/{shelf}/books/{book}", "shelves/{shelf}", false},
		{"shelves/{shelf}", "shelves/{shelf}", false},
		{"shelves", "shelves/{shelf}", false},
	}
	for _, tt := range tests {
		p, c := must(t, tt.parent), must(t, tt.child)
		if got := p.IsParentOf(c); got != tt.want {
			t.Errorf("%q.IsParentOf(%q) = %v", tt.parent, tt.child, got)
		}
	}
	if (Pattern{}).Matches(Pattern{}) || (Pattern{}).IsParentOf(must(t, "shelves/{shelf}")) {
		t.Error("the zero Pattern matches something")
	}
	if a, b := must(t, "a/{x}~{y}"), must(t, "a/{x}"); a.Matches(b) {
		t.Error("a segment of two variables matches a segment of one")
	}
}

// must parses a pattern the test knows to be good.
func must(t *testing.T, s string) Pattern {
	t.Helper()
	p, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestNoPanic feeds both parsers every prefix and suffix of good and bad
// input, with a few characters swapped in, and only asks that they return.
func TestNoPanic(t *testing.T) {
	seeds := []string{
		"shelves/{shelf}/books/{book}", "users/{user}/blurbs/{a}~{b}",
		"/v1/{name=shelves/*/books/*}:archive", "/v1/{parent=shelves/*}/books", "/v1/{a.b=**}/x:y",
	}
	for _, seed := range seeds {
		for i := 0; i <= len(seed); i++ {
			for _, in := range []string{seed[:i], seed[i:], seed[:i] + "{" + seed[i:], seed[:i] + "}" + seed[i:],
				seed[:i] + ":" + seed[i:], seed[:i] + "/" + seed[i:], seed[:i] + "=" + seed[i:], strings.Repeat(seed[i:], 2)} {
				Parse(in)
				ParseTemplate(in)
			}
		}
	}
}
