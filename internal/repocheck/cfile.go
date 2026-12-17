package repocheck

import (
	"os"
	"path"
	"regexp"
	"strings"
)

// The rules for C and C++, which only abi/c has:
//
//   - a file has at most MaxLines lines, like a Go file; the public header
//     cHeader, which holds the whole documented ABI, and generated files
//     are exempt;
//   - every function a public header under abi/c/include exports, marked
//     KILN_API, has a comment just above it, or follows one in a group of
//     declarations with no blank line between;
//   - nothing under abi includes a file outside abi, as nothing under abi
//     may import the kiln module (see abi.go).
const cHeader = "abi/c/include/kiln/abi.h"

// cInclude matches a quoted #include.
var cInclude = regexp.MustCompile(`^\s*#\s*include\s+"([^"]+)"`)

// isC reports whether name is a C or C++ source or header.
func isC(name string) bool {
	switch path.Ext(name) {
	case ".c", ".h", ".cc", ".cpp", ".hpp":
		return true
	}
	return false
}

// cFile checks one C or C++ file. filename is where to read it; rel is its
// path from the root.
func (c *checker) cFile(filename, rel string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	text := string(data)
	lines := strings.Split(text, "\n")
	if inABI(path.Dir(rel)) {
		c.cIncludes(rel, lines)
	}
	if generatedC(lines) {
		return nil
	}
	if strings.HasPrefix(rel, "abi/c/include/") {
		c.cDocs(rel, lines)
	}
	if n := lineCount(data); n > MaxLines && rel != cHeader {
		c.add(rel, 0, "file-length", "file has %d lines; the limit is %d", n, MaxLines)
	}
	return nil
}

// generatedC reports whether a file says, near its top, that it was
// generated and must not be edited.
func generatedC(lines []string) bool {
	head := strings.ToLower(strings.Join(lines[:min(len(lines), 10)], "\n"))
	return strings.Contains(head, "generated") && strings.Contains(head, "do not edit")
}

// cIncludes reports every quoted #include in a file under abi that leaves
// abi.
func (c *checker) cIncludes(rel string, lines []string) {
	for i, line := range lines {
		m := cInclude.FindStringSubmatch(line)
		if m == nil || !strings.HasPrefix(m[1], "../") {
			continue
		}
		if to := path.Join(path.Dir(rel), m[1]); !inABI(to) {
			c.add(rel, i+1, "import-layer", "%s is under the Apache License and may not include %s of the kiln module, which is under the AGPL", rel, to)
		}
	}
}

// cDocs reports every KILN_API declaration of a public header that no
// comment explains.
func (c *checker) cDocs(rel string, lines []string) {
	documented := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			documented = false
		case strings.HasPrefix(trimmed, "//") || strings.HasSuffix(trimmed, "*/"):
			documented = true
		case strings.HasPrefix(trimmed, "KILN_API ") && !documented:
			c.add(rel, i+1, "doc-comment", "exported function has no doc comment: %s", trimmed)
		}
	}
}
