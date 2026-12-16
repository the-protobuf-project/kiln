package driver

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact/export"
	"github.com/the-protobuf-project/kiln/compiler/ir/text"
)

// head starts each proto of TestCache. Its package is that of its directory.
const head = "syntax = \"proto3\";\npackage acme.%s.v1;\n"

// variants holds what each file of TestCache can be. An empty text means that
// the file is not there.
var variants = map[string][]string{
	"acme/base/v1/base.proto": {
		"// The base.\nmessage Base {\n  // Its name.\n  string name = 1;\n}\n",
		"\n\n// The base.\nmessage Base {\n  string name = 1;\n  string api_key = 2;\n}\n",
		"import \"google/protobuf/descriptor.proto\";\nmessage Base {}\nextend google.protobuf.FieldOptions { string tag = 50001; }\n",
		"message Basis {}\n", // what others use is gone
		"message Base {\n",   // does not parse
		"message Base { string a = 1; string a = 2; }\n",          // a name twice in one file
		"message Base { string a = 1; string b = 1; }\n",          // a number twice
		"import \"acme/top/v1/top.proto\";\nmessage Base {}\n",    // can be a cycle
		"message Base { Nope nope = 1; Base.Other other = 2; }\n", // no such types
		"message Base { option (google.api.nope) = true; }\n",     // no such option
		"import \"acme/base/v1/base.proto\";\nmessage Base {}\n",  // imports itself
		"", // not there
		withoutHead(baseProto),
		strings.Replace(withoutHead(baseProto), "bases/{base}", "things/{thing}", 1), // only matters to top
	},
	"acme/mid/v1/mid.proto": {
		"import \"acme/base/v1/base.proto\";\n// The middle.\nmessage Mid {\n  // The base.\n  acme.base.v1.Base base = 1;\n}\n",
		"import public \"acme/base/v1/base.proto\";\nmessage Mid {}\n",
		"import \"acme/base/v1/base.proto\";\nmessage Mid {}\n", // not used
		"import \"acme/nowhere.proto\";\nmessage Mid {}\n",
		"import \"acme/base/v1/base.proto\";\nmessage Mid { acme.base.v1.Base base = 1 [(acme.base.v1.tag) = \"x\"]; }\n",
		"message Mid { // (-- api-linter: core::0192::has-comments=disabled --)\n string id = 1; }\n",
		"import \"google/api/resource.proto\";\nmessage Mid { option (google.api.resource) = { type: \"mid.acme.com/Mid\" pattern: \"mids/{mid}\" }; string name = 1; }\n",
	},
	"acme/top/v1/top.proto": {
		"import \"acme/mid/v1/mid.proto\";\nmessage Top { acme.mid.v1.Mid mid = 1; }\n",
		"import \"acme/mid/v1/mid.proto\";\nmessage Top { acme.mid.v1.Mid mid = 1; acme.base.v1.Base base = 2; }\n",                    // needs a public import
		"import \"google/protobuf/descriptor.proto\";\nmessage Top {}\nextend google.protobuf.FieldOptions { string mark = 50001; }\n", // can be a number twice
		"message Top {}\n",
		"",
		withoutHead(topProto),
	},
	// The second has the names of the first file.
	"acme/copy/v1/copy.proto":   {"message Copy {}\n", "", ""},
	"acme/copy/v1/second.proto": {"message Second {}\n", "message Copy {}\n", "", ""},
	// With this one the other compiler is used.
	"acme/new/v1/new.proto": {"", "", "", "", "import \"acme/base/v1/base.proto\";\nmessage New { acme.base.v1.Base base = 1; }\n"},
	"kiln.yaml": {"", "", "lint:\n  core::0192: deny\n", "lint:\n  core::nope: deny\n", "edition: [\n",
		"overlay:\n  - match: acme.base.v1.Base.*\n    set:\n      aip.sensitive: true\n"},
}

// withoutHead returns text without its first two lines, syntax and package.
func withoutHead(text string) string { return strings.SplitN(text, "\n", 3)[2] }

