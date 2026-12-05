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


def test_pair_is_bound_to_reviewed_root_and_explicit_stable_fixed_version(tmp_path, monkeypatch):
    plan = tmp_path/'release/go-series'/f'{VERSION}.json'
    assert release.pair_version(tmp_path, VERSION) == ''
    plan.parent.mkdir(parents=True)
    monkeypatch.setattr(release, 'guest_version', lambda root: '12.3.4')
    plan.write_text('{"mariadb12":"v0.9.0"}')
    assert release.pair_version(tmp_path, VERSION) == 'v0.9.0'
    assert release.pair_version(tmp_path, 'v0.7.3') == ''
    monkeypatch.setattr(release, 'guest_version', lambda root: '13.3.0')
    with pytest.raises(ValueError, match='invalid stable'):
        release.pair_version(tmp_path, VERSION)
    plan.write_text('{"mariadb12":"latest"}')
    with pytest.raises(ValueError):
        release.pair_version(tmp_path, VERSION)


@pytest.mark.parametrize('problem', ['', 'stale', 'proxy-sha', 'tag-sha', 'guest', 'source', 'zip-version'])
def test_public_latest_gate(tmp_path, monkeypatch, problem):
    import io
    sha = '1'*40
    source = tmp_path/'go.mod'; source.write_text('expected')
    monkeypatch.setattr(release, 'distribution_files', lambda *a: {Path('go.mod'):source})
    monkeypatch.setattr(release.time, 'sleep', lambda seconds: None)
    attempts = []
    def fetch(url, timeout):
        assert url == f'https://proxy.golang.org/{release.MODULE}/@latest'
        attempts.append(url)
        return io.BytesIO(json.dumps(dict(Version='v0.7.1' if problem=='stale' or len(attempts)==1 else VERSION,
                            Origin={'Hash':'2'*40 if problem=='proxy-sha' else sha})).encode())
    monkeypatch.setattr(release, 'urlopen', fetch)
    def command(args, cwd, env=None):
        if args[0]=='git': return sha
        if args[1]=='list':
            assert env['GOPROXY']=='direct'; return json.dumps({'Origin':{'Hash':'2'*40 if problem=='tag-sha' else sha}})
        assert args[1:3]==['mod','download'] and env['GOPROXY']=='https://proxy.golang.org'
        assert not Path(env['GOMODCACHE']).exists()
        files={'go.mod':'wrong' if problem=='source' else 'expected'}
        if problem=='guest': files['internal/generatedgo/image.go']='wrong'
        v='v0.7.1' if problem=='zip-version' else VERSION
        put_zip(tmp_path,release.MODULE,v,files)
        return json.dumps(dict(Path=release.MODULE,Version=VERSION,Zip=str(tmp_path/'cache/download'/release.MODULE/'@v'/f'{v}.zip')))
    monkeypatch.setattr(release,'command',command)
    if problem:
        with pytest.raises(ValueError): release.root_latest(tmp_path, VERSION)
    else:
        assert release.root_latest(tmp_path, VERSION)['source_commit']==sha and len(attempts)==2


@pytest.mark.parametrize('selected', [VERSION, 'v0.7.1'])
def test_unversioned_fixed_consumer_must_select_planned_tag(tmp_path, monkeypatch, selected):
    sha = 'a'*40
    calls = []
    def command(args, cwd, env=None):
        calls.append(args)
        if args[0] == 'git': return sha if args[1] == 'rev-parse' else ''
        if args[1] == 'get':
            assert args[-1] == release.FIXED_MODULE+'/mariamemtest@latest'
            assert env['GOPROXY'] == release.PUBLIC_PROXY and not Path(env['GOMODCACHE']).exists()
        if args[1:] == ['list','-m','all']: return release.FIXED_MODULE+' '+selected
        if args[1] == 'list':
            assert args[-1] == release.FIXED_MODULE+'@'+VERSION
            return json.dumps({'Origin':{'Hash':sha}})
        return ''
    monkeypatch.setattr(release,'command',command)
    monkeypatch.setattr(release,'verify_cache',lambda *a, **k: 'zip')
    monkeypatch.setattr(release.subprocess,'run',lambda argv,**k: calls.append(argv))
    if selected != VERSION:
        with pytest.raises(ValueError,match='requested distribution'): release.smoke(ROOT,'mariadb12',VERSION,'latest')
        assert not any(c[:2]==['go','test'] for c in calls)
    else:
        assert release.smoke(ROOT,'mariadb12',VERSION,'latest')['source_commit'] == sha
        assert any(c[:2]==['go','test'] for c in calls)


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
