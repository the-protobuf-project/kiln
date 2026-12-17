package protoc

import (
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	factexport "github.com/the-protobuf-project/kiln/compiler/fact/export"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	irexport "github.com/the-protobuf-project/kiln/compiler/ir/export"
)

// NewContext returns what kiln attaches to the request of a plugin: the API
// graph and the facts of every file of facts' module, as --emit=ir-json and
// --emit=facts write them with --deps, and where each file's part of them is.
// version is kiln's.
func NewContext(version string, facts *fact.Table) (*pluginv1.Context, error) {
	m := facts.Module()
	graph, files, err := irexport.Indexed(m, nil)
	if err != nil {
		return nil, err
	}
	answers, nodes, of, err := factexport.Indexed(facts, nil)
	if err != nil {
		return nil, err
	}
	c := &pluginv1.Context{
		KilnVersion: version,
		IrFormat:    irv1.Version, Ir: graph,
		FactsFormat: factsv1.Version, Facts: answers,
	}
	for i := range m.Files {
		f := &m.Files[i]
		c.Files = append(c.Files, &pluginv1.File{Path: f.Name, Edition: edition(f).Enum(), Ir: toRange(files[i])})
	}
	for i, span := range nodes {
		f := c.Files[of[i]]
		if last := len(f.Facts) - 1; i > 0 && of[i-1] == of[i] && last >= 0 {
			f.Facts[last].Length = uint64(span.Offset+span.Length) - f.Facts[last].Offset
			continue
		}
		f.Facts = append(f.Facts, toRange(span))
	}
	return c, nil
}

// toRange returns s as the Context writes it.
func toRange(s irexport.Span) *pluginv1.Range {
	return &pluginv1.Range{Offset: uint64(s.Offset), Length: uint64(s.Length)}
}

// edition returns the edition of f as descriptors name it, or
// EDITION_UNKNOWN for a file that is not a proto.
func edition(f *ir.File) descriptorpb.Edition {
	switch f.Syntax {
	case "proto2":
		return descriptorpb.Edition_EDITION_PROTO2
	case "proto3":
		return descriptorpb.Edition_EDITION_PROTO3
	case "editions":
		return descriptorpb.Edition(descriptorpb.Edition_value["EDITION_"+f.Edition])
	}
	return descriptorpb.Edition_EDITION_UNKNOWN
}

// Encode returns req as kiln sends it to a plugin: encoded, with c, when it
// is not nil, after it in the field that pluginv1.Attachment declares. A
// plugin that does not know kiln skips that field. The same input gives the
// same bytes.
func Encode(req *pluginpb.CodeGeneratorRequest, c *pluginv1.Context) ([]byte, error) {
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(req)
	if err != nil || c == nil {
		return data, err
	}
	more, err := proto.MarshalOptions{Deterministic: true}.Marshal(&pluginv1.Attachment{KilnContext: c})
	if err != nil {
		return nil, err
	}
	return append(data, more...), nil
}
