// This module only keeps e2e out of the kiln module; Bazel builds it.
module github.com/the-protobuf-project/kiln/abi/e2e

go 1.26.0

require github.com/the-protobuf-project/kiln/abi/go v0.0.0

require google.golang.org/protobuf v1.36.12 // indirect

replace github.com/the-protobuf-project/kiln/abi/go => ../go
