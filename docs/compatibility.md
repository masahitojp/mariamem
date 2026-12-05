# SQL, drivers and protocol compatibility

This page describes the current SQL and wire profile. See
[installation](../README.md#installation) for the published package and
[Project status](project-status.md) for differences between it and `main`.

## MySQL and MariaDB dialect differences

mariamem runs MariaDB and speaks a bounded MySQL client protocol. A driver
connecting successfully does not imply MySQL 8 SQL or migration parity. For
engine-level differences, start with the [official MariaDB compatibility guide](https://mariadb.com/docs/server/editions-and-compatibility/comparisons-with-other-databases/mariadb-vs-mysql-compatibility).
For example, [MariaDB's `JSON` type](https://mariadb.com/docs/server/reference/data-types/string-data-types/json)
is an alias for `LONGTEXT COLLATE utf8mb4_bin`, not MySQL's binary JSON type.
If a test requires MySQL-specific behavior, run it against MySQL itself.

The following are bounded mariamem observations, not another engine comparison:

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
- **Node ORMs:** In the [bounded TypeORM and MikroORM trial](https://github.com/masahitojp/mariamem/issues/99),
  the MySQL dialects showed JSON and schema-diff discrepancies that did not
  occur with the tested MariaDB profiles. The documented JSON type difference
  does not establish the cause of those ORM results: no native-server control
  was run, and the results do not establish mariamem wire defects. The TypeORM
  default-timezone `DATETIME` shift occurred with
  both dialects; treat it as configuration. Use the
  [MariaDB configuration examples](node-orm.md) for tests targeting mariamem.

These observations do not add a MySQL compatibility implementation or a release
requirement. For a new discrepancy, report the exact SQL, client dialect and
versions, and whether the same SQL fails on native MariaDB. [#108](https://github.com/masahitojp/mariamem/issues/108)
records the original inventory.

## SQL and prepared statements

Stored procedures
and functions are supported through ordinary SQL, including
CALL result chains and Snapshot/Fork retention. Packages/package bodies are
outside product support and compatibility testing; events remain unavailable
in the embedded build (1235). DEFINER clauses and SQL SECURITY metadata are
accepted and retained, but `--skip-grant-tables` means account existence and
privileges are not enforced. See the [approved scope](decisions/routine-support-scope.md).
Since 0.6.0, the endpoint supports real server-side execution for Go explicit/implicit
Prepare and Python prepared cursors.
`DELIMITER` is a client directive, not server SQL. Python provides
an explicit [bounded dump reader](importing-dump.md); this is not a general
SQL-script importer or a Go dump API.

Oracle mysql-connector-python 26.7.0 has two named, accepted consumer exceptions:

- For the tested prepared CALL emitting two result sets via nextset, advancing
  after the first set can fail and leave that connection unusable. This affects
  pure mode on both supported guest platforms and macOS C/default in the fixed
  native-matched observations; it is not a claim about every CALL or driver.
- macOS C/default can shorten an untyped prepared character projection of
  A-NUL-B to A without a useful error. Typed binary columns preserve all bytes;
  pure mode preserves that projection. This is not evidence of file corruption.

Separately, in the native-matched macOS C-extension prepared syntax-error
case, the client reports `2006/HY000` although raw wire returns `1064/42000`
and subsequent SQL succeeds. This is the native-parity error-presentation
disposition, not a third exception under the CALL/NUL decision. It does not
make other `2006` errors safe or recoverable.

See the [CALL/NUL boundaries](decisions/prepared-consumer-exceptions.md)
and [syntax-error presentation](reviews/v06x-prepared-product-design.md#c-extension-syntax-error).
MariaDB Connector/Python 1.1.14 passed the two CALL/NUL cases in the recorded
macOS arm64 and Ubuntu x86_64 checks; this is not blanket driver compatibility or a repair to Oracle
Connector/Python. Ubuntu's additional explicit C-extension mode may be unavailable
and is an allowed SKIP, not C-mode compatibility PASS; required default/pure modes
have their own executed evidence. No driver mode is silently substituted.
Server-side cursors / COM_STMT_FETCH remain unsupported.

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

mariamem's MySQL protocol does not transfer client files for
`LOAD DATA LOCAL INFILE`. When switching an existing test to mariamem, replace
any `LOAD DATA INFILE` or `LOAD DATA LOCAL INFILE` step that reads a host CSV.
Read the CSV in the test client with a CSV parser and insert the rows using
parameterized `INSERT` statements. If the load statement is shared with
production code, replace the data-loading step in the test fixture.

<a id="wire-scope-for-current-source-builds"></a>

### Wire scope

Connection information defaults to root/empty password; placeholder credentials
are also accepted without authentication. TLS/SSL, compression,
DEPRECATE_EOF and alternate authentication are not advertised/supported in this
profile. COM_RESET_CONNECTION, server-side cursors/COM_STMT_FETCH, LOCAL INFILE
transfer, CHANGE_USER, STATISTICS, PROCESS_INFO and binlog/replication streaming
are outside this profile. Multi-packet continuation is also unsupported.
See [CSV files and LOAD DATA](#csv-files-and-load-data) for file-loading limits.
Metadata SQL is not an administrative wire command. Per-entry uncaptured paths
remain unverified. Passing application and release tests covers only the
protocol paths they exercise.
See the [bounded wire contract and reopening rule](decisions/v060-wire-contract.md).

See [bounded pipelining](mysql-protocol.md), [Go toolchains](go-compatibility.md)
and the [Python lifecycle reference](python-reference.md) for further limits.
