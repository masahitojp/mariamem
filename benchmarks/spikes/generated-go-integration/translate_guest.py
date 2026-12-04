#!/usr/bin/env python3
"""Translate an explicitly checksum-bound guest with the pinned patched generator.

Writes source-only inventory; never silently adopts a guest or enables runtime.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tarfile
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2]/'scripts'))
from build_feedback import go_environment, run as observed_run
from generate_review_go import (FORK_PATCHES, GROUP_FILENAME_CAP_PATCH, LAYOUT_PATCH_DIR, NAMED_CHUNKS,
                                SYMBOL_MAP_ADAPTER, SYMBOL_NAMES_ADAPTER, named_flags, prepare_converter)
from named_go_functions import write_locations
CONVERTER_SHA = '0f0f6efba81c3245227eca86e74455e875fd9a9ff49a4032ea893093d3023192'

PATCHES = ['imported-memory.patch','relaxed-madd.patch','pure-memory32.patch','controlled-thread-traps.patch','host-logical-memory.patch','linear-memory-owner.patch','helper-bridge.patch','export-collision.patch','zero-bulk-bounds.patch','wait-timeout-range.patch','thread-id-range.patch','memory32-bounds-subsumption.patch']

def sha(path):
    h = hashlib.sha256()
    with path.open('rb') as f:
        for chunk in iter(lambda:f.read(1048576), b''):
            h.update(chunk)
    return h.hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--guest', type=Path, required=True)
    parser.add_argument('--guest-sha256', required=True)
    parser.add_argument('--converter-archive', type=Path, required=True)
    parser.add_argument('--symbol-map', type=Path)
    parser.add_argument('--symbol-map-sha256')
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        parser.error('output must be fresh')
    if sha(args.guest) != args.guest_sha256 or sha(args.converter_archive) != CONVERTER_SHA:
        parser.error('input checksum mismatch')
    if bool(args.symbol_map) != bool(args.symbol_map_sha256):
        parser.error('--symbol-map and --symbol-map-sha256 must be supplied together')
    if args.symbol_map and sha(args.symbol_map) != args.symbol_map_sha256:
        parser.error('symbol map checksum mismatch')
    out = args.output.resolve()
    out.mkdir(parents=True)
    shutil.copyfile(args.guest, out/'guest.wasm')
    if sha(out/'guest.wasm') != args.guest_sha256:
        parser.error('copied guest checksum mismatch')
    (out/'guest.wasm.json').write_text(json.dumps({'wasm_sha256':args.guest_sha256,'module_sha256':args.guest_sha256,'snapshot_version':1})+'\n')
    (out/'go.mod').write_text('module example.com/guest-translation\n\ngo 1.26.0\n')
    converter = out/'converter'
    env = go_environment(dict(os.environ, GOTOOLCHAIN='go1.26.11', GOWORK='off'))
    patches = HERE.parent/'wasm2go'
    if args.symbol_map:
        pins = json.loads((HERE.parents[2]/'release/generated-go-translation.json').read_text())
        source = prepare_converter(args.converter_archive, LAYOUT_PATCH_DIR, converter, pins)
    else:
        converter.mkdir()
        with tarfile.open(args.converter_archive) as archive:
            archive.extractall(converter, filter='data')
        source = next(converter.iterdir())
        # Keep patch application inside this extracted source, including in worktrees.
        subprocess.run(['git', 'init', '-q'], cwd=source, check=True)
        for name in PATCHES:
            subprocess.run(['git','apply','--unidiff-zero',str(patches/name)],cwd=source,check=True)
    binary = out/'wasm2go'
    observed_run(['go','build','-mod=readonly','-trimpath','-buildvcs=false','-o',str(binary),'./cmd/wasm2go'],cwd=source,env=env,check=True,
                 phase='translate:converter-build', inputs=[args.converter_archive], outputs=[binary])
    module = out/'module'
    module.mkdir()
    (module/'go.mod').write_text('module example.com/mariamem-spike\n\ngo 1.26.0\n')
    generated = module/'generated'
    flags = []
    inputs = [out/'guest.wasm', binary]
    layout = {}
    if args.symbol_map:
        symbol_map = out/'function.map'
        names = out/'function-names.json'
        shutil.copyfile(args.symbol_map, symbol_map)
        if sha(symbol_map) != args.symbol_map_sha256:
            parser.error('copied symbol map checksum mismatch')
        flags = named_flags(symbol_map, names, NAMED_CHUNKS)
        inputs.append(symbol_map)
        layout = {'symbol_map_sha256': args.symbol_map_sha256,
                  'layout_patches_sha256': FORK_PATCHES,
                  'group_filename_cap_patch_sha256': sha(GROUP_FILENAME_CAP_PATCH),
                  'chunks': NAMED_CHUNKS,
                  'symbol_map_adapter_sha256': sha(SYMBOL_MAP_ADAPTER),
                  'symbol_names_adapter_sha256': sha(SYMBOL_NAMES_ADAPTER)}
    observed_run([str(binary), '-pure', *flags, '-i', str(out/'guest.wasm'), '-out-dir', str(generated),
                  '-pkg', 'generated', '-import', 'example.com/mariamem-spike/generated'],
                 env=env, check=True, phase='translate:wasm2go', inputs=inputs,
                 outputs=[generated/'generated.go'])
    if args.symbol_map:
        write_locations(generated, names)
    (generated/'base/spike_wait.go').write_text('package base\nfunc SpikeWait(m *Module) { if p := m.Threads.WaitThreads(); p != nil { panic(p) } }\n')
    shutil.copyfile(patches/'wait-contract-test.go.txt',generated/'base/spike_contract_test.go')
    inventory = {str(p.relative_to(generated)):sha(p) for p in sorted(generated.rglob('*')) if p.is_file()}
    record = {'guest_sha256':args.guest_sha256,'converter_commit':'00aa9c706bd201543ed977474c4ad419be9f3809','converter_archive_sha256':CONVERTER_SHA,'patched_converter_sha256':sha(binary),'patches_sha256':{name:sha(patches/name) for name in PATCHES},'files_sha256':inventory, **layout}
    (out/'input-manifest.json').write_text(json.dumps(record,indent=2)+'\n')
    print(out/'input-manifest.json')


if __name__ == '__main__':
    main()
