# Wasmer and native bundles are retired

**Status: Superseded runtime, not a fallback.** The retirement was integrated
at `11353247d9bfda50d1309fd821dadafb50e45f3c` and shipped in
[v0.4.3](../../release/NOTES-v0.4.3.md).

The maintained runtime is compiled generated Go. We removed live Wasmer/AOT
execution, bundle resolution, downloads and caches, and the separate legacy
packaging and release gates. Keeping both runtimes would have kept a second
setup, verification and publication path even though normal startup no longer
needed it. WASIX and Wasm still participate in guest generation; they do not
imply a Wasmer runtime dependency.

The accepted cost is that callers explicitly selecting a legacy runtime or
bundle must remove the override or use the matching older release. Deprecated
inputs that remain are not runtime selectors. This decision also does not
promise forced termination of non-cooperative generated execution.

Retain the current module/source identity and release guards, the applicable
notices and corresponding-source inputs, and the exact published assets.
Historical Wasmer releases are not amended by this decision. A request for a
second runtime would need a new requirement and evidence that the supported
path cannot meet it; an old Wasmer PASS or workaround is not such a requirement.

The pre-direct-link migration also tried embedding executable images and
materializing a private executable for each Go DB. That was a transitional
packaging path, not a supported alternative: per-DB decode, write and
verification took roughly half a second before process launch in that probe.
Current startup uses the linked Go runtime; do not restore either image materialization or
legacy overrides based on that migration report. The [migration experiment](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/benchmarks/v04-default-runtime-migration.md)
records its original workload, limitations and timings.

The [original Track A review](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/benchmarks/v043-wasmer-retirement.md)
and its [integration review](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/benchmarks/v043-retirement-current.md)
retain the original source, bounded macOS checks, limitations and compact
trial evidence in Git history. They are not current gates or a substitute for
exact-source release acceptance.
