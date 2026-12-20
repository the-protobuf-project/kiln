// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package lexicon

import (
	"strings"
	"unicode"
)

// SplitIdentifier splits an identifier into lower-case words. It splits at
// non-alphanumerics (snake_case, kebab-case, dotted.names), at case changes
// (camelCase, HTTPServer, URLs), and between a word and a number (cancel2:
// cancel, 2; line1: line, 1). A letter-digit run that is not a word and a
// number stays whole: v2, v1beta1, sha256, oauth2, utf8, ipv4, k8s, base64.
func SplitIdentifier(s string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		pieces := caseSplit(part)
		for i := 0; i < len(pieces); i++ {
			p := pieces[i]
			if i+1 < len(pieces) && get().whole[p+pieces[i+1]] { // O|Auth2, I|Pv4
				p += pieces[i+1]
				i++
			}
			out = append(out, digitSplit(p)...)
		}
	}
	return out
}

// caseSplit splits at case changes and lowers the pieces. Digits stay with
// what they follow.
func caseSplit(s string) []string {
	r := []rune(s)
	var out []string
	start := 0
	for i := 1; i < len(r); i++ {
		prev, cur := r[i-1], r[i]
		next := rune(0)
		if i+1 < len(r) {
			next = r[i+1]
		}
		lowerToUpper := (unicode.IsLower(prev) || unicode.IsDigit(prev)) && unicode.IsUpper(cur)
		// The last capital of a run starts a word (HTTPServer), unless the
		// run is a plural acronym (URLs).
		acronymEnd := unicode.IsUpper(prev) && unicode.IsUpper(cur) && unicode.IsLower(next) &&
			!(next == 's' && (i+2 == len(r) || !unicode.IsLower(r[i+2])))
		if lowerToUpper || acronymEnd {
			out = append(out, strings.ToLower(string(r[start:i])))
			start = i
		}
	}
	return append(out, strings.ToLower(string(r[start:])))
}

// digitSplit splits a lower-case piece with digits into a word and a number
// when its letters are a word (cancel2, line1), and keeps it whole when they
// are not (sha256, utf8, k8s) or it is a version (v2, v1beta1).
func digitSplit(p string) []string {
	if get().whole[p] || isVersion(p) {
		return []string{p}
	}
	runs := letterDigitRuns(p)
	if len(runs) == 1 {
		return runs
	}
	if isDigit(runs[0][0]) { // 2fa, 3d: a number and a unit stay together
		return []string{p}
	}
	if len(runs) != 2 || len(runs[0]) == 1 || IsAbbreviation(runs[0]) || POS(runs[0]) == 0 {
		return []string{p}
	}
	return runs
}

// isVersion reports whether p is v1, v2beta, v1alpha2 and so on.
func isVersion(p string) bool {
	rest, ok := strings.CutPrefix(p, "v")
	if !ok || rest == "" || !isDigit(rest[0]) {
		return false
	}
	rest = strings.TrimLeft(rest, "0123456789")
	for _, tag := range []string{"alpha", "beta", "p"} {
		if t, ok := strings.CutPrefix(rest, tag); ok {
			return strings.TrimLeft(t, "0123456789") == ""
		}
	}
	return rest == ""
}

func letterDigitRuns(p string) []string {
	var out []string
	start := 0
	for i := 1; i < len(p); i++ {
		if isDigit(p[i]) != isDigit(p[i-1]) {
			out = append(out, p[start:i])
			start = i
		}
	}
	return append(out, p[start:])
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// JoinSnake joins words with underscores: the inverse of SplitIdentifier for
// snake_case.
func JoinSnake(words []string) string { return strings.Join(words, "_") }
