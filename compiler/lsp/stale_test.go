package lsp

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestNoOldAnswers edits a document quickly and asks about it after each
// edit. An answer is about the text the client had when it asked, or the
// error ContentModified; problems are never of an older version.
func TestNoOldAnswers(t *testing.T) {
	dir := workspace(t, library)
	c := start(t, Options{Delay: time.Millisecond})
	c.initialize(dir, nil)
	path := filepath.Join(dir, "acme/library/v1/book.proto")
	base := strings.TrimLeft(library["acme/library/v1/book.proto"], "\n")
	version := func(n int) string {
		text := strings.Replace(base, "// A book on a shelf.", fmt.Sprintf("// A book on shelf %d.", n), 1)
		if n%3 == 0 {
			text = strings.Replace(text, "Cover cover = 2;", "Cover cover = 2; Nope nope = 3;", 1)
		}
		return text
	}
	c.open(path, version(1), 1)
	asked := map[int]int{}
	for n := 2; n <= 40; n++ {
		c.change(path, version(n), n)
		asked[c.ask("textDocument/hover", docAt(path, at(base, "Book {", 0)))] = n
		if n%5 == 0 {
			time.Sleep(20 * time.Millisecond) // let some compiles finish
		}
	}
	modified := 0
	for id, n := range asked {
		var h Hover
		err := c.answer(id, &h)
		switch {
		case err != nil && err.Code == contentModified:
			modified++
		case err != nil:
			t.Errorf("version %d: %v", n, err)
		case n%3 != 0 && !strings.Contains(h.Contents.Value, fmt.Sprintf("A book on shelf %d.", n)):
			t.Errorf("version %d: %s", n, h.Contents.Value)
		}
	}
	t.Logf("%d of %d answers were ContentModified", modified, len(asked))
	last := c.diagnostics(fileURI(path), 40)
	if errorsIn(last) != 0 {
		t.Errorf("%+v", last.Diagnostics)
	}
	// What came before the last list was never of a newer version.
	newest := int32(0)
	for _, m := range c.seen {
		var p publishParams
		if json.Unmarshal(m.Params, &p); m.Method == "textDocument/publishDiagnostics" && p.URI == fileURI(path) {
			if *p.Version < newest {
				t.Errorf("version %d after %d", *p.Version, newest)
			}
			newest = *p.Version
			if bad := errorsIn(p) != 0; bad != (newest%3 == 0) {
				t.Errorf("version %d: %+v", newest, p.Diagnostics)
			}
		}
	}
	c.stop()
}
