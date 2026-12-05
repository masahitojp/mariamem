# mariamem v0.8.0

The default Go module and Python `mariamem` package continue to run MariaDB
12.3.4. Neither the import paths nor the default engine series change.

## New features

- Set startup `sql_mode` in [Go](../docs/go.md#startup-sql_mode),
  [Python/pytest](../docs/python-reference.md#startup-sql_mode), or the host CLI
  (`--sql-mode`). Omit it to keep MariaDB's default, or pass an empty string to
  clear the modes. The startup setting carries over to Forks and Live resets;
  it does not enable a different SQL dialect ([#279](https://github.com/masahitojp/mariamem/pull/279)).
- Import a client-side CSV over direct TCP using an existing `LOAD DATA LOCAL
  INFILE` statement and path. The server starts with `local_infile` off; enable
  it on the target DB and restrict which files the client may send. A Fork
  inherits the committed rows, not the runtime opt-in. See the [CSV preparation
  guide](../docs/preparing-test-data.md#seed-from-a-client-side-csv)
  ([#313](https://github.com/masahitojp/mariamem/pull/313)).
- Fresh databases create MariaDB's engine-independent statistics tables, so
  `ANALYZE TABLE ... PERSISTENT FOR ALL` can store optimizer statistics.
  Forks inherit their baseline's statistics and can update them independently
  ([#293](https://github.com/masahitojp/mariamem/pull/293)).

## Fixes and compatibility

- A peer disappearing during a response or while the server awaits a requested
  file retires that physical session rather than stopping unrelated connections.
  If the worker cannot retire by its deadline, the instance still terminates.
  Refusing a file does not necessarily lose the connection: in the direct TCP
  checks with Connector/Python 9.5.0, the C extension could query again on the
  same connection; pure Python lost it on reuse. See [the comparison and its
  limits](../docs/compatibility.md#csv-files-and-load-data). This is not an
  atomicity guarantee for every interrupted upload.
- Repeated start/close cycles no longer leave the guest's WASI stdin reader
  goroutine behind after shutdown. This does not guarantee forced reclamation
  of hung guest execution ([#300](https://github.com/masahitojp/mariamem/pull/300)).

## Go distribution

- Keep using `github.com/masahitojp/mariamem` and its `mariamemtest` subpackage.
  The root module ZIP no longer includes generated guest source; Go fetches the
  selected guest as a versioned dependency ([#288](https://github.com/masahitojp/mariamem/pull/288)).
- To stay on MariaDB 12, use `github.com/masahitojp/mariamem/mariadb12`.
  The [release plan](go-series/v0.8.0.json) pairs the root `v0.8.0` and
  `mariadb12/v0.8.0` tags at the same source commit. The fixed tag follows
  only after the root's public checks pass and the Go proxy serves the
  guest-free root ZIP at `@latest`. Once the fixed tag is published, install its
  test helper with `go get github.com/masahitojp/mariamem/mariadb12/mariamemtest@v0.8.0`.
  [#290](https://github.com/masahitojp/mariamem/issues/290) tracks first publication.
  This pair does not include a fixed-series Python distribution.

## Internal changes

- Generated Go uses MariaDB symbol names and wasm2go v0.6.6; output filenames
  are bounded for Windows. Selected redundant memory bounds checks are removed
  without changing the required out-of-bounds trap behavior
  ([#281](https://github.com/masahitojp/mariamem/pull/281), [#283](https://github.com/masahitojp/mariamem/pull/283),
  [#292](https://github.com/masahitojp/mariamem/pull/292), [#295](https://github.com/masahitojp/mariamem/pull/295)).
- Translator-only regenerations can now verify license attribution against a
  previously audited, unchanged guest without rebuilding the linked intermediate.
  Release preview ZIP fixtures are deterministic
  ([#297](https://github.com/masahitojp/mariamem/pull/297), [#301](https://github.com/masahitojp/mariamem/pull/301)).

See [installation](../README.md#installation) for Go and Python requirements and
platform-specific wheel selection. Actual publication is recorded in [Releases](https://github.com/masahitojp/mariamem/releases).
