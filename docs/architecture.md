# Current mariamem architecture

This page describes the current source tree. See [Project status](project-status.md)
for the difference between the published release and `main`, and
[History](history/README.md) for the original v0.4 migration and other past
runtime designs.

## Execution and distribution

The engine is MariaDB 12.3.4. The build creates a pinned WASIX Wasm guest,
translates it with patched wasm2go, and compiles the result as Go source. Wasm
is a build intermediate. Normal execution does not require Wasmer, a native
bundle provisioner, a runtime download, or a separate MariaDB service.

```text
Go caller or Python's managed Go host
  → public Database / host service
  → Go native-wire backend (listener, admission, relay, lifetime)
  ↔ private control/data frames
  → MariaDB native protocol and SQL in a generated-Go guest instance
```

The root Go module on `main` contains the public API and uses a versioned guest
module dependency. It does not carry guest source in its root ZIP. Python
wheels bundle the Go host executable and use one managed host per independent
root lineage. Each DB still has its own engine, SQL sessions, virtual filesystem,
and mutable changes. Branches of a prepared baseline do not share mutable DB
state.

## Native wire and client connections

The guest owns the MariaDB protocol and SQL behavior, including prepared
statement routing and result production. The host owns the TCP listener,
session admission, relays, failure observation, and cleanup orchestration.
The private transport is not a public client protocol: an external client uses
the bounded MySQL protocol, and Go may opt in to an in-process connection that
uses the same host and guest path. Live keeps a stable TCP endpoint. See the
[wire and driver limits](compatibility.md) for command and option support.

The [binding](../internal/generatedgo/binding/binding.go) connects the
[Go host](../internal/host/native.go), [native-wire backend](../internal/nativewire/backend.go),
and [guest runner](../internal/generatedgo/runtime_wire.go). The old Go wire
serializer and private prepared-result adapter are not the current route.

## Baseline acquisition and Fork

Fresh startup initializes the DB filesystem, creates the managed system tables,
and applies validated startup `sql_mode` before admitting application sessions.
Restore validates managed structures instead of repairing an incompatible
baseline. See [SQL configuration limits](compatibility.md#startup-sql_mode-limits).

Ordinary [Snapshot capture](../internal/nativewire/capture.go) has a guest-owned
acceptance fence. A rejected precondition preserves the source; after acceptance,
failure can consume it. Capture joins the engine and workers before freezing the
owned database contents; it does not snapshot running stacks, locks, sessions,
or guest linear memory. The [non-consuming path](../internal/nativewire/keep.go)
is a distinct opt-in capture: it fences writes and preserves the source DB and
its idle sessions when its documented preconditions and cleanup conditions hold.
See the [Snapshot contract](decisions/snapshot-product-contract.md) and
[Go](go-reference.md#keepdatabase) / [Python](python-reference.md#keep-database)
references for details.

A Fork uses a process-local immutable baseline with a private writable view and
starts a new MariaDB instance. Saving initial state for a Fork is not copying
an already-running engine, and a baseline is not a portable save/load format.
The runtime also reuses a process-local static initial-memory image independently
of any user's Snapshot. That image contains program initialization data, not
application rows: instances receive private mappings for writable state. See
[startup and Fork stages](internals/startup-lifecycle.md) and the
[memory image decision](decisions/process-static-image-cache.md).

## Lifetime and resource ownership

Each Snapshot admits a finite number of children; closed baselines do not admit
new ones. Pending disposal does not return a reserved Fork slot, and releasing
a baseline does not forcibly close its already-started children. Independent
roots and workers are not subject to a shared global cap. See the
[Fork limit contract](decisions/issue53-fork-limit-adoption.md).

Synchronous Close waits for its shared cleanup result. In Go, `CloseAsync`
waits for the safe stopped boundary, then returns a handle while final cleanup
continues. `Wait` cancellation changes the caller's wait, not resource ownership;
`Disposed()` reports whether disposal was confirmed. Guest execution and worker
join precede releasing live guest resources. The
[WASI cleanup path](../internal/generatedgo/memory_lifetime.go) then closes WASI
resources before releasing guest memory. Shutdown does not promise forced
reclamation of a hung worker or immediate RSS reduction.

## Build inputs and validation

[Release verification](releasing.md#build-and-sourceprovenance-verification)
binds the engine inputs, generated-source inventory, guest identity, provenance,
licenses, and exact release candidate. Use the [distribution license manifest](../release/distribution-licenses.json)
and [development checks](development.md#local-verification) for their separate
boundaries. Historical tests, scoped race coverage, and old timing results are
not evidence for every workload, platform, or later commit. In particular, the
full generated engine is not generally Go race-detector clean.
