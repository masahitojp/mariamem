# Go toolchain compatibility

| Which Go version do I need? | Version | What it means |
| --- | --- | --- |
| Use the Go module | **1.26.0 or later** | The `go` directive in [`go.mod`](../go.mod) sets the minimum. You do not need the release build's exact compiler to import the module. |
| Reproduce a release build | **1.26.11** | Use the build toolchain pinned in [`release/inputs.lock.json`](../release/inputs.lock.json) for this source. To reproduce an older release, read the lock at its tag. |
| Interpret the forward-compatibility check | **1.27.3** | [External consumer acceptance](../scripts/generated_release_acceptance.py) checks the actual compiler version and runs the consumer test and smoke program with `GOTOOLCHAIN=local`. This is an additional check, not a new minimum or a test of every newer Go version. |

Applications may choose a compatible MySQL driver. The root package serves the
protocol without importing `go-sql-driver/mysql`; the supplied
[`mariamemtest` fixture](go-prepared-fixture.md) uses that driver for its pools.

<a id="historical-046-consumer-evidence"></a>
<a id="v047-qualification-history"></a>

## Earlier compiler checks

- **v0.4.6:** the [acceptance review](reviews/v046-human-review.md) and
  [original compiler/OS matrix](https://github.com/masahitojp/mariamem/blob/aeda390de9efbe4277c27d20198517c433e0a7be/docs/go-compatibility.md#historical-046-consumer-evidence)
  distinguish native release qualification from the emulated Ubuntu consumer run.
- **v0.4.7:** the [converter migration review](reviews/v047-upstream-migration.md)
  and [release notes](../release/NOTES-v0.4.7.md) describe the checks for that artifact.

These results apply to the recorded sources and APIs, not to a later candidate.
For Snapshot and Fork usage today, see [database lifetimes](go.md#low-level-database-lifetimes).
