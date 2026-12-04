"""Normal notices are explicit; legacy attribution and guest sources survive."""
import sys as _layout_sys
from pathlib import Path as _LayoutPath
_layout_sys.path.insert(0, str(_LayoutPath(__file__).resolve().parents[1] / 'scripts'))
from layout import GENERATED
import json
from pathlib import Path
import shutil
import sys
import pytest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'scripts'))
from distribution_licenses import inventory, paths, source_inputs


def test_distribution_partition_and_source_inputs():
    value = inventory(ROOT)
    normal = {p.name for p in paths(ROOT)}
    legacy = {p.name for p in paths(ROOT,legacy=True)}
    assert not any(n.startswith('Wasmer-') for n in normal)
    assert set(value['legacy_notices']) <= legacy
    assert {'LLVM-compiler-rt-LICENSE.txt','LLVM-libcxx-LICENSE.txt',
            'LLVM-libcxxabi-LICENSE.txt','LLVM-libunwind-LICENSE.txt',
            'WASIX-dlmalloc-NOTICE.txt','wasm2go-MIT.txt','wolfSSL-LICENSING.txt'} <= normal
    lock=json.loads((ROOT/'release/inputs.lock.json').read_text())
    selected={e['name'] for e in source_inputs(ROOT,lock)}
    original={e['name'] for e in lock['inputs'] if e.get('kind')!='runtime-binary'}
    assert original-selected == {'wasmer-source'}
    assert {'wasix-libc','llvm-project','wasi-headers','wasix-headers',
            'wolfssl','lite4mariadb','libmariadb','pcre2','libfmt'} <= selected


def test_unclassified_changed_and_missing_notices_fail(tmp_path):
    shutil.copytree(ROOT/'licenses',tmp_path/'licenses')
    (tmp_path/'release').mkdir()
    for name in ('distribution-licenses.json','generated-license-evidence.json'):
        shutil.copyfile(ROOT/'release'/name,tmp_path/'release'/name)
    extra=tmp_path/'licenses/unclassified.txt';extra.write_text('new')
    with pytest.raises(ValueError,match='unclassified'):inventory(tmp_path)
    extra.unlink()
    original=tmp_path/'licenses/wasm2go-MIT.txt';content=original.read_bytes()
    original.write_text('changed')
    with pytest.raises(ValueError,match='bytes differ'):inventory(tmp_path)
    original.write_bytes(content);original.unlink()
    with pytest.raises(ValueError,match='missing'):inventory(tmp_path)


def test_evidence_bound_to_adopted_guest_and_generated_source():
    from common import digest
    inventory(ROOT)
    evidence=json.loads((ROOT/'release/generated-license-evidence.json').read_text())
    pins=json.loads((ROOT/'release/generated-go-inputs.json').read_text())
    build=json.loads((ROOT/'release/generated-go-build.json').read_text())
    assert evidence['guest_sha256']==pins['guest_sha256']==build['guest_sha256']
    assert evidence['linked_sha256']==build['linked_guest_sha256']
    from distribution_licenses import verify_generated_attribution
    verify_generated_attribution(ROOT, evidence)
    assert evidence['audit_source_commit']==evidence['host_check']['source_commit']
    assert evidence['symbol_map_entries'] > 0
    assert evidence['historical_evidence']['source_commit']=='e0be06f3a20c72cbb5a9be27971280c80a3ec357'
    assert set(evidence['retained_symbols']) == {'MariaDB','lite4mariadb','WASIX libc',
        'wolfSSL','zlib','PCRE2','fmt','libc++','libc++abi','libunwind','compiler-rt','dlmalloc'}
    for row in evidence['retained_symbols'].values():
        assert row['generated_definitions'] and row['host_named_definitions']
        assert any(x['host_symbol_retained'] for x in row['examples'])
        for example in row['examples']:
            assert ('func '+example['generated_function']+'(') in (ROOT/example['generated_file']).read_text()


