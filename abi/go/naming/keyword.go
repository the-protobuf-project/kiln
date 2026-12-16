package naming

// GoKeyword reports whether s is a Go keyword, which cannot be a name.
func GoKeyword(s string) bool { return goKeywords[s] }

// RustKeyword reports whether s is a Rust keyword, strict or reserved, up
// to the 2024 edition of Rust.
func RustKeyword(s string) bool { return rustKeywords[s] }

// RustIdent returns s as a Rust identifier. A keyword becomes a raw
// identifier ("type" is "r#type"), except the four that Rust does not
// allow as raw identifiers ("crate", "self", "Self", "super"), which get
// an underscore at the end ("self_").
func RustIdent(s string) string {
	switch {
	case s == "crate" || s == "self" || s == "Self" || s == "super":
		return s + "_"
	case rustKeywords[s]:
		return "r#" + s
	}
	return s
}

// TSKeyword reports whether s is a reserved word of TypeScript or of
// JavaScript in strict mode, or one of the names "undefined", "NaN" and
// "Infinity", none of which generated code should declare.
func TSKeyword(s string) bool { return tsKeywords[s] }

// goKeywords are the Go keywords.
var goKeywords = set(
	"break", "case", "chan", "const", "continue", "default", "defer", "else",
	"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
	"map", "package", "range", "return", "select", "struct", "switch", "type", "var",
)

// rustKeywords are the strict and reserved keywords of Rust 2024.
var rustKeywords = set(
	"as", "async", "await", "break", "const", "continue", "crate", "dyn", "else",
	"enum", "extern", "false", "fn", "for", "gen", "if", "impl", "in", "let",
	"loop", "match", "mod", "move", "mut", "pub", "ref", "return", "self", "Self",
	"static", "struct", "super", "trait", "true", "type", "unsafe", "use", "where",
	"while", "abstract", "become", "box", "do", "final", "macro", "override",
	"priv", "try", "typeof", "unsized", "virtual", "yield",
)

// tsKeywords are the reserved words of TypeScript and of strict JavaScript.
var tsKeywords = set(
	"break", "case", "catch", "class", "const", "continue", "debugger", "default",
	"delete", "do", "else", "enum", "export", "extends", "false", "finally", "for",
	"function", "if", "import", "in", "instanceof", "new", "null", "return",
	"super", "switch", "this", "throw", "true", "try", "typeof", "var", "void",
	"while", "with", "yield", "let", "static", "implements", "interface",
	"package", "private", "protected", "public", "await", "arguments", "eval",
	"undefined", "NaN", "Infinity",
)

// set returns a set of words.
func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}
