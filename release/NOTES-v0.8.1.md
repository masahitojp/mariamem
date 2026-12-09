# mariamem v0.8.1

The default Go module and Python `mariamem` package continue to run MariaDB
12.3.4. Neither the import paths nor the default engine series change.

## New features

- Opt in to allowlisted per-instance MariaDB startup server options via
  `Options.ServerOptions` in [Go](../docs/go.md#startup-server-options),
  `server_options=` in
  [Python/pytest](../docs/python.md#startup-server-options), or
  `--server-option` in `mariamem-host`. The first allowlisted option is
  `innodb_snapshot_isolation` (`"ON"` or `"OFF"`), allowing MySQL-oriented test
  suites to disable MariaDB 11.6.2+'s `ERROR 1020` on `REPEATABLE READ`
  concurrent updates without changing mariamem's MariaDB-faithful default. The
  startup setting is written to per-instance `etc/my.cnf` and inherited across
  `Snapshot` (consuming and `KeepDatabase`), `Fork`, `Live`, and `Live.Reset`.
  See [compatibility](../docs/compatibility.md#startup-server-options-innodb_snapshot_isolation)
  ([#327](https://github.com/masahitojp/mariamem/pull/327)).

## Go distribution

- The [release plan](go-series/v0.8.1.json) pairs the root `v0.8.1` and
  `mariadb12/v0.8.1` tags at the same source commit. The fixed tag follows only
  after the root's public checks pass and the Go proxy serves the root ZIP at
  `@latest`. Once published, install its test helper with
  `go get github.com/masahitojp/mariamem/mariadb12/mariamemtest@v0.8.1`.
  This pair does not include a fixed-series Python distribution.

## Internal changes

- Expanded unit test coverage from the #319 mutation testing campaigns across
  `internal/nativewire`, `internal/snapshot`, and `python/mariamem/routing.py`
  without changing runtime behavior
  ([#329](https://github.com/masahitojp/mariamem/pull/329),
  [#330](https://github.com/masahitojp/mariamem/pull/330),
  [#332](https://github.com/masahitojp/mariamem/pull/332)).
- Release CI now runs selected public smoke jobs when qualification is skipped
  ([#325](https://github.com/masahitojp/mariamem/pull/325)), and Development
  checks updated the pinned TLC v1.8.0 `tla2tools.jar` checksum
  ([#327](https://github.com/masahitojp/mariamem/pull/327)).

See [installation](../README.md#installation) for Go and Python requirements and
platform-specific wheel selection. Actual publication is recorded in [Releases](https://github.com/masahitojp/mariamem/releases).
