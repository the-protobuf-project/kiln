package proto

import (
	"errors"
	"io/fs"
	"strings"

	"github.com/bufbuild/protocompile"
	"github.com/bufbuild/protocompile/linker"
	"github.com/bufbuild/protocompile/parser"
	"github.com/bufbuild/protocompile/reporter"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// errReported marks a file whose parse errors are already in the report.
// The resolver returns it so the compiler gives up on the file, and the
// compiler's own error about that is then dropped.
var errReported = errors.New("proto: file has errors that were already reported")

// linkCode returns the code for an error the compiler reports after parsing.
// protocompile gives these errors no type, so an import cycle is recognised
// by the fixed start of its message.
func linkCode(err error) string {
	var pos reporter.ErrorWithPos
	if errors.As(err, &pos) {
		err = pos.Unwrap()
	}
	if strings.HasPrefix(err.Error(), "cycle found in imports") {
		return CodeImportCycle
	}
	return CodeLink
}

// warningCode returns the code for a warning.
func warningCode(err error) string {
	var unused linker.ErrorUnusedImport
	switch {
	case errors.As(err, &unused):
		return CodeUnusedImport
	case errors.Is(err, parser.ErrNoSyntax):
		return CodeNoSyntax
	}
	return CodeWarning
}

// returned reports the error a compile of the single file name returned,
// unless the reporter has already seen its cause. protocompile returns
// rather than reports a failure to load an import, with the position of the
// import statement.
func (r *report) returned(name string, err error) {
	var panicked protocompile.PanicError
	var pos reporter.ErrorWithPos
	switch {
	case errors.Is(err, errReported), errors.Is(err, reporter.ErrInvalidSource):
		// The diagnostics that explain this are already stored.
	case errors.As(err, &panicked):
		r.add(diag.New(CodeInternal, diag.Error, source.Span{File: name},
			"the proto compiler panicked: %v", panicked.Value))
	case errors.As(err, &pos):
		code := CodeImport
		if isNotFound(err) {
			code = CodeUnresolvedImport
		}
		r.add(diag.New(code, diag.Error, r.span(pos), "%s", importMessage(pos)))
	case isNotFound(err):
		r.add(diag.New(CodeInput, diag.Error, source.Span{File: name}, "file not found in any import path"))
	default:
		r.add(diag.New(CodeInternal, diag.Error, source.Span{File: name}, "%v", err))
	}
}

// isNotFound reports whether err says that a file does not exist.
func isNotFound(err error) bool {
	return errors.Is(err, protoregistry.NotFound) || errors.Is(err, fs.ErrNotExist)
}

// importMessage words a failed import. The text of the import statement is
// the path, so "not found" needs no more than that.
func importMessage(err reporter.ErrorWithPos) string {
	if isNotFound(err) {
		return "import not found in any import path"
	}
	return err.Unwrap().Error()
}
