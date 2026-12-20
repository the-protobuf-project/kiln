package openapi

import (
	"regexp"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/frontend/lower"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// head reads what a document says about itself into d. A file that is no
// document takes that from the one that refers to it. It returns false, after
// an error, when d cannot be used.
func (c *compiler) head(d, from *doc) bool {
	version, ok := d.root.find("openapi")
	if old, swagger := d.root.find("swagger"); swagger {
		if version, ok = c.swagger(d, old); !ok { // it sets the edition
			return false
		}
	}
	if !ok {
		if from == nil {
			c.rep.Errorf(CodeVersion, d.root.span, "this is not an OpenAPI document: it has no key openapi that says which version it is")
			return false
		}
		d.edition, d.pkg, d.scope = from.edition, from.pkg, from.scope
		if d.edition == "2.0" {
			c.swaggerPart(d)
		}
		return true
	}
	d.whole = true
	if from != nil {
		d.asked = false // an API of its own
	}
	for _, known := range []string{"3.0", "3.1", "3.2"} {
		if v := version.val.text; d.edition == "" && (v == known || strings.HasPrefix(v, known+".")) {
			d.edition = known
		}
	}
	if d.edition == "" {
		c.rep.Errorf(CodeVersion, version.span, "kiln reads OpenAPI 3.0, 3.1 and 3.2, and not version %q", version.val.text)
		return false
	}
	info := d.root.get("info")
	if info == nil {
		c.rep.Errorf(CodeInvalid, version.span, "the document has no info, whose title and version name the package")
		return false
	}
	if !c.expect(info, "info", object) {
		return false
	}
	title := info.get("title")
	if title == nil {
		c.rep.Errorf(CodeInvalid, info.span, "info has no title, which names the package")
		return false
	}
	c.unused(info, "info", infoKeys)
	d.pkg = packageOf(title.text, info.str("version"), d.name)
	d.scope = d.pkg
	if p := c.opts.Packages[d.name]; p != "" {
		d.scope = p
	} else if p := c.opts.Packages[""]; p != "" && from == nil && len(c.opts.Inputs) == 1 {
		d.scope = p
	}
	return true
}

// Packages returns the packages of the documents in m for Options.Packages. An
// old version can have another file name, so when only one of roots is a
// document, its package is also the one of "", which stands for the only input.
func Packages(m *ir.Module, roots []ir.FileID) map[string]string {
	out := map[string]string{}
	for _, f := range m.Files {
		if f.Syntax == Syntax {
			out[f.Name] = f.Package
		}
	}
	var whole []string
	for _, id := range roots {
		if f := &m.Files[id]; f.NameSpan.IsValid() { // the title, which a part has not
			whole = append(whole, f.Package)
		}
	}
	if len(whole) == 1 {
		out[""] = whole[0]
	}
	return out
}

var (
	dateVersion = regexp.MustCompile(`^v?(\d{4})-(\d{2})-(\d{2})`)
	release     = regexp.MustCompile(`^v?(\d{1,9})(?:\.\d+)*(?:[-.]?(alpha|beta)[-.]?(\d{0,9}))?`)
)

// packageOf derives the package of a document: its title in lower_snake_case
// and the part of its version that says what is compatible. "Pet Store" in
// version 1.4.2 is pet_store.v1, in 2.0.0-beta.1 it is pet_store.v2beta1, and
// in 2024-06-20, pet_store.v20240620. A version that has no number in front is
// left out. A title without a letter of ASCII gives way to the name of the file.
func packageOf(title, version, file string) string {
	name := lower.Snake(title)
	if !lower.Legible(title) {
		name = lower.Snake(stem(file))
	}
	if m := dateVersion.FindStringSubmatch(version); m != nil {
		return name + ".v" + m[1] + m[2] + m[3]
	}
	if m := release.FindStringSubmatch(strings.ToLower(version)); m != nil {
		return name + ".v" + m[1] + m[2] + m[3]
	}
	return name
}
