"""Pinned engine-independent stat table extraction and failure oracles."""
import sys as _layout_sys
from pathlib import Path as _LayoutPath
_layout_sys.path.insert(0, str(_LayoutPath(__file__).resolve().parents[1] / 'scripts'))
from layout import FIXTURES
import base64
import importlib.util
import json
from pathlib import Path
import shutil

import pytest

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('stat_schema', ROOT/'scripts/stat_schema.py')
schema = importlib.util.module_from_spec(spec)
spec.loader.exec_module(schema)


def write_source_version(source, version):
    parts = version.split('.')
    (source/'VERSION').write_text(''.join(
        f'MYSQL_VERSION_{key}={number}\n'
        for key, number in zip(('MAJOR', 'MINOR', 'PATCH'), parts, strict=True)
    ))


@pytest.fixture
def inputs(tmp_path):
    source, root = tmp_path/'source', tmp_path/'root'
    (source/'scripts').mkdir(parents=True)
    (root/'guest').mkdir(parents=True)
    (root/'release').mkdir()
    raw = base64.decodebytes((ROOT/(FIXTURES / 'mariadb-proc-source.sql.base64')).read_bytes())
    (source/'scripts/mariadb_system_tables.sql').write_bytes(raw)
    lock = json.loads((ROOT/'release/inputs.lock.json').read_text())
    version = next(entry['version'] for entry in lock['inputs'] if entry['name'] == 'mariadb')
    write_source_version(source, version)
    for name in ['guest/stat_schema.json', 'release/inputs.lock.json']:
        shutil.copy2(ROOT/name, root/name)
    return source, root


def test_reviewed_stat_metadata_matches_pinned_ddls(inputs):
    source, root = inputs
    pin = json.loads((root/'guest/stat_schema.json').read_text())
    result = schema.prepare(source, root=root)
    assert result['tables_ddl_sha256'] == {t: pin['tables'][t]['ddl_sha256'] for t in schema.TABLES}
    assert result['header_sha256'] == schema.sha((source/result['header']).read_bytes())
    header = (source/result['header']).read_text()
    assert 'GNU General Public License' in header
    assert '"tinyint(3) unsigned"' in header
    with pytest.raises(ValueError, match='already exists'):
        schema.prepare(source, root=root)


@pytest.mark.parametrize('field,value', [('source_commit', '0'*40), ('server_version', '13.1.0'), ('source_file', 'other.sql')])
def test_stat_source_identity_mismatch_rejected(inputs, field, value):
    source, root = inputs
    path = root/'guest/stat_schema.json'
    pin = json.loads(path.read_text())
    pin[field] = value
    path.write_text(json.dumps(pin))
    with pytest.raises(ValueError, match='identity mismatch'):
        schema.prepare(source, root=root)


def test_stat_sql_byte_mutation_rejected(inputs):
    source, root = inputs
    p = source/'scripts/mariadb_system_tables.sql'
    p.write_bytes(p.read_bytes() + b'\n')
    with pytest.raises(ValueError, match='SQL source hash'):
        schema.prepare(source, root=root)


@pytest.mark.parametrize('table', ['table_stats', 'column_stats', 'index_stats'])
@pytest.mark.parametrize('mutation', ['missing', 'duplicate', 'changed'])
def test_stat_ddl_anchor_and_hash_bound(inputs, table, mutation):
    source, root = inputs
    p = source/'scripts/mariadb_system_tables.sql'
    raw = p.read_text()
    ddl = next(l for l in raw.splitlines() if l.startswith(f'CREATE TABLE IF NOT EXISTS {table} ('))
    if mutation == 'missing':
        raw = raw.replace(ddl, '')
    elif mutation == 'duplicate':
        raw = raw + '\n' + ddl
    else:
        raw = raw.replace(ddl, ddl.replace('varchar(64)', 'varchar(63)', 1))
    p.write_text(raw)
    pinpath = root/'guest/stat_schema.json'
    pin = json.loads(pinpath.read_text())
    pin['source_file_sha256'] = schema.sha(p.read_bytes())
    pinpath.write_text(json.dumps(pin))
    with pytest.raises(ValueError, match='DDL identity/anchor'):
        schema.prepare(source, root=root)


@pytest.mark.parametrize('mutation', ['nullable', 'type', 'collation', 'order', 'key', 'engine'])
def test_stat_expected_signature_cannot_drift(inputs, mutation):
    source, root = inputs
    path = root/'guest/stat_schema.json'
    pin = json.loads(path.read_text())
    tbl = pin['tables']['column_stats']
    if mutation == 'nullable':
        tbl['columns'][0][3] = 'YES'
    elif mutation == 'type':
        tbl['columns'][8][1] = 'tinyint unsigned'
    elif mutation == 'collation':
        tbl['columns'][0][2] = 'utf8mb4_bin'
    elif mutation == 'order':
        tbl['columns'][0], tbl['columns'][1] = tbl['columns'][1], tbl['columns'][0]
    elif mutation == 'key':
        tbl['primary_key'] = ['table_name', 'db_name', 'column_name']
    elif mutation == 'engine':
        tbl['engine'] = 'InnoDB'
    path.write_text(json.dumps(pin))
    with pytest.raises(ValueError, match='reviewed native metadata'):
        schema.prepare(source, root=root)
