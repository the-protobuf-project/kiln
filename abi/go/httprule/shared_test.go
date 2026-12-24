// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package httprule

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/golden"
)

// sharedFile holds what this package answers for the inputs of shared_inputs_test.go.
// The tests of the Rust crate and the C library read it too, so the three agree;
// go test -run TestShared -update rewrites it.
const sharedFile = "../../testdata/httprule.json"

// TestShared checks the answers of this package against sharedFile.
func TestShared(t *testing.T) {
	got, err := json.MarshalIndent(shared(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	if *golden.Update {
		if err := os.WriteFile(sharedFile, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(sharedFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s is stale: run go test ./httprule -run TestShared -update", sharedFile)
	}
}

type sharedCapture struct {
	Field string `json:"field"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

type sharedParse struct {
	Template string          `json:"template"`
	ErrorPos *int            `json:"error_pos,omitempty"`
	String   string          `json:"string,omitempty"`
	Verb     string          `json:"verb,omitempty"`
	Fields   []string        `json:"fields,omitempty"`
	Segments []string        `json:"segments,omitempty"`
	Captures []sharedCapture `json:"captures,omitempty"`
}

type sharedMatch struct {
	Template string            `json:"template"`
	Path     string            `json:"path"`
	Verb     string            `json:"verb,omitempty"`
	Raw      map[string]string `json:"raw"`
	Decoded  map[string]string `json:"decoded"`
	BadField *string           `json:"bad_field,omitempty"`
}

type sharedPair struct {
	A        string `json:"a"`
	B        string `json:"b"`
	Overlaps bool   `json:"overlaps"`
	Compare  int    `json:"compare"`
	Example  string `json:"example,omitempty"`
	// Conflicts and Shadowed are how many pairs Conflicts and Shadowed give
	// for the two routes, a then b.
	Conflicts int `json:"conflicts"`
	Shadowed  int `json:"shadowed"`
}

type sharedTable struct {
	Routes    []string    `json:"routes"`
	Sorted    []string    `json:"sorted"`
	Conflicts [][3]string `json:"conflicts"`
	Shadowed  [][3]string `json:"shadowed"`
}

type sharedDoc struct {
	About  string        `json:"about"`
	Parse  []sharedParse `json:"parse"`
	Decode [][2]*string  `json:"decode"`
	Match  []sharedMatch `json:"match"`
	Pairs  []sharedPair  `json:"pairs"`
	Tables []sharedTable `json:"tables"`
}

// segs splits a path as a router does: without the leading slash, on every
// slash.
func segs(path string) []string { return strings.Split(strings.TrimPrefix(path, "/"), "/") }

func shared() sharedDoc {
	d := sharedDoc{About: "Answers of abi/go/httprule. The tests of abi/rust (httprule) and abi/c (kiln_route_*) read this file too. " +
		"segments: the compiled route, with * and ** for the wildcards. A capture's end of -1 runs to the end of the path. " +
		"decode: [in, out], out null when it does not decode. match: a path split on its slashes; raw and decoded are null when it does not match, " +
		"and decoded is null with bad_field when a capture does not decode. pairs and tables: every route has the method GET; " +
		"a route's source in a table is its template; conflicts are [first, second, example] and shadowed [winner, loser, example]."}
	for _, s := range parseInputs {
		p := sharedParse{Template: s}
		tmpl, err := Parse(s)
		if err != nil {
			var se *SyntaxError
			errors.As(err, &se)
			p.ErrorPos = &se.Pos
			d.Parse = append(d.Parse, p)
			continue
		}
		r, _ := Compile(tmpl)
		p.String, p.Verb, p.Fields = tmpl.String(), tmpl.Verb, tmpl.Fields()
		for _, m := range r.Segments {
			if m.Kind == KindLiteral {
				p.Segments = append(p.Segments, m.Literal)
			} else {
				p.Segments = append(p.Segments, m.Kind.String())
			}
		}
		for _, c := range r.Captures {
			p.Captures = append(p.Captures, sharedCapture{c.Name(), c.Start, c.End})
		}
		d.Parse = append(d.Parse, p)
	}
	for _, in := range decodeInputs {
		pair := [2]*string{&in, nil}
		if out, err := DecodeSegment(in); err == nil {
			pair[1] = &out
		}
		d.Decode = append(d.Decode, pair)
	}
	for _, c := range matchInputs {
		r := MustCompile(c[0])
		m := sharedMatch{Template: c[0], Path: c[1], Verb: c[2]}
		m.Raw, _ = r.MatchPath(segs(c[1]), c[2])
		decoded, err := r.Match(segs(c[1]), c[2])
		var de *DecodeError
		if errors.As(err, &de) {
			m.BadField = &de.Field
		}
		m.Decoded = decoded
		d.Match = append(d.Match, m)
	}
	for _, c := range pairInputs {
		a, b := MustCompile(c[0]), MustCompile(c[1])
		a.HTTPMethod, b.HTTPMethod = "GET", "GET"
		p := sharedPair{A: c[0], B: c[1], Overlaps: Overlaps(a, b), Compare: Compare(a, b),
			Conflicts: len(Conflicts([]*Route{a, b})), Shadowed: len(Shadowed([]*Route{a, b}))}
		if p.Overlaps {
			p.Example = example(a, b)
		}
		d.Pairs = append(d.Pairs, p)
	}
	for _, table := range tableInputs {
		var rs []*Route
		for _, s := range table {
			r := MustCompile(s)
			r.HTTPMethod, r.Source = "GET", s
			rs = append(rs, r)
		}
		tb := sharedTable{Routes: table, Conflicts: [][3]string{}, Shadowed: [][3]string{}}
		for _, c := range Conflicts(rs) {
			tb.Conflicts = append(tb.Conflicts, [3]string{c.A.Source, c.B.Source, c.Example})
		}
		for _, s := range Shadowed(rs) {
			tb.Shadowed = append(tb.Shadowed, [3]string{s.Winner.Source, s.Loser.Source, s.Example})
		}
		SortBySpecificity(rs)
		for _, r := range rs {
			tb.Sorted = append(tb.Sorted, r.Source)
		}
		d.Tables = append(d.Tables, tb)
	}
	return d
}
