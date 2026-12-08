# AGENTS.md

Start with `docs/README.md` for current guides and `docs/development.md` for
verification and handoff. Before planning substantial changes, read the owning
Issue and relevant ADRs in `docs/decisions/`. Distinguish published releases
from changes on `main` by comparing with the published tag. Check commands and claims against the current files,
workflow or tests before using them in a handoff.

`docs/history/README.md`, old release notes, reviews and benchmark reports are
historical evidence, not current instructions or acceptance. Do not present
old commands, runtime options or pending items as current in a handoff. For a
historical decision or an explicitly requested reproduction, retain the
record's source commit or tag and its original scope.

Development cycle:

Explore → Challenge → Human decision → Implement → Verify

Do not mix architectural exploration and full implementation in one task unless
explicitly requested.

Use small spikes to reduce uncertainty before expensive architectural changes.

Before an investigation, record one decision/question, finite evidence and exit
conditions, workload/environment, active-work/tooling/heavy-CI budgets and an
inconclusive exit in its existing Issue or plan. Unless otherwise agreed, an
initial spike has 2 hours active work, including at most 30 minutes of measurement
tooling, and at most 2 heavy CI submissions. These are ceilings, not targets.
Do not turn measurement-tool limitations into new mandatory prerequisites.
At a budget boundary, report evidence, uncertainty, options and the cost of
continuing; obtain agreement before expanding scope/budget. Ordinary fixes within
the agreed bounds remain autonomous. See `docs/development.md#bounded-investigations`.

Keep investigation tied to its decision:

- Before substantial work, record the user/maintainer outcome, the decision this
  work informs, and finite exit/stop conditions in the parent issue. For
  comparisons, name the targets, conditions and result table before measuring.
- After each spike, answer the original question and recommend adoption,
  rejection or bounded evidence gathering. A successful experiment alone does
  not authorize another experiment; continue autonomously within approved scope.
- When direction changes, reconcile retained, non-applicable and replaced
  conditions, dependencies and exit criteria before adding work. Keep current
  status and remaining work at the top of the parent issue; link history below.

Use `docs/development.md#decision-driven-investigation` for the proportional
workflow. Reuse existing records; this adds no approval gate to authorized work.

Mechanical verification belongs in deterministic scripts and CI where possible.

Judge completion against the requested scope. Obtain agreement before reducing
that scope. Report confirmed results and unfinished work accurately.
See `docs/development.md#scope-and-completion`.
Investigation and review reports state the conclusion to the original question,
an evidence-based recommendation, and conditions for proceeding; when no judgment
is possible, state the missing evidence and the concrete work and cost to obtain it.

Before moving a PR from Draft/WIP to Ready, opening it as Ready, or requesting
Human Review, complete `docs/development.md#preparing-a-pr-for-review`: inspect
the final base-to-head diff, reduce new/revised evidence, verify retained records
and refresh the PR body/checklist. Repeat affected checks when results change.
Do not leave raw CI logs, full REST responses or duplicated metadata for the
reviewer to clean up. This author task adds no approval or heavy-CI gate.

Human Review opens with one decision needed now, a short recommendation and its
decisive reason, plus the strongest material objection and your assessment when
one exists. Do not repeat the rationale; link technical evidence and remaining
conditions afterward. Keep candidate adoption separate from later release approval.
Use no fixed length: the opening must explain what to decide, why, and the main
concern. Codex recommends; the Human decides and explores the evidence as PO.
Use the scalable format in `docs/development.md#human-review-recommendations`.
Keep approved product direction in `docs/decisions/` and track open work in
Issues and Milestones. Do not maintain a second progress list in the docs. After transferring decision-relevant facts, delete
obsolete reviews and raw evidence under `docs/decisions/evidence-retention.md`.
Retained historical records keep their original evidence and decision context.
Milestone/gate reviews follow the repository `review` skill
(`.agents/skills/review/SKILL.md`; Pi `/skill:review`, Codex `$review`), which
pins the artifact SHA, cross-checks prior acceptance conditions and checks
whether existing CI can detect each candidate gap.

Git source identity must be checked before builds/benchmarks. A 40-character SHA
and the first `ls-remote refs/tags/...` row do not prove commit identity. Use
`scripts/git_identity.py` and named `source_commit` / `tag_object_sha` fields;
release-baseline pins belong in `release/baselines/`. See
`docs/development.md#git-source-identity`. Do not hand-copy a tag object into a
candidate/source-commit field.

Use `docs/development.md#local-verification` to choose the canonical check for
the changed boundary; release acceptance and benchmarks are separate.

Keep verification proportional to the changed boundary. For experiment-workspace
skill/helper/docs/tests changes, run the relevant helper tests, skill validation,
touched Python tooling checks, affected public-source/boundary checks, and clean
diff/status checks. Do not run full `verify.py check`, Go runtime integration,
SQLAlchemy/GORM, Snapshot/Fork runtime acceptance, or broad release acceptance
unless a focused check identifies a concrete reason to expand scope. Before
expanding, explain the exact dependency from the changed files to that subsystem.

For documentation-only changes, inspect wording, references and diff/status;
do not rebuild or test unchanged runtime code. Report pre-existing user changes
separately rather than removing them to claim a clean checkout. This scope rule
does not weaken runtime-change or release gates when those boundaries are changed
or a release is explicitly requested.

Release CI responsibility and handoff:

The human decision is "release this candidate". Codex submits the exact candidate
to Release CI and hands off; CI owns build, acceptance, and guard evaluation.
The intended publication path is NOT READY → stop; READY → tag, publish, and
post-publication smoke. Starting that release workflow is the publication
approval for the transaction; there must be no second approval gate after READY.
The workflow defaults to `operation=verify` (no publication). Explicitly selecting
`operation=release` authorizes READY → exact tag, release, and public smoke.
Normal operations are only `verify` and `release`. CI automatically selects
valid exact-SHA READY reuse or full qualification in the same run; a preceding
verify is optional, never a required release step. Recovery modes/run IDs are
advanced overrides, not part of the normal human ceremony.

Codex submits work to CI; it does not supervise CI. After successful submission,
return the run URL, candidate SHA, and operation, then stop. Do not poll, wait, or
report elapsed build time. Re-enter only for a human status request, requested
failure/NOT READY diagnosis, or an unexpected engineering decision.

For open PR Development checks (`check.yml`), do not poll CI from inside the
agent loop; use the local event-driven one-shot watcher
`scripts/resume_after_ci.py` (see `docs/resume-after-ci.md`) to report a
specific PR run and head SHA back on completion. This watcher is only for PR
checks and does not replace Release CI handoff.

For an explicitly versioned release request, use the repository-local
`.agents/skills/release/SKILL.md` (`$release vX.Y.Z-alpha.N`). It prepares and
submits the existing workflow; it never chooses the release version.

Architecture experiments use `experiment/<short-purpose>` branches (for
example `experiment/wasix-continuation` or `experiment/storage-overlay`). Main
remains the stable product/measurement baseline: production behavior,
instrumentation, benchmarks, diagnostics, analysis and low-risk tooling.
Exploratory engine patches, runtime/VFS changes, cloning and disposable
prototypes belong on experiment branches, which are not assumed merge-ready.
Before integration, summarize hypothesis, correctness, benchmark results,
semantic differences, platform limits, upstream patches and the decision
(reject / continue / integrate). Integrate the smallest production-quality
change rather than blindly merging exploratory history.

Keep `guest/source.patch` canonical. Temporary guest changes belong in
`guest/experimental.patch` on the experiment branch; preparation records it
separately and release provenance rejects it. See `docs/development.md` for
measurement artifact reuse and experiment preparation.
