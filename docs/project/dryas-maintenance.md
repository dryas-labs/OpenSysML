# DRYAS engine integration

The integration branch tracks a selected release of [Open-MBEE/OpenSysML](https://github.com/Open-MBEE/OpenSysML).
Its base is `v0.14.1` at `0eb166888fc763311dd7e020a74500961deaf605`.
The Go module path and bundled library notices are preserved.

## Experimental stdio queries

Run `sysml-grpc -transport stdio` and parse a model first. Each method accepts a
`GetSymbolRequest` with the model hash and the qualified symbol ID, and returns a
`QueryResponse`. These methods are private to the stdio transport. They have no
generated SDK or public network RPC contract.

| Method | Result |
| --- | --- |
| `DryasDescribeInherited` | Effective features with their declaring owner, inheritance source and types |
| `DryasFindBySpecialization` | Project elements specializing the selected element, including transitive specializations |
| `DryasDescribeProvenance` | Implicit relationships and semantic metadata at the declaration |

The projection rejects ambiguous targets and duplicate result IDs. Consumers must
handle refusals and must not treat provisional semantic results as complete.

## Build and regression

Use the Go toolchain from `go.mod`. Run from the repository root.

```sh
go mod download
go build ./...
go vet ./...
python scripts/dryas-ci.py
python scripts/dryas-ci.py --build
go test ./...
```

The focused regression script checks for missing packages and skipped tests.
Its build mode compiles and launches `sysml`, `sysml-lsp` and `sysml-grpc` under
`bin/dryas-ci/`. The development version embeds the current Git revision.

For the external import qualification cases, run `bash scripts/download-pilot-corpora.sh`
and then `go test -count=1 ./tests/corpus -run '^TestPilotImportedNameClashQualification$'`.
The fixture qualifies ambiguous references in memory, leaving the pinned models intact.
See [upstream decisions](../../UPSTREAM.md) for the semantic differences.
