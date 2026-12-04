# Go toolchain compatibility

Current build and release validation uses **Go 1.26.11**.

For 0.6.2, build and release validation used **Go 1.26.10**. This picks up the
[GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809) (`crypto/x509.Certificate.Verify`) fix, which affects Go <1.26.10
and 1.27.0–1.27.2. The current forward-compat check uses **Go 1.27.3**. The
module minimum remains **Go 1.26.0**. The results below are historical records
at their stated toolchains and are not relabelled.

The recorded consumer results below belong to their stated historical sources.
Since 0.5.1, the public API no longer includes `LoadSnapshot`; see
[database lifetimes](go.md#low-level-database-lifetimes) for the current
preparation flow. Earlier compiler
checks do not qualify changed runtime/artifact bytes on main.

The module minimum remains **Go 1.26.0**. `go-sql-driver/mysql v1.10.1`
is a development/test client dependency; the production library does not import
it or require it to serve the MySQL wire protocol. Applications choose their
own compatible client driver. v0.4.6 made no dependency upgrade.

## Historical 0.4.6 consumer evidence

External-module consumers passed on **macOS arm64** using Go **1.26.8,
1.27.0, 1.27.1 and 1.27.2**, with `GOTOOLCHAIN=local` and actual compiler versions
recorded. Coverage included import/build, Start/SQL/Close, Snapshot/Fork,
multiple connections, commit/rollback and cleanup. These are accepted product
results.

**Ubuntu 24.04 x86_64 / Go 1.27.2** passed the same bounded external consumer
checks, including the new Go `LoadSnapshot` lifecycle. Actual compiler:
`go version go1.27.2 linux/amd64`, `GOTOOLCHAIN=local`, `CGO_ENABLED=1`.
This was real execution under Docker Desktop Rosetta x86_64 emulation on an
arm64 Mac, not cross-compilation or native x86_64 release qualification.
Cleanup returned goroutines 2 → 2 and left no runtime temporary entries.
Final v0.4.6 artifact qualification and public-tag smoke passed on native
macOS15 arm64 and Ubuntu24.04 x86_64 using Go1.26.8 in
[Release CI](https://github.com/masahitojp/mariamem/actions/runs/38040418075),
source `b56be17206b6beef18f55c8ea39b254638da8590`. This does not extend native
release qualification to Go1.27.2 on Ubuntu.

These checks use an exact-source private module-proxy fixture without a Go
`replace` directive. The completed public-tag/artifact release qualification
is separate evidence. Supported platforms and release evidence are separate from the
minimum language directive. No generated/runtime workaround is included.

The new `LoadSnapshot` API also passed focused macOS consumer/lifecycle checks
with Go 1.26.8 and 1.27.1. See the [v0.4.6 review](reviews/v046-human-review.md)
for exact scope, Ubuntu evidence and release gates.

## v0.4.7 qualification history

The upstream-converter migration retains the same minimum Go and driver pins.
Its external artifact acceptance now runs the existing consumer lifecycle and
public smoke program with both canonical Go1.26.8 and explicitly selected
Go1.27.2 (`GOTOOLCHAIN=local` for the latter). Both native release runners use
that same check. Earlier v0.4.6 compatibility evidence is historical, not proof
for a new generated artifact. See the [candidate review](reviews/v047-upstream-migration.md)
for its preparation results. The subsequent release is recorded in
[v0.4.7 release notes](../release/NOTES-v0.4.7.md).
