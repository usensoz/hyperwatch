# Contributing

Use Go **1.20.14**, as specified in `.go-version`. Keep changes compatible with this toolchain and preserve Windows Server 2012 R2 API availability. For local formatting checks on Windows, run the shell commands below from Git Bash.

```sh
test -z "$(gofmt -l cmd internal tests)"
go vet ./...
go test ./...
go test -race ./...  # Linux amd64 with a C compiler
go build ./cmd/hyperwatch
```

Optional Linux VMware Guest SDK support uses cgo and the system dynamic loader. Install a C compiler and the normal development headers for your distribution. The VMware shared library is loaded at runtime when installed.

```sh
CGO_ENABLED=1 go test -tags vmware_guestlib ./...
CGO_ENABLED=1 go build -tags vmware_guestlib ./cmd/hyperwatch
```

Use anonymized fixtures with exact asset units. Test failures and unsupported metrics as well as successful reads. Changes to memory collection should identify the source, permissions, expected availability and the behavior when a metric is absent. HyperWatch diagnostics must remain read-only.

The release workflow requires passing Linux and Windows CI for the source commit. Maintainers can run the Release workflow against the default branch with a version like `v1.0.0`. A pushed matching version tag also triggers the workflow. Release archives are built with `scripts/build-release.sh`.
