# Local benchmark module

This directory is a nested Go module so benchmark sources and saved measurements
are excluded from the product's Go module ZIP. Run local Go harnesses from here:

```sh
cd benchmarks
go build -mod=readonly -o /absolute/scratch/probe ./memorylifetime
go test -mod=readonly ./goisolation
```

The module replaces `github.com/masahitojp/mariamem` with `..`, selecting this
checkout. Set `GOWORK=off` for isolated reproduction. `modelcase` and `competitive`
remain independent nested modules with their existing dependencies and `../..`
replacement; invoke their commands within those directories.

Python entry points may still be invoked from the repository root; their Go
build commands use this module. Historical reports retain their original source
and commands; use the source commit named in each report when reproducing history.
Root `go test ./...` no longer includes these harnesses. Their explicit local
checks are separate from product runtime acceptance. No product fixture or GPL
corresponding-source input is removed by the module boundary.

---

# Optional lifecycle benchmarks

## Recent measurement and discovery reports

- [Sakila audit model case](sakila-modelcase/README.md): 100 application tests
  across embedded Forks and three shared MySQL workflows.
- [Sakila migration benchmark](sakila-migration/README.md): eight late-fee
  migration cases across embedded Forks and three shared MariaDB workflows.
- [Historical v0.5.3 → v0.6.0 latency](v060-latency.md): paired Go/Python
  observations, including small-workload increases; not a current-main comparison.
