"""Single-guest CRC32C binding, applied by the canonical runtime installer.

This is not a general WASM optimizer. The whole original validator and its
constant table must match before replacing its CRC calculation. All callers,
stored-checksum comparisons, LSN checks and other validation branches survive.
"""
import hashlib
from pathlib import Path
import re

from layout import GENERATED_CODE
from named_go_functions import function_body, resolve, restore_numeric_names

ROOT = Path(__file__).resolve().parents[1]

GUEST_SHA256 = 'd4eb1205742a8238a4f273e222a556b95bfce3cc9d4bcec5230aa3d85910fede'
PATH = 'code/p0/misc_z21.go'
FUNCTION = 'Fn18168'
BODY_SHA256 = '1b537315673b8ecf10340261b32b83dab26bb7e23ae396885d15210c41785f91'
BODY_NORMALIZED_SHA256 = '81dc315cc006fc97b6f81783a44e173d0f097ba9c77b729002d77fe0288f18ac'
SYMBOL = '_Z21buf_page_is_corruptedbPKhj'
TABLE_SHA256 = 'aa14839f04e2220eb7b6543158c9e0bee0f787fdd2ee2f2ee83125aa5a373dad'
TABLE_OFFSET = 7934464
TABLE_SIZE = 4096
CRC_BLOCKS = {'L23', *(f'L{i}' for i in range(37, 80))}


def validate_inputs(guest_sha256, data):
    table = data[TABLE_OFFSET:TABLE_OFFSET + TABLE_SIZE]
    if guest_sha256 != GUEST_SHA256 or hashlib.sha256(table).hexdigest() != TABLE_SHA256:
        raise ValueError('unreviewed CRC32C guest/table binding')


def binding(locations):
    if locations is None:
        return PATH, FUNCTION
    entry = resolve(locations, FUNCTION.removeprefix('Fn'), SYMBOL)
    return 'code/' + entry['file'], entry['go_name']


def function(text, locations=None):
    if locations is not None:
        _, name = binding(locations)
        body = function_body(text, name)
        observed = re.sub(r'\s+', '', restore_numeric_names(body, locations))
        if hashlib.sha256(observed.encode()).hexdigest() != BODY_NORMALIZED_SHA256:
            raise ValueError('CRC32C original validator changed; re-review binding')
        return body
    starts = list(re.finditer(r'(?m)^func ' + FUNCTION + r'\(', text))
    if len(starts) != 1:
        raise ValueError('CRC32C validator missing/duplicate')
    tail = text[starts[0].start():]
    following = re.search(r'\nfunc ', tail)
    body = tail[:following.start()] if following else tail
    if hashlib.sha256(body.encode()).hexdigest() != BODY_SHA256:
        raise ValueError('CRC32C original validator changed; re-review binding')
    return body


def apply(name, text, locations=None):
    if name != binding(locations)[0]:
        return text
    original = function(text, locations)
    parts = re.split(r'\n(L\d+):\n', original)
    blocks = {parts[i]: parts[i + 1] for i in range(1, len(parts), 2)}
    # These are the reviewed computation-only blocks. Nothing may enter their
    # interior or leave them except through the original checksum comparison.
    for label, body in blocks.items():
        edges = set(re.findall(r'goto (L\d+)', body))
        if label in CRC_BLOCKS:
            if not edges or edges - CRC_BLOCKS - {'L36'} or 'return ' in body or re.search(r'\b(?:Fn\d+|F_[A-Za-z0-9_]+)\(', body):
                raise ValueError('CRC32C computation boundary changed')
        elif edges & (CRC_BLOCKS - {'L23'}):
            raise ValueError('CRC32C interior has an external entry')
    updated = parts[0]
    for i in range(1, len(parts), 2):
        label, body = parts[i:i + 2]
        if label == 'L23':
            updated += '\nL23:\n\tv495 = int64(^base.CRC32C(m, l1, v40))\n\tgoto L36\n'
        elif label not in CRC_BLOCKS:
            updated += '\n' + label + ':\n' + body
    return text.replace(original, updated, 1)


def _resolve_consts(body, pkg, consts_source=None):
    if '_consts[' not in body:
        return body
    if consts_source is None:
        consts_source = (ROOT / GENERATED_CODE / pkg / f'{pkg}.go').read_text()
    m = re.search(r'var _consts = \[\d+\]uintptr\{([^}]+)\}', consts_source)
    if not m:
        raise ValueError(f'CRC32C reference _consts table missing in {pkg}')
    vals = [x.strip() for x in m.group(1).split(',')]
    return re.sub(r'_consts\[(\d+)\]', lambda match: f'uintptr({vals[int(match[1])]})', body)


def reference_source(text, locations=None, consts_source=None):
    """Keep the exact original validator in test-only Go for differential tests."""
    body = function(text, locations)
    path, name = binding(locations)
    body = body.replace('func ' + name + '(', 'func originalCRCValidator(', 1)
    pkg = Path(path).parts[1]
    body = _resolve_consts(body, pkg, consts_source)
    if locations is not None:
        packages = set()
        owner = {entry['go_name']: entry['package'] for entry in locations.values()}

        def qualify(match):
            package = owner[match[0]]
            packages.add(package)
            return f'{package}.{match[0]}'

        body = re.sub(r'\b(?:F_[A-Za-z0-9_]+|Fn\d+)(?=\()', qualify, body)
        imports = ''.join(f'\t"github.com/masahitojp/mariamem/internal/generatedgo/code/{package}"\n'
                          for package in sorted(packages))
    else:
        body = re.sub(r'\b(Fn\d+)\(', r'p4.\1(', body)
        imports = '\t"github.com/masahitojp/mariamem/internal/generatedgo/code/p4"\n'
    return ('// Code generated by scripts/runtime_crc32c.py; DO NOT EDIT.\n'
            '// Exact original validator; compiled only by tests.\npackage p4_test\n'
            'import (\n\t"github.com/masahitojp/mariamem/internal/generatedgo/code/base"\n'
            + imports + '\t"sync/atomic"\n\t"unsafe"\n)\n' + body + '\n')
