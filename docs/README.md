# Documentation

For installation, start with the [repository README](../README.md#installation).
Use [Releases](https://github.com/masahitojp/mariamem/releases) for what shipped,
[Issues](https://github.com/masahitojp/mariamem/issues) for open work (including
work without a milestone), and [Milestones](https://github.com/masahitojp/mariamem/milestones)
for release planning. To see what landed but has not shipped, compare the
last published tag with `main` rather than relying on Issue state.
[Decisions](decisions/README.md) explain product policy;
[History](history/README.md) indexes version-specific evidence.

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
