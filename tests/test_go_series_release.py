import json
from pathlib import Path
import sys
import zipfile

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "scripts"))
import generate_go_series as generation
import go_series_release as release

ROOT = Path(__file__).resolve().parents[1]
VERSION = "v0.7.2"
GUEST_SHA = "a" * 64


def test_generation_detects_stale_missing_and_wrong_source_import(tmp_path):
    for source in (*generation.API, *generation.HELPERS):
        target = tmp_path / source
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes((ROOT / source).read_bytes())

    generation.generate(tmp_path, "12", check=False)
    generation.generate(tmp_path, "12", check=True)
    generated = tmp_path / "mariadb12/snapshot.go"
    generated.write_text("stale")
    (tmp_path / "mariadb12/live.go").unlink()
    with pytest.raises(ValueError, match=r"snapshot\.go.*live\.go"):
        generation.generate(tmp_path, "12", check=True)
    (tmp_path / "mariamemtest/http.go").write_text("package mariamemtest\n")
    with pytest.raises(ValueError, match="expected exactly one"):
        generation.generate(tmp_path, "12", check=True)


def put_zip(cache, module, version, files):
    directory = cache / 'cache/download' / module / '@v'
    directory.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(directory / (version + '.zip'), 'w') as archive:
        for file, content in files.items():
            archive.writestr(f'{module}@{version}/{file}', content)


def test_discovery_zip_guest_leak_fails_even_outside_the_dependency_graph(tmp_path):
    put_zip(tmp_path, release.GUEST, 'v0.1.0', {
        'provenance.json': json.dumps({'guest_sha256': GUEST_SHA}),
        'guest_identity.go': f'const compiledGuestSHA256 = "{GUEST_SHA}"',
    })
    put_zip(tmp_path, release.MODULE, VERSION, {'mariamem.go': 'package mariamem'})
    assert release.verify_cache(tmp_path, GUEST_SHA)
    put_zip(tmp_path, release.MODULE, VERSION,
            {'internal/generatedgo/guest_identity.go': 'unwanted guest'})
    with pytest.raises(ValueError, match='unexpected module'):
        release.verify_cache(tmp_path, GUEST_SHA)


def test_fixed_release_leaves_default_tags_outside_the_transaction():
    refs = release.tag_refs(ROOT, 'mariadb12', VERSION)
    assert list(refs)[-1] == 'mariadb12/' + VERSION
    assert VERSION not in refs
    assert not any(tag.startswith('internal/control/') for tag in refs)
    assert release.tag_refs(ROOT, 'default', VERSION)[VERSION] == Path('.')


@pytest.mark.parametrize('matching', [True, False])
def test_partial_publish_checks_internal_commit_before_moving_any_tags(monkeypatch, matching):
    from types import SimpleNamespace
    commit = "1" * 40
    other = "2" * 40
    calls = []
    refs = release.tag_refs(ROOT, 'mariadb12', VERSION)
    first = next(iter(refs))
    already = 'refs/tags/' + first

    def command(args, cwd):
        if args[1] == 'ls-remote':
            return f'{commit if matching else other}\t{already}' if args[-2] == already else ''
        if args[1:] == ['rev-parse', 'HEAD']:
            return commit
        if args[1] == 'rev-parse':
            return 'different-tree' if args[-1].startswith(other) else 'candidate-tree'
        pytest.fail(args)

    monkeypatch.setattr(release, 'command', command)
    monkeypatch.setattr(release, 'require_commit', lambda *args: SimpleNamespace(source_commit=commit))
    monkeypatch.setattr(release.subprocess, 'run', lambda args, **options: calls.append(args))
    if not matching:
        with pytest.raises(ValueError, match='internal tag contents differ'):
            release.ensure_tags(ROOT, 'mariadb12', VERSION, 'user/repo', include_target=True)
        assert not any(args[1] == 'push' for args in calls)
    else:
        release.ensure_tags(ROOT, 'mariadb12', VERSION, 'user/repo', include_target=True)
        pushed = [args[-1] for args in calls if args[1] == 'push']
        assert all(not ref.endswith(':' + already) for ref in pushed)
        assert pushed[-1] == commit + ':refs/tags/mariadb12/' + VERSION
