#!/usr/bin/env python3
"""Verify canonical generated source, pinned inputs and guest identity."""
from layout import GENERATED
from named_go_functions import FILE as LOCATIONS
import hashlib
import json
from pathlib import Path
from generate_runtime import HANDWRITTEN_FILES, handwritten_owner
from runtime_static_image import verify_sources

ROOT = Path(__file__).resolve().parents[1]
MAX_GENERATED_REL_PATH = 140


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def require(value, message):
    if not value:
        raise ValueError(message)


def main():
    source = ROOT/GENERATED
    record = json.loads((source/'provenance.json').read_text())
    pins = ROOT/'release/generated-go-inputs.json'
    require(record['input_manifest_sha256'] == digest(pins), 'input manifest changed')
    # Ordinary handwritten integration files are versioned Go source, outside
    # the unchanged transpilation inventory.
    handwritten = set(HANDWRITTEN_FILES)
    require(not handwritten & set(record['files_sha256']),
            'generated/handwritten ownership overlaps; review the installer boundary')
    inventory = {p.relative_to(source).as_posix():digest(p) for p in source.rglob('*')
                 if p.is_file() and p.name != 'provenance.json' and p.relative_to(source).as_posix() not in handwritten}
    too_long = sorted(p.relative_to(ROOT).as_posix() for p in source.rglob('*')
                      if p.is_file() and len(p.relative_to(ROOT).as_posix()) > MAX_GENERATED_REL_PATH)
    require(not too_long, f'generated paths exceed {MAX_GENERATED_REL_PATH} chars (Windows MAX_PATH guard): ' + ', '.join(too_long[:5]))
    for name in handwritten:
        owner = handwritten_owner(ROOT, name)
        if owner != source/name:
            require(owner.is_file() and (source/name).is_file(), 'template-owned source/output missing: '+name)
            require(digest(owner) == digest(source/name), 'template-owned handwritten output changed: '+name)
    expected = record['files_sha256']
    changed = sorted(n for n in set(inventory) | set(expected) if inventory.get(n) != expected.get(n))
    require(not changed, 'generated source inventory changed: ' + ', '.join(changed) +
            '; edit the canonical generator/adapter, then regenerate; do not refresh provenance to bless an unexplained edit')
    inputs = json.loads(pins.read_text())
    require(record['guest_sha256'] == inputs['guest_sha256'], 'guest identity changed')
    if 'function_locations_sha256' in inputs:
        require(digest(source/'code'/LOCATIONS) == inputs['function_locations_sha256'],
                'function locations differ from translation inputs')
    verify_sources(source)
    print('PASS: generated source inventory, pinned inputs and guest identity')


if __name__ == '__main__':
    main()
