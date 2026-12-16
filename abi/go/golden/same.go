package golden

import (
	"slices"
	"testing"
)

// Same fails t for every file that differs between two runs of a plugin
// on the same input. Run the plugin twice in one test and pass both
// outputs.
//
// A golden test alone does not find this kind of bug. Go ranges over a
// map in a random order, so a plugin that writes a map's entries without
// sorting them can write different output on each run; the golden file
// was written by one run, and a later run often agrees with it. Two runs
// in one test catch it far more often.
func Same(t testing.TB, first, second map[string]string) {
	t.Helper()
	names := sorted(first)
	for _, n := range sorted(second) {
		if _, ok := first[n]; !ok {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		a, inA := first[name]
		b, inB := second[name]
		switch {
		case !inA:
			t.Errorf("output changes between runs: %s is written on the second run only", name)
		case !inB:
			t.Errorf("output changes between runs: %s is written on the first run only", name)
		case a != b:
			t.Errorf("output changes between runs: %s differs.\n%s\n"+
				"This is almost always a map written in range order; sort the keys first.",
				name, firstDiff(a, b))
		}
	}
}

// sorted returns the keys of files in order.
func sorted(files map[string]string) []string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}
