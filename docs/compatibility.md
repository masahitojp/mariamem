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

Stored procedures and functions work through ordinary SQL, including text
`CALL` result chains and Snapshot/Fork retention. Packages and package bodies
are outside the supported and tested scope; events are unavailable in the
embedded build (error 1235). `DEFINER` and `SQL SECURITY` metadata are retained,
but accounts and privileges are not enforced. See the
[routine scope](decisions/routine-support-scope.md). `DELIMITER` is a client
directive, not server SQL. Python's [bounded dump reader](importing-dump.md) is
not a general SQL-script importer or a Go dump API.

Since v0.7.1, the native-wire guest uses MariaDB's own prepared statement
handlers instead of the old Go wire implementation. Go explicit and implicit
prepare paths and Python prepared cursors remain covered by the selected
[Go and Python consumer checks](../scripts/check_prepared_consumers.py).
A prepared cursor is not necessarily a server-side result cursor. The
[native-wire experiment](https://github.com/masahitojp/mariamem/issues/238#issuecomment-7076414722)
passed the tested `COM_STMT_FETCH` and bulk execute cases with MariaDB
Connector/Python 1.1.14. These are experimental results, not a cross-driver
or cross-platform release guarantee.

### Connector/Python exceptions

Oracle `mysql-connector-python` 26.7.0 has two accepted exceptions. The
[native-wire qualification](https://github.com/masahitojp/mariamem/actions/runs/45341245599)
matched the recorded reference on macOS arm64 and Ubuntu x86_64; a match does
not turn the observed functional failures into passes:

- For the tested prepared CALL emitting two result sets via nextset, advancing
  after the first set can fail and leave that connection unusable. This affects
  pure mode in the macOS and Ubuntu checks and C/default in the recorded macOS
  profile. It is not a claim about every `CALL` or driver.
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

Client-file transfer with `LOAD DATA LOCAL INFILE` is outside the supported
import profile. For tests that read a host CSV, parse the CSV in the test client
and insert the rows using parameterized `INSERT` statements instead. If the
load statement is shared with production code, replace the data-loading step
in the test fixture.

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

The [v0.6.0 wire contract](decisions/v060-wire-contract.md) records the old
Go wire scope, not a capability list for native wire. Do not infer support
from upstream dispatch alone. In particular, alternative authentication,
session reset (`COM_RESET_CONNECTION`), user changes, administrative commands,
and binlog/replication streaming are not promised by this local test profile.
[Packet and pipelining limits](mysql-protocol.md) still apply; native wire does
not remove the input-size limit or guarantee arbitrary packet continuation.
See [CSV files and LOAD DATA](#csv-files-and-load-data) for the import scope.

See [Go toolchains](go-compatibility.md) and the
[Python lifecycle reference](python-reference.md) for further limits.
