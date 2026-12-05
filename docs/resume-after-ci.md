# Report one PR run back to its local Codex session

Run this local, one-shot watcher in a separate terminal. No Actions installation,
CI rerun or change to the PR is required. Use Python 3.11+, authenticated `gh`
with `gh event listen` (checked on 2.106.1), and an installed `codex` with
`exec resume` (CLI syntax checked on 0.174.0). Keep the original worktree and
session available. The watcher reads `session_meta` for **your explicit UUID**
in `${CODEX_HOME:-~/.codex}/sessions`; there is no `--last`, provider fallback
or selection based on the PR branch. Archived/cloud sessions are not supported.

## Choose the run before the PR is merged

Set `PR` to the number of your open PR and `SESSION_ID` to the UUID of the
local Codex session **you intend to resume**. From the checkout containing this
script, list Development checks runs associated with both that PR and its head:

```sh
REPO=masahitojp/mariamem
SHA=$(gh pr view "$PR" -R "$REPO" --json state,headRefOid \
  --jq 'select(.state == "OPEN") | .headRefOid')
gh api -X GET "repos/$REPO/actions/workflows/check.yml/runs" \
  -f event=pull_request -f head_sha="${SHA:?No open PR head found}" --paginate \
  --jq ".workflow_runs[] | select(any(.pull_requests[]; .number == $PR)) | [.id, .status, .html_url] | @tsv"
```

Use the numeric PR number (not a URL). If `SHA` is empty, stop: the PR is not
open or the lookup failed. If no row appears for a newly opened PR, wait for
Actions to register the run and repeat the lookup. Set `RUN_ID` to the ID from
the row you intend to watch; do not substitute the latest run on the branch.

```sh
python3 scripts/resume_after_ci.py --pr "$PR" --run "$RUN_ID" \
  --sha "$SHA" --session "$SESSION_ID"
```

This previews the report **when CI completes**. To deliver it instead, add
`--execute` before starting the watcher. An eligible run that has already
completed is reported immediately. Otherwise the watcher listens to the PR
check-suite stream, reads the target again after every attach
(including reconnect), and maps each suite through `actions/runs?check_suite_id=…`.
Each subscription window lasts at most two minutes. If no notification resolves
that run, the watcher rechecks **only the specified run** on timeout and opens a
new window if needed. This covers a silent stream without a human restart.
Stderr identifies whether startup, attachment, an event or the timeout check
found completion. Listener errors other than the timeout are not swallowed.
The run must match the repository, PR association, run ID and head SHA; runs
without that PR association are not eligible. After merge, the run API can
return `pull_requests: []` even when the PR checks page still links to the run.
The watcher then stops with `Specified run does not match the repository, PR
and SHA`. This is an identity check, **not a CI failure**. Inspect the run in
GitHub for its result; retrying the same empty association will not deliver it.
Only `completed` is actionable. API/authentication errors exit visibly; fix the
error and restart with identical arguments.

The default only prints a shell-quoted preview with cwd, provider, attempt URL,
SHA, conclusion and prompt. To **actually resume**, add `--execute` to the same
watcher invocation, not to the printed Codex command. Use a trusted local Codex
installation and a session not currently handling another turn. The report goes
to the watcher terminal and the specified session. On non-success, evidence is
from that attempt's Jobs API, not the latest attempt or raw logs: earliest
completed failed/timed-out job (job ID breaks ties), failed steps if available,
and a job URL. Cancellation without a failed job is reported as such; a step
name is not a root-cause diagnosis.

Execution reserves `${XDG_STATE_HOME:-~/.local/state}/mariamem/ci-resume/<run>-<attempt>`
before spawning Codex, across sessions/processes using the same state directory.
Dry-run does not reserve it. This intentionally promises **at most once**, not
exactly once: if the process crashes after reservation or Codex fails, the
marker remains; check the terminal/session before any manual recovery. A new
attempt has a new key; start a watcher for it when needed. The watcher does
not retry, repair, push or dispatch CI. It does not replace Release CI handoff.
