package naming

import "testing"

// check runs f on each input and compares with the wanted output.
func check(t *testing.T, name string, f func(string) string, cases map[string]string) {
	t.Helper()
	for in, want := range cases {
		if got := f(in); got != want {
			t.Errorf("%s(%q) = %q, want %q", name, in, got, want)
		}
	}
}

func TestGoName(t *testing.T) {
	check(t, "GoName", GoName, map[string]string{
		"author_id":    "AuthorID",
		"isbn":         "ISBN",
		"display_name": "DisplayName",
		"api_url":      "APIURL",
		"uuid":         "UUID",
		"pololu_12":    "Pololu12",
		"name":         "Name",
	})
}

func TestCamel(t *testing.T) {
	check(t, "Camel", Camel, map[string]string{
		"author_id":      "authorID",
		"display_name":   "displayName",
		"published_year": "publishedYear",
		"tag_ids":        "tagIDs",
		"name":           "name",
	})
}

func TestLowerFirst(t *testing.T) {
	check(t, "LowerFirst", LowerFirst, map[string]string{
		"Author": "author", "BookAuthor": "bookAuthor", "": "",
	})
}

func TestSnake(t *testing.T) {
	check(t, "Snake", Snake, map[string]string{
		"Book":        "book",
		"BookAuthor":  "book_author",
		"AuthorID":    "author_id",   // acronym at the end
		"HTTPServer":  "http_server", // acronym at the start
		"ISBN":        "isbn",        // only an acronym
		"DisplayName": "display_name",
		"shelves":     "shelves", // already lowercase
	})
}

func TestUpperSnake(t *testing.T) {
	check(t, "UpperSnake", UpperSnake, map[string]string{
		"FICTION":       "FICTION",
		"FOCUS_TIME":    "FOCUS_TIME",
		"focusTime":     "FOCUS_TIME",
		"FocusTime":     "FOCUS_TIME",
		"9S":            "9S",
		"out_of_office": "OUT_OF_OFFICE",
		"a__b":          "A_B",
	})
}

func TestGoPackage(t *testing.T) {
	check(t, "GoPackage", GoPackage, map[string]string{
		"bookstore_v1": "bookstorev1", "inventory": "inventory",
	})
}

func TestIdent(t *testing.T) {
	check(t, "Ident", Ident, map[string]string{
		"FICTION": "FICTION", "9S": "_9S", "_9S": "_9S", "": "_",
	})
}

func TestSnakePlural(t *testing.T) {
	check(t, "SnakePlural", SnakePlural, map[string]string{
		"Book":       "books",
		"BookAuthor": "book_authors",
		// A consonant and "y" become "ies".
		"CancellationPolicy": "cancellation_policies",
		"MembershipSummary":  "membership_summaries",
		// A word that ends in "s" stays the same.
		"BufferSettings":  "buffer_settings",
		"StayConstraints": "stay_constraints",
		// "x", "z", "ch" and "sh" take "es".
		"Box":  "boxes",
		"Dish": "dishes",
		// A vowel and "y" keep the "y".
		"Gateway": "gateways",
		// Irregular plurals are not handled.
		"Shelf": "shelfs",
	})
}

func TestPlural(t *testing.T) {
	check(t, "Plural", Plural, map[string]string{
		"": "", "book": "books", "book_author": "book_authors", "match": "matches",
	})
}
