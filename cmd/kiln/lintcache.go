package main

import (
	"os"
	"path/filepath"

	"github.com/the-protobuf-project/kiln/compiler/lint/store"
)

// lintCacheEnv is the environment variable that says where the lint results
// of a run are kept, so that a run on the same files, with the same kiln,
// levels and kiln.yaml, reports them again and does not run the rules again.
// "off" turns the store off, and then the rules run every time; it does not
// skip lint. When it is empty, the store is kiln/lint in the user's cache
// directory, such as ~/.cache or ~/Library/Caches.
const lintCacheEnv = "KILN_LINT_CACHE"

// lintStore returns the store of lint results that lintCacheEnv names, or nil
// when it is off or the cache directory is not known.
func lintStore() *store.Store {
	switch dir := os.Getenv(lintCacheEnv); dir {
	case "off":
		return nil
	case "":
		base, err := os.UserCacheDir()
		if err != nil {
			return nil
		}
		return store.Open(filepath.Join(base, "kiln", "lint"))
	default:
		return store.Open(dir)
	}
}
