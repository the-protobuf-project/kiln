package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repo makes a git repository that holds testdata/library below protos/ in
// one commit of the branch main, and goes there. It returns a function that
// runs git, and the path of the proto.
func repo(t *testing.T) (git func(args ...string), path string) {
	t.Helper()
	path = filepath.Join("protos", "acme", "library", "v1", "library.proto")
	data, err := os.ReadFile("testdata/library/acme/library/v1/library.proto")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	git = func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	git("init", "-q", "-b", "main")
	git("add", ".")
	git("commit", "-q", "-m", "one")
	return git, path
}

// change replaces text in the file at path.
func change(t *testing.T, path, old, now string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), old) {
		t.Fatalf("%s lacks %q: %v", path, old, err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), old, now, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAgainst(t *testing.T) {
	git, path := repo(t)
	if code, _, errs := kiln("--against=main", "protos"); code != 0 || errs != "" {
		t.Fatalf("nothing changed: exit %d, stderr:\n%s", code, errs)
	}
	// What main gains after the branch left it is not missing from the branch.
	git("tag", "v1")
	git("switch", "-q", "-c", "work")
	git("switch", "-q", "main")
	change(t, path, "  string title = 2", "  // Who wrote it.\n  string author = 3 [(google.api.field_behavior) = OPTIONAL];\n  // What is on the cover.\n  string title = 2")
	git("commit", "-q", "-am", "two")
	git("switch", "-q", "work")
	if code, _, errs := kiln("--against=main", "protos"); code != 0 {
		t.Errorf("main went on: exit %d, stderr:\n%s", code, errs)
	}
	change(t, path, "string title = 2", "string heading = 2")
	for _, rev := range []string{"main", "v1", "HEAD"} {
		code, _, errs := kiln("--against="+rev, "--emit=ir=out.ir", "protos")
		if code != 1 || !strings.Contains(errs, "error[kiln::breaking::renamed]: field title was renamed to heading") || !strings.Contains(errs, rev+":acme/library/v1/library.proto") {
			t.Errorf("%s: exit %d, stderr:\n%s", rev, code, errs)
		}
	}
	if _, err := os.Stat("out.ir"); err == nil {
		t.Error("an output was written although a change breaks clients")
	}
	if code, _, errs := kiln("--against=nope", "protos"); code != 2 || !strings.Contains(errs, "nope is neither a git revision nor a directory") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestAgainstOther(t *testing.T) {
	git, path := repo(t)
	// Protos that are not in the old version.
	if err := os.MkdirAll("more", 0o755); err != nil {
		t.Fatal(err)
	}
	git("mv", "protos/acme", "more/acme")
	if code, _, errs := kiln("--against=main", "more"); code != 0 || !strings.Contains(errs, "note[kiln::against::empty]") {
		t.Errorf("new protos: exit %d, stderr:\n%s", code, errs)
	}
	git("reset", "-q", "--hard")
	// An old version that does not compile.
	change(t, path, "message Book {", "message Book")
	git("commit", "-q", "-am", "broken")
	git("tag", "broken")
	change(t, path, "message Book", "message Book {")
	if code, _, errs := kiln("--against=broken", "protos"); code != 1 || !strings.Contains(errs, "error[kiln::against::broken]: broken does not compile") {
		t.Errorf("a broken version: exit %d, stderr:\n%s", code, errs)
	}
	if left, _ := filepath.Glob(filepath.Join(os.TempDir(), "kiln-against-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
