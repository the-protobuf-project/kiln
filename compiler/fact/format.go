package fact

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Format returns the value of a fact as text for a person. A reference to a
// node is the node's name, or "none". A struct is its fields that are set,
// as "Name=value", and a list is its elements, both joined with ", ".
func (t *Table) Format(v any) string {
	if v == nil {
		return "none"
	}
	if r, ok := v.(ir.Ref); ok {
		if n := t.m.Node(r); n != nil {
			return n.Name
		}
		return "none"
	}
	if s, ok := v.(fmt.Stringer); ok {
		return s.String()
	}
	rv := reflect.ValueOf(v)
	var parts []string
	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return "none"
		}
		return t.Format(rv.Elem().Interface())
	case reflect.Struct:
		for i := range rv.NumField() {
			if f := rv.Type().Field(i); f.IsExported() && !rv.Field(i).IsZero() {
				parts = append(parts, f.Name+"="+t.Format(rv.Field(i).Interface()))
			}
		}
	case reflect.Slice:
		for i := range rv.Len() {
			parts = append(parts, t.Format(rv.Index(i).Interface()))
		}
	default:
		return fmt.Sprint(v)
	}
	return strings.Join(parts, ", ")
}
