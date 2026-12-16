package naming

import "strings"

// Plural returns the English plural of a snake_case noun. Only the last
// word changes. A word that already ends in "s" stays the same, so
// "settings" does not become "settingss"; "x", "z", "ch" and "sh" take
// "es"; a consonant and "y" become "ies" ("policy" is "policies"); any
// other word takes "s". Irregular plurals ("shelf") are not handled.
func Plural(snake string) string {
	head, word := "", snake
	if i := strings.LastIndexByte(snake, '_'); i >= 0 {
		head, word = snake[:i+1], snake[i+1:]
	}
	return head + pluralWord(word)
}

// SnakePlural is Plural of Snake: "BookAuthor" is "book_authors".
func SnakePlural(s string) string { return Plural(Snake(s)) }

// pluralWord returns the plural of one lowercase word.
func pluralWord(w string) string {
	switch {
	case w == "":
		return w
	case strings.HasSuffix(w, "s"):
		return w
	case strings.HasSuffix(w, "x"), strings.HasSuffix(w, "z"),
		strings.HasSuffix(w, "ch"), strings.HasSuffix(w, "sh"):
		return w + "es"
	case strings.HasSuffix(w, "y") && len(w) >= 2 && !isVowel(w[len(w)-2]):
		return w[:len(w)-1] + "ies"
	default:
		return w + "s"
	}
}

// isVowel reports whether b is an ASCII vowel.
func isVowel(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}
	return false
}
