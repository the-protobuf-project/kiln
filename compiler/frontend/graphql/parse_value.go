package graphql

// locations lists where a directive can be. The first ones are in queries,
// and the others in schemas.
var locations = map[string]bool{
	"QUERY": true, "MUTATION": true, "SUBSCRIPTION": true, "FIELD": true, "FRAGMENT_DEFINITION": true,
	"FRAGMENT_SPREAD": true, "INLINE_FRAGMENT": true, "VARIABLE_DEFINITION": true,
	"SCHEMA": true, "SCALAR": true, "OBJECT": true, "FIELD_DEFINITION": true, "ARGUMENT_DEFINITION": true,
	"INTERFACE": true, "UNION": true, "ENUM": true, "ENUM_VALUE": true, "INPUT_OBJECT": true,
	"INPUT_FIELD_DEFINITION": true,
}

// location reads where a directive can be.
func (p *parser) location() name {
	n := p.name("where the directive can be, such as FIELD_DEFINITION")
	if !p.failed && !locations[n.text] {
		p.lx.rep.Errorf(CodeSyntax, n.span, "%s is no place for a directive", n.text)
		p.failed = true
	}
	return n
}

// value reads a constant value. A variable cannot be in a schema.
func (p *parser) value() *value {
	start := p.tok.start
	v := &value{text: p.tok.text}
	switch {
	case p.tok.kind == whole:
		v.form = intValue
	case p.tok.kind == real:
		v.form = floatValue
	case p.tok.kind == text || p.tok.kind == block:
		v.form = stringValue
	case p.isWord("true") || p.isWord("false"):
		v.form = boolValue
	case p.isWord("null"):
		v.form = nullValue
	case p.tok.kind == word:
		v.form = enumLiteral
	case p.take("["):
		v.form = listValue
		for p.deeper() && !p.take("]") {
			v.items = append(v.items, p.value())
			p.depth--
		}
		p.depth--
		v.span = p.spanFrom(start)
		return v
	case p.take("{"):
		v.form = objectValue
		for p.deeper() && !p.take("}") {
			a := &argument{name: p.name("the name of a field")}
			p.expect(":")
			a.val = p.value()
			v.fields = append(v.fields, a)
			p.depth--
		}
		p.depth--
		v.span = p.spanFrom(start)
		return v
	case p.is("$"):
		p.fail("a value must come here, and a variable cannot be in a schema")
		return v
	default:
		p.fail("a value must come here")
		return v
	}
	p.advance()
	v.span = p.spanFrom(start)
	return v
}