def test_upstream_notice_comparison_checks_original_not_just_repository_hash(tmp_path):
    import io
    import tarfile
    from common import digest
    from distribution_licenses import verify_upstream_notices
    (tmp_path/'licenses').mkdir();(tmp_path/'release').mkdir();downloads=tmp_path/'build/downloads';downloads.mkdir(parents=True)
    text=tmp_path/'licenses/original.txt';text.write_text('original')
    evidence=tmp_path/'release/generated-license-evidence.json';evidence.write_text('{}')
    value={'version':1,'contract':'generated-go-v1','components':{'library':'DISTRIBUTED / DERIVED'},
           'distributed_notices':{'original.txt':digest(text)},'legacy_notices':{},
           'legacy_source_inputs':['wasmer-source'],'evidence_sha256':digest(evidence),
           'upstream_notice_files':{'original.txt':{'input':'library','path':'LICENSE'}}}
    def record():
        (tmp_path/'release/distribution-licenses.json').write_text(json.dumps(value))
    record();archive=downloads/'source.tar.gz'
    with tarfile.open(archive,'w:gz') as t:
        m=tarfile.TarInfo('library-revision/LICENSE');m.size=8;t.addfile(m,io.BytesIO(b'original'))
    lock={'inputs':[{'name':'library','file':archive.name,'sha256':digest(archive)}]}
    assert verify_upstream_notices(tmp_path,lock)
    text.write_text('modified');value['distributed_notices']['original.txt']=digest(text);record()
    with pytest.raises(ValueError,match='upstream notice bytes differ'):verify_upstream_notices(tmp_path,lock)


def test_image_metadata_cannot_hide_generated_attribution_drift(tmp_path):
    from distribution_licenses import verify_generated_attribution
    from common import digest
    import shutil
    (tmp_path/'release').mkdir(exist_ok=True)
    shutil.copyfile(ROOT/'release/attribution-tolerance.json', tmp_path/'release/attribution-tolerance.json')
    policy_path = tmp_path/'release/attribution-tolerance.json'
    policy = json.loads(policy_path.read_text())
    # This fixture audits the current source as its own baseline.
    policy['generated_file_deltas'] = []
    policy.pop('input_manifest_delta', None)  # Synthetic audit includes current input identity.
    policy['metadata_files'][0]['before'] = None
    policy_path.write_text(json.dumps(policy, indent=2)+'\n')
    target = tmp_path/GENERATED
    (target/'image').mkdir(parents=True)
    for name in ('provenance.json', 'image/layout.json'):
        shutil.copyfile(ROOT/GENERATED/name, target/name)
    evidence = json.loads((ROOT/'release/generated-license-evidence.json').read_text())
    # Exercise the historical metadata-only path independently of whether the
    # current canonical audit already includes image metadata.
    import hashlib
    historical = json.loads((target/'provenance.json').read_text())
    historical['files_sha256'].pop('image/layout.json')
    evidence.pop('audited_image_metadata_sha256', None)
    evidence['generated_provenance_sha256'] = hashlib.sha256(
        (json.dumps(historical, indent=2)+'\n').encode()).hexdigest()
    assert verify_generated_attribution(tmp_path, evidence) == 'unchanged-generated-code; image-metadata-only'
    original = (target/'provenance.json').read_bytes()
    for mutation in ('source', 'extra', 'guest'):
        value = json.loads(original)
        if mutation == 'source': value['files_sha256']['code/alias.go'] = '0'*64
        elif mutation == 'extra': value['files_sha256']['extra.json'] = '0'*64
        else: value['guest_sha256'] = '0'*64
        (target/'provenance.json').write_text(json.dumps(value, indent=2)+'\n')
        with pytest.raises(ValueError, match='beyond image metadata'):
            verify_generated_attribution(tmp_path, evidence)
    (target/'provenance.json').write_bytes(original)
    (target/'image/layout.json').write_text('{}')
    with pytest.raises(ValueError, match='metadata mismatch'):
        verify_generated_attribution(tmp_path, evidence)


