package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The kiln plugin for Claude Code, in the-protobuf-project/claude-plugins,
// teaches people to use kiln: a skill with a reference, and agents that run
// kiln. TestClaudeReference keeps it true to this kiln. It fails when the
// plugin names a flag, a subcommand, a value, a diagnostic code or a fact key
// that kiln does not have, and when kiln has one that the reference does not
// mention. TestClaudeLintRules keeps the generated list of lint rules current;
// scripts/claude-reference.sh rewrites it. Both run when KILN_CLAUDE_PLUGIN
// names the plugin's directory, as the CI of that repository does, and skip
// otherwise.

// claudeDoc is kiln's own page about the plugin, which is checked with it.
const claudeDoc = "../../docs/claude.md"

// claudePlugin returns the directory of the plugin and of its reference, or
// skips the test when KILN_CLAUDE_PLUGIN does not name it.
func claudePlugin(t *testing.T) (dir, ref string) {
	t.Helper()
	dir = os.Getenv("KILN_CLAUDE_PLUGIN")
	if dir == "" {
		t.Skip("KILN_CLAUDE_PLUGIN does not name the directory of the kiln plugin for Claude Code")
	}
	return dir, filepath.Join(dir, "skills", "kiln", "references") + "/"
}

func TestClaudeReference(t *testing.T) {
	if os.Getenv("TEST_SRCDIR") != "" {
		t.Skip("reads the Go sources, which a Bazel test does not see")
	}
	claudeDir, claudeRef := claudePlugin(t)
	docs := claudeDocs(t, claudeDir, claudeRef)
	k := knownNames(t)
	t.Run("commands", func(t *testing.T) {
		for path, text := range docs {
			for _, c := range kilnCalls(text) {
				for _, problem := range k.check(c) {
					t.Errorf("%s: %q: %s", path, c.line, problem)
				}
			}
		}
	})
	t.Run("codes", func(t *testing.T) {
		for path, text := range docs {
			for _, code := range codeTokens(text) {
				if !k.knowsCode(code) {
					t.Errorf("%s: kiln has no diagnostic code or lint rule %s", path, code)
				}
			}
			for _, m := range acceptBreak.FindAllStringSubmatch(text, -1) {
				if !k.codes["kiln::breaking::"+m[1]] {
					t.Errorf("%s: kiln has no breaking change %q", path, m[1])
				}
			}
			for _, key := range factTokens(text) {
				if !k.facts[key] {
					t.Errorf("%s: kiln has no fact key %s", path, key)
				}
			}
		}
	})
	t.Run("coverage", func(t *testing.T) {
		commands := docs[claudeRef+"commands.md"]
		for cmd, flags := range k.flags {
			for flag := range flags {
				if !mentions(commands, flag) {
					t.Errorf("commands.md does not mention %s of kiln %s", flag, cmd)
				}
			}
			if cmd != "" && !strings.Contains(commands, "kiln "+cmd) {
				t.Errorf("commands.md does not mention kiln %s", cmd)
			}
		}
		for flag, values := range k.values {
			for _, v := range values {
				if !strings.Contains(commands, flag+"="+v) && !strings.Contains(commands, "`"+v+"`") {
					t.Errorf("commands.md does not mention %s=%s", flag, v)
				}
			}
		}
		codes := docs[claudeRef+"codes.md"] + docs[claudeRef+"breaking.md"]
		for code := range k.diagnostics {
			if !mentions(codes, code) {
				t.Errorf("codes.md and breaking.md do not mention %s", code)
			}
		}
		for key := range k.facts {
			if !mentions(docs[claudeRef+"facts.md"], key) {
				t.Errorf("facts.md does not mention %s", key)
			}
		}
	})
}

// acceptBreak matches the code of a break that kiln.yaml accepts, as an
// example writes it: "- break: renamed" or "{break: renamed".
var acceptBreak = regexp.MustCompile(`(?m)(?:^[\s-]*|\{)break: ?([a-z][a-z-]*)`)

// mentions reports whether text has word as a whole token: not as part of a
// longer flag, code or name.
func mentions(text, word string) bool {
	re := regexp.MustCompile(`(^|[^\w:-])` + regexp.QuoteMeta(word) + `($|[^\w:-]|::[^a-z0-9])`)
	return re.MatchString(text)
}

// claudeDocs returns the text of every Markdown file of the plugin, and of
// docs/claude.md, by path.
func claudeDocs(t *testing.T, claudeDir, claudeRef string) map[string]string {
	t.Helper()
	docs := map[string]string{}
	paths := []string{claudeDoc}
	for _, pattern := range []string{claudeDir + "/*.md", claudeDir + "/agents/*.md", claudeDir + "/skills/kiln/*.md", claudeRef + "*.md"} {
		found, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, found...)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		docs[path] = string(data)
	}
	for _, want := range []string{"commands.md", "codes.md", "breaking.md", "facts.md", "lint-rules.md"} {
		if _, ok := docs[claudeRef+want]; !ok {
			t.Fatalf("the reference has no %s", want)
		}
	}
	return docs
}
