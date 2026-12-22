package config

import (
	"gopkg.in/yaml.v3"

	"github.com/the-protobuf-project/kiln/compiler/source"
)

// Builtins says what to do with the files that are built into kiln, such as
// google/api/http.proto.
type Builtins struct {
	// Comments gives those files the comments of their .proto text in the
	// descriptors and the IR. It is the same as the flag --builtin-comments.
	Comments bool
	// CommentsSpan covers the value, or is zero when the key is not there.
	CommentsSpan source.Span
}

// builtins reads the builtins section.
func (p *parser) builtins(n *yaml.Node) Builtins {
	var out Builtins
	if n.Kind != yaml.MappingNode {
		p.bad(n, "builtins must be a mapping, such as comments: true")
		return out
	}
	p.pairs(n, "builtins", []string{"comments"}, func(_ string, v *yaml.Node) {
		if v.Kind != yaml.ScalarNode || v.Decode(&out.Comments) != nil {
			p.bad(v, "comments must be true or false")
			return
		}
		out.CommentsSpan = p.span(v)
	})
	return out
}
