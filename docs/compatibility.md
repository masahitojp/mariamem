# SQL, drivers and protocol compatibility

This page describes the current SQL and wire profile. See
[installation](../README.md#installation) for the published package. Features
available only on `main` are marked below.

## MySQL and MariaDB dialect differences

mariamem runs MariaDB and speaks a bounded MySQL client protocol. A driver
connecting successfully does not imply MySQL 8 SQL or migration parity. For
engine-level differences, start with the [official MariaDB compatibility guide](https://mariadb.com/docs/server/editions-and-compatibility/comparisons-with-other-databases/mariadb-vs-mysql-compatibility).
For example, [MariaDB's `JSON` type](https://mariadb.com/docs/server/reference/data-types/string-data-types/json)
is an alias for `LONGTEXT COLLATE utf8mb4_bin`, not MySQL's binary JSON type.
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

Startup `sql_mode` configuration is on `main`, not in the published v0.7.1.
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

### CSV files and LOAD DATA

`LOAD DATA INFILE` resolves its path in the embedded database's filesystem.
Host paths such as `/var/lib/mysql-files/data.csv` are outside that filesystem,
even when the file exists on the machine running the tests. A missing directory
can produce error 1290 mentioning `--secure-file-priv`.

On current-source native-wire builds with MariaDB 12.3.4, direct TCP clients
can use [MariaDB's standard `LOAD DATA LOCAL INFILE`](https://mariadb.com/docs/server/reference/sql-statements/data-manipulation/inserting-loading-data/load-data-into-tables-or-index/load-data-infile#load-data-local-infile).
mariamem starts with `local_infile` off. Use the server's standard `SET GLOBAL
local_infile` setting and the client's file permission controls. A Fork starts
with the default off; it does not inherit a runtime enable from the source DB.
This does not change non-`LOCAL` file access.

The maintained direct TCP check uses go-sql-driver/mysql with an explicitly
registered test file. This does not cover [connection routing](connection-routing.md)
or other guest series, and it does not establish a maximum supported CSV size.
If the connection path or driver cannot authorize the transfer, read the CSV
in the test client and use parameterized `INSERT` statements for fixture setup.
A refused or abandoned transfer leaves no rows and retires only that physical
connection, as described in [abandoned responses](mysql-protocol.md#abandoned-responses-retire-one-session).
A driver that reuses a connection after refusing the file itself must expect that
connection to be gone; MariaDB 12.3.4 behaves the same way.

MySQL Connector/Python chooses an implementation at connect time. Without
`use_pure`, its C extension is preferred and the pure Python implementation is
the fallback. The two differ in how a locally refused file ends the connection,
so record which one a test actually used before comparing results:

```python
conn = mysql.connector.connect(host=..., port=..., user='root', database='test')
print(type(conn).__name__)   # CMySQLConnection or MySQLConnection
```

Both implementations were compared against MariaDB 12.3.4 for the checks above.
They are not promises for every driver setting, and the implementation a given
application ends up with depends on its own installed wheel.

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
