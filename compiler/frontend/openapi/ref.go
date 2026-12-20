package openapi

import (
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// naming is the name that a schema has by where it is.
type naming struct {
	name string
	// at is where the name is written, or the zero Span when it is the name
	// of a file. span covers the name and the schema.
	at, span source.Span
}

// scheme matches the start of a URL.
var scheme = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.-]+:|//)`)

// docOf returns the file that n is in.
func (c *compiler) docOf(n *node) *doc { return c.byName[n.span.File] }

// editionOf returns the edition of the document that n is in, or "".
func (c *compiler) editionOf(n *node) string {
	if d := c.docOf(n); d != nil {
		return d.edition
	}
	return ""
}

// resolve returns what the $ref of n refers to, or nil after an error.
func (c *compiler) resolve(n *node) *node {
	ref := n.get("$ref")
	if ref == nil || !c.expect(ref, "$ref", text) {
		return nil
	}
	if scheme.MatchString(ref.text) {
		c.rep.Errorf(CodeRemoteRef, ref.span, "kiln does not fetch %s: save the file next to this one and refer to that", ref.text)
		return nil
	}
	file, pointer, _ := strings.Cut(ref.text, "#")
	from := c.byName[ref.span.File]
	to := from
	if file != "" {
		if plain, err := url.PathUnescape(file); err == nil {
			file = plain
		}
		to = c.load(filepath.Join(filepath.Dir(from.abs), filepath.FromSlash(file)), from, ref.span)
		if to == nil {
			return nil // load has said why
		}
		if to != from && !has(from.refs, to) {
			from.refs = append(from.refs, to)
		}
	}
	return c.point(to, pointer, ref)
}

// has reports whether d is in list.
func has(list []*doc, d *doc) bool {
	for _, one := range list {
		if one == d {
			return true
		}
	}
	return false
}

// point returns the place in d that a JSON pointer names.
func (c *compiler) point(d *doc, pointer string, ref *node) *node {
	at, name := d.root, naming{name: stem(d.name), span: d.root.span}
	if pointer != "" && pointer[0] != '/' {
		c.rep.Errorf(CodeUnresolvedRef, ref.span, "kiln follows a path such as #/components/schemas/Book, and not the anchor #%s", pointer)
		return nil
	}
	for _, token := range strings.Split(pointer, "/")[1:] {
		if plain, err := url.PathUnescape(token); err == nil {
			token = plain
		}
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		next, found := at.find(token)
		if i, err := strconv.Atoi(token); !found && err == nil && i >= 0 && i < len(at.list) {
			next, found = member{key: "Item", val: at.list[i], span: at.list[i].span}, true
		}
		if !found {
			c.rep.Errorf(CodeUnresolvedRef, ref.span, "%s has nothing at %s", d.name, pointer)
			return nil
		}
		at, name = next.val, naming{next.key, next.at, next.span}
	}
	if _, known := c.named[at]; !known {
		c.named[at] = name
	}
	return at
}

// deref follows the $ref of something that is no schema until there is none.
// It returns nil after an error. n may be nil.
func (c *compiler) deref(n *node) *node {
	for seen := map[*node]bool{}; n != nil && n.get("$ref") != nil; n = c.resolve(n) {
		if seen[n] {
			c.rep.Errorf(CodeCycle, n.get("$ref").span, "this $ref leads back to itself")
			return nil
		}
		seen[n] = true
	}
	return n
}

// stem returns the name of a file without its directory and endings.
func stem(file string) string {
	base := path.Base(file)
	if i := strings.IndexByte(base, '.'); i > 0 {
		return base[:i]
	}
	return base
}
