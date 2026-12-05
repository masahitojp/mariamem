# mariamem

**A real MariaDB for each test, without Docker.**

You do not need a separate MariaDB server or a Wasm runtime to run your tests.
Connect with an ordinary MySQL driver and commit normally. Prepare schema and
seed data once, then give each test its own database: a commit in one test does
not change the starting data for the next.

Version documented here: Python `0.7.1` / Go `v0.7.1` ([release notes](release/NOTES-v0.7.1.md)).

## Before using mariamem

**If you use MySQL in production, match your test database's `sql_mode` to
production.** Run `SELECT @@SESSION.sql_mode` on a connection opened by your
production application. On `main`, set the supported modes when starting
mariamem: [Go](docs/go.md#startup-sql_mode) or [Python/pytest](docs/python-reference.md#startup-sql_mode).
The published v0.7.1 packages do not have this startup option.

For example, MySQL 8.0 enables `ONLY_FULL_GROUP_BY` by default; mariamem uses
MariaDB's default, which omits it. `SELECT name FROM users GROUP BY country`
can therefore pass in tests but fail in production: if several users can share
a country, the query does not say which name to return. Matching modes helps
catch this difference, but does not guarantee MySQL compatibility. See
[SQL mode limits](docs/compatibility.md#startup-sql_mode-limits).

**Point your application and migrations at the test database.** Pass them the
connection settings returned by mariamem. Starting it does not change your
application's connection URL or redirect already-open connections. For new
connections from supported Python drivers, [scoped routing](docs/connection-routing.md)
is an opt-in alternative.

Use mariamem for disposable test data only: it does not authenticate connection credentials.

## Installation

Release CI runs the Go backend on macOS (arm64), Linux (x86_64 and arm64),
and Windows (x86_64 and arm64).

### Python

The Python package bundles the Go backend and requires **Python 3.11+**.
Wheels are available for macOS 15+ (arm64), Linux (x86_64 and aarch64,
glibc 2.28+ or musl 1.2+), and Windows build 22000+ (x86_64 and arm64).

```sh
python3 -m venv .venv
source .venv/bin/activate
```

Install from PyPI (macOS, Linux, or Windows):

```sh
python -m pip install 'mariamem[test]==0.7.1'
```

For library use without pytest tools, omit the `[test]` extra.

Save this as `test_database.py`:

```python
import pymysql


def test_query(mariamem_connection_info):
    with pymysql.connect(**mariamem_connection_info) as conn:
        with conn.cursor() as cur:
            cur.execute("SELECT 1")
            assert cur.fetchone() == (1,)
```

Run `python -m pytest test_database.py`. The fixture owns an independent database
for the test; the `with` block closes its SQL connection before fixture cleanup.
See the [pytest fixture guide](docs/python.md#pytest-fixtures) for other fixtures.

<details>
<summary>Alternative to PyPI: Ubuntu 24.04 x86_64 wheel from GitHub Releases</summary>

```sh
gh release download v0.7.1 --repo masahitojp/mariamem \
  --pattern 'mariamem-0.7.1-py3-none-linux_x86_64.whl'
python -m pip install './mariamem-0.7.1-py3-none-linux_x86_64.whl[test]'
```

</details>

### Go

The `mariamem` module requires **Go 1.26.0 or later**.

In a new directory:

```sh
go mod init example.com/mariamem-test
go get github.com/masahitojp/mariamem@v0.7.1
go get github.com/go-sql-driver/mysql
```

Save this as `database_test.go`:

```go
package example_test

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mariamem"
)

func TestQuery(t *testing.T) {
	db, err := mariamem.Start(t.Context(), mariamem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()

	pool, err := sql.Open("mysql", db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var value int
	if err := pool.QueryRowContext(t.Context(), "SELECT 1").Scan(&value); err != nil {
		t.Fatal(err)
	}
	if value != 1 {
		t.Fatalf("got %d, want 1", value)
	}
}
```

Run `go test ./...`. Deferred cleanup closes the SQL pool before the database.
Next: [prepare migrations and seed once](docs/go.md#prepare-once-fork-independent-databases).

## Choose your next step

| What you need | Guide |
| --- | --- |
| pytest: run migrations and seed once per worker; give each test an independent database | [Preparation recipe](docs/preparing-test-data.md) |
| Go: prepare once per `mariamemtest` fixture in each test package process; give each test its own pool and database | [Prepared Go tests](docs/go-prepared-fixture.md) |
| Route new connections from existing Python application code | [Opt-in routing](docs/connection-routing.md) |
| Django | [Ordinary runner](docs/django-testing.md) · [Prepared classes and xdist](docs/django-prepared.md) |
| Browser / HTTP E2E | [Owned entries](docs/examples/e2e_owned/README.md) |
| Prepare from a MariaDB dump | [Dump reader](docs/importing-dump.md) |
| Node ORMs | [Connection settings](docs/node-orm.md) |

<a id="before-using-it"></a>

## Runtime limits and recovery

mariamem runs MariaDB 12.3.4 and supports a subset of the MySQL protocol. When
choosing a client, check [SQL and driver compatibility](docs/compatibility.md).

If active SQL is interrupted, close the invalidated database and start another.
Forced reclamation of hung execution is not guaranteed.

Prepared baselines are process-local. Fork capacity is finite; release children
before acquiring more and choose worker counts for your memory budget. See
[Python limits](docs/python-reference.md) or [Go limits](docs/go-reference.md),
including failure paths that require a fresh lineage.

[Documentation](docs/README.md) · [Current architecture](docs/architecture.md) ·
[Issues](https://github.com/masahitojp/mariamem/issues) · [Milestones](https://github.com/masahitojp/mariamem/milestones) · [History](docs/history/README.md).

<details>
<summary>Release audit files</summary>

```sh
gh release download v0.7.1 --repo masahitojp/mariamem \
  --pattern 'SHA256SUMS' --pattern 'mariamem-0.7.1-corresponding-source.tar.gz'
```

For a manual wheel audit, match the platform-specific asset, such as
`mariamem-0.7.1-py3-none-macosx_15_0_arm64.whl`, against `SHA256SUMS`.

Build/forward-compatibility pins and historical results are in
[Go compatibility](docs/go-compatibility.md).

</details>

Project code is [GPL-2.0-only](LICENSE); see [NOTICE](NOTICE) and
[THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES). The guest derives from
[shyim/lite4mariadb](https://github.com/shyim/lite4mariadb) and MariaDB Server;
the original testing API was informed by [shibukawa/pgmem](https://github.com/shibukawa/pgmem).
