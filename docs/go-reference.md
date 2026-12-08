# Go ownership and lifecycle reference

For your first test and preparation, start with the [Go guide](go.md).

## In-memory baseline lifetime

`Snapshot(ctx, SnapshotOptions{})` consumes a disconnected source DB and owns a
fixed baseline with private immutable blocks. Heap-backed capture seals the same
backing and checks its identity and structure, without rescanning every byte.
Content checks remain at internal import/transfer boundaries and when borrowed
file mappings are copied into owned memory.
`Fork` creates independent MariaDB execution
with private block changes. Closing the baseline prevents new Forks and waits
for admitted startups; started children remain usable until separately closed.

Snapshot content is process-local. `SnapshotOptions.Destination` and
`LoadSnapshot` are removed in this version. Re-run migrations/seed to prepare
state in each test process. No user-managed file or daemon is required.
Closing a handle releases its ownership; other children may still own blocks.
Go memory reclamation and OS RSS reduction have different timing.

### KeepDatabase

Set `SnapshotOptions{KeepDatabase: true}` to keep the source running with the
same idle connections, connection IDs, and session variables. The source and
Forks can be written independently. The default remains a consuming Snapshot.

KeepDatabase needs one free connection slot and an existing default database.
It rejects `Rollback: true`, open transactions, attached or detached prepared
XA transactions, and sessions holding `LOCK TABLES ... WRITE` on persistent
tables. The caller's context bounds the wait for in-flight SQL, handshakes, and
session cleanup. Once capture is accepted, new SQL waits and the capture and
its cleanup run to completion even if the context expires.

Temporary tables and MEMORY rows stay in the source. Forks have no temporary
tables and start with empty MEMORY tables.

If capture returns `ErrUnusable` with `HostError.Closed=true`, close the source
with `Database.Close` and use a new database. Do not reuse its connections.
This can happen during cleanup: the host could confirm neither that the global
read lock was released nor that the internal session was closed.

Adding `KeepDatabase` changes the field count of `SnapshotOptions`. Use keyed
struct literals in external Go code.

### Per-Snapshot Fork limits

Since 0.6.1, Go exposes `SnapshotOptions.MaxForks` and `Snapshot.MaxForks()`.
This function-body excerpt assumes a live disconnected `source`, a caller-owned
bounded `ctx`, the `mariamem` import and an enclosing function returning an error.
Commit/close preparation pools and call `source.WaitDisconnected(ctx)` first:

```go
prepared, err := source.Snapshot(ctx, mariamem.SnapshotOptions{MaxForks: 2})
if err != nil { return err }
defer prepared.Close()
child, err := prepared.Fork(ctx)
if err != nil { return err }
defer child.Close()
```

Omit `SnapshotOptions.MaxForks` or set it to `0` for automatic sizing. Read
`prepared.MaxForks()` to see the resolved limit. Invalid values are rejected
before consuming the source. See [Fork defaults and the sizing formula](fork-capacity.md)
for a container example and the separate default used by the prepared-test helper.

A slot counts reservation/startup, a live child and unconfirmed cleanup. Full
capacity waits before starting another MariaDB. Go's context covers waiting and
startup; an expired capacity wait returns `HostError` with code `pool_timeout`,
stage `fork_wait` and an underlying context error. Closing a child permits a
later Fork. Capacity errors include `max_forks`, observed `occupied_slots` and
"close owned children or increase max_forks". Counts include reserved/startup,
live and unconfirmed-cleanup owners; they can change after sampling. Go's
underlying context error remains available through `errors.Is`.
Closing the baseline wakes capacity waiters while existing children
remain usable. When a consuming Snapshot returns an error while its child is
still shutting down, the slot remains occupied until disposal succeeds. A cleanup
failure or unresolved cleanup debt stops admission; later disposal alone does
not automatically resume it. Prepare a new baseline or use an explicit Live
Reset that confirms all cleanup debt. There is no unlimited Snapshot/Fork setting.

A capture failure has a stricter limit: if cleanup of its newly owned Snapshot
also fails, the shared host records permanent `captureDebt`. `Owned.Close` caches
that error and cannot retry the descriptors; the affected parent slot remains
occupied and admission stays stopped, even after runtime disposal is confirmed.
Cleanup retry and Live Reset cannot clear this capture debt. Do not reuse that
pool; safely close its remaining owners and prepare a fresh independent lineage.
This is distinct from retryable child-runtime cleanup debt described above.

Do not synchronously request another child while the same goroutine holds every
slot. Release one first, or use a context deadline/cancellation; a deferred Close
runs only after the waiting Fork returns. Use keyed option literals when upgrading:
the expanded `SnapshotOptions` / `HTTPConfig` structs require updates to positional
literals.

