# Documentation

For installation, start with the [repository README](../README.md#installation).
[Project status](project-status.md) separates the published release from
changes on `main`. [Published release notes](https://github.com/masahitojp/mariamem/releases)
are versioned; [History](history/README.md) indexes older records.

## User guides

| Task | Guide |
| --- | --- |
| Python fixtures, preparation, manual Forks and failures | [Python](python.md) |
| Go pools, fixtures, Forks and opt-in Pipe | [Go](go.md), [prepared helper](go-prepared-fixture.md) |
| Route existing Python application connections | [Scoped routing](connection-routing.md) |
| Prepare migrations/seed or import a bounded dump | [Preparation](preparing-test-data.md), [dump reader](importing-dump.md) |
| Ordinary Django rollback/flush testing | [Standard runner](django-testing.md), [example](examples/django/README.md) |
| Prepared Django classes and local xdist | [Prepared Django](django-prepared.md#configure-worker-count) |
| Sequential browser/HTTP tests | [Live](live.md), [owned entries](examples/e2e_owned/README.md), [manual examples](examples/live/README.md) |
| Connect Node ORMs | [TypeORM / MikroORM](node-orm.md) |
| Understand protocol and toolchain limits | [MySQL protocol](mysql-protocol.md), [Go compatibility](go-compatibility.md) |

## Options and compatibility

- [Python fixture options and lifecycle](python-reference.md)
- [Go ownership, Fork limits and errors](go-reference.md)
- [SQL, driver exceptions and protocol scope](compatibility.md)

## Maintainer guides

- [How the engine runs](architecture.md) and [why it works this way](decisions/README.md)
- [Startup, Snapshot and Fork lifecycle (日本語)](internals/startup-lifecycle.md) — processing stages and reuse boundaries
- [Development and proportional verification](development.md)
- [Release preparation and CI handoff](releasing.md)
- [Disposable experiment workspaces](experiment-workspace.md)
- [Distribution licenses and notices](../release/distribution-licenses.json); [original artifact audit](v04-license-inventory.md)

## Historical material

Use [History](history/README.md) for previous release, runtime and measurement
records. Their old commands, failures and acceptance results are not current
instructions or release requirements.
