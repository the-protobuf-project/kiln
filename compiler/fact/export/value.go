package export

import (
	"encoding"
	"encoding/json"
	"reflect"
	"strings"
	"unicode"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// plain turns the value of a fact into data that encoding/json writes as
// docs/facts.md says: a Ref as the Name of its node, a type that writes its
// own JSON or text as it does, and any other struct as an object of the
// fields that are set, with their names in snake_case.
func plain(m *ir.Module, v any) any {
	switch v := v.(type) {
	case nil:
		return nil
	case ir.Ref:
		if !m.Has(v) {
			return nil
		}
		return nameOf(m, v)
	case json.Marshaler, encoding.TextMarshaler:
		return v
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return nil
		}
		return plain(m, rv.Elem().Interface())
	case reflect.Slice:
		out := make([]any, rv.Len())
		for i := range out {
			out[i] = plain(m, rv.Index(i).Interface())
		}
		return out
	case reflect.Struct:
		out := map[string]any{}
		for i := range rv.NumField() {
			if f := rv.Type().Field(i); f.IsExported() && !rv.Field(i).IsZero() {
				out[snake(f.Name)] = plain(m, rv.Field(i).Interface())
			}
		}
		return out
	}
	return v
}

// snake turns a Go field name such as MinOpen into min_open.
func snake(name string) string {
	var b strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
