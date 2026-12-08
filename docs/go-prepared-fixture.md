# Prepared Go tests

Use `github.com/masahitojp/mariamem/mariamemtest` to prepare a database once
and give each test its own pool. The helper owns capture and cleanup; your
callback runs the migrations and seed and reports whether they succeeded.

```go
package app_test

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
```

Save the example as `items_test.go`, install the published module as shown in
[installation](../README.md#installation), and run `go test ./...`.
The helper imports/configures its
driver; the tests do not need `sql.Open` or a blank driver import.

Both tests start from the declared schema/seed in either order, including after a
previous test commits or fails. Preparation runs once per fixture in this test
package process. Other packages/processes have their own baselines. A nil Prepare
explicitly selects an empty baseline. Nothing persists between `go test` runs.

The helper closes its preparation pool and waits for physical disconnect before
capture; retire any pools/connections opened by your callback or migration tool.
There is no implicit rollback, retry or original-database fallback. Child pools
use normal driver prepared execution (at most 2 open connections, 1 idle);
the preparation pool allows 1 open connection. These are limits on SQL
connections in a pool, not on the number of child databases.

## Parallel tests and Fork capacity

Call `t.Parallel()` **before** `fixture.DB(t)`. Repeated calls for the same
`testing.T` return the same pool; a subtest requesting its own pool needs
another child database.

`go test -parallel` controls test scheduling. `mariamemtest.Options.MaxForks`
controls child databases **per fixture** (omitted or `0`: **2**, not automatic),
including children starting up or still being cleaned up. Compare the
[Fork defaults by API](fork-capacity.md) if you also use Snapshots directly. Increasing `-parallel` does not add
slots. Separate fixtures and packages running under `go test -p` have separate
budgets.

For example, with `MaxForks: 1`, a parent that holds a child cannot wait for a
subtest to acquire its own: the parent cleanup runs too late to free the slot.
Let the subtest acquire the only child instead. Increasing `OperationTimeout`
only extends the wait. Its default is 120 seconds for setup and each acquisition;
it is cooperative and does not forcibly kill a stuck callback or guest.

`DB(t)` registers pool-before-child cleanup. `Fixture.Close()` stops admission,
actively ends all helper-owned handles and then closes the baseline; it does not
wait for future `t.Cleanup` callbacks. Calls are idempotent. For ownership outside
TestMain use `New(ctx, options)` and check `Close()` yourself. Underlying shutdown
uses its own lifetime; canceled test contexts do not skip cleanup. Hard kills,
noncooperative work and unregistered external pools are not automatically reaped.

The helper passes the same `MaxForks` to its private Snapshot. The outer lifecycle budget still owns SQL
pool cleanup; the Snapshot owns DB startup/disposal. Acquire outer before inner
and dispose the DB before releasing outer, so the inner limit does not add a
second healthy capacity wait. Explicit limits range from 1 to 2,147,483,647.

Helper setup/acquisition errors explain the stage, preserved original failure,
cleanup state and a next action (or an unknown underlying cause). `errors.Is` and
`errors.As` can inspect both original and cleanup errors, including MySQL errno
and SQLSTATE. Ordinary test assertions and SQL calls keep their normal output.
After a capture failure, successful helper-owner finalization is reported
separately from unverified capture-internal cleanup; inspect the original error
for backing-release details. A generic capture error does not imply a busy DB.
Cleanup errors are reported even when the test already failed. `Run` skips the
suite on failed setup, preserves a nonzero suite exit code and changes a zero
exit to1 when final cleanup fails. It does not retry failed work.

The bounded helper is adopted on main. Its [acceptance review](reviews/v06x-go-fixture-acceptance-review.md)
records the runtime and installed-consumer checks on both hosts and the exact
source tested. Controlled backend failures do not prove
every engine-internal fault, and the documented budgets are not a throughput,
peak-resource or cold-setup guarantee. The older
[implementation record](reviews/v06x-go-fixture-implementation.md) preserves the
checkpoints that preceded adoption; it is not a list of new user prerequisites.


## Same-process pools (since 0.6.2)

Set `InProcess: true` in `mariamemtest.Options` to use `net.Pipe` for the
helper-owned preparation and child pools. Default pools remain TCP. External
commands using the preparation DSN still use TCP. The ownership, MaxForks,
connection retirement and teardown rules above are unchanged. See the
[Go connection guide](go.md#same-process-connections) for low-level
connector configuration and error behavior.

## Startup server options

Pass `DatabaseOptions: mariamem.Options{ServerOptions: ...}` in
`mariamemtest.Options` to apply allowlisted per-instance MariaDB startup
settings (such as `innodb_snapshot_isolation: "OFF"`) consistently across
`Prepare` and every test Fork. See
[startup server options](go-reference.md#startup-server-options) and
[compatibility](compatibility.md#startup-server-options-innodb_snapshot_isolation).
