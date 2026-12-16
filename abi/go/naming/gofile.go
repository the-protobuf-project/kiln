package naming

import (
	"strconv"
	"strings"
)

// GoDoc turns a description into Go comment lines: one tab-indented "// "
// line for each line of desc, each ending in a newline, ready to sit above
// a field or a declaration. A blank description gives "", so no comment is
// written.
func GoDoc(desc string) string {
	if strings.TrimSpace(desc) == "" {
		return ""
	}
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimRight(desc, "\n"), "\n") {
		b.WriteString("\t// ")
		b.WriteString(strings.TrimRight(line, " \t"))
		b.WriteByte('\n')
	}
	return b.String()
}

// GoFile turns a type name into a Go file name in snake_case: "VenueKind"
// is "venue_kind.go". When the last word is one Go reads as a build
// constraint (an operating system, an architecture, or "test"), guard is
// added, so "FooWindows" with guard "enum" is "foo_windows_enum.go"; an
// empty guard adds nothing. used keeps the names taken so far: a name
// already in it gets a number, as Unique does.
func GoFile(name, guard string, used map[string]bool) string {
	s := Snake(name)
	if guard != "" && buildWords[s[strings.LastIndex(s, "_")+1:]] {
		s += "_" + guard
	}
	return Unique(s, used) + ".go"
}

// Unique returns base, or base with the smallest number from 2 up that is
// not in used ("name2", "name3"), and adds the result to used.
func Unique(base string, used map[string]bool) string {
	name := base
	for i := 2; used[name]; i++ {
		name = base + strconv.Itoa(i)
	}
	used[name] = true
	return name
}

// buildWords are the last words of a file name that Go reads as a build
// constraint (GOOS and GOARCH values) or as a test file.
var buildWords = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true,
	"hurd": true, "illumos": true, "ios": true, "js": true, "linux": true, "nacl": true,
	"netbsd": true, "openbsd": true, "plan9": true, "solaris": true, "wasip1": true,
	"windows": true, "zos": true,
	"386": true, "amd64": true, "amd64p32": true, "arm": true, "arm64": true,
	"arm64be": true, "armbe": true, "loong64": true, "mips": true, "mips64": true,
	"mips64le": true, "mips64p32": true, "mips64p32le": true, "mipsle": true, "ppc": true,
	"ppc64": true, "ppc64le": true, "riscv": true, "riscv64": true, "s390": true,
	"s390x": true, "sparc": true, "sparc64": true, "wasm": true,
	"test": true,
}
