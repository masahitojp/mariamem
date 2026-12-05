# Local benchmarks

Use these harnesses to compare a specific database lifecycle or test workflow,
not to certify a release or estimate general SQL throughput. Run one campaign
at a time. Choose the comparison, fixture, machine and stopping condition
before collecting samples.

## Run a lifecycle measurement

From the **repository root**, check the [source identity](../docs/development.md#git-source-identity)
and use the [Go build toolchain](../docs/go-compatibility.md) for that source.
For a short generated-Go run:

```sh
python3 scripts/git_identity.py inspect HEAD
python3 scripts/verify.py bench go-isolation --runs 3 --warmup 1 --workers 1
```

`go-isolation` builds the runner outside the timed interval. It does not need
an installed Python wheel, Docker or a native bundle. Do not pass `--native-dir`.
The three samples above exercise the harness; they do not establish a new
performance baseline. For the optional Go versus Testcontainers comparison,
use `python3 scripts/verify.py bench competitive` on Ubuntu 24.04 x86_64 with
Docker. It resolves the pinned container image before timing.

For other workloads, `python3 scripts/verify.py bench --help` lists the
entry points. The Python [ready](ready_to_query.py), [seeded](seeded_database.py),
[parallel](parallel_databases.py) and [memory](memory_scaling.py) harnesses
share [setup and metadata collection](_common.py). Check the expected package
layout against the wheel being measured: the `mariamem` backend of these
scripts reads `_native/manifest.json` by default. Do not substitute an old
manifest to make a different wheel look like the measured artifact.

For direct Go harness work, run commands from the relevant benchmark module:

```sh
cd benchmarks
go build -mod=readonly -o /absolute/scratch/probe ./memorylifetime
go test -mod=readonly ./goisolation
```

The nested [Go module](go.mod) uses this checkout via `replace`; its sources
and saved results are outside the product's root module ZIP. `modelcase` and
`competitive` have their own modules. Root `go test ./...` does not test them.
For an isolated module build, set `GOWORK=off` in the selected module.

## Measurement boundaries

- **Ready for what?** Distinguish Start to first successful SQL, preparing a
  committed seed and capturing a Snapshot, and Fork to first verified query.
  Report preparation and cleanup separately; state explicitly if they are
  included in a suite total. A shared server reset does not isolate tests the
  same way as independent Forks.
- **Compare like runs.** Record source/guest and runner identity, toolchain,
  OS/CPU, fixture rows, worker count, warmups and sample count. Separate
  warmups from measured trials and diagnostic runs from ordinary latency.
  Warmup does not flush machine or container caches. When comparing Python
  and Go, record the installed wheel and host too: these are different call
  paths, not a direct measure of language overhead.
- **Memory and CPU have different scopes.** A sampled RSS peak can miss the
  instantaneous peak or count shared pages twice. Descendant CPU can miss
  short-lived processes. Docker cgroup usage includes cache; it is not the
  same as summed process RSS. Do not infer a memory-efficiency ratio from the
  two. Missing observations are not zero.
- **Keep the evidence with its inputs.** The Go runner records raw samples,
  settings and identities in `benchmarks/results/` by default. Use `--json`
  for a specific path there or outside the checkout. Retain failures and the
  measurement conditions. A fresh run is a new cohort, not a replacement for
  archived samples.

## Find a comparison

Read the linked report for the measured revision, environment, commands and
limits. A result on a tagged release or an experimental candidate is not a
result on today's `main`.

| Source or workload | What was compared |
| --- | --- |
| Sakila application tests | [100 read/write tests](sakila-modelcase/README.md): embedded Forks versus three shared MySQL workflows. |
| Sakila migration tests | [Eight late-fee cases](sakila-migration/README.md): embedded Forks versus three shared MariaDB workflows. |
| Prepared application suites | [Parallel cases](parallel-modelcase.md), [shared reads](shared-read-modelcase.md) and [repeated isolation](practical-suite-comparison.md): check which modes share a server, schema or reader. |
| Timer and storage candidates | [Timer candidate versus its baseline](timer-product/README.md), [shared-host campaign](sharedhost/README.md) and [MemFS allocation investigation](../docs/reviews/memfs-optimization-discovery.md). The [Snapshot contract](../docs/decisions/snapshot-product-contract.md) records what was adopted. |
| Go compiler comparison | [Go 1.26.8 versus 1.27.2](../docs/benchmarks/go126-vs-go127.md): paired macOS arm64 suite timings and resources, not compiler support policy. |
| v0.5.3 → v0.6.0 | [Go and Python latency](v060-latency.md), including the small-workload increases. |
| Published v0.5.0 versus the adopted storage candidate | [Product verification](main-product-verification.md): bounded Fresh/Fork suites and resource observations. |
| v0.4 direct-link transition | [v0.3 reference](v04-baseline.md), [direct-link candidate](v04-direct-link-baseline.md), [v0.4.3 characterization](v043-characterization.md) and [final release baseline](v043-release-baseline.md). Distinguish prepared scaling from Fresh-only observations. |
| v0.2 Wasmer-era isolation | [Final local latency](final-v02-local-reference.md), [hosted two-worker verification](two-worker-verification.md), [Go versus Testcontainers](testcontainers-comparison.md), [memory/session envelope](memory-session-envelope.md) and [MariaDB initialization attribution](mariadb-init-investigation.md). |
| v0.1 alpha | [Manual baseline](baseline-0.1.0a1.md); its original full scripts/environment were not captured. |

The [archived benchmark guide](https://github.com/masahitojp/mariamem/blob/aeda390de9efbe4277c27d20198517c433e0a7be/benchmarks/README.md#02-fast-baseline)
retains the old runner flags, Python wheel procedures, lifecycle waterfall and
AOT campaign instructions. Reproduce those results at the **measurement source
named by each report**, not by passing legacy flags to the current runner.

## Historical compact result checks

These check saved summaries and hashes without starting a database:

```sh
python3 benchmarks/v060-latency-evidence/analyze.py --check
python3 benchmarks/modelcase/check_results.py --check --results benchmarks/modelcase/results
python3 benchmarks/modelcase/check_results.py --check --results benchmarks/modelcase/shared-read-results
```

## Retained evidence budget

Keep raw local output under ignored `benchmarks/results/`. Normal source checks
run [`check_benchmark_evidence.py`](../scripts/check_benchmark_evidence.py):
new or changed evidence is limited to 256 KiB per file, 1 MiB and 50 files per
change. Changed files count at their full size; deletions do not offset them.
The immutable migration baseline also caps cumulative files and bytes, with
separate caps for `docs/reviews/` and `docs/benchmarks/`. Existing oversized
blobs are allowed only at their original path and identity. See the [retention
policy](../docs/decisions/evidence-retention.md) before adding evidence; do not
truncate inconvenient samples or failures to fit a budget.
