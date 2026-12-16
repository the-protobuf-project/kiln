package openapi

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// The graph has names as protos do: lower_snake_case for a field, so that a
// rule that knows create_time also knows createTime, and UpperCamelCase for a
// type. What the document says is still there, as the JSON name and the span.

func lower(c byte) bool { return c >= 'a' && c <= 'z' }
func upper(c byte) bool { return c >= 'A' && c <= 'Z' }
func digit(c byte) bool { return c >= '0' && c <= '9' }
func alnum(c byte) bool { return lower(c) || upper(c) || digit(c) }

// legible reports whether s has a letter or a digit of ASCII, which is all
// that a name can be made of.
func legible(s string) bool {
	for i := range len(s) {
		if alnum(s[i]) {
			return true
		}
	}
	return false
}

// segments splits s at everything that is no letter or digit. A sign in front
// is a word: a list is often sorted by "name" or "-name". Text with nothing
// legible gives its bytes as hex.
func segments(s string) []string {
	if s == "" {
		return []string{"empty"}
	}
	if !legible(s) {
		if len(s) > 8 {
			return []string{fmt.Sprintf("x%08x", hash(s))}
		}
		return []string{fmt.Sprintf("x%x", s)}
	}
	var out []string
	switch {
	case s[0] == '-':
		out = append(out, "minus")
	case s[0] == '+':
		out = append(out, "plus")
	}
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && alnum(s[j]) {
			j++
		}
		if j > i {
			out = append(out, s[i:j])
		}
		i = j + 1
	}
	return out
}

// words splits s into its words, in lower case. A word starts at a capital
// after a small letter or a digit, and at the last one of several: "HTTPServer"
// is http and server. The s of "userIDs" belongs to the word before it.
func words(s string) []string {
	var out []string
	for _, part := range segments(s) {
		start := 0
		for i := 1; i < len(part); i++ {
			if !upper(part[i]) {
				continue
			}
			follows := i+1 < len(part) && lower(part[i+1]) && !(part[i+1] == 's' && i+2 == len(part))
			if !upper(part[i-1]) || follows {
				out = append(out, strings.ToLower(part[start:i]))
				start = i
			}
		}
		out = append(out, strings.ToLower(part[start:]))
	}
	return out
}

// snake returns s in lower_snake_case. A name cannot start with a digit, so
// then there is an underscore in front.
func snake(s string) string { return lead(strings.Join(words(s), "_")) }

// camel returns s in UpperCamelCase. The capitals that s has are kept.
func camel(s string) string {
	var out strings.Builder
	for _, part := range segments(s) {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return lead(out.String())
}

// lead puts an underscore before a digit.
func lead(name string) string {
	if digit(name[0]) {
		return "_" + name
	}
	return name
}

// valueName returns the name of a value of an enum, with the name of the enum
// in front as protos have it: "active" of Status is STATUS_ACTIVE.
func valueName(enum, value string) string {
	prefix := strings.ToUpper(snake(enum)) + "_"
	name := strings.ToUpper(strings.Join(words(value), "_"))
	if strings.HasPrefix(name, prefix) {
		return name
	}
	return prefix + name
}

// hash returns a number for s that is the same everywhere.
func hash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

// lastNumber is the greatest number a field can have.
const lastNumber = 1<<29 - 1

// numberOf returns the number of the field or the enum value called name.
// OpenAPI has no numbers, and the place in the document would give others to
// what follows when something is added. So the number comes from the name
// alone. Nobody sends it, but it tells apart and keeps its meaning, as one in a
// proto does. When two names of one message meet, which happens once in some
// hundred million pairs, the later one in the alphabet takes the next free one.
func numberOf(name string, taken map[int32]bool) int32 {
	n := int32(hash(name)%lastNumber) + 1
	for taken[n] || n >= 19000 && n <= 19999 { // protobuf keeps these
		n = n%lastNumber + 1
	}
	taken[n] = true
	return n
}

// unique returns name, or name with the first number that is not taken.
func unique(name string, taken func(string) bool) string {
	out := name
	for i := 2; taken(out); i++ {
		out = fmt.Sprintf("%s_%d", name, i)
	}
	return out
}
