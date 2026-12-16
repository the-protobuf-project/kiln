package golden

import "testing"

func TestSame(t *testing.T) {
	r := &recorder{TB: t}
	Same(r, map[string]string{"a": "1", "b": "2"}, map[string]string{"a": "1", "b": "2"})
	r.none(t, "equal runs")

	r = &recorder{TB: t}
	Same(r, map[string]string{"a": "1", "b": "2"}, map[string]string{"a": "x", "c": "3"})
	for _, want := range []string{
		"a differs", "b is written on the first run only", "c is written on the second run only",
	} {
		if !r.has(want) {
			t.Errorf("failures miss %q:\n%s", want, r.text())
		}
	}
	if len(r.errors) != 3 || !r.has("sort the keys") {
		t.Errorf("want 3 failures in order, got:\n%s", r.text())
	}
}

func TestFirstDiff(t *testing.T) {
	if got := firstDiff("a\nb", "a\nb\nc"); got != "line 3:\n  want: \"<EOF>\"\n  got:  \"c\"" {
		t.Errorf("firstDiff = %q", got)
	}
	if got := firstDiff("x", "x"); got != "contents differ" {
		t.Errorf("firstDiff of equal text = %q", got)
	}
}
