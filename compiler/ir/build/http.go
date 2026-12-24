package build

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// verbs maps the field number of a google.api.HttpRule pattern to its verb.
var verbs = [...]string{2: "GET", 3: "PUT", 4: "POST", 5: "DELETE", 6: "PATCH"}

// http decodes a google.api.HttpRule into x: the rule itself, then each of
// its additional bindings. A binding nested inside a binding is not valid
// (google/api/http.proto), so it is an error, and is left out.
func (b *builder) http(x *ir.Method, val []byte) {
	n := 1
	for w := (wire{buf: val}); w.next(); {
		if w.is(11) {
			n++
		}
	}
	if x.HTTP == nil {
		x.HTTP = make([]ir.HTTPRule, 0, n)
	}
	x.HTTP = append(x.HTTP, b.rule(x, val))
	for w := (wire{buf: val}); w.next(); {
		if w.is(11) {
			at := b.rule(x, w.val)
			x.HTTP = append(x.HTTP, at)
			for in := (wire{buf: w.val}); in.next(); {
				if in.is(11) {
					inner := b.rule(x, in.val)
					b.errorf(CodeOption, "google.api.http of %s has an additional_bindings inside the additional_bindings of %s %s, which google/api/http.proto does not allow: move %s %s up beside it", x.Name, at.Verb, at.Path, inner.Verb, inner.Path)
				}
			}
		}
	}
}

// rule decodes the pattern and bodies of one google.api.HttpRule.
func (b *builder) rule(x *ir.Method, val []byte) ir.HTTPRule {
	var r ir.HTTPRule
	w := wire{buf: val}
	for w.next() {
		switch {
		case w.num >= 2 && w.num <= 6 && w.is(w.num):
			r.Verb, r.Path = verbs[w.num], w.str()
		case w.is(7):
			r.Body = w.str()
		case w.is(8): // custom: a CustomHttpPattern of kind and path
			for c := (wire{buf: w.val}); c.next(); {
				switch {
				case c.is(1):
					r.Verb = c.str()
				case c.is(2):
					r.Path = c.str()
				}
			}
		case w.is(12):
			r.ResponseBody = w.str()
		}
	}
	if w.bad {
		b.errorf(CodeOption, "google.api.http of %s is not valid wire format", x.Name)
	}
	return r
}

// operation decodes a google.longrunning.OperationInfo into x.
func (b *builder) operation(x *ir.Method, val []byte) {
	if x.LongRunning == nil {
		x.LongRunning = &ir.LongRunning{}
	}
	w := wire{buf: val}
	for w.next() {
		switch {
		case w.is(1):
			x.LongRunning.ResponseType = w.str()
		case w.is(2):
			x.LongRunning.MetadataType = w.str()
		}
	}
	if w.bad {
		b.errorf(CodeOption, "google.longrunning.operation_info of %s is not valid wire format", x.Name)
	}
}

// split cuts s at its commas and trims the space around each part. Empty
// parts are dropped, so "" gives no parts at all.
func split(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	out := make([]string, 0, strings.Count(s, ",")+1)
	for s != "" {
		part, rest, _ := strings.Cut(s, ",")
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
		s = rest
	}
	return out
}
