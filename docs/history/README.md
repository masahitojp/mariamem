# History

This is the index for historical decisions and evidence, not an installation or
release guide. For those, start at [Documentation](../README.md). Open work is
tracked in [Issues](https://github.com/masahitojp/mariamem/issues).

## Published release evidence

- [v0.7.1 publication record](release-v0.7.1.md): source commit, tag object, Release CI and published wheels.
- For other versions, start with the [published tag and assets](https://github.com/masahitojp/mariamem/releases).

## Earlier records

| Looking for | Historical record |
| --- | --- |
| Published changes and exact release tags | [Versioned releases](https://github.com/masahitojp/mariamem/releases) and their [release notes](../../release/) |
| Project adoption timelines, trade-offs, and earlier work tracking | [Project status before the documentation consolidation](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/project-status.md) and the earlier [v0.6.2 status log](https://github.com/masahitojp/mariamem/blob/47121e1be0b399ba4e2270ce3e25c411ade0e2eb/docs/project-status.md) |
| Snapshot save/load removal and ownership changes | [v0.5.1 notes](../../release/NOTES-v0.5.1.md) and [v0.5.2 notes](../../release/NOTES-v0.5.2.md) |
| Wasmer and the original generated-Go migration | [Retirement decision](../decisions/wasmer-retirement.md), [v0.4 candidate and measurements](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/benchmarks/v04-generated-go-candidate.md) and [historical architecture](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/v04-generated-go-architecture.md) |
| Wasmer-era ORM consumer observations | [v0.3 acceptance](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/v03-acceptance.md) links the archived SQLAlchemy and GORM runs. For current recipes use [Go](../go.md) and [Python routing](../connection-routing.md). |
| v0.6.2 additional wheel publication | [Historical release record](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/project-status.md#additional-062-distribution-169) |
| Startup and Fork measurements | [Original startup lifecycle measurements](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/internals/startup-lifecycle.md#2026-11-07の試作でfreshとforkを同じ状態まで測った結果) |
| Tested performance approaches not adopted | [Go futex and memory-growth probes](../decisions/runtime-cost-probes.md) and [buffer-pool default](../decisions/buffer-pool-default.md) |
| Retained performance comparisons and their scope | [Retention disposition](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/project-status.md#historical-benchmark-reports-retained-2026-11-14) and the [benchmark index](../../benchmarks/README.md) |

To reproduce an old observation, start from its pinned source and the inputs
recorded with it. Old FAIL, SKIP, or pending entries are not current work or
release conditions. A historical PASS does not qualify later source.

Use the [decision guide](../decisions/README.md) for continuing rules and for
alternatives deliberately not adopted. Design drafts, gate reviews and CI
receipts describe the source they examined, not what to implement next.
Keep only compact records with a continuing purpose in the current tree; do
not copy removed documents here. See the [evidence retention policy](../decisions/evidence-retention.md).