def test_replaced_image_binding_reconstructs_exact_audited_provenance(tmp_path):
    from distribution_licenses import verify_generated_attribution
    import shutil
    (tmp_path/'release').mkdir()
    shutil.copyfile(ROOT/'release/attribution-tolerance.json', tmp_path/'release/attribution-tolerance.json')
    target = tmp_path/GENERATED
    shutil.copytree(ROOT/(GENERATED / 'image'), target/'image')
    shutil.copyfile(ROOT/(GENERATED / 'provenance.json'), target/'provenance.json')
    evidence = json.loads((ROOT/'release/generated-license-evidence.json').read_text())
    # Exercise a metadata transition explicitly, including after a fresh exact audit.
    from common import digest
    provenance = target/'provenance.json'
    record = json.loads(provenance.read_text())
    layout = target/'image/layout.json'
    policy_path = tmp_path/'release/attribution-tolerance.json'
    policy = json.loads(policy_path.read_text())
    # This synthetic audit already includes all current source changes.
    policy['generated_file_deltas'] = []
    policy.pop('input_manifest_delta', None)  # Synthetic audit includes current input identity.
    for row in policy['metadata_files']:
        if row['path'] == 'image/layout.json':
            row['before'] = digest(layout)
    policy_path.write_text(json.dumps(policy, indent=2)+'\n')
    evidence['generated_provenance_sha256'] = digest(provenance)
    evidence['audited_image_metadata_sha256'] = digest(layout)
    layout.write_bytes(layout.read_bytes()+b'\n')
    record['files_sha256']['image/layout.json'] = digest(layout)
    provenance.write_text(json.dumps(record, indent=2)+'\n')
    assert verify_generated_attribution(tmp_path, evidence) == 'unchanged-generated-code; image-metadata-only'
    bad = dict(evidence, audited_image_metadata_sha256='0'*64)
    with pytest.raises(ValueError, match='beyond image metadata'):
        verify_generated_attribution(tmp_path, bad)
    record = json.loads((target/'provenance.json').read_text())
    record['files_sha256']['code/alias.go'] = '0'*64
    (target/'provenance.json').write_text(json.dumps(record, indent=2)+'\n')
    with pytest.raises(ValueError, match='beyond image metadata'):
        verify_generated_attribution(tmp_path, evidence)


def _audit_fixture(tmp_path, monkeypatch, *, nm_output=None, buildinfo=None, head_sha='a'*40):
    import hashlib
    import audit_generated_licenses as audit
    from layout import GENERATED_CODE

    def sha_bytes(data):
        return hashlib.sha256(data).hexdigest()

    root = tmp_path / 'repo'
    work = tmp_path / 'work'
    work.mkdir()

    guest = work / 'mariamem.wasm'
    linked = work / 'linked.wasm'
    fmap = work / 'function.map'
    host = work / 'mariamem-host'
    output = work / 'evidence-out.json'

    guest.write_bytes(b'canonical-guest-wasm')
    linked.write_bytes(b'canonical-linked-wasm')
    fmap.write_text('10:mysql_server_init\n20:l4m_exec\n')
    host.write_bytes(b'fake-host-binary')

    guest_sha = sha_bytes(guest.read_bytes())
    linked_sha = sha_bytes(linked.read_bytes())
    map_sha = sha_bytes(fmap.read_bytes())

    (root / 'release').mkdir(parents=True)
    (root / GENERATED / 'image').mkdir(parents=True)
    (root / GENERATED_CODE / 'p0').mkdir(parents=True)

    (root / GENERATED_CODE / 'p0/mysql.go').write_text(
        'package p0\nfunc F_mysql_server_init() {\n}\nfunc F_l4m_exec() {\n}\n'
    )
    (root / GENERATED_CODE / 'function-locations.json').write_text(json.dumps({
        '10': {'symbol': 'mysql_server_init', 'go_name': 'F_mysql_server_init', 'package': 'p0', 'file': 'p0/mysql.go'},
        '20': {'symbol': 'l4m_exec', 'go_name': 'F_l4m_exec', 'package': 'p0', 'file': 'p0/mysql.go'},
    }, indent=2) + '\n')
    (root / GENERATED / 'provenance.json').write_text('{"files_sha256": {}}\n')
    (root / GENERATED / 'image/layout.json').write_text('{"layout": 1}\n')

    (root / 'release/generated-go-build.json').write_text(json.dumps({
        'guest_sha256': guest_sha,
        'linked_guest_sha256': linked_sha,
        'symbol_map_sha256': map_sha,
    }, indent=2) + '\n')
    (root / 'release/generated-go-inputs.json').write_text(json.dumps({
        'guest_sha256': guest_sha,
    }, indent=2) + '\n')
    (root / 'release/generated-license-evidence.json').write_text(json.dumps({
        'version': 1,
        'guest_sha256': guest_sha,
        'linked_sha256': linked_sha,
        'symbol_map_sha256': map_sha,
        'symbol_map_entries': 2,
        'retained_symbols': {
            'MariaDB': {'pattern': '^mysql_server_init$'},
            'lite4mariadb': {'pattern': '^l4m_exec$'},
        },
    }, indent=2) + '\n')

    default_nm = (
        '00001000 T github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_mysql_server_init\n'
        '00002000 T github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_l4m_exec\n'
    )
    default_buildinfo = (
        f'{host}: go1.26.11\n'
        f'\tbuild\tvcs=git\n'
        f'\tbuild\tvcs.revision={head_sha}\n'
        f'\tbuild\tvcs.modified=false\n'
    )

    def fake_check_output(cmd, **kwargs):
        if cmd[:3] == ['go', 'tool', 'nm']:
            return default_nm if nm_output is None else nm_output
        if cmd[:3] == ['go', 'version', '-m']:
            return default_buildinfo if buildinfo is None else buildinfo
        if cmd[:3] == ['git', 'rev-parse', 'HEAD']:
            return head_sha + '\n'
        raise AssertionError(f'unexpected subprocess call: {cmd}')

    monkeypatch.setattr(audit.subprocess, 'check_output', fake_check_output)
    return {
        'audit': audit, 'root': root, 'guest': guest, 'linked': linked,
        'fmap': fmap, 'host': host, 'output': output, 'linked_sha': linked_sha,
        'head_sha': head_sha, 'sha_bytes': sha_bytes,
    }


