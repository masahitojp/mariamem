# Go usage

This guide targets `v0.8.0`. See [installation](../README.md#go) for Go requirements.
Start with the [README test](../README.md#go), then prepare schema and seed
once with `mariamemtest` as shown below.

## Prepare once, Fork independent databases

Put migrations and seed SQL in `Prepare`, then request `fixture.DB(t)` in each
test. A nil `Prepare` uses an empty baseline. The complete example includes two
ordinary tests and bounded parallel subtests. Save it as `items_test.go` in a
new package:

```go
package example_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/masahitojp/mariamem/mariamemtest"
)

var fixture *mariamemtest.Fixture

func TestMain(m *testing.M) {
	os.Exit(mariamemtest.Run(m, mariamemtest.Options{
		Prepare: func(ctx context.Context, db *sql.DB, dsn string) error {
			// Migration commands can use ctx and dsn. Return their original
			// error, retain stderr and never log a DSN containing credentials.
			if _, err := db.ExecContext(ctx,
				"CREATE TABLE items (id INT PRIMARY KEY, label VARCHAR(32)) ENGINE=InnoDB"); err != nil {
				return err
			}
			_, err := db.ExecContext(ctx, "INSERT INTO items VALUES (1, 'seed')")
			return err
		},
		MaxForks: 2,
	}, func(f *mariamemtest.Fixture) { fixture = f }))
}

func TestCommit(t *testing.T) {
	db := fixture.DB(t)
	if _, err := db.ExecContext(t.Context(), "DELETE FROM items"); err != nil {
		t.Fatal(err)
	}
}

func TestSeed(t *testing.T) {
	db := fixture.DB(t)
	var label string
	if err := db.QueryRowContext(t.Context(),
		"SELECT label FROM items WHERE id=1").Scan(&label); err != nil {
		t.Fatal(err)
	}
	if label != "seed" {
		t.Fatalf("starting label: %q", label)
	}
}

func TestParallelSeeds(t *testing.T) {
	for _, name := range []string{"first", "second", "third", "fourth"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db := fixture.DB(t)
			if _, err := db.ExecContext(t.Context(), "INSERT INTO items VALUES (2, 'own')"); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM items").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 2 {
				t.Fatalf("count = %d, want seed plus this child's insert", count)
			}
		})
	}
}
```

Run `go test ./...`. `TestCommit` and `TestSeed` see the same seed in either order; committed
mutations and ordinary assertion failures do not become the next test's data.
`Run` invokes preparation once in this package process, runs the suite and closes
the fixture before returning its exit code to `os.Exit`. Preparation failures
skip the suite; final cleanup failure changes an otherwise successful exit to1.
Repeated `DB(t)` in one test returns that test's pool. Another test/subtest gets
another child. Do not close the supplied pool manually; the helper registers
cleanup in pool-before-child order.

Your callback may use the supplied `db` or pass `dsn` to a migration command.
Return the original error, finish transactions and retire any additional pools
or processes before returning. The helper closes its preparation pool and waits
for physical disconnect before capture. It cannot find unregistered application
work or force noncooperative callbacks to stop.

### Sequential and parallel cases

Ordinary tests run sequentially. `TestParallelSeeds` in the complete example
uses testing subtests and calls `t.Parallel()` before `DB(t)`.

`MaxForks: 2` bounds admitted child lifecycles per fixture. Run with
`go test -parallel 4 ./...` to allow four scheduled parallel tests while that
fixture still admits at most two children at a time. The parent does not acquire
a DB while waiting for subtests. Other packages/processes and additional
fixtures have independent budgets and baselines; this is not a global resource
cap or a throughput promise. No goroutine join or manual child cleanup is needed
for these testing subtests.

For helper timeouts, admission failures, cleanup debt and explicit fixture
ownership with `New`, see [prepared Go fixtures](go-prepared-fixture.md).

## Low-level database lifetimes

### Start fresh

Use `mariamem.Start(ctx, mariamem.Options{})` when you need a Fresh database
outside the test helper. Open a driver pool using its DSN, then close statements
and pools before the database. For a manual prepared lifecycle, commit and close
preparation connections, call `WaitDisconnected`, capture with `Snapshot`, and
close each Fork before releasing the baseline. Successful capture consumes the
source. These APIs remain available; ordinary tests above delegate ownership
to `mariamemtest`. Snapshots are process-local and cannot be loaded from saved
files. Rerun migrations and seed data to recreate the baseline.

To keep the source and its idle connections, commit preparation work and opt in
from a function that returns an error:

```go
baseline, err := db.Snapshot(ctx, mariamem.SnapshotOptions{KeepDatabase: true})
if err != nil {
    return err
}
defer baseline.Close()
```

Continue using the same database and connections. Forks start from the captured
baseline, independently of later writes on the source. See the
[KeepDatabase reference](go-reference.md#keepdatabase) for capture requirements
and error handling.

When application code accepts `*sql.DB`, pass `fixture.DB(t)` through that
construction seam, including to GORM's MySQL configuration. Keep distinct pools
for distinct children; never switch an existing pool to another endpoint. An
application-created pool remains application-owned and must close before its
child; the helper cannot automatically enroll it. Its supplied pools use real
prepared execution (`InterpolateParams=false`). Python's opt-in
[routing](connection-routing.md) is a separate integration.

<a id="same-process-connections-unreleased"></a>

## Same-process connections

Since 0.6.2, Go callers can select same-process MySQL wire connections.

TCP remains the default. For Go-owned pools, opt in to `net.Pipe` with
`mariamemtest.Options{InProcess: true}`. This selects Pipe for the helper's
preparation and per-test pools. The `Prepare` callback's DSN still targets TCP,
so an external migration command can use it normally. No Node/Python connection
routing, global driver registration or listener-free startup is implied.

For a low-level `Database` returned by Start or Fork, assign its method to the
normal MySQL connector. The following is a function-body excerpt: `db` is that
live `*mariamem.Database`, and the enclosing function returns an error. Import
`database/sql` and `mysql "github.com/go-sql-driver/mysql"`; close the
pool before the owning database. For a complete test file, use the helper
example [above](#prepare-once-fork-independent-databases) and add `InProcess: true` to its keyed Options literal:

```go
config, err := mysql.ParseDSN(db.DSN())
if err != nil {
    return err
}
config.DialFunc = db.DialContext
connector, err := mysql.NewConnector(config)
if err != nil {
    return err
}
pool := sql.OpenDB(connector)
defer pool.Close() // Before closing/capturing the owning database.
```

The connector stays bound to that specific Database. It accepts only `tcp` or
`tcp4` and the exact endpoint from that Database's DSN; it never redirects an
unrelated endpoint. Database name and normal driver settings still apply.
`DSN()` keeps its existing interpolation setting; select
`config.InterpolateParams = false` for real prepared parameter execution.

The same handshake, wire handlers, session slots and guest serve both transports.
A full local Pipe admission returns a `HostError` matching `ErrCapacity` before
starting a worker; TCP keeps its existing MySQL1040 response. Closed/consumed
owners match `ErrClosed`, and failed instances match `ErrUnusable`. A cancelled
Dial context is rejected; after Dial returns, the driver controls handshake/query
cancellation and I/O deadlines. Query interruption retains instance invalidation
and cooperative cleanup semantics.

Close every connection/pool and call `WaitDisconnected` before Snapshot capture.
A raw pipe awaiting handshake is busy and prevents capture. Forked databases
require their own connector/DialContext. Closing one child does not close its
siblings. Live's stable public endpoint continues to use TCP; do not reuse a
consumed Database's dialer for another owner. This opt-in reduces TCP overhead,
not SQL/wire work, and adds no compatibility or performance guarantee.

## Development and compatibility

Install the published module and optional release audit files with:

```sh
go get github.com/masahitojp/mariamem@v0.8.0
gh release download v0.8.0 --repo masahitojp/mariamem \
  --pattern 'SHA256SUMS' --pattern 'mariamem-0.8.0-corresponding-source.tar.gz'
```

Runtime details belong in [architecture](architecture.md).
See [local verification](development.md#local-verification) for scoped
development checks and [release notes](../release/NOTES-v0.8.0.md).
The full generated guest is not
Go race-detector clean; focused checks do not establish general race cleanliness.

Since 0.6.0, the package supports stable Live endpoints across sequential browser E2E
cases. Use independent Forks for concurrent cases; Live does not promise a
parallel shared mutable endpoint. See the [Live guide](live.md) for connection
draining and reset ownership.

## Owned E2E entry

The [owned E2E examples](examples/e2e_owned/README.md) demonstrate
application-specific preparation/start/quiescence/stop hooks over Live. This
entry was approved for bounded main adoption with the supplied hook obligations;
it is available since 0.6.0. Existing direct Live APIs remain the mechanism
underneath the entry. See the [integration receipt](reviews/e2e-integration-ci-41095184074/assessment.json)
for exact tested source/profiles. Arbitrary unregistered work and non-cooperative
shutdown remain outside the guarantee; detailed resource characterization is deferred.

<a id="per-snapshot-fork-limits"></a>
<a id="in-memory-baseline-lifetime"></a>
<a id="lifecycle-cancellation-and-errors"></a>
<a id="wire-scope"></a>
<a id="wire-scope-for-current-source-builds"></a>

## Reference

- [Snapshot ownership, Fork limits, cancellation and errors](go-reference.md)
- [SQL, driver exceptions and wire limits](compatibility.md)

### Process-local initialization image (v0.7.0)

The initial memory image is reused within the process. See the
[initialization-image ownership reference](go-reference.md#process-local-initialization-image)
for lifetime, sharing and failure behavior.


## Asynchronous cleanup

For why stopping the database and releasing its Fork slot are separate, see the
[cleanup ownership decision](decisions/database-cleanup-ownership.md).

`CloseAsync(ctx)` stops use of a database and waits for guest execution, readers
and host sessions to stop. Memory and other cleanup then continue in the
background. Keep every non-nil handle, including on error, and wait before ending
the enclosing workload:

```go
func stopAndReclaim(ctx context.Context, db *mariamem.Database) error {
    handle, stopErr := db.CloseAsync(ctx)
    if handle == nil {
        return stopErr
    }
    return errors.Join(stopErr, handle.Wait(context.Background()))
}
```

`Wait` returns the initial cleanup result; canceling a wait does not cancel
cleanup. `Disposed()` reports confirmed reclamation. A cleanup error can retain
resources and the Fork slot, even after guest execution stops. Ordinary `Close()`
waits for the same operation and preserves its synchronous guarantee. Repeated
calls share one shutdown. New operations are rejected once shutdown begins.

Cleanup overlaps a later Fork only when capacity is available. With MaxForks
fully occupied, the next Fork waits for reclamation. Prior measurements observed
small workload-dependent gains; this API promises no speedup. Snapshot.Close
does not implicitly drain its children. Python's process-host lifecycle is a
separate interface; this API is currently Go-only.

## Startup `sql_mode`

This option requires v0.8.0 or later.

Set `Options.SQLMode` with `mariamem.SQLMode(...)` when a suite needs stricter
MySQL 8.0 rules or more permissive MySQL 5.6 rules than MariaDB's default:

```go
db, err := mariamem.Start(ctx, mariamem.Options{
    SQLMode: mariamem.SQLMode(
        "ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION",
    ),
})
```

Pass `mariamem.SQLMode("")` to clear all flags (or `nil` to keep MariaDB's
default). `mariamemtest.Options.DatabaseOptions.SQLMode` uses the same setting.
See [startup `sql_mode` reference](go-reference.md#startup-sql_mode) for
inheritance and rejected modes.

## Startup server options

This option is available on `main` after v0.8.0 (not in v0.8.0 or earlier).

Set `Options.ServerOptions` when a suite needs allowlisted per-instance MariaDB
startup settings, such as disabling `innodb_snapshot_isolation` for MySQL-style
`REPEATABLE READ` concurrent updates:

```go
db, err := mariamem.Start(ctx, mariamem.Options{
    ServerOptions: map[string]string{
        "innodb_snapshot_isolation": "OFF",
    },
})
```

`mariamemtest.Options.DatabaseOptions.ServerOptions` uses the same setting. See
[startup server options reference](go-reference.md#startup-server-options) and
[compatibility](compatibility.md#startup-server-options-innodb_snapshot_isolation).

## Fixed MariaDB series source

The root Go package follows the latest supported MariaDB LTS and currently
uses MariaDB 12.3.4. Starting with v0.8.0, the root ZIP is guest-free; its selected guest
comes from a versioned dependency. The root import and `mariamemtest` path
are unchanged.

The `github.com/masahitojp/mariamem/mariadb12` module and its `mariamemtest`
subpackage are the fixed-series paths for MariaDB 12. The first fixed tag,
`mariadb12/v0.8.0`, is paired with the root `v0.8.0` release, but published
only after the root passes its public checks. Once that fixed tag exists, use
`go get github.com/masahitojp/mariamem/mariadb12/mariamemtest@v0.8.0`.
See [#290](https://github.com/masahitojp/mariamem/issues/290) for publication status.

For repository changes, edit the root API and test helper sources and run
`python scripts/generate_go_series.py --series 12` with the project's Go
toolchain. CI compares the generated Go sources with the checked-in files.
The repository's Go workspace resolves local modules for development.
External consumer checks use standalone modules and a fresh module cache.
