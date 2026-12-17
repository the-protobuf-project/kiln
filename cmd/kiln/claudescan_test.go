package main

import (
	"regexp"
	"slices"
	"strings"
)

// call is one kiln command line that the plugin's text gives.
type call struct {
	line string   // the text it was found in
	args []string // what follows "kiln"
}

// inlineCode matches a span of inline code in Markdown.
var inlineCode = regexp.MustCompile("`[^`\n]+`")

// kilnCalls returns every kiln command in the code of a Markdown text: in
// fenced blocks, and in inline code. Prose is not read, so that "kiln reads
// protos" is not a command.
func kilnCalls(text string) []call {
	var segments []string
	fenced := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			segments = append(segments, line)
			continue
		}
		for _, span := range inlineCode.FindAllString(line, -1) {
			segments = append(segments, strings.Trim(span, "`"))
		}
	}
	var out []call
	for _, seg := range segments {
		words := strings.Fields(seg)
		for i, w := range words {
			if strings.Trim(w, `'"`) != "kiln" {
				continue
			}
			c := call{line: strings.TrimSpace(seg)}
			for _, arg := range words[i+1:] {
				if ends(arg) {
					break
				}
				c.args = append(c.args, strings.Trim(arg, `'"`))
			}
			out = append(out, c)
		}
	}
	return out
}

// ends reports whether a word ends a command in a shell line.
func ends(word string) bool {
	for _, sep := range []string{"|", "&", ";", ")", "#", ">", "<", "2>"} {
		if strings.HasPrefix(word, sep) {
			return true
		}
	}
	return false
}

// check returns what is wrong with c: a subcommand, a flag or a value that
// kiln does not have.
func (k *names) check(c call) []string {
	var problems []string
	cmd, args := "", c.args
	switch {
	case len(args) > 0 && args[0] == "lsp":
		cmd, args = "lsp", args[1:]
	case len(args) > 0 && args[0] == "plugin":
		args = args[1:]
		if len(args) == 0 || strings.HasPrefix(args[0], "-") {
			return nil
		}
		if args[0] != "new" && args[0] != "test" {
			return []string{"kiln plugin has no command " + args[0]}
		}
		cmd, args = "plugin "+args[0], args[1:]
	}
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") || arg == "-" || arg == "--" || arg == "..." {
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if !k.flags[cmd][name] {
			problems = append(problems, strings.TrimSpace("kiln "+cmd)+" has no flag "+name)
			continue
		}
		if hasValue {
			problems = append(problems, k.checkValue(name, value)...)
		}
	}
	return problems
}

// placeholder matches a value that stands for one, such as FILE or KIND.
var placeholder = regexp.MustCompile(`[A-Z\[<{$]`)

// checkValue returns what is wrong with a value of a flag.
func (k *names) checkValue(flag, value string) []string {
	known, ok := k.values[flag]
	if !ok || placeholder.MatchString(value) {
		return nil
	}
	if flag != "--emit" {
		if !slices.Contains(known, value) {
			return []string{flag + " does not take " + value}
		}
		return nil
	}
	var problems []string
	for _, item := range strings.Split(value, ",") {
		kind, _, toDir := strings.Cut(item, "=")
		if !toDir && !slices.Contains(known, kind) {
			problems = append(problems, "--emit has no kind "+kind+"; a plugin needs =DIR")
		}
	}
	return problems
}

// codeToken matches a diagnostic code or a lint rule, or a group of them.
var codeToken = regexp.MustCompile(`(?:^|[^\w:-])((?:kiln|proto|openapi|graphql|descriptors|core|client-libraries|cloud)::[a-z0-9][a-z0-9:-]*)`)

// codeTokens returns every code that a text names, without a trailing "::".
func codeTokens(text string) []string {
	var out []string
	for _, m := range codeToken.FindAllStringSubmatch(text, -1) {
		out = append(out, strings.TrimRight(m[1], ":-"))
	}
	return out
}

// factToken matches a fact key, such as aip.read_only.
var factToken = regexp.MustCompile(`(?:^|[^\w./-])(aip\.[a-z_]+)`)

// factTokens returns every fact key that a text names. aip.dev, the site of
// the AIPs, is not one.
func factTokens(text string) []string {
	var out []string
	for _, m := range factToken.FindAllStringSubmatch(text, -1) {
		if m[1] != "aip.dev" {
			out = append(out, m[1])
		}
	}
	return out
}
