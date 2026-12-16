package graphql

import "github.com/the-protobuf-project/kiln/compiler/source"

// What the parser makes: the definitions of a file of the type system
// definition language, each with its place in the text.

// name is a name as it is written.
type name struct {
	text string
	span source.Span
}

// form is what a definition defines.
type form uint8

const (
	schemaForm form = iota
	scalarForm
	objectForm
	interfaceForm
	unionForm
	enumForm
	inputForm
	directiveForm
)

// String names s in a message, with its article.
func (s form) String() string {
	return [...]string{"the schema", "a scalar", "an object type", "an interface", "a union", "an enum", "an input type", "a directive"}[s]
}

// definition is one definition or extension.
type definition struct {
	form   form
	extend bool
	desc   *name // its description, whose text is what the string says
	// name is that of the type or the directive, and the keyword schema for
	// the schema.
	name       name
	span       source.Span
	implements []name
	directives []*directive
	// fields are those of an object type or an interface, the fields of an
	// input type, or the arguments of a directive.
	fields     []*field
	members    []name // of a union
	values     []*enumValue
	roots      []root // of the schema
	locations  []name // of a directive
	repeatable bool
}

// field is a field, an argument, or a field of an input type. Only the first
// has arguments, and only the others a default.
type field struct {
	desc       *name
	name       name
	args       []*field
	typ        *typeRef
	def        *value
	directives []*directive
	span       source.Span
}

// enumValue is one value of an enum.
type enumValue struct {
	desc       *name
	name       name
	directives []*directive
	span       source.Span
}

// root says which object type is the root of one kind of operation.
type root struct {
	op, typ name
}

// typeRef is a type as a field names it: a named type, or a list of one, and
// either can be non-null.
type typeRef struct {
	named   name // when it is no list
	elem    *typeRef
	nonNull bool
	span    source.Span
}

// directive is one use of a directive.
type directive struct {
	name name
	args []*argument
	span source.Span
}

// argument is an argument of a directive, or a field of an object value.
type argument struct {
	name name
	val  *value
}

// valueForm is what a value is.
type valueForm uint8

const (
	intValue valueForm = iota
	floatValue
	stringValue
	boolValue
	nullValue
	enumLiteral
	listValue
	objectValue
)

// value is a value written in the schema: a default, or the argument of a
// directive. A variable cannot be in a schema.
type value struct {
	form   valueForm
	text   string // of a scalar: the number as written, the string, or the name
	items  []*value
	fields []*argument
	span   source.Span
}

// arg returns the argument of d called key, or nil.
func (d *directive) arg(key string) *value {
	for _, a := range d.args {
		if a.name.text == key {
			return a.val
		}
	}
	return nil
}
