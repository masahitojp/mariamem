# SQL, drivers and protocol compatibility

This page describes the current SQL and wire profile. See
[installation](../README.md#installation) for the package version and supported platforms.

## MySQL and MariaDB dialect differences

mariamem runs MariaDB and speaks a bounded MySQL client protocol. A driver
connecting successfully does not imply MySQL 8 SQL or migration parity. For
engine-level differences, start with the [official MariaDB compatibility guide](https://mariadb.com/docs/server/editions-and-compatibility/comparisons-with-other-databases/mariadb-vs-mysql-compatibility).
For example, [MariaDB's `JSON` type](https://mariadb.com/docs/server/reference/data-types/string-data-types/json)
is an alias for `LONGTEXT COLLATE utf8mb4_bin`, not MySQL's binary JSON type,
and MariaDB 11.6.2+ enables `innodb_snapshot_isolation=ON` by default (causing
`ERROR 1020` on `REPEATABLE READ` concurrent updates; see
[Startup server options](#startup-server-options-innodb_snapshot_isolation) for
the per-instance opt-in switch).
If a test requires MySQL-specific behavior, run it against MySQL itself.

The Umami migration and a follow-up SQL probe showed the following:

- **Umami v2.20.2:** The unmodified MySQL migration `05_add_visit_id` failed
  with SQL error 1305 (`BIN_TO_UUID` not found) on both the tested mariamem
  build and native MariaDB 12.3.3. A test-only function used to diagnose an
  empty database is not a supported workaround and did not validate upgrades
  with existing rows.
- **128-bit binary bit operations:** A separate native MariaDB 12.3.3 probe
  for the migration's byte-string masking returned a different result from
  the expected bytewise calculation, with a DECIMAL truncation warning. The
  expectation was calculated in Python; native MySQL 8 was not tested.
  See [the Umami report and native probes](https://github.com/masahitojp/mariamem/tree/1dbe11b9d47630b6061500e47aaafd9df6ffbb66/benchmarks/spikes/umami-dogfood)
  and [the scope decision](https://github.com/masahitojp/mariamem/issues/107#issuecomment-6639211824).

These observations do not add a MySQL compatibility implementation or a release
requirement. For a new discrepancy, report the exact SQL, client dialect and
versions, and whether the same SQL fails on native MariaDB. [#108](https://github.com/masahitojp/mariamem/issues/108)
records the original inventory.

## SQL and prepared statements

Stored procedures and functions work through ordinary SQL, including text
`CALL` result chains and Snapshot/Fork retention. Packages and package bodies
are outside the supported and tested scope; events are unavailable in the
embedded build (error 1235). `DEFINER` and `SQL SECURITY` metadata are retained,
but accounts and privileges are not enforced. See the
[routine scope](decisions/routine-support-scope.md). `DELIMITER` is a client
directive, not server SQL. Python's [bounded dump reader](importing-dump.md) is
not a general SQL-script importer or a Go dump API.

Since [v0.7.1](../release/NOTES-v0.7.1.md), MariaDB handles prepared statements
on the wire. The old Go handler's rejection rules are no longer the reference
for prepared input; the comparison is with native MariaDB of the same version.
The endpoint's [input limits](mysql-protocol.md) still apply.

With `go-sql-driver/mysql`, `PrepareContext` uses server-side prepare even
with interpolation enabled. For an ordinary parameterized `QueryContext`, the
low-level Go `Database.DSN()` defaults to client-side interpolation. Set
`InterpolateParams=false` to exercise implicit server-side prepare; the
[Go fixture pools](go.md#low-level-database-lifetimes) already do this. The
[consumer checks](../scripts/check_prepared_consumers.py) also exercise Oracle
Connector/Python's `cursor(prepared=True)`.
A prepared cursor is not necessarily a server-side result cursor. The
[native-wire experiment](https://github.com/masahitojp/mariamem/issues/238#issuecomment-7076414722)
passed the tested `COM_STMT_FETCH` and bulk execute cases with MariaDB
Connector/Python 1.1.14. These are experimental results, not a cross-driver
or cross-platform release guarantee.

### Connector/Python exceptions

Oracle `mysql-connector-python` 26.7.0 has two accepted exceptions. The
[native-wire candidate checks](https://github.com/masahitojp/mariamem/actions/runs/45341245599)
on macOS arm64 and Ubuntu x86_64 matched the **recorded native MariaDB 12.3.3**
results. The [v0.7.1 release run](https://github.com/masahitojp/mariamem/actions/runs/45850395073/job/140018807057)
ran the same check on Ubuntu, not macOS. A match means the known failures are
still present; it is not a functional pass or a fresh native-server comparison.

- For a prepared `CALL` returning two result sets, the client fetched the
  first, but `nextset()` and a subsequent `SELECT` on that connection failed.
  This was observed in pure mode on macOS and Ubuntu, and in C/default mode on
  macOS. It is not a claim about every `CALL` or driver.
- In macOS C/default mode, untyped `SELECT %s` with the bytes `41 00 42`
  returned just `A` without an error. Pure mode preserved the projection. In a
  separate test, inserting the same bytes into a `VARBINARY` column and reading
  them back preserved all three. The projection is not evidence of data loss
  in storage.

Separately, in the native-matched macOS C-extension prepared syntax-error
case, the client reports `2006/HY000` although raw wire returns `1064/42000`
and subsequent SQL succeeds. This is the native-parity error-presentation
disposition, not a third exception under the CALL/NUL decision. It does not
make other `2006` errors safe or recoverable.

See the [CALL/NUL boundaries](decisions/prepared-consumer-exceptions.md)
and [syntax-error presentation](reviews/v06x-prepared-product-design.md#c-extension-syntax-error).
MariaDB Connector/Python 1.1.14 passed the recorded `CALL` and NUL controls.
That is not blanket driver compatibility or a repair to Oracle Connector/Python.
An unavailable explicit C mode is a skip, not a pass; the default and pure
modes have their own results. The checks do not silently substitute a mode.

### Startup `sql_mode` limits

Startup `sql_mode` configuration requires v0.8.0 or later.
It uses `Options.SQLMode` in Go, `sql_mode=` in Python, or `--sql-mode` in
standalone `mariamem-host`, and applies `@@GLOBAL.sql_mode`
before client connections are accepted and inherits that startup setting across
`Snapshot`/`Fork`/`Live`. Modes that alter SQL quoting, backslash escaping, or
dialect parsing (`ANSI_QUOTES`, `NO_BACKSLASH_ESCAPES`, `ORACLE`,
`EMPTY_STRING_IS_NULL`, and composite modes expanding to them such as `ANSI`,
`POSTGRESQL`, `MSSQL`, `DB2`, `MAXDB`) are rejected with `invalid_options`
because they conflict with client driver escaping (such as Go `DSN()`
`interpolateParams=true`) and unsupported dialect scopes. Manual
`SET GLOBAL sql_mode` statements issued during a session are not persisted in
snapshots.

### Startup server options (`innodb_snapshot_isolation`)

Startup `ServerOptions` / `server_options` configuration requires v0.8.1 or later
(not available in v0.8.0 or earlier releases).

MariaDB 11.6.2+ enables `innodb_snapshot_isolation=ON` by default. Under
`REPEATABLE READ`, updating or locking a row that another transaction committed
after the current transaction created its read view fails with
`ERROR 1020 (HY000): Record has changed since last read in table ...`. MySQL
has no such variable and allows the update against the latest committed row
(`OFF` equivalent).

To opt in to MySQL-like behavior per instance without changing mariamem's
MariaDB-faithful default, pass `innodb_snapshot_isolation` via allowlisted
startup server options:

- Go: `mariamem.Start(ctx, mariamem.Options{ServerOptions: map[string]string{"innodb_snapshot_isolation": "OFF"}})`
- Python: `mariamem.start(server_options={"innodb_snapshot_isolation": "OFF"})`
- Standalone CLI (`mariamem-host`): `--server-option innodb_snapshot_isolation=OFF`

Startup `ServerOptions` / `server_options` are applied before guest startup via
per-instance `etc/my.cnf` and inherited across `Snapshot` (consuming and
`KeepDatabase`), `Fork`, `Live`, and `Live.Reset`. Manual
`SET GLOBAL innodb_snapshot_isolation = OFF` statements issued during a session
are not persisted across `Snapshot` → `Fork` and raise `ERROR 1193` on native
MySQL servers.

### CSV files and LOAD DATA

`LOAD DATA INFILE` resolves its path in the embedded database's filesystem.
Host paths such as `/var/lib/mysql-files/data.csv` are outside that filesystem,
even when the file exists on the machine running the tests. A missing directory
can produce error 1290 mentioning `--secure-file-priv`.

[MariaDB's `LOAD DATA LOCAL INFILE`](https://mariadb.com/docs/server/reference/sql-statements/data-manipulation/inserting-loading-data/load-data-into-tables-or-index/load-data-infile#load-data-local-infile)
instead reads a file on the client. Direct TCP supports this starting in v0.8.0 with the
MariaDB 12.3.4 guest, **not in v0.7.1**. See [Seed from a client-side CSV](preparing-test-data.md#seed-from-a-client-side-csv)
for the per-DB opt-in, client permissions and the v0.7.1 alternative.

A client refusing a file does **not** always lose its connection. In the
[Connector/Python 9.5.0 comparison](https://github.com/masahitojp/mariamem/issues/308#issuecomment-7440875508),
a file outside the allowed directory inserted no rows on either mariamem or
the MariaDB 12.3.4 control. The next query depended on the implementation:

| Direct TCP client | After the refusal |
| --- | --- |
| `CMySQLConnection` (C extension) | Error 2068; the same physical connection could run the next query. |
| `MySQLConnection` (pure Python) | The next query on the same connection failed because the connection was lost. Other existing connections and a new connection remained usable. |

Check `type(conn).__name__` on the actual connection. Without `use_pure`, the
C extension is preferred when available; this was the [reported application path](https://github.com/masahitojp/mariamem/issues/308#issuecomment-7441005320),
not a guarantee for every installation. If the peer disappears during an
exchange, [session retirement](mysql-protocol.md#abandoned-responses-retire-one-session)
applies; the refusal check is not a rollback guarantee for an interrupted upload.

The [Go regression test](../tests/gointegration/local_infile_test.go) uses an
explicitly registered file over TCP. These checks do not cover [connection routing](connection-routing.md),
other guest series, every driver or disconnect timing, or a maximum CSV size.

<a id="wire-scope-for-current-source-builds"></a>

### Wire scope

The local test endpoint defaults to `root` with an empty password and accepts
placeholder credentials. It does not authenticate users or provide TLS. The
[integration tests](../tests/test_python_wire.py) check TLS request rejection
and exercise zlib compression, including timeout enforcement for a second
command buffered in a compressed frame. This is not support for every
compression mode. The [native-wire handshake probe](https://github.com/masahitojp/mariamem/issues/238#issuecomment-7075823633)
also observed `CLIENT_DEPRECATE_EOF` in the server greeting. An advertised flag
is not an acceptance result for every client path.

A command that MariaDB recognizes is not necessarily supported by mariamem's
local test endpoint. In particular, alternative authentication,
session reset (`COM_RESET_CONNECTION`), user changes, administrative wire
commands and binlog/replication streaming are not promised by this local test
profile. `SET GLOBAL local_infile` is verified SQL for the specific CSV flow
above, not a guarantee for other administrative operations.
[Packet and pipelining limits](mysql-protocol.md) still apply; native wire does
not remove the input-size limit or guarantee arbitrary packet continuation.
See [CSV files and LOAD DATA](#csv-files-and-load-data) for the import scope.

See [Go toolchains](go-compatibility.md) and the
[Python lifecycle reference](python-reference.md) for further limits.