Finite admission shipped in 0.6.1. See the
[adoption decision](decisions/issue53-fork-limit-adoption.md) for its accepted
limits and [published release evidence](history/README.md#published-release-evidence)
for version-specific records. Historical candidate receipts retain their own SHAs.


## Lifecycle, cancellation and errors

Start's context governs startup, not the lifetime of the returned DB.
Zero startup/shutdown/query timeouts default to 120/30/30 seconds; negative
values are rejected. Close is idempotent and returns its stored cleanup result.
Endpoint information remains available after Close; it does not imply the DB
is usable.

Snapshot forwards its context without adding a default timeout. The shutdown
deadline does not make freeze/content validation context-interruptible; cleanup can
outlast it. A successful consuming Snapshot closes its source; precondition
rejection leaves it running. Failure after acceptance can consume it as well
(`HostError.Closed`). Use `errors.Is` with `ErrBusy`,
`ErrTransactionActive`, `ErrClosed`, and `errors.As` with `*HostError`.

SQL/driver exceptions and unsupported commands are listed in
[compatibility](compatibility.md).

Multiple SQL clients have separate sessions, transactions and temporary tables.
Current capacity is 16, not a permanent API or throughput guarantee. Excess TCP
connections receive recoverable MySQL error 1040; Go Pipe admission returns
`ErrCapacity`. Slots are reused after disconnect cleanup. Close the pool before `WaitDisconnected`.
`WaitDisconnected` observes host session cleanup; it does not close pools,
prevent new connections or complete database disposal. Stop application work
first, and use a context deadline when the caller needs a bounded wait.
The DSN enables driver-side parameter interpolation for ordinary queries.
Go explicit Prepare uses real prepared execution since 0.6.0;
interpolation is not required as a substitute for it.

Ordinary SQL errors leave the DB usable. A fatal guest
worker trap invalidates the DB promptly and retains its cause, without waiting
for the query timeout. Host query timeout, client cancellation or disconnect
during active SQL also invalidates the DB. Close it and start/fork
another rather than retrying against it. `db.Err()` matches `ErrUnusable` and
retains the cause; a host deadline also matches `context.DeadlineExceeded`.
`db.Closed()` becomes true. Forced reclamation of hung execution is not guaranteed.

`HostError.Code` identifies startup/lifecycle errors and `Stage` adds diagnostic
context; causes remain unwrap-able. Startup failures return no usable DB.
`Logs()` retains bounded diagnostics. Stage names are not a stable list of
internal mechanisms.

## Startup `sql_mode`

`Options.SQLMode` is available starting in v0.8.0. The v0.7.1 Go module has no such field.

`Options.SQLMode` (`*string`) configures `@@GLOBAL.sql_mode` before the database
accepts client connections:

- `nil` (default): keeps MariaDB's default (`STRICT_TRANS_TABLES,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION`).
- `mariamem.SQLMode("")`: clears all flags (useful for permissive MySQL 5.6 suites; `"NO_ENGINE_SUBSTITUTION"` matches MySQL 5.6's default).
- MySQL 5.7 default (7 flags): `"ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION"`.
- MySQL 8.0 default (6 flags): `"ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION"`.

`Snapshot` (both consuming and `KeepDatabase`), `Fork`, `Live`, and
multi-generation re-snapshots inherit the `Options.SQLMode` chosen at `Start`.
Manual `SET GLOBAL sql_mode = ...` executed from a SQL session is in-memory
engine state and is not persisted across `Snapshot`/`Fork`.

Malformed flag strings, unknown MariaDB flags, and quote/escape/dialect-changing
modes (`ANSI_QUOTES`, `NO_BACKSLASH_ESCAPES`, `ORACLE`, `EMPTY_STRING_IS_NULL`,
and composite modes expanding to them such as `ANSI`, `POSTGRESQL`, `MSSQL`,
`DB2`, `MAXDB`) are rejected with `HostError{Code: "invalid_options", Stage: "sql_mode"}`.
`Closed` is `false` when no cleanup remains pending and `true` if shutdown
cleanup is still pending.

## Startup server options

`Options.ServerOptions` is available on `main` after v0.8.0 (not in v0.8.0 or
earlier Go modules).

`Options.ServerOptions` (`map[string]string`) accepts allowlisted per-instance
MariaDB startup options written to `etc/my.cnf` before guest startup (currently
`innodb_snapshot_isolation`: `"ON"` or `"OFF"`). Keys are case-insensitive and
normalize `-` to `_`; unknown keys, duplicate normalized keys, control
characters, and invalid values are rejected before guest startup with
`HostError{Code: "invalid_options", Stage: "startup_options", Closed: false}`.
Omitted or empty `ServerOptions` preserves MariaDB's defaults.

The map is defensively cloned at `Start` and inherited unchanged across
`Snapshot` (consuming and `KeepDatabase`), `Fork`, `Live`, `Live.Reset`, and
multi-generation re-snapshots. Both the root `mariamem` package and
`mariadb12` expose this field. Adding `ServerOptions` changes the field count
and comparability of `Options`; use keyed struct literals in external Go code.
See [compatibility](compatibility.md#startup-server-options-innodb_snapshot_isolation)
for `innodb_snapshot_isolation` details.

## Process-local initialization image


The implementation builds an immutable initialization image on first use and keeps
one shared backing file until the host process exits. Closing a DB still releases
its own workers, connections and writable memory. The shared image contains
engine initialization bytes, not your schema or data. Its size is fixed per
compiled engine (about 8.5 MiB of static pages in the measured Mac prototype),
not per DB; this is not a fixed RSS guarantee. Go shares it within the Go process;
Python shares it within each managed Go host, not across independent starts or
pytest workers. Initialization failure stops new image admissions for that host;
restart the host/process after correcting the underlying error. See the
[ownership decision](decisions/process-static-image-cache.md).
