// Package config reads kiln.yaml.
//
// The file is optional and holds only what convention cannot know. kiln
// runs the same with no file as with an empty one. What it may hold today:
//
//	edition: 2026            # pin the edition of the derivation rules
//	overlay:                 # set facts without editing the protos
//	  - match: acme.library.v1.LibraryService.Get*
//	    set:
//	      aip.read_only: true
//	lint:                    # raise the level of a lint rule
//	  core::0192::has-comments: deny
//	builtins:                # the files that are built into kiln
//	  comments: true         # give them the comments of their .proto text
//	against:                 # accept a breaking change that is meant
//	  accept:
//	    - break: renamed
//	      node: acme.library.v1.Book.title
//	      reason: No client has read it since 2024.
//
// Parsing is strict: a key the file may not hold is an error that names the
// keys it may. Every value keeps the span it was written at, so a
// diagnostic about a setting points at its line.
package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Name is the file kiln looks for in the working directory.
const Name = "kiln.yaml"

// Diagnostic codes this package reports.
const (
	// CodeRead is reported when the file cannot be read.
	CodeRead = "kiln::config::read"
	// CodeSyntax is reported when the file is not valid YAML.
	CodeSyntax = "kiln::config::syntax"
	// CodeUnknownKey is reported for a key the file may not hold.
	CodeUnknownKey = "kiln::config::unknown-key"
	// CodeBadValue is reported for a value of the wrong shape.
	CodeBadValue = "kiln::config::bad-value"
)

// File is the content of one kiln.yaml. The zero File is what kiln uses
// when there is none.
type File struct {
	// Path is where the file was read from, or "" when there is none.
	Path string
	// Edition pins the edition of the derivation rules. Zero means the
	// newest the binary knows.
	Edition int
	// Overlay lists the overlay rules in the order written.
	Overlay []Rule
	// Lint lists the levels of lint rules in the order written.
	Lint []LintLevel
	// Accept lists the breaking changes that are meant, in the order
	// written.
	Accept []Accept
	// Builtins says what to do with the files built into kiln.
	Builtins Builtins
}

// Rule sets facts on the nodes a selector matches.
type Rule struct {
	// Match is the selector: a glob over full names, or a resource type.
	Match     string
	MatchSpan source.Span
	// Set lists the facts to set, in the order written.
	Set []Setting
}

// Setting is one fact and the value to give it.
type Setting struct {
	Key string
	// Value is a bool, an int, a float64 or a string.
	Value any
	// Span covers the value.
	Span source.Span
}

// LintLevel gives a level to a lint rule, or to every rule whose code starts
// with a name.
type LintLevel struct {
	Rule  string
	Level string
	// Reason says why the rule is allowed, when it is.
	Reason string
	// Span covers the name of the rule.
	Span source.Span
}

// Load reads the file at path. An empty path means Name in the working
// directory, and then a missing file is not an error: Load returns the zero
// File. The file's text is added to sources so diagnostics can show it. When
// replace has an entry for the path, or for the absolute form of it, that is
// used as the text of the file, which then need not be on disk.
// Problems are reported to out; if there is any, Load returns false.
func Load(path string, replace map[string][]byte, sources *source.Set, out diag.Sink) (*File, bool) {
	optional := path == ""
	if optional {
		path = Name
	}
	data, given := replace[path]
	if abs, err := filepath.Abs(path); err == nil && !given {
		data, given = replace[abs]
	}
	var err error
	if !given {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		if optional && errors.Is(err, fs.ErrNotExist) {
			return &File{}, true
		}
		out.Report(diag.New(CodeRead, diag.Error, source.Span{File: path}, "cannot read the configuration: %v", err))
		return nil, false
	}
	f := source.NewFile(path, data)
	f.Disk = path
	return parse(f, sources, out)
}
