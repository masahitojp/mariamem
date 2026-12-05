---
name: release
description: Prepare and submit a mariamem release when the human explicitly requests a versioned release; never choose the version.
---

# Release mariamem

Read `AGENTS.md` and `docs/releasing.md` from the repository root. They own
release policy; this skill only prepares and hands off. Use the release Issue
for candidate-specific scope, not as authorization to publish.

The current normal contract is `generated-go-v1`: ordinary direct-linked Go
source/module, macOS arm64 and Ubuntu24.04 x86_64 host-only wheels, common GPL
corresponding source, provenance/notices and SHA256SUMS. WASM is a build
intermediate. Do not prepare Wasmer AOT/native bundles for this default path.
Legacy runtime fallback is retired; historical reference tooling is not a supported runtime. Verify mode is publication-free and available for
an explicitly requested exact-SHA CI audit; it does not authorize release mode.

For a [reviewed Go release pair](../../../docs/releasing.md#go-mariadb-12-module),
identify both tag names and the exact source at handoff; one normal `release`
submission covers both. Never invent the fixed version, dispatch a second
workflow on success, or treat candidate preparation as publication approval.

Require an explicit human version, e.g. `release v0.1.0-alpha.5`. Missing version
means stop and request it; never infer, choose, or recommend a next version.
The request authorizes preparation, commit, push, and release workflow dispatch
as one transaction. Do not ask for a second publication approval.

Use a Python environment with `pytest` and `PyMySQL` for preparation commands.
Check these before submit; create an ignored or temporary venv if needed. Do not
modify the global Python installation. Release CI owns Go1.26.11 compilation and
runtime qualification; local preparation does not require a Go build.

1. Before edits, run `python scripts/release_prepare.py preflight <version>`.
   Stop on unmet release-policy prerequisites. This checks project-supported version syntax, clean tree,
   main/origin identity, fast-forward remote history, and unused tag/release.
   Inspect any unpushed history; include only history belonging to this release,
   never silently include unrelated commits. Do not reset/discard dirty changes.
2. Update only the five semantic components in `python/mariamem/_version.py`
   to the supplied version. Derive Python spelling using that module, not a
   second editable version field. Update current-release examples in `README.md`,
   `docs/go.md`, `docs/python.md`, and the intro of `docs/releasing.md`;
   preserve historical records/evidence. Existing `check_version.py` owns checks.
3. Prepare tracked `release/NOTES-<stage>.<serial>.md` for prereleases or
   `release/NOTES-vX.Y.Z.md` for stable releases, with a heading containing the
   exact requested tag. Follow the [release-note format](../../../docs/releasing.md#release-notes-and-usage-reconciliation):
   put new features first, describe fixes and compatibility separately when
   relevant, and keep internal changes out of the feature list. Omit empty
   sections. Summarize actual changes; do not invent product/performance claims.
4. Run `<venv>/bin/python scripts/release_prepare.py submit <version>`. It restricts the
   diff to preparation files, invokes the focused `release_preparation_checks.py`
   without local Go compilation or runtime qualification, and commits that
   explicit file set when preparation is needed, pushes normally, verifies exact
   remote source SHA, and dispatches existing Release CI once with
   `mode=auto`, `operation=release`. An already-prepared clean candidate is valid;
   do not create a new commit just to submit it. CI automatically reuses valid
   exact-SHA READY/artifacts or performs full qualification in that same run.
   A reviewed `release/runtime-validation.json` may authenticate unchanged runtime
   inputs against pinned both-platform `runtime-qualification-v1` evidence.
   Intent version2 is required; historical Product receipts are never relabelled.
   Submit validates it before push; CI validates it before build and in the guards. Missing/invalid
   evidence stops instead of triggering duplicate runtime qualification. This
   reuses runtime evidence only: exact final-version artifacts, external consumers,
   licenses/source/provenance and public smoke remain required. Report tested
   runtime basis separately from the final source SHA.
   Do not require a preliminary verify dispatch or choose recovery run IDs.
   `submit <version> --operation verify` is an optional publication-free audit,
   not a prerequisite for release. Local preparation checks do not replace CI.
   If failure is confirmed to precede workflow dispatch, repair routine local
   environment problems and retry under the existing release authorization.
   Preserve preparation changes and inspect commit/push state before retrying.
   Stop on policy/acceptance failures or ambiguous dispatch status; never
   force-push or retry a possibly submitted run.
5. Once submit succeeds, immediately report the returned version, candidate SHA,
   operation and workflow URL. Do not poll, wait, or supervise CI. The initial
   release request is the only publication approval, including READY reuse.

Do not build artifacts, manage candidate hashes, create tags/releases, upload
assets, use Docker/Tart, or recreate Release CI locally. CI owns build,
acceptance, READY, publication, and public smoke. If submission returns no run
URL despite success, give the workflow page and stop; do not redispatch.

Return:

```text
Release submitted.
Version: <version>
Candidate: <sha>
Operation: release
Workflow: <url>

CI now owns build, acceptance, publication, and public smoke.
If it fails, invoke Codex again with that workflow run.
```
