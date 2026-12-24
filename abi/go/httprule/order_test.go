// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package httprule

import (
	"strings"
	"testing"
)

// orderSet holds routes that the comparison once ordered in a circle:
// "/v1" before "/v1/books/**" before "/v1/*" before "/v1".
var orderSet = []string{"/v1", "/v1/books/**", "/v1/*", "/v1/**", "/v1/books/*", "/v1/books", "/v1/books:scan", "/v1/{name=books/*}/pages"}

// TestCompareIsAnOrder checks that Compare is antisymmetric and transitive,
// which sorting needs.
func TestCompareIsAnOrder(t *testing.T) {
	var rs []*Route
	for _, s := range orderSet {
		rs = append(rs, MustCompile(s))
	}
	for _, a := range rs {
		for _, b := range rs {
			if Compare(a, b) != -Compare(b, a) {
				t.Errorf("Compare(%s, %s) is not the opposite of the reverse", a.Template.Raw, b.Template.Raw)
			}
			for _, c := range rs {
				if Compare(a, b) < 0 && Compare(b, c) < 0 && Compare(a, c) >= 0 {
					t.Errorf("%s < %s < %s, but not %s < %s", a.Template.Raw, b.Template.Raw, c.Template.Raw, a.Template.Raw, c.Template.Raw)
				}
			}
		}
	}
}

// TestSortIgnoresInputOrder checks that a table sorts the same from every
// rotation of its routes, and that of two routes that overlap the more
// specific one comes first.
func TestSortIgnoresInputOrder(t *testing.T) {
	var want string
	for shift := range orderSet {
		var rs []*Route
		for i := range orderSet {
			r := MustCompile(orderSet[(i+shift)%len(orderSet)])
			r.HTTPMethod, r.Source = "GET", r.Template.Raw
			rs = append(rs, r)
		}
		SortBySpecificity(rs)
		var names []string
		for i, r := range rs {
			names = append(names, r.Template.Raw)
			for _, later := range rs[i+1:] {
				if Overlaps(r, later) && Compare(r, later) > 0 {
					t.Errorf("rotation %d: %s is after the less specific %s", shift, later.Template.Raw, r.Template.Raw)
				}
			}
		}
		got := strings.Join(names, " ")
		if want == "" {
			want = got
		}
		if got != want {
			t.Errorf("rotation %d sorts to %s, want %s", shift, got, want)
		}
	}
}

// TestDecodeSegmentRawBytes checks that bytes that are not UTF-8 are
// refused without an escape too.
func TestDecodeSegmentRawBytes(t *testing.T) {
	if _, err := DecodeSegment("a\xffb"); err == nil {
		t.Error("a raw 0xff byte was accepted")
	}
}