// content returns a variant as the whole text of the file called name.
func content(name, body string) string {
	if body == "" || name == "kiln.yaml" {
		return body
	}
	text := fmt.Sprintf(head, strings.Split(name, "/")[1]) + body
	if strings.Contains(name, "/new/") {
		return strings.Replace(text, "syntax = \"proto3\"", "edition = \"2024\"", 1)
	}
	return text
}

// outcome returns everything that Load and Lint say about opts.
func outcome(t *testing.T, opts Options) string {
	t.Helper()
	var found diag.Collector
	res, err := Load(context.Background(), opts, &found)
	if err == nil {
		err = Lint(res, nil, &found)
	}
	var out strings.Builder
	fmt.Fprintln(&out, err, res.Sources.Paths())
	for _, d := range found.All() {
		type all diag.Diagnostic // without the method that makes it one line
		fmt.Fprintf(&out, "%+v\n", all(d))
	}
	if res.Module != nil {
		facts, err := export.JSON(res.Facts, nil)
		fmt.Fprintln(&out, text.Print(res.Module), string(facts), err)
	}
	return out.String()
}

// TestCache changes files at random, on disk or not, and checks that what a
// cache gives is what a compile without one gives.
func TestCache(t *testing.T) {
	for seed := range uint64(4) {
		randomEdits(t, seed)
	}
}

// randomEdits is one run of TestCache.
func randomEdits(t *testing.T, seed uint64) {
	t.Helper()
	dir := t.TempDir()
	names := slices.Sorted(maps.Keys(variants))
	rnd := rand.New(rand.NewPCG(seed, 0))
	replace := map[string][]byte{}
	cold := Options{Inputs: []string{dir}, ImportPaths: []string{dir}, Config: filepath.Join(dir, "kiln.yaml")}
	cached := cold
	cached.Cache = NewCache()
	for step := range 120 {
		name := names[rnd.IntN(len(names))]
		if step < len(names) {
			name = names[step] // start with every file
		}
		all := variants[name]
		which := rnd.IntN(len(all))
		if rnd.IntN(3) == 0 {
			which = 0 // a build without errors has to be common
		}
		path, body := filepath.Join(dir, name), content(name, all[which])
		os.Remove(path)
		delete(replace, path)
		switch {
		case name == "kiln.yaml" && body == "":
			replace[path] = nil
		case body == "":
		case rnd.IntN(2) == 0:
			replace[path] = []byte(body)
		default:
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		// A compile can leave the compiler reading its map behind, so each
		// gets its own, as the language server does.
		cold.Replace = maps.Clone(replace)
		cached.Replace = maps.Clone(replace)
		same(t, cold, outcome(t, cached), fmt.Sprintf("seed %d, step %d, %s to variant %d", seed, step, name, which))
	}
}

// same checks that a compile of opts gives got. Where files import each other
// or declare the same thing, the compiler reports what it comes to first,
// which differs from run to run, also without a cache; see unstable.
func same(t *testing.T, opts Options, got, when string) {
	t.Helper()
	want := outcome(t, opts)
	if stable(want) == stable(got) {
		return
	}
	a, b := strings.Split(stable(got), "\n"), strings.Split(stable(want), "\n")
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			t.Fatalf("%s: line %d is with a cache\n%s\nand without\n%s", when, i, a[i], b[i])
		}
	}
	t.Fatalf("%s: %d lines with a cache, %d without", when, len(a), len(b))
}

// unstable matches the problems that protocompile reports in whichever file
// it comes to first.
var unstable = regexp.MustCompile(`(?m)^.*(cycle found in imports|already defined).*\n`)

// stable returns an outcome without the unstable problems, and says which
// kinds of them it had.
func stable(outcome string) string {
	out := unstable.ReplaceAllString(outcome, "")
	for _, kind := range []string{"cycle found in imports", "already defined"} {
		if strings.Contains(outcome, kind) {
			out += kind + "\n"
		}
	}
	return out
}
