package graphql

import (
	"math"
	"strconv"
)

// fits reports whether v is a value of the type r, as the spec coerces input:
// a single value is also a list of one, and an integer is also a float.
func (c *compiler) fits(v *value, r *typeRef) bool {
	switch {
	case v.form == nullValue:
		return !r.nonNull
	case r.elem != nil && v.form == listValue:
		for _, item := range v.items {
			if !c.fits(item, r.elem) {
				return false
			}
		}
		return true
	case r.elem != nil:
		return c.fits(v, r.elem)
	}
	t := c.types[r.named.text]
	if t == nil {
		return true // reported where it is named
	}
	switch t.form {
	case enumForm:
		return v.form == enumLiteral && t.value(v.text) != nil
	case inputForm:
		return v.form == objectValue && c.object(v, t)
	}
	return scalarFits(v, t)
}

// scalarFits reports whether v is a value of the scalar t. A custom scalar
// takes any value: only its service knows what it accepts.
func scalarFits(v *value, t *typeDef) bool {
	switch t.name {
	case "Int":
		n, err := strconv.ParseInt(v.text, 10, 64)
		return v.form == intValue && err == nil && n >= math.MinInt32 && n <= math.MaxInt32
	case "Float":
		// A Float is finite, so 1e999 is none.
		_, err := strconv.ParseFloat(v.text, 64)
		return (v.form == intValue || v.form == floatValue) && err == nil
	case "String":
		return v.form == stringValue
	case "Boolean":
		return v.form == boolValue
	case "ID":
		return v.form == stringValue || v.form == intValue
	}
	return !t.builtin
}

// object reports whether the object v is a value of the input type t: each
// field is one of t and fits, and each field that must be there is.
func (c *compiler) object(v *value, t *typeDef) bool {
	given := map[string]bool{}
	for _, a := range v.fields {
		f := t.field(a.name.text)
		if f == nil || given[a.name.text] || !c.fits(a.val, f.typ) {
			return false
		}
		given[a.name.text] = true
	}
	for _, f := range t.fields {
		if f.typ.nonNull && f.def == nil && !given[f.name.text] {
			return false
		}
	}
	return true
}

// field returns the field of t called key, or nil.
func (t *typeDef) field(key string) *field {
	for _, f := range t.fields {
		if f.name.text == key {
			return f
		}
	}
	return nil
}

// value returns the value of the enum t called key, or nil.
func (t *typeDef) value(key string) *enumValue {
	for _, v := range t.values {
		if v.name.text == key {
			return v
		}
	}
	return nil
}
