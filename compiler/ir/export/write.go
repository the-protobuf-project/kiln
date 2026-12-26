package export

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/source"
)

func (w writer) node(n *ir.Node) irv1.Node {
	out := irv1.Node{Name: n.Name, Comment: n.Comment, Span: spanOf(n.Span), NameSpan: spanOf(n.NameSpan)}
	if n.File != w.in {
		out.File = w.m.Files[n.File].Name
	}
	for _, o := range n.Options {
		value := o.Raw
		if value == nil {
			value = []byte{} // written as "", not as null
		}
		out.Options = append(out.Options, irv1.Option{Name: o.Name, Number: o.Number, Value: value, Span: spanOf(o.Span)})
	}
	out.SourceName = n.SourceName
	for _, x := range n.SourceExtensions {
		out.SourceExtensions = append(out.SourceExtensions, irv1.SourceExtension{Name: x.Name, Value: x.Value, Span: spanOf(x.Span)})
	}
	return out
}

// spanOf returns s without its file, which the node or its file says, or nil
// when the place is not known.
func spanOf(s source.Span) *irv1.Span {
	if !s.IsValid() {
		return nil
	}
	at := func(p source.Pos) irv1.Position { return irv1.Position{Line: p.Line, Column: p.Col, Offset: p.Offset} }
	return &irv1.Span{Start: at(s.Start), End: at(s.End)}
}

func (w writer) message(i uint32) irv1.Message {
	m := &w.m.Messages[i]
	out := irv1.Message{
		Node: w.node(&m.Node), Local: m.Local, JSONFormat: m.JSONFormat,
		Fields:     run(m.Fields, func(i uint32) irv1.Field { return w.field(&w.m.Fields[i], m.Oneofs) }),
		Messages:   each(m.Nested, w.message),
		Enums:      each(m.Enums, w.enum),
		Extensions: each(m.Extensions, w.extension),
		Extendable: ranges(m.Extendable), Reserved: ranges(m.Reserved.Numbers), ReservedNames: m.Reserved.Names,
		Synthetic: m.Synthetic, SourceKind: m.SourceKind, Implements: m.Implements,
	}
	if !m.Resource.IsZero() {
		out.Resource = w.resource(m.Resource.Index)
	}
	for _, o := range m.Oneofs {
		n := w.node(&o.Node)
		out.Oneofs = append(out.Oneofs, irv1.Oneof{
			Name: o.Name, Synthetic: o.Synthetic, Discriminator: discriminator(o.Discriminator),
			Comment: n.Comment, Options: n.Options, Span: n.Span, NameSpan: n.NameSpan,
		})
	}
	return out
}

func ranges(list []ir.Numbers) []irv1.Numbers {
	var out []irv1.Numbers
	for _, r := range list {
		out = append(out, irv1.Numbers(r))
	}
	return out
}

// field returns f, which is in a message with the given oneofs.
func (w writer) field(f *ir.Field, oneofs []ir.Oneof) irv1.Field {
	out := irv1.Field{
		Node: w.node(&f.Node), Number: f.Number, JSONName: f.JSONName,
		Type: f.Type.Scalar.String(), TypeName: w.name(f.Type.Ref), Cardinality: f.Card.String(),
		Behavior: f.Behavior.Names(),
		Required: f.Required, Expanded: f.Expanded, Delimited: f.Delimited, Unverified: f.Unverified,
		Location: f.Location, Format: f.Format, Nullable: f.Nullable, ScalarName: f.ScalarName,
	}
	for i := range f.Arguments {
		out.Arguments = append(out.Arguments, w.field(&f.Arguments[i], nil))
	}
	if f.Card == ir.Map {
		out.MapKey = f.MapKey.String()
	}
	if f.Oneof > 0 && int(f.Oneof) <= len(oneofs) {
		out.Oneof = oneofs[f.Oneof-1].Name
	}
	if f.HasDefault {
		out.Default = &f.Default
	}
	if !f.Reference.IsZero() {
		out.Reference = &irv1.Reference{Type: f.Reference.Type, ChildType: f.Reference.ChildType}
	}
	return out
}

func (w writer) extension(i uint32) irv1.Field {
	x := &w.m.Extensions[i]
	out := w.field(&x.Field, nil)
	out.Extends = w.name(ir.Ref{Kind: ir.KindMessage, Index: x.Parent})
	return out
}

func (w writer) enum(i uint32) irv1.Enum {
	e := &w.m.Enums[i]
	return irv1.Enum{
		Node: w.node(&e.Node), Local: e.Local, Closed: e.Closed, JSONFormat: e.JSONFormat,
		Values: run(e.Values, func(i uint32) irv1.EnumValue {
			v := &w.m.EnumValues[i]
			out := irv1.EnumValue{Node: w.node(&v.Node), Number: v.Number}
			if v.HasJSONName {
				out.JSONName = &v.JSONName
			}
			return out
		}),
		Reserved: ranges(e.Reserved.Numbers), ReservedNames: e.Reserved.Names,
	}
}

func (w writer) service(i uint32) irv1.Service {
	s := &w.m.Services[i]
	return irv1.Service{Node: w.node(&s.Node), DefaultHost: s.DefaultHost, OAuthScopes: s.OAuthScopes, Methods: run(s.Methods, w.method)}
}

func (w writer) method(i uint32) irv1.Method {
	m := &w.m.Methods[i]
	out := irv1.Method{
		Node: w.node(&m.Node), Input: w.name(m.Input), Output: w.name(m.Output),
		ClientStreaming: m.ClientStreaming, ServerStreaming: m.ServerStreaming, Signatures: signatures(m.Signatures),
		SourcePath: m.SourcePath, Tags: m.Tags, Summary: m.Summary, Description: m.Description, Security: security(m.Security),
	}
	out.Upgrade = upgrade(m.Upgrade)
	for _, h := range m.HTTP {
		out.HTTP = append(out.HTTP, httpRule(h))
	}
	if m.LongRunning != nil {
		lr := m.LongRunning
		out.LongRunning = &irv1.LongRunning{ResponseType: lr.ResponseType, MetadataType: lr.MetadataType}
		if !lr.Response.IsZero() {
			out.LongRunning.ResponseTypeName = w.name(lr.Response)
		}
		if !lr.Metadata.IsZero() {
			out.LongRunning.MetadataTypeName = w.name(lr.Metadata)
		}
	}
	return out
}

// signatures returns the signatures of a method for JSON. An empty signature,
// method_signature = "", is a signature with no fields: [] in JSON, never
// null, which a reader that expects a list of strings cannot decode.
func signatures(in [][]string) [][]string {
	if in == nil {
		return nil
	}
	out := make([][]string, len(in))
	for i, s := range in {
		out[i] = s
		if s == nil {
			out[i] = []string{}
		}
	}
	return out
}

func (w writer) resource(i uint32) *irv1.Resource {
	r := &w.m.Resources[i]
	return &irv1.Resource{
		Node: w.node(&r.Node), Patterns: r.Patterns, Singular: r.Singular, Plural: r.Plural,
		NameField: r.NameField, History: r.History, Style: r.Style,
	}
}
