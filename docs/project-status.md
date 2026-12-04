# mariamem project status

This page tracks the published release, what is on `main` but not published,
and continuing maintainer decisions. GitHub issues own open work; historical
results stay in [History](history/README.md) under their original source and
conditions.

## Current published release

[v0.7.1](https://github.com/masahitojp/mariamem/releases/tag/v0.7.1) was published
on 2026-11-26 with MariaDB 12.3.4 and the native-wire runtime. It includes
non-consuming snapshots and Snapshot cancellation and cleanup fixes. Read the
[release notes](../release/NOTES-v0.7.1.md) for the shipped features and scope.

- Release source commit `e00b3ec41f9c5d4ca3f85db4ff73198dbf3613e9`;
  annotated tag object `ab8e02f58019b5f06d749d84ff84f74a6baa3028`.
- [Release CI 45850395073](https://github.com/masahitojp/mariamem/actions/runs/45850395073)
  succeeded on that source, including publication and PyPI smoke. This is not
  evidence for later commits or other platform/driver combinations.
- The normal Python package is [on PyPI](https://pypi.org/project/mariamem/0.7.1/).
  [Installation](../README.md#installation) distinguishes PyPI wheels, the
  additional Ubuntu wheel on GitHub, and Go module use.

## Next release candidate

`main` still uses MariaDB 12.3.4. Since v0.7.1 it has added startup `sql_mode`,
separated the generated guest from the root Go module ZIP, and added standard
engine-independent statistics tables to Fresh bootstrap. It has also fixed
WASI input-reader disposal. These are integrated changes, not claims about
published v0.7.1 artifacts. See the [current source architecture](v04-generated-go-architecture.md).

The maintainer selected **v0.8.0** for preparation, but publication is on hold
until the [documentation inventory and corrections](https://github.com/masahitojp/mariamem/issues/303)
are reflected in a new final candidate. The earlier local preparation and its
checks do not qualify that future commit. See [#290](https://github.com/masahitojp/mariamem/issues/290)
for the ordered publication plan and the exact candidate when selected.

## MariaDB series and distribution

The root Go module and the default `mariamem` Python package follow the latest
supported MariaDB LTS. Only 12 is offered now. The direction is to offer roughly
the two most recent LTS series and maintain each offered series for its upstream
LTS maintenance period. It is not a hard cap during overlapping maintenance,
retroactive support for older releases, support for previews, or a commitment
to run two engine series in one process.

- Go keeps its existing root import. A versioned dependency provides its selected
  guest; the root ZIP is guest-free in the new distribution. The
  `github.com/masahitojp/mariamem/mariadb12` module is the fixed-series path
  ([#276](https://github.com/masahitojp/mariamem/issues/276)). The root release
  comes first. Verify the public Go proxy serves the guest-free root at
  `@latest` before publishing the fixed-series tag ([#290](https://github.com/masahitojp/mariamem/issues/290)).
- The planned Python fixed distribution is `mariamem-mariadb12`, imported as
  `mariamem_mariadb12` ([#289](https://github.com/masahitojp/mariamem/issues/289)).
  It is not yet available. Wheels must contain their own series' host.
- Provide the fixed 12 paths before moving the defaults to 13. Announce a
  migration path; use a minor update for the default-series change if still on
  0.x. Series-specific fixes may publish separately under the shared version
  scheme. [#291](https://github.com/masahitojp/mariamem/issues/291) tracks that
  transition; no MariaDB 13 release is approved here.

<a id="v060--dogfood-and-fixture-ergonomics"></a>
<a id="adopted-ownership-optimization--unreleased"></a>
<a id="prepared-p6-canonical-ownership--complete-adopted-on-main"></a>

## Product contract

mariamem reduces setup and cleanup for tests that need a real MariaDB. It is a
local test endpoint, not a persistent service or a security boundary. Prefer
explicit ownership and opt-in integration with existing test runners.

Prepare schema and seed once per worker or process, then Fork independent
mutable databases. Snapshot is process-local, with no public save/load.
By default, successful capture consumes its source; rejected preconditions
preserve it. With the supported opt-in Keep mode, the source and its idle
sessions survive. Closing the baseline prevents new children without closing
already started children. [Snapshot ownership](decisions/snapshot-product-contract.md)
and [Fork limits](decisions/issue53-fork-limit-adoption.md) own those contracts.

Python manages one host per independent root lineage; Go runs in the caller's
process. TCP is the default. Go can opt in to a same-process connection through
`DialContext`; the live endpoint still uses TCP. Credentials are placeholders,
not authentication. See [Go](go.md), [Python](python.md), and [Live](live.md).

## Supported scope and limitations

Go requires 1.26.0 or later; Python requires 3.11 or later. Build and
forward-compatibility pins are tracked in [Go compatibility](go-compatibility.md).
Use [installation](../README.md#installation) for platform and wheel details.

See the [wire and driver limits](compatibility.md), including the two named
Oracle Connector/Python exceptions, and the [Django guide](django-testing.md).
These are bounded compatibility claims, not MySQL parity. Full generated
execution is not Go race-detector clean. Neither the API nor the release checks
promise forced reclamation of a hung guest, immediate RSS reduction on Close,
or a workload-independent speedup.

## Current work tracking

- [#303](https://github.com/masahitojp/mariamem/issues/303): align user-facing
  documentation and the checks that consume it before preparing the release.
- [#290](https://github.com/masahitojp/mariamem/issues/290),
  [#289](https://github.com/masahitojp/mariamem/issues/289), and
  [#291](https://github.com/masahitojp/mariamem/issues/291): fixed-series
  distribution and the later default-series transition.
- [#162](https://github.com/masahitojp/mariamem/issues/162) and
  [#271](https://github.com/masahitojp/mariamem/issues/271) remain open and
  labelled `not-reproduced`. The recorded finite checks did not reproduce the
  reported behavior; that is neither a fix nor a new release requirement.
- [#143](https://github.com/masahitojp/mariamem/issues/143) remains on hold;
  [#164](https://github.com/masahitojp/mariamem/issues/164) tracks measurements
  during a separately approved LTS update. See [open issues](https://github.com/masahitojp/mariamem/issues)
  for other work and the current decision on each item.

## CI ownership

Use [local verification](development.md#local-verification) for the changed
boundary; a documentation change does not justify rebuilding the runtime.
[Release CI](releasing.md) owns qualification, publication, and public smoke
for the exact submitted source. Candidate preparation is not a new release
approval or an acceptance result.

<a id="additional-062-distribution-169"></a>
<a id="crc32c-optimization--main-adoption-approved-unreleased"></a>
<a id="historical-benchmark-reports-retained-2026-11-14"></a>

## Historical decisions and evidence

Use the [history index](history/README.md) for dated release, adoption, and
measurement records. Their exact source, scope, and failure results remain
historical. A recorded PASS does not qualify later main or a new release.
