package openapi

import "github.com/the-protobuf-project/kiln/compiler/source"

// kind is what a node of a document is.
type kind uint8

const (
	null kind = iota
	boolean
	number
	text
	list
	object
)

// String names k in a message, with its article.
func (k kind) String() string {
	return [...]string{"null", "true or false", "a number", "text", "a list", "an object"}[k]
}

// node is one value of a document. YAML and JSON both become nodes, and a node
// is the same thing as long as it is the same pointer: a YAML alias is the
// node it stands for.
type node struct {
	kind kind
	// text is the value of a scalar: what a string says, or a number as it is
	// written.
	text string
	span source.Span
	list []*node  // of a list
	keys []member // of an object
	// index finds a key in an object that has many.
	index map[string]int
}

// member is one key of an object and its value.
type member struct {
	key string
	at  source.Span // the key
	// span covers the key and what is written after it, which for a YAML alias
	// is not the value itself.
	span source.Span
	val  *node
}

// indexed is how many keys an object has before it gets an index.
const indexed = 12

// newObject returns an object with the members given.
func newObject(span source.Span, keys []member) *node {
	n := &node{kind: object, span: span, keys: keys}
	if len(keys) > indexed {
		n.index = make(map[string]int, len(keys))
		for i := len(keys) - 1; i >= 0; i-- {
			n.index[keys[i].key] = i
		}
	}
	return n
}

// find returns the member with the key given.
func (n *node) find(key string) (member, bool) {
	if n == nil {
		return member{}, false
	}
	if n.index != nil {
		i, ok := n.index[key]
		if !ok {
			return member{}, false
		}
		return n.keys[i], true
	}
	for _, m := range n.keys {
		if m.key == key {
			return m, true
		}
	}
	return member{}, false
}

// get returns the value of key, or nil when n has none, is no object, or has
// null there, which YAML makes of a key with nothing after it.
func (n *node) get(key string) *node {
	m, ok := n.find(key)
	if !ok || m.val.kind == null {
		return nil
	}
	return m.val
}

// str returns the text of the scalar at key, or "".
func (n *node) str(key string) string {
	if v := n.get(key); v != nil {
		return v.text
	}
	return ""
}

// is reports whether key is true.
func (n *node) is(key string) bool {
	v := n.get(key)
	return v != nil && v.kind == boolean && v.text == "true"
}

// members returns the members of n that are not null. n may be nil.
func (n *node) members() []member {
	if n == nil {
		return nil
	}
	var out []member
	for _, m := range n.keys {
		if m.val.kind != null {
			out = append(out, m)
		}
	}
	return out
}

// items returns the elements of n. n may be nil.
func (n *node) items() []*node {
	if n == nil {
		return nil
	}
	return n.list
}
