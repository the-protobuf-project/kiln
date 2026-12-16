package build

import "github.com/the-protobuf-project/kiln/compiler/ir"

// arena hands out the small slices that hang off the nodes. The index
// lists, oneofs and imports are counted beforehand, so each of them is one
// allocation that is cut into pieces. Option values are not counted; they
// are packed into chunks.
type arena struct {
	u32    []uint32
	oneofs []ir.Oneof
	fileID []ir.FileID
	raw    []byte
	opts   []ir.Option
	// scratch holds the wire form of the options message being read, and
	// tmp its options before they are sorted. Both are reused.
	scratch []byte
	tmp     []ir.Option
}

const (
	// rawChunk is how many bytes of option values one chunk holds.
	rawChunk = 16 << 10
	// optChunk is how many options one chunk holds.
	optChunk = 256
)

// takeU32 returns an empty slice with room for n indexes. Appending more
// than n would allocate, never overwrite a neighbour.
func (a *arena) takeU32(n int) []uint32 {
	if n > len(a.u32) {
		a.u32 = make([]uint32, n)
	}
	out := a.u32[:0:n]
	a.u32 = a.u32[n:]
	return out
}

// takeOneofs returns a slice of n oneofs.
func (a *arena) takeOneofs(n int) []ir.Oneof {
	if n > len(a.oneofs) {
		a.oneofs = make([]ir.Oneof, n)
	}
	out := a.oneofs[:n:n]
	a.oneofs = a.oneofs[n:]
	return out
}

// takeFiles returns an empty slice with room for n file IDs.
func (a *arena) takeFiles(n int) []ir.FileID {
	if n > len(a.fileID) {
		a.fileID = make([]ir.FileID, n)
	}
	out := a.fileID[:0:n]
	a.fileID = a.fileID[n:]
	return out
}

// keep returns a copy of p that lives as long as the module, or nil when p
// is empty.
func (a *arena) keep(p []byte) []byte {
	if len(p) == 0 {
		return nil
	}
	if len(p) > cap(a.raw)-len(a.raw) {
		a.raw = make([]byte, 0, max(rawChunk, len(p)))
	}
	start := len(a.raw)
	a.raw = append(a.raw, p...)
	return a.raw[start:len(a.raw):len(a.raw)]
}

// keepOptions returns a copy of list that lives as long as the module.
func (a *arena) keepOptions(list []ir.Option) []ir.Option {
	if len(list) == 0 {
		return nil
	}
	if len(list) > cap(a.opts)-len(a.opts) {
		a.opts = make([]ir.Option, 0, max(optChunk, len(list)))
	}
	start := len(a.opts)
	a.opts = append(a.opts, list...)
	return a.opts[start:len(a.opts):len(a.opts)]
}
