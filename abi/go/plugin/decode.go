// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// decodeOptions make encoding/json/v2 read JSON as encoding/json does: names
// match without regard to case, and a name twice or bad UTF-8 is not an
// error. kiln writes neither, so only a hand-made Context could tell.
var decodeOptions = json.JoinOptions(
	json.MatchCaseInsensitiveNames(true),
	jsontext.AllowDuplicateNames(true),
	jsontext.AllowInvalidUTF8(true),
)

// IR returns kiln's API graph of every file of the request. It decodes the
// whole graph; IRFile decodes one file.
func (g *Gen) IR() (*irv1.Document, error) {
	if g.ir == nil {
		c, err := g.Context()
		if err != nil {
			return nil, err
		}
		var doc irv1.Document
		if err := json.Unmarshal(c.GetIr(), &doc, decodeOptions); err != nil {
			return nil, fmt.Errorf("kiln sent an API graph that does not decode: %w", err)
		}
		g.ir = &doc
	}
	return g.ir, nil
}

// Facts returns kiln's facts about every file of the request. It decodes
// them all; FactsFile decodes those of one file.
func (g *Gen) Facts() (*factsv1.Document, error) {
	if g.facts == nil {
		c, err := g.Context()
		if err != nil {
			return nil, err
		}
		var doc factsv1.Document
		if err := json.Unmarshal(c.GetFacts(), &doc, decodeOptions); err != nil {
			return nil, fmt.Errorf("kiln sent facts that do not decode: %w", err)
		}
		g.facts = &doc
	}
	return g.facts, nil
}

// IRFile returns kiln's graph of the file at path, as IR has it, or nil when
// the request has no such file. When the Context says where each file is, as
// a Context from a newer kiln does, only that file is decoded, so a plugin
// that reads the files it generates does not pay for those it imports. What
// IR, IRFile, Facts and FactsFile return may share memory: do not change it.
func (g *Gen) IRFile(path string) (*irv1.File, error) {
	if f, ok := g.irFiles[path]; ok {
		return f, nil
	}
	c, indexed, err := g.indexed()
	if err != nil {
		return nil, err
	}
	var f *irv1.File
	switch {
	case !indexed:
		doc, err := g.IR()
		if err != nil {
			return nil, err
		}
		f = doc.File(path)
	case g.files[path] != nil:
		r := g.files[path].GetIr()
		f = &irv1.File{}
		if err := decodeRange(c.GetIr(), r, "", f); err != nil {
			return nil, fmt.Errorf("kiln sent an API graph that does not decode: %w", err)
		}
	}
	g.irFiles[path] = f
	return f, nil
}

// FactsFile returns kiln's facts about the nodes declared in the file at
// path, in the order of Facts, and no nodes when the request has no such
// file. Like IRFile, it decodes only those when the Context says where they
// are.
func (g *Gen) FactsFile(path string) (*factsv1.Document, error) {
	if d, ok := g.factFiles[path]; ok {
		return d, nil
	}
	c, indexed, err := g.indexed()
	if err != nil {
		return nil, err
	}
	d := &factsv1.Document{Version: factsv1.Version, Nodes: []factsv1.Node{}}
	if !indexed {
		all, err := g.Facts()
		if err != nil {
			return nil, err
		}
		for _, n := range all.Nodes {
			if n.File == path {
				d.Nodes = append(d.Nodes, n)
			}
		}
	}
	for _, r := range g.files[path].GetFacts() {
		var part []factsv1.Node
		if err := decodeRange(c.GetFacts(), r, "[]", &part); err != nil {
			return nil, fmt.Errorf("kiln sent facts that do not decode: %w", err)
		}
		d.Nodes = append(d.Nodes, part...)
	}
	g.factFiles[path] = d
	return d, nil
}

// indexed returns the Context, and whether it says where each file is.
func (g *Gen) indexed() (*pluginv1.Context, bool, error) {
	c, err := g.Context()
	if err != nil {
		return nil, false, err
	}
	if g.files == nil {
		g.files = map[string]*pluginv1.File{}
		for _, f := range c.GetFiles() {
			g.files[f.GetPath()] = f
		}
	}
	files := c.GetFiles()
	return c, len(files) > 0 && files[0].GetIr() != nil, nil
}

// decodeRange decodes the bytes of data that r names into v, between the
// two bytes of wrap when it is not "".
func decodeRange(data []byte, r *pluginv1.Range, wrap string, v any) error {
	end := r.GetOffset() + r.GetLength()
	if end < r.GetOffset() || end > uint64(len(data)) {
		return fmt.Errorf("the range %d+%d is outside its %d bytes", r.GetOffset(), r.GetLength(), len(data))
	}
	part := data[r.GetOffset():end]
	if wrap != "" {
		part = append(append([]byte{wrap[0]}, part...), wrap[1])
	}
	return json.Unmarshal(part, v, decodeOptions)
}
