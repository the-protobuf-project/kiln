package ir

import (
	"sync"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Module is one compiled workspace at level 1. Build it once, then treat it
// as read-only: Lookup and Verify cache an index on first use.
type Module struct {
	Files      []File
	Messages   []Message
	Fields     []Field
	Enums      []Enum
	EnumValues []EnumValue
	Services   []Service
	Methods    []Method
	Resources  []Resource
	Extensions []Extension
	// Sources holds the text of every file, for spans. It may be nil when
	// the module came from descriptors with no source.
	Sources *source.Set

	once  sync.Once
	names map[string]Ref   // declarations by fully qualified name
	types map[string][]Ref // resources by type
	paths map[string]Ref   // files by import path
	dups  []Ref            // nodes whose name was already taken
}

// Count returns how many nodes of kind k the module holds.
func (m *Module) Count(k Kind) int {
	switch k {
	case KindFile:
		return len(m.Files)
	case KindMessage:
		return len(m.Messages)
	case KindField:
		return len(m.Fields)
	case KindEnum:
		return len(m.Enums)
	case KindEnumValue:
		return len(m.EnumValues)
	case KindService:
		return len(m.Services)
	case KindMethod:
		return len(m.Methods)
	case KindResource:
		return len(m.Resources)
	case KindExtension:
		return len(m.Extensions)
	}
	return 0
}

// Has reports whether r points at a node of this module.
func (m *Module) Has(r Ref) bool { return int(r.Index) < m.Count(r.Kind) }

// Node returns the shared part of the node r points at, or nil when r
// points at nothing.
func (m *Module) Node(r Ref) *Node {
	if !m.Has(r) {
		return nil
	}
	switch r.Kind {
	case KindFile:
		return &m.Files[r.Index].Node
	case KindMessage:
		return &m.Messages[r.Index].Node
	case KindField:
		return &m.Fields[r.Index].Node
	case KindEnum:
		return &m.Enums[r.Index].Node
	case KindEnumValue:
		return &m.EnumValues[r.Index].Node
	case KindService:
		return &m.Services[r.Index].Node
	case KindMethod:
		return &m.Methods[r.Index].Node
	case KindResource:
		return &m.Resources[r.Index].Node
	}
	return &m.Extensions[r.Index].Node
}

// Lookup finds a message, field, enum, enum value, service or method by its
// fully qualified name.
func (m *Module) Lookup(name string) (Ref, bool) {
	m.once.Do(m.index)
	r, ok := m.names[name]
	return r, ok
}

// FileByPath finds a file by its import path.
func (m *Module) FileByPath(path string) (Ref, bool) {
	m.once.Do(m.index)
	r, ok := m.paths[path]
	return r, ok
}

// index builds the name maps. The first node with a name keeps it; later
// ones are recorded in dups for Verify to report. Only a resource type may be
// declared more than once.
func (m *Module) index() {
	m.names, m.types, m.paths = map[string]Ref{}, map[string][]Ref{}, map[string]Ref{}
	for i := range m.Resources {
		typ := m.Resources[i].Name
		m.types[typ] = append(m.types[typ], Ref{Kind: KindResource, Index: uint32(i)})
	}
	for _, k := range Kinds() {
		into := m.names
		switch k {
		case KindFile:
			into = m.paths
		case KindResource:
			continue
		}
		for i := range m.Count(k) {
			r := Ref{Kind: k, Index: uint32(i)}
			name := m.Node(r).Name
			if _, taken := into[name]; taken {
				m.dups = append(m.dups, r)
				continue
			}
			into[name] = r
		}
	}
}
