# Report one PR run back to its local Codex session

Run this local, one-shot watcher in a separate terminal. No Actions installation,
CI rerun or change to the PR is required. Use Python 3.11+, authenticated `gh`
with `gh event listen` (checked on 2.106.1), and an installed `codex` with
`exec resume` (CLI syntax checked on 0.174.0). Keep the original worktree and
session available. The watcher reads `session_meta` for **your explicit UUID**
in `${CODEX_HOME:-~/.codex}/sessions`; there is no `--last`, provider fallback
or selection based on the PR branch. Archived/cloud sessions are not supported.

For example, from the checkout containing this script, preview the completed
[PR #307 run](https://github.com/masahitojp/mariamem/actions/runs/47490941033):

```sh
python3 scripts/resume_after_ci.py --pr 307 --run 47490941033 \
  --sha 21761aeae00672b48145260be8247bde9194ca26 --session "$SESSION_ID"
```

Set `SESSION_ID` to the UUID of the session **you intend to resume**. For a
running PR substitute its PR number, exact Actions run ID and 40-character
head SHA. An already-completed run returns immediately. Otherwise the watcher
listens to the PR check-suite stream, reads the target again after every attach
(including reconnect), and maps each suite through `actions/runs?check_suite_id=…`.
Each subscription window lasts at most two minutes. If no notification resolves
that run, the watcher rechecks **only the specified run** on timeout and opens a
new window if needed. This covers a silent stream without a human restart.
Stderr identifies whether startup, attachment, an event or the timeout check
found completion. Listener errors other than the timeout are not swallowed.
The run must match the repository, PR association, run ID and head SHA; runs
without that PR association are not eligible. Only `completed` is actionable.
API/authentication errors exit visibly; restart with identical arguments.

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
