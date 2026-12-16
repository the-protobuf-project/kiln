package classify

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/aip/pattern"
)

// cutWord reports whether name begins with the word prefix and returns what
// follows it. A word ends where the next one begins, with a capital or a
// digit, so "GetBook" begins with "Get" and "Getaway" and "Get" do not.
func cutWord(name, prefix string) (string, bool) {
	rest, ok := strings.CutPrefix(name, prefix)
	if !ok || rest == "" || !(upper(rest[0]) || rest[0] >= '0' && rest[0] <= '9') {
		return "", false
	}
	return rest, true
}

// upper reports whether c is an ASCII capital.
func upper(c byte) bool { return c >= 'A' && c <= 'Z' }

// served reports whether the method's HTTP rule allows the class whose
// AIP names the HTTP methods in verbs. Only the first rule counts, not its
// additional bindings. A method with no HTTP rule is not served over HTTP
// and passes.
func (s *shape) served(verbs []string) bool {
	if len(s.method.HTTP) == 0 {
		return true
	}
	for _, v := range verbs {
		if s.method.HTTP[0].Verb == v {
			return true
		}
	}
	return false
}

// customVerb returns the custom verb of the method: the part of its first
// HTTP path after the colon, or else NameVerb of its name.
func (s *shape) customVerb() string {
	if len(s.method.HTTP) > 0 {
		if t, err := pattern.ParseTemplate(s.method.HTTP[0].Path); err == nil && t.Verb != "" {
			return t.Verb
		}
	}
	return NameVerb(s.name)
}

// NameVerb returns the verb a method's name begins with, in lower case:
// "archive" for "ArchiveBook". AIP-136 asks that a custom method be named
// verb then noun, so the verb is the first word. A run of capitals is one
// word that ends before the capital of the next: "xml" for "XMLParse".
func NameVerb(name string) string {
	if name == "" {
		return ""
	}
	end := 1
	for end < len(name) && !upper(name[end]) {
		end++
	}
	if end == 1 {
		for end < len(name) && upper(name[end]) {
			end++
		}
		if end > 1 && end < len(name) {
			end--
		}
	}
	return strings.ToLower(name[:end])
}
