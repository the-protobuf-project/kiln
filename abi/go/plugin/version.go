// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"fmt"
	"strings"
)

// CheckKiln returns an error when kiln, the version that kiln sent in its
// Context, is older than minimum, or when minimum is no version. It is the
// check of Options.MinimumKiln, for a plugin that reads a Context itself. An empty
// minimum, and a kiln version that is empty, as kiln plugin test sends, that
// is no version, or that is 0.0.0 with a pre-release, as a build from a
// checkout sends ("0.0.0-dev"), pass.
func CheckKiln(kiln, minimum string) error {
	if minimum == "" {
		return nil
	}
	want, ok := parseVersion(minimum)
	if !ok {
		return fmt.Errorf("the plugin's minimum kiln is %q, which is no version such as 0.5.0", minimum)
	}
	have, ok := parseVersion(kiln)
	if !ok || checkout(have) || compareVersions(have, want) >= 0 {
		return nil
	}
	return fmt.Errorf(`this plugin needs kiln %s or newer, and kiln %s made the graph: install a newer kiln ("brew upgrade --cask the-protobuf-project/tap/kiln", or see https://github.com/the-protobuf-project/kiln/releases), or set %s to its path`,
		strings.TrimPrefix(minimum, "v"), strings.TrimPrefix(kiln, "v"), KilnEnv)
}

// checkout reports whether v is the version of a build from a checkout,
// 0.0.0 with a pre-release such as "dev", which passes every minimum.
func checkout(v version) bool {
	return v.core == [3]string{"0", "0", "0"} && len(v.pre) > 0
}

// version is a version split into its numbers and its pre-release
// identifiers, as semantic versioning has them. Build metadata is dropped.
type version struct {
	core [3]string
	pre  []string
}

// parseVersion reads a version such as "0.4.3", "v0.5.0-rc.1" or "0.5". A
// missing number is 0. It reports false for anything else.
func parseVersion(s string) (version, bool) {
	var v version
	s, _, _ = strings.Cut(strings.TrimPrefix(s, "v"), "+")
	s, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return v, false
	}
	v.core = [3]string{"0", "0", "0"}
	for i, p := range parts {
		if !number(p) {
			return v, false
		}
		v.core[i] = p
	}
	if hasPre {
		v.pre = strings.Split(pre, ".")
		for _, id := range v.pre {
			if id == "" || strings.Trim(id, "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ-") != "" {
				return v, false
			}
		}
	}
	return v, true
}

// number reports whether s is a number with no leading zero.
func number(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == "" && (s == "0" || s[0] != '0')
}

// compareVersions returns -1, 0 or 1 as a is older than, as old as, or newer
// than b. A pre-release is older than its release.
func compareVersions(a, b version) int {
	for i := range a.core {
		if c := compareNumbers(a.core[i], b.core[i]); c != 0 {
			return c
		}
	}
	switch {
	case a.pre == nil && b.pre == nil:
		return 0
	case a.pre == nil:
		return 1
	case b.pre == nil:
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		x, y := a.pre[i], b.pre[i]
		nx, ny := strings.Trim(x, "0123456789") == "", strings.Trim(y, "0123456789") == ""
		var c int
		switch {
		case nx && ny:
			c = compareNumbers(x, y)
		case nx:
			c = -1
		case ny:
			c = 1
		default:
			c = strings.Compare(x, y)
		}
		if c != 0 {
			return c
		}
	}
	return compareNumbers(fmt.Sprint(len(a.pre)), fmt.Sprint(len(b.pre)))
}

// compareNumbers compares two numbers written in decimal, of any length.
func compareNumbers(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}
