"""Daily smoke must not accept a missing or skipped LOCAL test."""
import json
from pathlib import Path
import subprocess
import sys

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / 'scripts'))
import verify


@pytest.mark.parametrize('action', ['pass', 'skip', None, 'fail'])
def test_local_infile_smoke_requires_named_test_pass(monkeypatch, action):
    def go_test(command, **options):
        assert command[0:2] == ['go', 'test']
        assert './tests/gointegration' in command
        assert '^TestLoadDataLocalTCP$' in command
        assert '-tags=integration' in command and '-count=1' in command
        package_pass = {'Action': 'pass', 'Package': 'gointegration'}
        events = [package_pass]
        if action is not None:
            events.insert(0, {'Action': action, 'Test': 'TestLoadDataLocalTCP'})
        output = ''.join(json.dumps(row) + '\n' for row in events)
        return subprocess.CompletedProcess(command, int(action == 'fail'), stdout=output)

    monkeypatch.setattr(verify, 'observed_run', go_test)
    if action == 'pass':
        verify.require_local_infile_smoke({})
    elif action == 'fail':
        with pytest.raises(subprocess.CalledProcessError):
            verify.require_local_infile_smoke({})
    else:
        with pytest.raises(ValueError, match='missing or skipped'):
            verify.require_local_infile_smoke({})
