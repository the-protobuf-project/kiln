package render

import (
	"io"
	"os"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// SGR parameters for the styles the renderer uses.
const (
	bold   = "1"
	red    = "1;31"
	yellow = "1;33"
	blue   = "1;34"
	green  = "1;32"
)

// UseColor reports whether output written to w should be coloured: w is an
// *os.File that is a character device, the NO_COLOR environment variable is
// unset or empty (see https://no-color.org), and TERM is not "dumb".
//
// The check looks only at the file mode, so a character device that is not
// a terminal, such as /dev/null, also counts.
func UseColor(w io.Writer) bool {
	return useColor(w, os.Getenv("NO_COLOR"), os.Getenv("TERM"))
}

// useColor is UseColor with the environment passed in.
func useColor(w io.Writer, noColor, term string) bool {
	if noColor != "" || term == "dumb" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok || f == nil {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// severityStyle returns the style of a severity: red for errors, yellow
// for warnings and blue for notes.
func severityStyle(s diag.Severity) string {
	switch s {
	case diag.Note:
		return blue
	case diag.Warning:
		return yellow
	default:
		return red
	}
}

// paint wraps s in the escape codes for style when colour is on.
func (p *printer) paint(style, s string) string {
	if !p.color || s == "" {
		return s
	}
	return "\x1b[" + style + "m" + s + "\x1b[0m"
}
