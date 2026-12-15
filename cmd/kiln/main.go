// Command kiln is the compiler's command line.
//
//	kiln ir dump [paths...]    print the IR of the protos under the paths
//	kiln version               print the version
//
// It exits with 0 on success, 1 when the build reported an error, and 2
// when it was called wrongly.
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
