package naming

import "testing"

func TestGoDoc(t *testing.T) {
	check(t, "GoDoc", GoDoc, map[string]string{
		"":                                  "",
		"   \n\t ":                          "",
		"Human-readable name.":              "\t// Human-readable name.\n",
		"line one\nline two":                "\t// line one\n\t// line two\n",
		"trailing space   \nkept trimmed  ": "\t// trailing space\n\t// kept trimmed\n",
	})
}

func TestGoFile(t *testing.T) {
	used := map[string]bool{}
	cases := []struct{ name, guard, want string }{
		{"VenueKind", "enum", "venue_kind.go"},
		{"Kind", "enum", "kind.go"},
		{"PropertyUnits", "schema", "property_units.go"},
		// The last word is an operating system, so the guard is added.
		{"FooWindows", "enum", "foo_windows_enum.go"},
		// A single word that is a constraint is guarded too.
		{"Test", "schema", "test_schema.go"},
		// No guard: the name stays as it is.
		{"BarLinux", "", "bar_linux.go"},
	}
	for _, c := range cases {
		if got := GoFile(c.name, c.guard, used); got != c.want {
			t.Errorf("GoFile(%q, %q) = %q, want %q", c.name, c.guard, got, c.want)
		}
	}
}

func TestGoFileTwice(t *testing.T) {
	used := map[string]bool{}
	if got := GoFile("Order", "schema", used); got != "order.go" {
		t.Fatalf("first = %q, want order.go", got)
	}
	if got := GoFile("Order", "schema", used); got != "order2.go" {
		t.Fatalf("second = %q, want order2.go", got)
	}
}

func TestUnique(t *testing.T) {
	used := map[string]bool{}
	for i, want := range []string{"name", "name2", "name3"} {
		if got := Unique("name", used); got != want {
			t.Errorf("call %d = %q, want %q", i, got, want)
		}
	}
	taken := map[string]bool{"x": true}
	if got := Unique("x", taken); got != "x2" {
		t.Errorf("taken base = %q, want x2", got)
	}
}
