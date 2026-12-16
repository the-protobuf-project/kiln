package driver

import (
	"github.com/the-protobuf-project/kiln/compiler/frontend/proto"
	"github.com/the-protobuf-project/kiln/compiler/lint"
)

// Cache keeps in memory what Load and Lint worked out about single files, for
// a program that compiles the same protos again and again, such as the
// language server. With it, the files whose text did not change are not parsed
// again, and those that import no changed file are not linted again. What is
// reported and made is the same as without one. Uses of one Cache may not
// overlap.
type Cache struct {
	protos *proto.Cache
	lint   lint.Memo
}

// NewCache returns an empty Cache.
func NewCache() *Cache { return &Cache{protos: proto.NewCache()} }

// front returns the part of c that the front end uses.
func (c *Cache) front() *proto.Cache {
	if c == nil {
		return nil
	}
	return c.protos
}

// memo returns the part of c that the lint rules use.
func (c *Cache) memo() *lint.Memo {
	if c == nil {
		return nil
	}
	return &c.lint
}
