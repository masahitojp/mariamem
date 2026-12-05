import io
import json
import os
from contextlib import nullcontext, redirect_stderr, redirect_stdout
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / 'scripts'))
import resume_after_ci as w


class ResumeAfterCI(unittest.TestCase):
    target = w.Target(307, 99, 'f' * 40)
    session = '00000000-0000-4000-8000-000000000001'
    event = {'type': w.EVENT, 'data': {'api_url': f'https://api.github.com/{w.API}/check-suites/42'}}

    def row(self, **changes):
        return dict(dict(id=99, head_sha=self.target.sha, repository={'full_name': w.REPO},
                         pull_requests=[{'number': 307}], check_suite_id=42, status='completed',
                         conclusion='success', run_attempt=2), **changes)

    def test_suite_maps_to_exact_completed_run_only(self):
        for changes in ({'id': 98}, {'head_sha': '0'*40}, {'pull_requests': []},
                        {'repository': {'full_name': 'other/repo'}}, {'check_suite_id': 43},
                        {'status': 'in_progress'}, {}):
            with self.subTest(changes=changes), patch.object(w, 'api', return_value=[
                    {'workflow_runs': [self.row(**changes)]}]) as api:
                self.assertEqual(self.target.from_event(self.event), None if changes else self.row())
                api.assert_called_once_with('actions/runs?check_suite_id=42&per_page=100', pages=True)
        with patch.object(w, 'api') as api:
            for event in ({}, {'type': w.EVENT, 'data': {'api_url': 'https://other/check-suites/42'}}):
                self.assertIsNone(self.target.from_event(event))
            api.assert_not_called()

    def test_reconcile_after_start_and_reattachment(self):
        for ready in w.READY:
            with self.subTest(ready=ready), patch.object(w, 'api', side_effect=[
                    self.row(status='queued'), self.row(status='in_progress'), self.row()]) as api, \
                    patch.object(w, 'listener', return_value=nullcontext(['Listening for events.', ready])):
                self.assertEqual(w.wait(self.target), self.row())
                self.assertEqual([c.args for c in api.call_args_list], [('actions/runs/99',)] * 3)

    def test_stream_ignores_other_run_then_delivers_target(self):
        line = json.dumps(self.event)
        with patch.object(w, 'api', side_effect=[self.row(status='queued'),
                [{'workflow_runs': [self.row(id=98)]}], [{'workflow_runs': [self.row()]}]]) as api, \
                patch.object(w, 'listener', return_value=nullcontext([line, line, line])):
            self.assertEqual(w.wait(self.target), self.row())
            self.assertEqual(api.call_count, 3)  # Exit once; don't consume the repeated notification.

    def test_missing_event_reconciles_and_renews_without_restarting_watcher(self):
        # Each fake gh attaches, emits no event and expires. Only the second
        # timeout sees completion. Use real children to exercise EOF/exit 8.
        with TemporaryDirectory() as d, patch.dict(os.environ, PATH=d):
            gh = Path(d) / 'gh'
            gh.write_text(f'#!{sys.executable}\nimport sys\n'
                          'assert sys.argv[-2:] == ["--timeout", "2m"]\n'
                          'print("Listening for events.", flush=True)\nsys.exit(8)\n')
            gh.chmod(0o700)
            for result in ('success', 'failure'):
                with self.subTest(result=result), redirect_stderr(io.StringIO()) as log, \
                        patch.object(w, 'api', side_effect=[self.row(status='in_progress')]*4
                                     + [self.row(conclusion=result)]) as api:
                    self.assertEqual(w.wait(self.target)['conclusion'], result)
                    self.assertEqual([c.args for c in api.call_args_list], [('actions/runs/99',)] * 5)
                    self.assertIn('Completed via timeout reconciliation', log.getvalue())

    def test_listener_error_is_not_a_timeout(self):
        with TemporaryDirectory() as d, patch.dict(os.environ, PATH=d), \
                patch.object(w, 'api', return_value=self.row(status='queued')) as api:
            gh = Path(d) / 'gh'; gh.write_text('#!/bin/sh\nexit 4\n'); gh.chmod(0o700)
            with self.assertRaisesRegex(RuntimeError, 'exited .4.'):
                w.wait(self.target)
            api.assert_called_once_with('actions/runs/99')

    def test_startup_does_not_subscribe_for_completed_or_mismatched_run(self):
        with patch.object(w, 'listener') as listen:
            with patch.object(w, 'api', return_value=self.row()):
                self.assertEqual(w.wait(self.target), self.row())
            with patch.object(w, 'api', return_value=self.row(head_sha='b'*40)), self.assertRaises(ValueError):
                w.wait(self.target)
            listen.assert_not_called()

    def test_attempt_specific_failure_evidence(self):
        def job(i, end, result):
            return dict(id=i, name=f'job {i}', completed_at=end, conclusion=result, html_url=f'url/{i}',
                        steps=[dict(name='compile', conclusion=result)])
        pages = [{'jobs': [job(1, '01:01', 'cancelled'), job(2, '01:03', 'failure')]},
                 {'jobs': [job(3, '01:02', 'timed_out')]}]
        with patch.object(w, 'api', return_value=pages) as api:
            evidence = w.report(self.row(conclusion='failure'))
            self.assertEqual(evidence['first_failed_job']['url'], 'url/3')
            self.assertEqual(evidence['first_failed_job']['failed_steps'], ['compile'])
            api.assert_called_once_with('actions/runs/99/attempts/2/jobs?per_page=100', pages=True)
        with patch.object(w, 'api', return_value=[{'jobs': []}]):
            self.assertIsNone(w.report(self.row(conclusion='cancelled'))['first_failed_job'])

    def test_exact_local_rollout_id_and_context(self):
        with TemporaryDirectory() as d:
            home = Path(d); directory = home / 'sessions/2026/12/05'; directory.mkdir(parents=True)
            f = directory / f'rollout-date-{self.session}.jsonl'
            def save(sid):
                f.write_text(json.dumps(dict(type='session_meta', payload=dict(id=sid, cwd=d,
                            model_provider='local-provider'))) + '\nnot parsed\n')
            save(self.session)
            self.assertEqual(w.session_context(home, self.session), (home, 'local-provider'))
            save('other')
            with self.assertRaises(ValueError):
                w.session_context(home, self.session)

    def test_dry_run_then_atomic_claim_across_sessions_and_restart(self):
        with TemporaryDirectory() as d, redirect_stdout(io.StringIO()) as preview, \
                patch.object(w.subprocess, 'run') as launch, \
                patch.object(w.subprocess, 'check_output', return_value='[]') as preflight:
            cwd = Path(d); state = cwd / 'state'
            def send(row, execute, sid=self.session):
                w.deliver(row, sid, cwd, 'local-provider', state, execute)
            send(self.row(), False)
            launch.assert_not_called(); preflight.assert_not_called(); self.assertFalse(state.exists())
            self.assertIn('/attempts/2', preview.getvalue())
            send(self.row(), True); send(self.row(), True, 'other-session')
            launch.assert_called_once()
            cmd = launch.call_args.args[0]; self.assertEqual(cmd[:4], ['codex', 'exec', '--sandbox', 'read-only'])
            self.assertEqual(cmd[-3:-1], ['resume', self.session]); self.assertIn('model_provider="local-provider"', cmd)
            self.assertEqual(launch.call_args.kwargs['cwd'], cwd)
            launch.side_effect = subprocess.CalledProcessError(1, 'fake-codex')
            with self.assertRaises(subprocess.CalledProcessError):
                send(self.row(run_attempt=3), True)
            send(self.row(run_attempt=3), True)
            self.assertEqual(launch.call_count, 2)

    def test_refuse_effective_mcp_before_reservation(self):
        with TemporaryDirectory() as d, redirect_stdout(io.StringIO()), \
                patch.object(w.subprocess, 'check_output', return_value='[{"enabled":true}]'), \
                patch.object(w.subprocess, 'run') as launch, self.assertRaises(ValueError):
            w.deliver(self.row(), self.session, Path(d), 'provider', Path(d)/'state', True)
        launch.assert_not_called()
