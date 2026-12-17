package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/the-protobuf-project/kiln/plugin/protoc"
)

// buildCPlugin builds the C or C++ plugin in dir into tmp, with CMake or
// with Bazel as pluginBuild found.
func buildCPlugin(dir, tmp, how string) (gen protoc.Generator, err error) {
	cmakeLists, _ := os.ReadFile(filepath.Join(dir, "CMakeLists.txt"))
	buildFile, _ := os.ReadFile(filepath.Join(dir, "BUILD.bazel"))
	var name, built string
	switch how {
	case buildCMake:
		name = string(cmakeBinary.FindSubmatch(cmakeLists)[1])
		build := filepath.Join(tmp, "build")
		if err := runIn(dir, "cmake", "-S", ".", "-B", build, "-DCMAKE_BUILD_TYPE=Release"); err != nil {
			return gen, err
		}
		if err := runIn(dir, "cmake", "--build", build, "--target", name, "--config", "Release"); err != nil {
			return gen, err
		}
		for _, p := range []string{filepath.Join(build, name), filepath.Join(build, "Release", name)} {
			for _, ext := range []string{"", ".exe"} {
				if fileExists(p + ext) {
					built = p + ext
				}
			}
		}
	case buildBazel:
		name = string(bazelBinary.FindSubmatch(buildFile)[1])
		if err := runIn(dir, "bazel", "build", "//:"+name); err != nil {
			return gen, err
		}
		out, err := exec.Command("bazel", "cquery", "--output=files", "//:"+name).Output()
		if err != nil {
			return gen, fmt.Errorf("bazel cquery //:%s in %s failed: %v", name, dir, err)
		}
		built = filepath.Join(dir, strings.TrimSpace(strings.Split(string(out), "\n")[0]))
	default:
		return gen, fmt.Errorf("%s: no CMake or Bazel plugin in %s", how, dir)
	}
	if built == "" {
		return gen, fmt.Errorf("the build in %s made no %s", dir, name)
	}
	bin := filepath.Join(tmp, filepath.Base(built))
	data, err := os.ReadFile(built)
	if err == nil {
		err = os.WriteFile(bin, data, 0o755)
	}
	return protoc.Generator{Name: strings.TrimPrefix(name, "protoc-gen-"), Path: bin, Dir: dir}, err
}

// runIn runs a build command in dir, and returns its output in the error when
// it fails.
func runIn(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if said, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s in %s failed (%v):\n%s", name, strings.Join(args, " "), dir, err, said)
	}
	return nil
}
