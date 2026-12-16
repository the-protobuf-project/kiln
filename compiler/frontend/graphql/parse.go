package graphql

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// parser reads the definitions of one file. After the first error it stops:
// what follows an error is seldom what the author meant.
type parser struct {
	lx     *lexer
	tok    token
	prev   token // the token before this one
	depth  int   // of the lists in the value or the type being read
	failed bool
}

// maxDepth is how deeply lists can be nested. More would only be a way to
// make the parser run out of stack.
const maxDepth = 256

// deeper goes one list deeper, and fails when that is too deep. It returns
// false also after another error.
func (p *parser) deeper() bool {
	if p.depth++; p.failed {
		return false
	}
	if p.depth > maxDepth {
		p.lx.rep.Errorf(CodeSyntax, p.lx.span(p.prev.start, p.prev.end), "lists and objects cannot be nested more than %d levels deep", maxDepth)
		p.failed = true
		return false
	}
	return true
}

// parse returns the definitions of a file, and false after an error, which
// it reports.
func parse(f *source.File, rep *report) ([]*definition, bool) {
	p := &parser{lx: &lexer{file: f, src: f.Content, rep: rep}}
	p.advance()
	var out []*definition
	for p.tok.kind != end && !p.failed {
		if d := p.definition(); d != nil {
			out = append(out, d)
		}
	}
	return out, !p.failed && !p.lx.failed
}

// advance moves to the next token.
func (p *parser) advance() {
	p.prev = p.tok
	p.tok = p.lx.next()
}

// fail reports that the token is not what was expected. After an error of the
// lexer, which is reported, it says nothing more.
func (p *parser) fail(format string, args ...any) {
	if !p.failed && !p.lx.failed {
		at := p.lx.span(p.tok.start, p.tok.end)
		p.lx.rep.Errorf(CodeSyntax, at, "%s, and this is %s", fmt.Sprintf(format, args...), p.describe())
	}
	p.failed = true
}

// describe names the token in a message.
func (p *parser) describe() string {
	switch p.tok.kind {
	case end:
		return "the end of the file"
	case punct:
		return fmt.Sprintf("%q", p.tok.text)
	case word:
		return "the name " + p.tok.text
	case whole, real:
		return "the number " + p.tok.text
	}
	return "a string"
}

// is reports whether the token is the punctuator s.
func (p *parser) is(s string) bool { return p.tok.kind == punct && p.tok.text == s }

// isWord reports whether the token is the name s.
func (p *parser) isWord(s string) bool { return p.tok.kind == word && p.tok.text == s }

// take moves past the punctuator s if it is there, and reports whether it was.
func (p *parser) take(s string) bool {
	if p.is(s) {
		p.advance()
		return true
	}
	return false
}

// expect moves past the punctuator s, and fails when it is not there.
func (p *parser) expect(s string) bool {
	if !p.take(s) {
		p.fail("%q must come here", s)
		return false
	}
	return true
}

// name reads a name.
func (p *parser) name(what string) name {
	if p.tok.kind != word {
		p.fail("%s must come here", what)
		return name{}
	}
	n := name{text: p.tok.text, span: p.lx.span(p.tok.start, p.tok.end)}
	p.advance()
	return n
}

// spanFrom returns the place from start to the end of the last token.
func (p *parser) spanFrom(start int) source.Span { return p.lx.span(start, p.prev.end) }

// description reads a description, if there is one.
func (p *parser) description() *name {
	if p.tok.kind != text && p.tok.kind != block {
		return nil
	}
	d := &name{text: p.tok.text, span: p.lx.span(p.tok.start, p.tok.end)}
	p.advance()
	return d
}

// forms maps the keyword of a definition to what it defines.
var forms = map[string]form{
	"schema": schemaForm, "scalar": scalarForm, "type": objectForm, "interface": interfaceForm,
	"union": unionForm, "enum": enumForm, "input": inputForm, "directive": directiveForm,
}

// definition reads one definition or extension.
func (p *parser) definition() *definition {
	start := p.tok.start
	desc := p.description()
	if p.is("{") || p.isWord("query") || p.isWord("mutation") || p.isWord("subscription") || p.isWord("fragment") {
		what := "an operation"
		if p.isWord("fragment") {
			what = "a fragment"
		}
		p.lx.rep.Errorf(CodeExecutable, p.lx.span(p.tok.start, p.tok.end),
			"this is %s, and kiln reads schemas: the definitions of types, and not the queries that use them", what)
		p.failed = true
		return nil
	}
	extend := p.isWord("extend")
	if extend {
		if desc != nil {
			p.lx.rep.Errorf(CodeSyntax, desc.span, "an extension cannot have a description")
			p.failed = true
			return nil
		}
		p.advance()
	}
	f, ok := forms[p.tok.text]
	if p.tok.kind != word || !ok || extend && f == directiveForm {
		p.fail("a definition must come here, such as type or enum")
		return nil
	}
	d := &definition{form: f, extend: extend, desc: desc}
	keyword := p.lx.span(p.tok.start, p.tok.end)
	p.advance()
	if f == schemaForm {
		d.name = name{text: "schema", span: keyword}
	} else if f != directiveForm {
		d.name = p.name("a name")
	}
	p.body(d)
	d.span = p.spanFrom(start)
	if extend && !p.failed && !d.says() {
		p.lx.rep.Errorf(CodeSyntax, d.span, "this extension adds nothing")
		p.failed = true
	}
	return d
}

// says reports whether an extension adds anything.
func (d *definition) says() bool {
	return len(d.implements)+len(d.directives)+len(d.fields)+len(d.members)+len(d.values)+len(d.roots) > 0
}
