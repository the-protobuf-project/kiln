package main

import (
	"os"
	"testing"
)

// TestMain keeps the tests out of the user's cache: they run with the store
// of lint results off, and the ones that test it set their own directory.
func TestMain(m *testing.M) {
	os.Setenv(lintCacheEnv, "off")
	os.Exit(m.Run())
}
