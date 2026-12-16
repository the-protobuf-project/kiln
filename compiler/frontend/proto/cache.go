package proto

import (
	"bytes"
	"sync"

	"github.com/bufbuild/protocompile/ast"
	"github.com/bufbuild/protocompile/parser"
	"github.com/bufbuild/protocompile/reporter"

	"github.com/the-protobuf-project/kiln/compiler/diag"
)

// Cache keeps the syntax trees of the files a compile read, so that the next
// compile with the same Cache parses only the files whose text changed. A tree
// is only read by the compiler, never changed, so it can be used again; the
// descriptors are made anew each time. The result is the same as without a
// Cache.
type Cache struct {
	mu    sync.Mutex
	trees map[string]*tree
	round int // counts the compiles, to forget the files no longer read
}

// NewCache returns an empty Cache.
func NewCache() *Cache { return &Cache{trees: map[string]*tree{}} }

// tree is one file that parsed without an error.
type tree struct {
	content []byte
	node    *ast.FileNode
	said    []diag.Diagnostic // what parsing reported, which can be warnings
	round   int
}

// begin notes that a compile starts and returns its number. c may be nil.
func (c *Cache) begin() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.round++
	return c.round
}

// end forgets the files that the compile numbered round did not read.
func (c *Cache) end(round int) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for path, t := range c.trees {
		if t.round < round {
			delete(c.trees, path)
		}
	}
}

// parse returns the syntax tree of the file at path, which holds content, and
// reports to rep what parsing it reports. The error is errReported when it
// does not parse. c may be nil.
func (c *Cache) parse(path string, content []byte, rep *report, round int) (*ast.FileNode, error) {
	if c != nil {
		c.mu.Lock()
		t := c.trees[path]
		same := t != nil && bytes.Equal(t.content, content)
		if same {
			t.round = max(t.round, round)
		}
		c.mu.Unlock()
		if same {
			for _, d := range t.said {
				rep.add(d)
			}
			return t.node, nil
		}
	}
	mine := newReport(rep.set)
	node, err := parser.Parse(path, bytes.NewReader(content), reporter.NewHandler(mine.reporter(fixed(CodeSyntax))))
	for _, d := range mine.list {
		rep.add(d)
	}
	if err != nil {
		return nil, errReported
	}
	if c != nil {
		c.mu.Lock()
		c.trees[path] = &tree{content: content, node: node, said: mine.list, round: round}
		c.mu.Unlock()
	}
	return node, nil
}
