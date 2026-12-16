package fact

import (
	"encoding"
	"fmt"
	"reflect"

	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// Kind returns the kind of node the registered key id applies to, and
// whether a key with that id is registered. KindInvalid means any kind.
func (t *Table) Kind(id string) (ir.Kind, bool) {
	s, ok := t.keys[id]
	if !ok {
		return ir.KindInvalid, false
	}
	return s.kind, true
}

// Module returns the module the table is about.
func (t *Table) Module() *ir.Module { return t.m }

// Decode turns a value read from configuration (a bool, a number or a
// string) into the type of the registered key id, ready for Override:
//
//   - a value that already has the key's type is returned as it is;
//   - a number is converted to the key's numeric type, and a bool or string
//     to a named bool or string type;
//   - a string is given to the key type's UnmarshalText when it has one;
//   - for a key whose value is a node, a string is looked up as the node's
//     name or resource type.
func (t *Table) Decode(id string, v any) (any, error) {
	s, ok := t.keys[id]
	if !ok {
		return nil, fmt.Errorf("no fact key %q", id)
	}
	if s.holds(v) {
		return v, nil
	}
	want := reflect.TypeOf(s.def)
	if want == nil {
		return nil, fmt.Errorf("%s cannot be set from configuration", id)
	}
	text, isText := v.(string)
	if isText && want == reflect.TypeOf(ir.Ref{}) {
		if r, ok := t.m.Lookup(text); ok {
			return r, nil
		}
		if r, ok := t.m.Resource(text); ok {
			return r, nil
		}
		return nil, fmt.Errorf("no node named %q", text)
	}
	if isText {
		ptr := reflect.New(want)
		if u, ok := ptr.Interface().(encoding.TextUnmarshaler); ok {
			if err := u.UnmarshalText([]byte(text)); err != nil {
				return nil, err
			}
			return ptr.Elem().Interface(), nil
		}
	}
	if got := reflect.ValueOf(v); sameFamily(got.Kind(), want.Kind()) {
		return got.Convert(want).Interface(), nil
	}
	return nil, fmt.Errorf("%s is a %s, but the value is a %T", id, want, v)
}

// sameFamily reports whether a value of kind from converts to kind to
// without changing what it means: bool to bool, string to string, number
// to number.
func sameFamily(from, to reflect.Kind) bool {
	number := func(k reflect.Kind) bool {
		return k >= reflect.Int && k <= reflect.Float64 && k != reflect.Uintptr
	}
	switch {
	case from == reflect.Bool, from == reflect.String:
		return from == to
	default:
		return number(from) && number(to)
	}
}
