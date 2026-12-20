package driver

import (
	"os"
	"regexp"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// CodeRemote is reported when an input, or the version given to --against, is
// a URL. kiln never fetches.
const CodeRemote = "kiln::input::remote"

// scheme matches the start of a URL: a scheme and "://".
var scheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)

// isRemote reports whether path is a URL that kiln would have to fetch. A file
// that exists is never one, whatever its name.
func isRemote(path string) bool {
	if !scheme.MatchString(path) {
		return false
	}
	_, err := os.Stat(path)
	return err != nil
}

// reportRemote reports each of paths that is a URL, and returns whether there
// was one.
func reportRemote(paths []string, out diag.Sink) bool {
	found := false
	for _, p := range paths {
		if !isRemote(p) {
			continue
		}
		found = true
		out.Report(diag.New(CodeRemote, diag.Error, source.Span{File: p}, "kiln does not fetch %s", p).
			WithHelp("save the document to a file and pass that; for a GraphQL endpoint, save its schema as SDL"))
	}
	return found
}
