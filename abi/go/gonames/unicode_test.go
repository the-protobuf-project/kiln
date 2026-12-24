// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package gonames

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// The tables of letters and digits that Sanitized uses, written for the C
// library and the Rust crate, so that the three agree on every rune.
const (
	cTables    = "../../c/src/gonames_unicode.c"
	rustTables = "../../rust/src/gonames/unicode.rs"
)

// runs returns the ranges of runes for which is holds.
func runs(is func(rune) bool) [][2]rune {
	var out [][2]rune
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !is(r) {
			continue
		}
		if n := len(out); n > 0 && out[n-1][1] == r-1 {
			out[n-1][1] = r
		} else {
			out = append(out, [2]rune{r, r})
		}
	}
	return out
}

func table(b *strings.Builder, open, line, close string, rs [][2]rune) {
	b.WriteString(open)
	for _, r := range rs {
		fmt.Fprintf(b, line, r[0], r[1])
	}
	b.WriteString(close)
}

// tables returns the C file and the Rust file.
func tables() (string, string) {
	letters, digits := runs(unicode.IsLetter), runs(unicode.IsDigit)
	by := "by abi/go/gonames (go test ./gonames -run TestUnicodeTables -update) from"
	of := "unicode.IsLetter and unicode.IsDigit of Go, Unicode " + unicode.Version + ". Do not edit."
	var c strings.Builder
	fmt.Fprintf(&c, "/* Generated %s\n * %s */\n", by, of)
	c.WriteString("#include \"gonames.h\"\n\n")
	table(&c, "static const uint32_t letters[][2] = {\n", "    {0x%x, 0x%x},\n", "};\n\n", letters)
	table(&c, "static const uint32_t digits[][2] = {\n", "    {0x%x, 0x%x},\n", "};\n\n", digits)
	c.WriteString(`static bool in(const uint32_t (*t)[2], size_t n, uint32_t r) {
  size_t lo = 0, hi = n;
  while (lo < hi) {
    size_t mid = lo + (hi - lo) / 2;
    if (r < t[mid][0]) {
      hi = mid;
    } else if (r > t[mid][1]) {
      lo = mid + 1;
    } else {
      return true;
    }
  }
  return false;
}

bool gn_is_letter(uint32_t r) { return in(letters, sizeof letters / sizeof letters[0], r); }

bool gn_is_digit(uint32_t r) { return in(digits, sizeof digits / sizeof digits[0], r); }
`)
	var rs strings.Builder
	fmt.Fprintf(&rs, "// @generated %s\n// %s\n", by, of)
	rs.WriteString("\n//! The letters and digits of Go, for sanitized.\n\n")
	table(&rs, "#[rustfmt::skip]\nconst LETTERS: &[(u32, u32)] = &[\n", "    (0x%x, 0x%x),\n", "];\n\n", letters)
	table(&rs, "#[rustfmt::skip]\nconst DIGITS: &[(u32, u32)] = &[\n", "    (0x%x, 0x%x),\n", "];\n\n", digits)
	rs.WriteString(`fn within(table: &[(u32, u32)], c: char) -> bool {
    let c = u32::from(c);
    table
        .binary_search_by(|&(lo, hi)| {
            if hi < c {
                std::cmp::Ordering::Less
            } else if lo > c {
                std::cmp::Ordering::Greater
            } else {
                std::cmp::Ordering::Equal
            }
        })
        .is_ok()
}

/// unicode.IsLetter of Go.
pub(super) fn is_letter(c: char) -> bool {
    within(LETTERS, c)
}

/// unicode.IsDigit of Go.
pub(super) fn is_digit(c: char) -> bool {
    within(DIGITS, c)
}
`)
	return c.String(), rs.String()
}

// TestUnicodeTables keeps the tables of C and Rust those of Go. Under
// Bazel, which gives this test only abi/testdata, it skips.
func TestUnicodeTables(t *testing.T) {
	c, rs := tables()
	for path, want := range map[string]string{cTables: c, rustTables: rs} {
		if *update {
			if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			t.Skipf("%s is not here", path)
		}
		if err != nil || string(got) != want {
			t.Errorf("%s is not current (%v): run go test ./gonames -run TestUnicodeTables -update", path, err)
		}
	}
}

// TestSharedSanitized checks Sanitized on the go_sanitized cases of
// abi/testdata/naming.json, which the Rust and C tests read too.
func TestSharedSanitized(t *testing.T) {
	data, err := os.ReadFile("../../testdata/naming.json")
	if err != nil {
		t.Fatal(err)
	}
	var shared struct {
		GoSanitized [][2]string `json:"go_sanitized"`
	}
	if err := json.Unmarshal(data, &shared); err != nil || len(shared.GoSanitized) == 0 {
		t.Fatalf("naming.json: %v, %d cases", err, len(shared.GoSanitized))
	}
	for _, c := range shared.GoSanitized {
		if got := Sanitized(c[0]); got != c[1] {
			t.Errorf("Sanitized(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestCleanPrefix: the name of the generated files is path.Join of the
// import path and the file's base, so it is clean; the import path is not.
func TestCleanPrefix(t *testing.T) {
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"x/a.proto"},
		Parameter:      proto.String("Mx/a.proto=example.com/a/../b//c/.;cp"),
		ProtoFile:      []*descriptorpb.FileDescriptorProto{{Name: proto.String("x/a.proto"), Syntax: proto.String("proto3")}},
	}
	n, err := New(req)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := n.File("x/a.proto")
	if f.ImportPath != "example.com/a/../b//c/." || f.FilenamePrefix != "example.com/b/c/a" {
		t.Errorf("File = %q, %q", f.ImportPath, f.FilenamePrefix)
	}
}