- [Historical parallel application suite](parallel-modelcase.md) and
  [shared-read follow-up](shared-read-modelcase.md): separate same-host cohorts,
  compact samples and pinned raw archives. [Historical retention decision](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/project-status.md#historical-benchmark-reports-retained-2026-11-14).

- [Timer product candidate versus main](timer-product/README.md): single-Mac
  Go Pipe paired Fresh/Fork and P4/P8 shop70 results; startup improves,
  whole-suite benefit remains uncertain. Exact candidate/source identities retained.

- [D/shared-host adopted implementation](../docs/decisions/snapshot-product-contract.md)
  and [current comparison harness](sharedhost/README.md): identity-bound macOS
  preparation/Snapshot/children/Close results, resource observations and retained
  slow trial. These adopted main changes are newer than published v0.5.0.
- [Go 1.26.8 vs 1.27.2](../docs/benchmarks/go126-vs-go127.md): same-source
  macOS arm64 suite timings, CPU, allocation and RSS. No consistent practical
  toolchain speedup was demonstrated. The linked evidence retains trial JSON,
  statistics, profile summaries, hashes and reproduction commands.
- [memfs optimization discovery](../docs/reviews/memfs-optimization-discovery.md):
  source comparison with pinned pglite-go. Fresh allocation is primarily attributed
  to `Fd_allocate → Truncate → resizeMemData`; allocation share is not a speedup
  estimate. This is historical input preceding D/shared-host adoption, not a
  statement that current main still uses the inspected contiguous MemFS.

These reports retain their original measured/inspected source identities.
Publishing the reports on main does not qualify main's runtime or approve an
optimization. Reproduction uses the pinned measurement source, not current HEAD.

## Benchmark scope

Current generated-Go measurements use `go-isolation` with no `--native-dir`.
Historical Wasmer sections below retain accounting/harness design as reference;
use their pinned old source tags for reproduction. They are not current product
runtime selectors. See [the Wasmer retirement decision](../docs/decisions/wasmer-retirement.md).

These scripts measure developer-facing database lifecycle latency and memory
scaling. They are not SQL-engine throughput benchmarks, CI requirements, or
pass/fail performance thresholds. They do not change the product implementation.
The repository-level entry point is `python3 scripts/verify.py bench WORKLOAD [options]`,
where `WORKLOAD` is `ready`, `seeded`, `parallel`, `memory`, `isolation`, or `go-isolation`.

The historical [0.1.0a1 manual baseline](baseline-0.1.0a1.md) is retained as a
reference. These scripts formalize its workloads; exact reproduction of its
numbers is not claimed because the original full scripts/environment were not
captured. Compare future runs using the same script revision and settings.

The fixed-reference [repeated isolated-test comparison](practical-suite-comparison.md)
measures fresh servers, prepared Fork and shared-container schema reset separately,
including 10/50/100-test suite costs and their different isolation guarantees.

## Setup

Install a locally built mariamem wheel into a venv as described in
[development](../docs/development.md). Use the installed package, not `PYTHONPATH`
pointing to source. For the optional Testcontainers comparison:

```sh
.venv/bin/python -m pip install -r benchmarks/requirements.txt
```

Docker must be running and reachable by the Python Docker SDK. These scripts
respect Testcontainers' Docker configuration, including `DOCKER_HOST`. If your
Docker CLI uses a non-default context, configure the SDK endpoint accordingly.
No Docker connection or Testcontainers import is needed for `--backend mariamem`.

```sh
# Fresh DB -> connect -> SELECT 1
.venv/bin/python benchmarks/ready_to_query.py --backend both --runs 10 --warmup 1

# One template preparation, then 10 independent forks; fresh seeded containers
.venv/bin/python benchmarks/seeded_database.py --backend both --rows 1000 --runs 10

# Each trial retains all DBs until every DB returns the expected COUNT
.venv/bin/python benchmarks/parallel_databases.py --backend both --workers 1 2 4 8 --runs 3

# Samples during startup, then holds all ready DBs for 30 seconds
.venv/bin/python benchmarks/memory_scaling.py --backend both --workers 1 4 8 \
  --rows 1000 --runs 3 --hold 30 --interval 0.2

# Short implementation smoke; not a new baseline
.venv/bin/python benchmarks/seeded_database.py --backend mariamem --runs 1 --warmup 0 --rows 10
```

Default backend is `mariamem`. Use `--image mariadb:12.3` (default) or, preferably,
an immutable digest. JSON records the resolved image ID/digests, package versions,
OS/CPU/Python, Git commit/dirty state, and native manifest. Actual MariaDB versions
are recorded per DB. The two backends may run different MariaDB versions.

## Measurement boundaries

- Preflight pulls the DB and Ryuk images if absent and starts Ryuk **before any
  timer**. Container runs use the resolved DB image ID. Concurrent removal of
  cached images during a benchmark is not supported.
- Warmup runs and measurement runs are explicitly labelled and retained as raw
  samples. Summary statistics use only measurement runs. Warmup does not flush
  OS/Docker/runtime caches. Setting `--warmup 0` measures first-use effects too.
- Ready-to-query starts immediately before instance creation and ends when
  `SELECT 1` returns the correct result. Connection readiness polling is included
  (20 ms retry interval, 120 s deadline). Cleanup is timed separately.
- Seeded mariamem prepares a template with an InnoDB table, rows, commit, COUNT,
  disconnect, and cold snapshot. Preparation is recorded, including the source
  DB's shutdown. Warmup and measurement use separate template preparations.
- Each Testcontainers seeded DB starts fresh and creates the same table/rows.
  Schema: integer primary key plus `VARCHAR(64)`; each payload is 32 `x` characters;
  inserts use batches of at most 1,000 rows. This is not a schema/fixture size sweep.
- A fork's ready timing includes restoration, connection, and verified COUNT.
  The sequential report shows both preparation and amortized `prep + ready` cost.
  That sum excludes per-DB teardown; raw cleanup timings remain available.
- Parallel trials start one thread per DB and measure until the last verified
  COUNT completes. Every DB stays alive until the group is ready; teardown comes
  afterward. Per-DB timings and group wall times are both retained. Template
  preparation is reported separately and reused across measured worker counts;
  it is not silently included in each group's wall time.
- A version query occurs after each readiness timestamp. It is metadata work,
  not part of that DB's ready time, but can perturb concurrent work slightly.
- Failures raise an error, clean up owned DBs/containers, and preserve completed
  samples with `completed: false`. Nothing compares a timing to the manual baseline
  to decide success.

## Memory caveats

`memory_scaling.py` retains all independently seeded DBs while sampling startup
and the requested hold period. Warmups only start/query/close; they do not perform
the 30-second hold or memory sampling. Template preparation is outside the sampled
window and is still reported separately. This does not measure template peak memory.

| Backend | Mechanism | Included / excluded |
|---|---|---|
| mariamem | macOS `ps` RSS, summed over benchmark process descendants | Go host and Wasmer trees; excludes Python parent and sampling `ps` process |
| Testcontainers | Docker API `memory_stats.usage`, summed for labelled benchmark containers | Linux cgroup usage including cache; excludes Docker VM/daemon and Ryuk |

**These absolute memory values are not directly comparable.** Do not infer an
exact memory-efficiency ratio. Docker API raw usage can differ from the
cache-adjusted value displayed by `docker stats`. Summed process RSS can count
shared resident pages more than once. OS pressure and reclamation affect results.

The peak is the maximum *observed sample*, not a guarantee of the true instantaneous
peak. `--interval` is a requested delay after each collection: Docker/`ps` overhead
can make the effective interval longer and perturb startup. Each sample retains
its timestamp, collection duration, and per-process/container values. Container
stats are read sequentially, so their sum is not a perfectly simultaneous snapshot.
The ready sample is the nearest observed sample; the last sample may precede the
exact hold endpoint. Compare scaling and transient behavior with those limits.

## Output

Human-readable timings and min/median/mean/max summaries go to stdout. Raw JSON is
always saved under `benchmarks/results/`, or to `--json PATH`. Repository-local
custom paths must also be inside that directory; external paths are allowed.
Warmup samples, preparation, ready/cleanup timings, environment metadata, and
memory time series remain separate. Keep raw output local: it may contain process
IDs, container IDs, and machine-specific errors.

`benchmarks/results/` is ignored by Git and excluded by the source-release file
selector. Scripts, this documentation, and the labelled historical baseline are
source assets. No benchmark is added to mandatory CI.

## 0.2 FAST baseline

**Canonical core benchmark: Go `go-isolation`.** Python `isolation` remains the
end-to-end installed-wheel consumer regression benchmark. Both use the same
1000-row InnoDB fixture, batch size, warmup/measurement phases, readiness SQL,
1/4/8 independent forks and linear-interpolated p50/p95 with retained raw samples.
No result is a performance gate.

```sh
python3 scripts/verify.py bench go-isolation --native-dir /path/to/native \
  --runs 20 --warmup 2 --workers 1 4 8 --rows 1000 --queries 100 --stage-timing
```

`benchmarks/goisolation` is a standalone Go runner, using the public Go API,
`database/sql` and go-sql-driver/mysql. The thin `go_isolation.py` entry point
builds it **outside measurement**, then reuses the Python JSON summaries/waterfall.
No Python mariamem installation is needed for this command. All measured lifecycle
timestamps are in Go. The runner directly exposes `--workers 1,4,8` if invoked
without the wrapper; canonical wrapper flags match the Python benchmark.

The Go path is caller → in-process host → Wasmer/guest. Python is wrapper and
artifact/snapshot validation → separate Go host process → Wasmer/guest. A
Python-vs-Go difference is a **path difference**, not automatically Python language
CPU overhead. Artifact validation counts, driver behavior, host process startup,
GC and persistent-runner caches can differ. Compare matching runtime/guest hashes,
source revisions, fixtures, toolchains, sampling settings and machine state.

Go records `caller`, `host`, and optional `guest` stages. A small internal
context recorder associates traces with each concurrent public call; shared PID
or trace-file completion order is never used to guess instance identity.
The public Go artifact validation before host startup is inside caller total but
has no separate timer. Python wrapper stages remain available for that path.
`--guest-stage-timing` requires a matching rebuilt instrumented guest in both APIs.

Cost accounting differs deliberately:

| Metric | Python consumer | Go core |
| --- | --- | --- |
| `cost.sampled_descendant_cpu_seconds` | Separate Go hosts + runtime descendants | Runtime descendants only |
| Parent CPU | `python_cpu_seconds` | `runner_cpu_seconds`, getrusage SELF: in-process host + Go driver/runtime/GC/sampler |
| `cost.sampled_peak_rss_bytes` | Host + runtime descendant RSS | Runtime descendant RSS only |
| Whole Go process tree RSS | Not the same scope | `cost.sampled_process_tree_peak_rss_bytes`, includes persistent Go runner/host |
| Incremental RSS per DB | Descendants minus pre-batch baseline | Whole Go process tree minus pre-batch baseline |

Parent CPU covers the full lifecycle/hold/cleanup; descendant CPU is sampled and
can miss process edges. These cannot be added into exact accounting or compared
as identical scopes. RSS sums double-count shared pages; a persistent Go runner
retains heaps/caches and raw report data and can experience GC, unlike Python's
new host per DB. Runner RSS includes the harness and Go SQL driver, not just host
allocations.
Raw samples keep runner RSS, descendant members, tree RSS and baseline separately.
Missing observations are null, not zero estimates. Snapshot CPU/RSS stay unavailable.

For a paired run, install a wheel containing the same guest/runtime and current
Go host, then run Python and Go **sequentially** with identical flags. Record
wheel/binary/manifest identity; `api: go` vs `api: python` labels aligned JSON cases.
The opt-in guest-build workflow performs both paths with the exact fresh AOT and
writes their individual JSON/waterfall artifacts and paired comparison.
`python benchmarks/compare_baselines.py go.json python.json` rejects differing
source/platform, fixture/sampling settings, sample counts or guest/runtime hashes
before rendering equivalent cases. It is informational CI, not a
mandatory benchmark gate. Do not compare different runners as a language ratio.

### Python consumer regression benchmark

Use an installed release wheel and PyMySQL in an isolated environment. Run locally
or on a supported CI runner (macOS 15+ arm64 or Ubuntu 24.04 x86_64):

```sh
python3 -m venv /tmp/mariamem-baseline
/tmp/mariamem-baseline/bin/python -m pip install /path/to/mariamem-0.1.0-PLATFORM.whl pymysql
unset PYTHONPATH MARIAMEM_NATIVE_DIR
/tmp/mariamem-baseline/bin/python scripts/verify.py bench isolation \
  --runs 10 --warmup 1 --workers 1 4 8 --rows 1000 --queries 100
```

`isolation_baseline.py` uses the wheel runtime without checkout imports; an
explicit native override is permitted and recorded. JSON records harness commit
(and dirty state), installed package origin/version, native manifest identity,
actual MariaDB version, settings, warmup/measurement raw observations and p50/p95
(linear interpolation). Generated results stay in ignored `benchmarks/results/`;
use `--json /external/path.json` to retain history elsewhere. No timing threshold
is a pass/fail gate. Failures preserve partial samples with `completed: false`.

Cases are Start→first SELECT, cold Snapshot after InnoDB schema/seed/commit and
disconnect, prepared Fork→connect→first verified COUNT at concurrency 1/4/8,
steady SELECT 1, and SELECT 1 through two simultaneous independent sessions.
Fork is the primary metric: group ready-wall and per-DB latencies are retained,
with separate p50/p95. Snapshot preparation/seed is excluded from Snapshot timing
and parallel-fork timing; phases prepare separate templates. Regression queries
retain each timing; multi-client checks verify session-variable isolation.

Cost collection uses `ps` RSS and cumulative CPU for descendant host/runtime
processes, excluding the Python parent and sampling `ps`. JSON keeps every sample
and collection duration. Peak RSS means **sampled peak**, not exact peak. Ready
incremental RSS subtracts the pre-batch baseline and divides by DB count; this is
not unique physical allocation (shared pages may be counted repeatedly). CPU is
a sampled observed delta, not complete runtime CPU: fast exits and unsampled
startup/exit work are missed, and `ps` time precision varies (Linux can be coarse). Rare PID reuse can alias
CPU observations within a trial. Python process CPU
is recorded separately for the complete lifecycle including cleanup/hold/sampling.
Runtime CPU observations stop before batch cleanup. Sampler failures are recorded;
missing observations yield null rather than fabricated CPU values.

Snapshot-only CPU/RSS are currently unavailable (null): the source exists before
that boundary and exits during Snapshot, making reaped-child CPU attribution
unreliable. This measurement limitation is explicit rather than estimating cost.
Sampling perturbs latency; compare with identical interval/hold settings. Use
`--runs 1 --warmup 0 --rows 10 --queries 5` for an implementation smoke, not a
statistically useful baseline. Testcontainers comparison and profiling come next;
this harness does not select or optimize an isolation architecture.

## Opt-in lifecycle waterfall

With a wheel built from the instrumented source (including the matching Go host),
add `--stage-timing` to `bench isolation`. The installed runtime/guest may be the
unchanged v0.1 artifacts; record the native manifest and host hash for comparison.
A published pre-instrumentation wheel cannot supply these traces and fails clearly
when stage timing is requested. No guest/Wasm rebuild is needed for host timing.

```sh
/path/to/instrumented-venv/bin/python scripts/verify.py bench isolation \
  --stage-timing --runs 20 --warmup 2 --workers 1 4 8 --rows 1000
```

`MARIAMEM_TIMING_DIR` is an internal benchmark diagnostic switch, not a public
API. The harness creates a temporary directory, reads structured per-host
startup/snapshot records, and retains raw monotonic nanosecond offsets in JSON.
Without the switch the host does not create traces. Diagnostic write errors do
not change database behavior; a benchmark requesting absent traces fails.

The JSON `stage_timings` and `stage_summary` have separate nested clock scopes:

- **caller:** Start/Fork return, client handshake, first successful SQL.
- **python_startup:** native validation, snapshot validation, wrapper temporary
  files, host spawn, host control ready.
- **host startup:** artifact/snapshot validation, transfer directory preparation,
  Wasmer command/pipes preparation, process spawn, guest API v2 ready, wire listener.
- **host snapshot:** preconditions/destination, sessions drained, export ack,
  guest process termination, snapshot publish (copy/inventory/hash/commit marker).

Each stage is the difference between consecutive offsets in that scope. Host
startup is nested within Python's host-control wait; neither scope is additive
with the caller's startup total. Do not sum p50/p95 columns into a synthetic total.
Different scopes have independent zero points; absolute alignment is not inferred.

For a freshly rebuilt instrumented guest, use `--guest-stage-timing` (implies
`--stage-timing` and rejects missing guest records). The additional **guest**
clock scope records main entry, restore copy begin/end, open preparation,
`mysql_server_init()` begin/end, bootstrap connection/schema completion, and
ready preparation. Restore is the actual `/snapshot-in/data` → `/mariadb` copy;
Start records the same boundaries with no restore copy. Server initialization
includes MariaDB/InnoDB; individual InnoDB internals are not observed.

`startup_envelope / outside_recorded_guest_interval` subtracts the measured
guest main→ready-prepared duration from the measured host spawn-return→ready
wait for each instance. It includes pre-main Wasmer/AOT/WASIX/CRT work and C/C++
static constructors, diagnostic
file writing, ready delivery and scheduling. It is **not** an exact Wasmer
initialization timer or proof that runtime initialization is the whole residual.
There is no structured Wasmer-initialized boundary available in the current
unmodified runtime. Independent clock origins are never aligned.

The opt-in guest writes a small JSON file in the existing transfer mount before
sending the unchanged ready reply. It adds no SQL or protocol messages and never
changes startup success on diagnostic I/O failure. The host reads it after wire
listener readiness. Existing host-only timing works with older guest artifacts.

For CI measurement, manually dispatch `guest-build-boundary.yml` with
`lifecycle_measurement=true` on the exact pushed commit. It rebuilds Linux WASM,
verifies the exact macOS AOT handoff, installs the matching wheel in a temporary
venv, then measures 20 samples + 2 warmups, 1/4/8 forks and 1000-row preparation.
The `guest-startup-stages-<sha>` Actions artifact contains raw JSON, a Markdown
waterfall and AOT provenance; the job summary contains the same table. Nothing
is published. Submit and hand off; do not poll the guest build.

`python benchmarks/stage_report.py <result.json>` renders an existing result.
Raw results remain ignored. Measurements from a different CI machine/toolchain
must not be interpreted as a controlled speed comparison with local baselines.

Snapshot export ack likewise combines MariaDB shutdown and
guest filesystem export; host publish combines materialization and verification.
CPU/RSS stay correlated by trial and host PID; no per-stage CPU attribution is
claimed. Benchmark reads of host traces occur after the first-SQL timestamp, but may still
perturb concurrent peers; Python records a few additional clock reads and hosts
write one small file per lifecycle operation. This is measurement instrumentation,
not a logging framework or an optimization.

## MariaDB initialization attribution (architecture probe)

Build a matching guest with the canonical Linux WASM → product-platform AOT
path. An old release guest cannot supply these additional markers. Go remains
the canonical core benchmark; no Python consumer or release artifact rebuild is
needed for this probe.

```sh
python3 scripts/verify.py bench go-isolation --native-dir build/guest-aot \
  --init-diagnostics --memory-diagnostics --runs 20 --warmup 2 \
  --workers 1 4 8 --rows 1000 --json benchmarks/results/init-1000.json
python3 benchmarks/init_report.py benchmarks/results/init-1000.json
```

`--init-diagnostics` requests bounded embedded-server/InnoDB markers, OS process
and current-thread CPU clocks, logical POSIX file I/O, wrapped allocator balance
and request totals, successful thread creates, and WASM linear-memory capacity.
`--memory-diagnostics` collects post-ready `vmmap -summary` / `ps -M` on macOS,
or `/proc` mappings/PSS/private pages/status/thread inventory on Ubuntu, once
per case. Unavailable diagnostics remain explicit rather than guessed values.
They run after first SQL and cost sampling; extra diagnostic duration/self CPU
are recorded. Whole-lifecycle wall/runner CPU includes that work on those trials.
Retained mapping text also increases the benchmark runner's own memory footprint.

These are diagnostic observations, not exclusive allocations: wrapped C heap
balance excludes unwrapped allocations and may include frees of pre-enable
allocations. Linear-memory capacity is neither resident memory nor memory used
by MariaDB. OS RSS may count shared pages repeatedly. I/O is through the WASIX
filesystem, not host disk activity; libc-internal stdio and mmap are blind spots.
CPU and summed I/O durations can overlap threads; do not subtract them from wall
time and label the remainder as waiting.

The disposable source-text validation-reuse probe was retired when typed,
single-startup artifact identity ownership entered the Go production path.
Its historical measurements remain in `mariadb-init-investigation.md` and the
experiment branch reports; they describe the earlier implementation. Current
benchmarks exercise production validation, including all required native hashes,
sidecar checks, mutation checks and snapshot inventory validation.

Dispatch `guest-build-boundary.yml` with `initialization_measurement=true` for
macOS 15 arm64 and Ubuntu 24.04 x86_64 observations: one common instrumented
WASM, target-specific AOT, 20 measured trials / two warmups at ×1/4/8, 1,000 and
100,000 rows and diagnostics-off control. Results,
raw samples, mapping/thread text and AOT provenance are uploaded as
`initialization-<platform>-<commit>`. No performance gates or release operations
run. Submit this long-running workflow and hand off without polling it.

## Same-run Go / Testcontainers practical comparison

The maintained Go comparison uses `python3 scripts/verify.py bench competitive
--native-dir /path/to/verified/native` on Ubuntu 24.04 x86_64 with Docker.
Use `guest-build-boundary.yml` with `competitive_baseline=true` for same-run CI,
immutable WASM/AOT reuse, digest-pinned official MariaDB and raw artifacts.
See [methodology/results](testcontainers-comparison.md). Docker belongs only to
this competitor measurement, not mariamem's canonical build/release path.

For the production ×1/4/8/16 memory/CPU envelope and the separate one-DB,
16-session readiness probe, use `python3 scripts/verify.py bench envelope
--native-dir /path/to/native --runs 20 --warmup 1
--json benchmarks/results/init-memory-envelope.json` or dispatch
`guest-build-boundary.yml` with `memory_envelope=true`. See
[memory/session measurement contract](memory-session-envelope.md).
Failures are retained as evidence; no performance threshold or tuning is applied.

### Final v0.2 verification and fixed-reference acceptance

See [two-worker-verification.md](two-worker-verification.md) for the bounded
verification change, paired hosted regression procedure and final diagnostics-OFF
30-trial local p95 <500 ms acceptance. Hosted runner allocation is not the absolute
performance gate.

## v0.4 architecture baseline

The [v0.4 baseline](v04-baseline.md) measures released v0.3.0 on the fixed local
M1 reference without product changes. `v04_baseline.py` reuses the canonical Go
fixture and OS resource helper for 30 independent startup trials, ×1/4/8/16
resource scaling, and a separate five-trial attribution pass. `v04_orm.py` calls
the existing SQLAlchemy dogfood CRUD case with fresh Start and prepared Fork.
Run them sequentially; suite totals include prepared setup and all teardown.
`v04_report.py` renders the report and retains comparable observations in
`v04-baseline-values.json`. These are comparison baselines, not performance gates
or a decision about the next architecture.

## Current v0.4 direct-link reference

[Canonical production direct-link baseline](v04-direct-link-baseline.md) supersedes
selected-bundle/native-image spike numbers for ordinary Go. Use
`v04_candidate.py --runs 30 --scaling-runs 10` without `--native-dir`, and choose any additional consumer suite only for a concrete changed boundary. Clear native/runtime
overrides rather than setting an empty Python native path. `v04_direct_link_report.py`
records p50/p95 comparisons, RSS and historical physical-footprint boundaries,
raw checksums and retained post-Close footprint. `--fresh-resources-only` is a
separate Start observation; it must not replace prepared scaling.

Normal acceptance and focused handwritten/runtime race tests precede measurement.
The full generated guest is not Go race-detector clean; the documented v0.4 scope
retains the diagnostic/evidence without suppression. The
v0.4.2 memory-contract gate, v0.4.3 product comparison and v0.5 guest/toolchain
race census were follow-ups at the time; see the [shared-memory evidence limits](../docs/decisions/shared-memory-evidence-limits.md) for the retained decision. The full
race diagnostic is not a v0.4 release gate; observed races are not called harmless.

## v0.4.3 closeout

The [characterization](v043-characterization.md) separates prepared-file OS CoW,
Fork integrity validation, Snapshot export and recurring query reads. The
release baseline uses the unchanged `v04_candidate.py` public 1000-row scenario:
30 startup trials and one measurement per parallel size 1/4/8/16, after existing
warmups. This is a bounded final baseline, not another ORM/crossover campaign.
Run no other performance benchmark on the same machine during this campaign.
Historical Wasmer comparisons require historical tags; current selectors reject
legacy inputs. `v04_orm.py` is an old v0.3 harness, not a current release gate.

[Final v0.4.3 baseline and compact evidence](v043-release-baseline.md).

## Historical compact result checks

These commands verify saved statistics and hashes without rerunning databases:

```sh
python3 benchmarks/v060-latency-evidence/analyze.py --check
python3 benchmarks/modelcase/check_results.py --check --results benchmarks/modelcase/results
python3 benchmarks/modelcase/check_results.py --check --results benchmarks/modelcase/shared-read-results
```

Reproduction uses each report's pinned source. A new run is a new cohort;
historical observations do not qualify current main.

## Retained evidence budget

Normal source checks run `scripts/check_benchmark_evidence.py` for every scope.
New or changed evidence is limited to 256 KiB per file, 1 MiB and 50 files per
change, counting the complete changed files without subtracting deletions.
Cumulative evidence counts and bytes cannot exceed the immutable Issue213
migration baseline; `docs/reviews/` and `docs/benchmarks/` have separate caps so
moving payloads there cannot evade review. Existing oversized blobs are allowed
only at their original path and identity. Maintained baseline code/inputs are
classified separately; unknown files count until reviewed. Preserve necessary
samples and failures: an exceptional retention need requires an explicit policy
change, not truncating observations. Lower caps after cleanup. See the script's
fixed baseline SHA and constants; the baseline is Git history, not a new dump.
