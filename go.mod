module github.com/the-protobuf-project/kiln

go 1.27.0

require (
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20261204210525-474a40234d2e.2
	cloud.google.com/go/longrunning v1.6.0
	github.com/bufbuild/protocompile v0.14.2-0.20261126171244-e0dc630fbef2
	github.com/googleapis/api-linter/v2 v2.4.1
	github.com/jhump/protoreflect/v2 v2.0.1
	github.com/spf13/cobra v1.10.2
	github.com/the-protobuf-project/kiln/abi/go v0.0.0
	google.golang.org/genproto v0.0.0-20261214173527-5f09e1c32006
	google.golang.org/genproto/googleapis/api v0.0.0-20261214173527-5f09e1c32006
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261214173527-5f09e1c32006
	google.golang.org/protobuf v1.37.0-rc.1
	gopkg.in/yaml.v3 v3.0.1
)

require (
	bitbucket.org/creachadair/stringset v0.0.12 // indirect
	buf.build/gen/go/bufbuild/protodescriptor/protocolbuffers/go v1.36.12-20250109164928-1da0de137947.1 // indirect
	github.com/bmatcuk/doublestar/v4 v4.10.4 // indirect
	github.com/gertd/go-pluralize v0.2.1 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/petermattis/goid v0.0.0-20260716134002-a9b348f0a2b9 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/stoewer/go-strcase v1.3.1 // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	github.com/tidwall/btree v1.8.1 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/exp v0.0.0-20260709172345-9ea1abe57597 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/grpc v1.86.0 // indirect
)

// abi/go is in this repository. kiln is built with the copy here, so the two
// always agree.
replace github.com/the-protobuf-project/kiln/abi/go => ./abi/go
