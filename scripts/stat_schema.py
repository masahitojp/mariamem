"""Generate the pinned engine-independent stat table DDLs and metadata contract.

This deliberately supports only the adopted MariaDB table_stats, column_stats,
and index_stats definitions, not arbitrary SQL. Source drift fails preparation;
it is not a runtime schema-upgrade mechanism.
"""
import hashlib
import json
from pathlib import Path
import re

from routine_schema import parts

ROOT = Path(__file__).resolve().parents[1]
HEADER = 'wasm/stat_schema_sql.inc'
TABLES = ('column_stats', 'index_stats', 'table_stats')


def sha(data):
    return hashlib.sha256(data).hexdigest()


def column_type(text):
    quote, depth, end = False, 0, 0
    for end, c in enumerate(text):
        if c == "'":
            quote = not quote
        elif not quote:
            if c == '(':
                depth += 1
            elif c == ')':
                depth -= 1
            elif c.isspace() and depth == 0:
                break
    else:
        end = len(text)
    value, attrs = text[:end], text[end:]
    quote, normalized = False, []
    for c in value:
        if c == "'":
            quote = not quote
        if quote or not c.isspace():
            normalized.append(c if quote else c.lower())
    value = ''.join(normalized)
    unsigned = re.match(r'^\s+unsigned\b', attrs, re.I)
    if unsigned:
        attrs = attrs[unsigned.end():]
        if value == 'tinyint':
            value = 'tinyint(3)'
        value += ' unsigned'
    if not re.fullmatch(
            r'(?:varchar\(\d+\)|varbinary\(\d+\)|decimal\(\d+,\d+\)|longblob|'
            r'(?:tinyint|int|bigint)\(\d+\) unsigned|enum\(.+\))',
            value):
        raise ValueError('unreviewed stat column type: ' + value)
    return value, attrs


def definition(table, ddl):
    prefix = f'CREATE TABLE IF NOT EXISTS {table} ('
    if not ddl.startswith(prefix):
        raise ValueError(f'{table} DDL anchor changed')
    body, tail = ddl[len(prefix):].rsplit(')', 1)
    engine = re.search(r'\bengine=(\w+)', tail, re.I)
    collation = re.search(r'\bCOLLATE (\w+)', tail, re.I)
    if not engine or not collation:
        raise ValueError(f'{table} engine/collation not found')
    columns, key = [], None
    for item in parts(body):
        if item.startswith('PRIMARY KEY '):
            match = re.fullmatch(r'PRIMARY KEY \((\w+(?:,\w+)*)\)', item)
            if not match:
                raise ValueError(f'unreviewed {table} primary key')
            key = match[1].split(',')
            continue
        name, type_and_attrs = item.split(None, 1)
        if not re.fullmatch(r'[a-z_][a-z_0-9]*', name):
            raise ValueError(f'unreviewed {table} column name')
        kind, attrs = column_type(type_and_attrs)
        collate = re.search(r'\bcollate (\w+)', attrs, re.I)
        charset = ((collate[1] if collate else collation[1])
                   if kind.startswith(('char(', 'varchar(', 'enum(', 'set(')) or kind == 'text' else None)
        nullable = 'NO' if re.search(r'\bNOT\s+NULL\b', attrs, re.I) else 'YES'
        columns.append([name, kind, charset, nullable])
    if not columns or not key:
        raise ValueError(f'unreviewed {table} layout')
    return dict(columns=columns, primary_key=key, engine=engine[1])


def prepare(source, *, root=ROOT):
    source, root = Path(source), Path(root)
    pin = json.loads((root/'guest/stat_schema.json').read_text())
    lock = json.loads((root/'release/inputs.lock.json').read_text())
    upstream = next(p for p in lock['inputs'] if p['name'] == 'mariadb')
    if (pin['version'] != 1 or pin['source_commit'] != upstream['revision']
            or pin['server_version'] != upstream['version']
            or pin['source_file'] != 'scripts/mariadb_system_tables.sql'
            or tuple(sorted(pin['tables'])) != TABLES):
        raise ValueError('stat source identity mismatch')
    version = dict(re.findall(r'^MYSQL_VERSION_(MAJOR|MINOR|PATCH)=(\d+)$',
                              (source/'VERSION').read_text(), re.M))
    if '.'.join(version[k] for k in ['MAJOR', 'MINOR', 'PATCH']) != pin['server_version']:
        raise ValueError('stat source version mismatch')
    raw = (source/pin['source_file']).read_bytes()
    if sha(raw) != pin['source_file_sha256']:
        raise ValueError('stat SQL source hash mismatch')
    raw_lines = raw.decode().splitlines()
    copyright = raw.decode().split('SET NAMES', 1)[0]
    if '*/' in copyright:
        raise ValueError('unexpected license header delimiter')
    ddls, specs = {}, {}
    for table in TABLES:
        expected = pin['tables'][table]
        matches = [line for line in raw_lines
                   if line.startswith(f'CREATE TABLE IF NOT EXISTS {table} (')]
        if len(matches) != 1 or sha(matches[0].encode()) != expected['ddl_sha256']:
            raise ValueError(f'stat DDL identity/anchor mismatch: {table}')
        ddl = matches[0]
        spec = definition(table, ddl)
        if any(spec[k] != expected[k] for k in ['columns', 'primary_key', 'engine']):
            raise ValueError(f'stat DDL differs from reviewed native metadata: {table}')
        ddls[table] = ddl
        specs[table] = spec

    lines = ['/* Generated from ' + pin['source_file'] + ' @ ' + pin['source_commit'],
             copyright, '*/']
    # Order matches ORDER BY TABLE_NAME, ORDINAL_POSITION / SEQ_IN_INDEX.
    lines.append('static const char *const stat_schema_ddls[] = {')
    for table in TABLES:
        lines.append('  ' + json.dumps(ddls[table]) + ',')
    lines.append('};')
    lines.append('static const char *const stat_schema_columns[][5] = {')
    for table in TABLES:
        for row in specs[table]['columns']:
            lines.append('  {' + ', '.join('NULL' if v is None else json.dumps(v) for v in (table, *row)) + '},')
    lines.append('};')
    lines.append('static const char *const stat_schema_keys[][2] = {')
    for table in TABLES:
        for col in specs[table]['primary_key']:
            lines.append('  {' + json.dumps(table) + ', ' + json.dumps(col) + '},')
    lines.append('};')
    lines.append('static const char *const stat_schema_engines[][2] = {')
    for table in TABLES:
        lines.append('  {' + json.dumps(table) + ', ' + json.dumps(specs[table]['engine']) + '},')
    lines.append('};')
    lines.append('')
    text = '\n'.join(lines)
    target = source/HEADER
    target.parent.mkdir(parents=True, exist_ok=True)
    if target.exists():
        raise ValueError('stat generated header already exists')
    target.write_text(text)
    return {
        'source_commit': pin['source_commit'],
        'source_file_sha256': sha(raw),
        'tables_ddl_sha256': {t: pin['tables'][t]['ddl_sha256'] for t in TABLES},
        'metadata_sha256': sha(json.dumps(specs, sort_keys=True, separators=(',', ':')).encode()),
        'header': HEADER,
        'header_sha256': sha(text.encode()),
    }
