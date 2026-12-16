// Package fact answers questions about IR nodes: is this method read-only,
// what is this message's primary key, how large can this field be.
//
// A plugin never reads an option. It declares a Key, a typed question about
// one kind of node, and asks a Table for the answer with Get. The Table
// resolves every key through the same four steps and records which one
// answered:
//
//  1. an overlay, set from configuration with Table.Override;
//  2. an annotation, read from the node's options by Key.Annotation;
//  3. a derivation, computed from the IR and from other facts by a Rule;
//  4. the key's Default.
//
// A derivation may ask for other facts. The Table records each read, caches
// each answer, and handles chains that loop back on themselves: with a
// Key.Join it evaluates to a fixed point, and without one it reports
// CodeCycle. A Table is used from one goroutine.
package fact

import (
	"reflect"
	"sync"

	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Source says which step answered a fact.
type Source uint8

const (
	// Unset means nothing answered: the key is required and has no value.
	Unset Source = iota
	// Default means the key's default was used.
	Default
	// Derived means a rule computed the value.
	Derived
	// Annotation means the value was written on the node.
	Annotation
	// Overlay means configuration set the value.
	Overlay
)

// String returns "unset", "default", "derived", "annotation" or "overlay".
func (s Source) String() string {
	return [...]string{"unset", "default", "derived", "annotation", "overlay"}[s]
}

// Value is the answer to one fact with where it came from.
type Value[T any] struct {
	// V is the value. It is the zero T when Source is Unset.
	V T
	// Source is the step that answered.
	Source Source
	// Rule is the id of the rule that derived the value, when one did.
	Rule string
	// Span is where the value was written: the annotation in the proto or
	// the line of configuration. It is zero for derived and default values.
	Span source.Span
	// Redundant is true when an annotation says what the rule would have
	// derived anyway, so the annotation can be deleted.
	Redundant bool
}

// Ok reports whether the fact has a value.
func (v Value[T]) Ok() bool { return v.Source != Unset }

// Rule is one way to derive a fact.
type Rule[T any] struct {
	// ID names the rule in provenance and diagnostics, such as
	// "aip/read-only-from-class".
	ID string
	// Edition is the first edition the rule applies in. A Table uses the
	// rule with the highest edition not above its own, so a derivation can
	// change in a new edition without changing output under an old one.
	Edition int
	// Derive computes the fact for the node at r. It asks for other facts
	// through q. It returns false when it cannot say.
	Derive func(q *Query, r ir.Ref) (T, bool)
}

// Key is a typed question about nodes of one kind. Declare each key once,
// as a package-level pointer, and pass that pointer to Get.
type Key[T any] struct {
	// ID is the key's name. Its prefix up to the first dot names its
	// owner: "aip.read_only" belongs to aip.
	ID string
	// Kind is the kind of node the key applies to. KindInvalid means any.
	Kind ir.Kind
	// Default answers when no other step does.
	Default T
	// Required means there is no default: a node nothing answers for is
	// reported as CodeMissing, with Help saying what would answer it.
	Required bool
	Help     string
	// Annotation reads the fact from the node's options. It returns the
	// span of the option and whether it is set.
	Annotation func(m *ir.Module, r ir.Ref) (T, source.Span, bool)
	// Rules derive the fact. See Rule.Edition for which one is used.
	Rules []Rule[T]
	// Join combines two values of a fact whose derivation loops back on
	// itself, as it does for a recursive message. With Join set, the Table
	// starts from Bottom and repeats the derivation until the value stops
	// changing. Join must only ever move a value one way (false to true,
	// smaller to larger) or the repetition does not end.
	Join   func(a, b T) T
	Bottom T
	// Equal compares two values. Nil means reflect.DeepEqual.
	Equal func(a, b T) bool

	once sync.Once
	s    *spec
}

// spec is a Key with its type erased, which is what the Table works with.
type spec struct {
	id       string
	kind     ir.Kind
	def      any
	required bool
	help     string
	bottom   any
	annotate func(m *ir.Module, r ir.Ref) (any, source.Span, bool)
	rules    []erasedRule
	join     func(a, b any) any
	equal    func(a, b any) bool
	holds    func(v any) bool // whether v is a T
}

// erasedRule is a Rule with its type erased.
type erasedRule struct {
	id      string
	edition int
	derive  func(q *Query, r ir.Ref) (any, bool)
}

// spec returns k with its type erased. It is built once.
func (k *Key[T]) spec() *spec {
	k.once.Do(func() {
		s := &spec{id: k.ID, kind: k.Kind, def: k.Default, required: k.Required, help: k.Help, bottom: k.Bottom}
		s.holds = func(v any) bool { _, ok := v.(T); return ok }
		s.equal = reflect.DeepEqual
		if k.Equal != nil {
			s.equal = func(a, b any) bool { return k.Equal(a.(T), b.(T)) }
		}
		if k.Join != nil {
			s.join = func(a, b any) any { return k.Join(a.(T), b.(T)) }
		}
		if k.Annotation != nil {
			s.annotate = func(m *ir.Module, r ir.Ref) (any, source.Span, bool) { return k.Annotation(m, r) }
		}
		for _, rule := range k.Rules {
			s.rules = append(s.rules, erasedRule{rule.ID, rule.Edition, func(q *Query, r ir.Ref) (any, bool) { return rule.Derive(q, r) }})
		}
		k.s = s
	})
	return k.s
}

// Registered is a Key of any type. Only *Key implements it.
type Registered interface{ spec() *spec }

// Query is the handle a derivation asks for other facts through.
type Query struct{ t *Table }

// Module returns the module the facts are about.
func (q *Query) Module() *ir.Module { return q.t.m }

// Get answers key k for the node at r.
func Get[T any](q *Query, k *Key[T], r ir.Ref) Value[T] {
	res := q.t.resolve(k.spec(), r)
	v, _ := res.value.(T)
	return Value[T]{V: v, Source: res.source, Rule: res.rule, Span: res.span, Redundant: res.redundant}
}