def test_audit_with_linked_artifact_succeeds_and_preserves_contract(tmp_path, monkeypatch):
    fx = _audit_fixture(tmp_path, monkeypatch)
    fx['audit'].main([
        '--linked', str(fx['linked']),
        '--guest', str(fx['guest']),
        '--function-map', str(fx['fmap']),
        '--host', str(fx['host']),
        '--output', str(fx['output']),
    ], root=fx['root'])
    got = json.loads(fx['output'].read_text())
    assert got['audit_source_commit'] == fx['head_sha']
    assert got['linked_sha256'] == fx['linked_sha']
    assert got['method'] == fx['audit'].LINKED_METHOD
    assert got['host_check']['source_commit'] == fx['head_sha']
    assert got['host_check']['buildinfo'].startswith('mariamem-host:')
    assert got['retained_symbols']['MariaDB']['host_named_definitions'] == 1
    assert got['retained_symbols']['lite4mariadb']['host_named_definitions'] == 1
    assert got['generated_provenance_sha256'] == fx['sha_bytes']((fx['root'] / GENERATED / 'provenance.json').read_bytes())
    assert got['audited_image_metadata_sha256'] == fx['sha_bytes']((fx['root'] / GENERATED / 'image/layout.json').read_bytes())


def test_audit_with_unchanged_guest_succeeds_without_linked_file(tmp_path, monkeypatch):
    fx = _audit_fixture(tmp_path, monkeypatch)
    fx['linked'].unlink()
    fx['audit'].main([
        '--unchanged-guest',
        '--guest', str(fx['guest']),
        '--function-map', str(fx['fmap']),
        '--host', str(fx['host']),
        '--output', str(fx['output']),
    ], root=fx['root'])
    got = json.loads(fx['output'].read_text())
    assert got['audit_source_commit'] == fx['head_sha']
    assert got['linked_sha256'] == fx['linked_sha']
    assert got['method'] == fx['audit'].UNCHANGED_GUEST_METHOD
    assert 'without a fresh linked-artifact audit' in got['method']
    assert got['retained_symbols']['MariaDB']['examples'][0]['generated_function'] == 'F_mysql_server_init'


def test_audit_requires_exactly_one_of_linked_or_unchanged_guest(tmp_path, monkeypatch):
    fx = _audit_fixture(tmp_path, monkeypatch)
    base_args = [
        '--guest', str(fx['guest']),
        '--function-map', str(fx['fmap']),
        '--host', str(fx['host']),
        '--output', str(fx['output']),
    ]
    with pytest.raises(SystemExit):
        fx['audit'].main(base_args, root=fx['root'])
    with pytest.raises(SystemExit):
        fx['audit'].main(['--linked', str(fx['linked']), '--unchanged-guest', *base_args], root=fx['root'])


