package ir

import "testing"

func TestResourceFrom(t *testing.T) {
	const book = "a.com/Book"
	message := Ref{Kind: KindMessage}
	m := &Module{}
	for i, pkg := range []string{"acme.library.v1beta1", "acme.library.v1", "acme.shop.v1", ""} {
		m.Files = append(m.Files, File{Package: pkg})
		r := Resource{Node: Node{Name: book, File: FileID(i)}}
		if i < 2 {
			r.Message = message
		}
		m.Resources = append(m.Resources, r)
	}
	for pkg, want := range map[string]uint32{
		"acme.library.v1":      1, // its own
		"acme.library.v1beta1": 0,
		"acme.library.v2":      0, // as near to both: the first
		"acme.shop.v1":         0, // a message before its own definition
		"other":                0,
	} {
		if r, ok := m.ResourceFrom(book, pkg); !ok || r.Index != want {
			t.Errorf("from %s: %+v, %v, want %d", pkg, r, ok, want)
		}
	}
	// Among definitions only, the package decides.
	if r := m.Nearest(m.ResourcesOf(book)[2:], "acme.shop.v1.admin"); r.Index != 2 {
		t.Errorf("nearest definition = %+v", r)
	}
	if _, ok := m.ResourceFrom("a.com/Pen", "acme.library.v1"); ok {
		t.Error("found a resource that is not declared")
	}
}
