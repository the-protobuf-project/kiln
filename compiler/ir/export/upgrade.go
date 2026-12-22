package export

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// upgrade returns u for JSON, or nil when a method has none.
func upgrade(u *ir.Upgrade) *irv1.Upgrade {
	if u == nil {
		return nil
	}
	out := &irv1.Upgrade{Protocol: u.Protocol, Description: u.Description, Frame: u.Frame, FrameSchema: u.FrameSchema}
	for _, h := range u.Headers {
		out.Headers = append(out.Headers, irv1.ResponseHeader{
			Name: h.Name, Description: h.Description, Required: h.Required, Deprecated: h.Deprecated, Schema: h.Schema,
		})
	}
	return out
}
