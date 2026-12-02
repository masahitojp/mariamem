"""Exact guest/body/data boundary for the dictionary contention regression."""
from layout import FIXTURES, GENERATED_CODE
from named_go_functions import FILE as LOCATIONS, function_body, load_locations, restore_numeric_names
import hashlib
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]


def bound_body(root, locations, name, files):
    index = name.removeprefix('Fn')
    entry = locations.get(index)
    if entry is None:
        raise ValueError('missing dictionary fixture function: '+name)
    path = root/GENERATED_CODE/entry['file']
    if path not in files:
        files[path] = path.read_text()
    return restore_numeric_names(function_body(files[path], entry['go_name']), locations)


def validate_body(text, expected):
    observed = hashlib.sha256(re.sub(r'\s+', '', text).encode()).hexdigest()
    if observed != expected:
        raise ValueError('dictionary fixture body changed')


def validate(root=ROOT):
    root = Path(root)
    pins = json.loads((root/(FIXTURES / 'dictionary-wait-layout.json')).read_text())
    guest = json.loads((root/'release/generated-go-inputs.json').read_text())
    if (guest['guest_sha256'] != pins['guest_sha256'] or
            guest['data_sha256'] != pins['data_sha256']):
        raise ValueError('dictionary fixture guest/data changed')
    locations = load_locations(root/GENERATED_CODE/LOCATIONS)
    files = {}
    for name, entry in pins['functions'].items():
        validate_body(bound_body(root, locations, name, files), entry['normalized_sha256'])
    return pins


if __name__ == '__main__':
    validate()
    print('PASS: exact dictionary guest/body/data regression binding')
