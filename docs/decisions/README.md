# Why the system works this way

For instructions use the [user and maintainer guides](../README.md). Read a
decision record when you need its rationale, alternatives or limits. An
approval to try a candidate is not proof it shipped; check the
[published release](https://github.com/masahitojp/mariamem/releases) for that tag.

| Question | Decision and applicability |
| --- | --- |
| What does a Snapshot own? When is a Fork slot free? | [Process-local baselines](snapshot-product-contract.md), [finite Fork capacity](issue53-fork-limit-adoption.md) and [cleanup ownership](database-cleanup-ownership.md) govern the database lifetime. Persisting a Snapshot for later load is not a supported alternative. |
| Which SQL routines and client paths can a test rely on? | [Routine support](routine-support-scope.md) and [scoped routing](connection-routing-contract.md) explain the boundaries. The [accepted prepared-client failures](prepared-consumer-exceptions.md) are still checked; the old phase status in that hash-bound decision is historical. Use [current compatibility](../compatibility.md) for driver versions and symptoms. |
| Why not use a different runtime, memory policy or platform check? | [Wasmer was retired](wasmer-retirement.md); it is not a fallback. The [smaller default buffer pool](buffer-pool-default.md) and [two host-runtime optimizations](runtime-cost-probes.md) were not adopted. [macOS platform checking](macos-platform-check.md) caches success, not failures. |
| What happens when a client vanishes mid-response or mid-`LOCAL` upload? | [Abandoned responses](abandoned-response-retirement.md) retire only that session; the instance is poisoned only if the worker cannot retire by its deadline. |
| What did the shared-memory checks establish? | The [accepted verification limit](shared-memory-evidence-limits.md) distinguishes the tested cases from the unverified purge ordering assumption. |
| Which MariaDB LTS series should the default and fixed packages follow? | [MariaDB series and distribution](mariadb-series.md) explains the support window and migration order. |
| What governs guest inputs and evidence? | [Patch ownership](guest-patch-management.md) and [evidence retention](evidence-retention.md) are maintainer policies. For actual inputs use the pinned manifests and [release guide](../releasing.md). |
| Why do older records describe different wire limits or pending features? | The [retired Go handler](legacy-go-wire-scope.md), [prepared Django deferral](d1-v060-deferral.md) and [past release scope](https://github.com/masahitojp/mariamem/blob/541db12ce0da1d19263c0744145910179b3afdea/docs/decisions/v060-release-scope.md) describe decisions for those implementations or releases. They are not today's command list, roadmap or release checklist. |

Other records in this directory retain the scope of their original decision.
Use the [history index](../history/README.md) for source-pinned comparisons and
reviews. A rejected option belongs with the reason for rejecting it, not on a
list of work waiting to be implemented.