@pytest.mark.parametrize('mutation,use_linked,match', [
    ('wrong_linked', True, 'canonical linked artifact'),
    ('wrong_guest', False, 'canonical guest artifact'),
    ('wrong_map', False, 'canonical Binaryen function map'),
    ('build_guest_drift', False, 'canonical guest/link/map manifests differ'),
    ('build_linked_drift', False, 'canonical guest/link/map manifests differ'),
    ('build_map_drift', False, 'canonical guest/link/map manifests differ'),
    ('inputs_guest_drift', False, 'canonical guest/link/map manifests differ'),
    ('build_linked_drift', True, 'canonical guest/link/map manifests differ'),
])
def test_audit_rejects_mismatched_inputs_and_manifests(tmp_path, monkeypatch, mutation, use_linked, match):
    fx = _audit_fixture(tmp_path, monkeypatch)
    if mutation == 'wrong_linked':
        fx['linked'].write_bytes(b'other-linked')
    elif mutation == 'wrong_guest':
        fx['guest'].write_bytes(b'other-guest')
    elif mutation == 'wrong_map':
        fx['fmap'].write_text('10:other_sym\n')
    elif mutation == 'build_guest_drift':
        p = fx['root'] / 'release/generated-go-build.json'
        data = json.loads(p.read_text())
        data['guest_sha256'] = '0' * 64
        p.write_text(json.dumps(data))
    elif mutation == 'build_linked_drift':
        p = fx['root'] / 'release/generated-go-build.json'
        data = json.loads(p.read_text())
        data['linked_guest_sha256'] = '0' * 64
        p.write_text(json.dumps(data))
    elif mutation == 'build_map_drift':
        p = fx['root'] / 'release/generated-go-build.json'
        data = json.loads(p.read_text())
        data['symbol_map_sha256'] = '0' * 64
        p.write_text(json.dumps(data))
    elif mutation == 'inputs_guest_drift':
        p = fx['root'] / 'release/generated-go-inputs.json'
        data = json.loads(p.read_text())
        data['guest_sha256'] = '0' * 64
        p.write_text(json.dumps(data))

    mode = ['--linked', str(fx['linked'])] if use_linked else ['--unchanged-guest']
    with pytest.raises(ValueError, match=match):
        fx['audit'].main([
            *mode,
            '--guest', str(fx['guest']),
            '--function-map', str(fx['fmap']),
            '--host', str(fx['host']),
            '--output', str(fx['output']),
        ], root=fx['root'])


@pytest.mark.parametrize('failure,match', [
    ('dirty_vcs', 'clean source identity'),
    ('wrong_revision', 'clean source identity'),
    ('missing_host_symbol', 'missing positive retained-function evidence'),
    ('symbol_map_mismatch', 'generated source symbol differs'),
    ('missing_go_definition', 'generated definition differs'),
])
def test_audit_rejects_unclean_host_and_broken_symbol_bindings(tmp_path, monkeypatch, failure, match):
    from layout import GENERATED_CODE
    head_sha = 'a' * 40
    nm_output = None
    buildinfo = None
    if failure == 'dirty_vcs':
        buildinfo = f'mariamem-host: go1.26.11\n\tbuild\tvcs.revision={head_sha}\n\tbuild\tvcs.modified=true\n'
    elif failure == 'wrong_revision':
        buildinfo = f'mariamem-host: go1.26.11\n\tbuild\tvcs.revision={"b" * 40}\n\tbuild\tvcs.modified=false\n'
    elif failure == 'missing_host_symbol':
        nm_output = '00001000 T github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_mysql_server_init\n'

    fx = _audit_fixture(tmp_path, monkeypatch, nm_output=nm_output, buildinfo=buildinfo, head_sha=head_sha)
    if failure == 'symbol_map_mismatch':
        loc = fx['root'] / GENERATED_CODE / 'function-locations.json'
        data = json.loads(loc.read_text())
        data['10']['symbol'] = 'wrong_symbol'
        loc.write_text(json.dumps(data))
    elif failure == 'missing_go_definition':
        (fx['root'] / GENERATED_CODE / 'p0/mysql.go').write_text('package p0\nfunc F_l4m_exec() {\n}\n')

    with pytest.raises(ValueError, match=match):
        fx['audit'].main([
            '--unchanged-guest',
            '--guest', str(fx['guest']),
            '--function-map', str(fx['fmap']),
            '--host', str(fx['host']),
            '--output', str(fx['output']),
        ], root=fx['root'])


def test_repository_canonical_manifests_match_evidence_pins():
    evidence = json.loads((ROOT / 'release/generated-license-evidence.json').read_text())
    build = json.loads((ROOT / 'release/generated-go-build.json').read_text())
    pins = json.loads((ROOT / 'release/generated-go-inputs.json').read_text())
    assert evidence['guest_sha256'] == build['guest_sha256'] == pins['guest_sha256']
    assert evidence['linked_sha256'] == build['linked_guest_sha256']
    assert evidence['symbol_map_sha256'] == build['symbol_map_sha256']
