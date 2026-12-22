package proto

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestWalkFollowsLinks checks that a directory given through a symbolic
// link is read, that a link below it is followed, and that a link back up
// does not go round for ever.
func TestWalkFollowsLinks(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"real/a.proto", "real/sub/b.proto", "other/c.proto", "real/notes.txt"} {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for link, to := range map[string]string{"link": "real", "real/more": "../other", "real/sub/up": "..", "real/gone.proto": "nowhere"} {
		if err := os.Symlink(filepath.FromSlash(to), filepath.Join(root, filepath.FromSlash(link))); err != nil {
			t.Skip(err)
		}
	}
	got, err := walk(filepath.Join(root, "link"))
	if err != nil {
		t.Fatal(err)
	}
	for i, path := range got {
		rel, _ := filepath.Rel(filepath.Join(root, "link"), path)
		got[i] = filepath.ToSlash(rel)
	}
	slices.Sort(got)
	if want := []string{"a.proto", "gone.proto", "more/c.proto", "sub/b.proto"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
