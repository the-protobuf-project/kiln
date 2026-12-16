// Package templates parses and runs text/template files that a plugin
// embeds. A plugin keeps its .tpl files in its own package, parses them
// once with MustParse, and runs one by its file name with Render.
// Templates should hold only layout; names and types are worked out in
// Go before they reach a template.
package templates

import (
	"io"
	"io/fs"
	"text/template"
)

// MustParse parses the files in fsys that match patterns into one set.
// Each template is named by its file's base name, such as
// "models.go.tpl", which is how Render and {{template}} find it. It
// panics on an error, so call it once when the package starts.
func MustParse(fsys fs.FS, patterns ...string) *template.Template {
	return template.Must(template.ParseFS(fsys, patterns...))
}

// Render runs the template called name from set with data, into w.
func Render(set *template.Template, w io.Writer, name string, data any) error {
	return set.ExecuteTemplate(w, name, data)
}
