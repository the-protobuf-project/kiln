// Package naming turns names into identifiers for generated code: case
// conversion (snake_case, camelCase, PascalCase, SCREAMING_SNAKE_CASE),
// English plurals, Go acronyms, and the reserved words of Go, Rust and
// TypeScript. It knows nothing of protobuf; it works on plain strings.
package naming

import "strings"

// goAcronyms maps lowercase words to their Go spelling, as in
// https://go.dev/wiki/CodeReviewComments#initialisms.
var goAcronyms = map[string]string{
	"id": "ID", "url": "URL", "http": "HTTP", "https": "HTTPS",
	"uuid": "UUID", "api": "API", "uri": "URI", "ip": "IP",
	"isbn": "ISBN", "sql": "SQL", "db": "DB", "json": "JSON",
	"xml": "XML", "html": "HTML", "ok": "OK", "uid": "UID",
}

// GoName turns snake_case into a Go PascalCase name, with Go's acronyms:
// "author_id" is "AuthorID", "isbn" is "ISBN", "display_name" is
// "DisplayName". It is for names that are the plugin's own: protoc-gen-go
// writes "AuthorId", which is gonames.CamelCase.
func GoName(s string) string {
	var b strings.Builder
	for _, part := range strings.Split(s, "_") {
		if upper, ok := goAcronyms[strings.ToLower(part)]; ok {
			b.WriteString(upper)
		} else if len(part) > 0 {
			b.WriteString(strings.ToUpper(part[:1]))
			b.WriteString(part[1:])
		}
	}
	return b.String()
}

// Camel turns snake_case into camelCase. The first word stays as it is;
// a later "id" or "ids" word becomes "ID" or "IDs": "author_id" is
// "authorID", "display_name" is "displayName".
func Camel(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		switch strings.ToLower(p) {
		case "id":
			b.WriteString("ID")
		case "ids":
			b.WriteString("IDs")
		default:
			if len(p) > 0 {
				b.WriteString(strings.ToUpper(p[:1]))
				b.WriteString(p[1:])
			}
		}
	}
	return b.String()
}

// LowerFirst lowers the first letter of s: "BookAuthor" is "bookAuthor".
func LowerFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// Snake turns PascalCase or camelCase into snake_case and keeps runs of
// capitals together: "BookAuthor" is "book_author", "AuthorID" is
// "author_id", "HTTPServer" is "http_server". A capital starts a new word
// when the letter before it is not a capital, or when it ends a run of
// capitals and a lowercase letter follows (the "S" in "HTTPServer").
func Snake(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && r >= 'A' && r <= 'Z' {
			prevUpper := runes[i-1] >= 'A' && runes[i-1] <= 'Z'
			nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
			if !prevUpper || nextLower {
				b.WriteByte('_')
			}
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

// UpperSnake turns a name into SCREAMING_SNAKE_CASE. A name already in that
// form stays the same ("FOCUS_TIME"); a lowercase letter followed by a
// capital gets an underscore between them ("focusTime" is "FOCUS_TIME").
// Runs of underscores become one.
func UpperSnake(s string) string {
	var b strings.Builder
	prevLower := false
	for _, r := range s {
		if r >= 'A' && r <= 'Z' && prevLower {
			b.WriteByte('_')
		}
		b.WriteRune(r)
		prevLower = r >= 'a' && r <= 'z'
	}
	out := strings.ToUpper(b.String())
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	return out
}

// GoPackage turns a name into a Go package name: lowercase, with no
// underscores. "bookstore_v1" is "bookstorev1".
func GoPackage(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "_", ""))
}

// Ident puts an underscore before s when s does not start with a letter or
// an underscore, so it can be an identifier: "9S" is "_9S". The empty
// string is "_".
func Ident(s string) string {
	if s == "" {
		return "_"
	}
	c := s[0]
	if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && c != '_' {
		return "_" + s
	}
	return s
}
