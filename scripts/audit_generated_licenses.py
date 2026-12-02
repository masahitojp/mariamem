#!/usr/bin/env python3
"""Repeat retained-function attribution; diagnostic only, never rewrite guest."""
from layout import GENERATED, GENERATED_CODE
import argparse
import json
from pathlib import Path
import re
import subprocess
from common import ROOT, digest
from named_go_functions import DEFINITION, FILE as LOCATIONS, load_locations


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ('linked','guest','function-map','host','output'):
        parser.add_argument('--'+name,type=Path,required=True)
    args=parser.parse_args()
    original=json.loads((ROOT/'release/generated-license-evidence.json').read_text())
    if digest(args.guest)!=original['guest_sha256'] or digest(args.linked)!=original['linked_sha256']:
        raise ValueError('not the canonical guest/link artifact')
    if digest(args.function_map)!=original['symbol_map_sha256']:
        raise ValueError('not the recorded canonical Binaryen function map')
    names={int(i):name for i,name in (line.split(':',1) for line in args.function_map.read_text().splitlines())}
    locations=load_locations(ROOT/GENERATED_CODE/LOCATIONS)
    nm=subprocess.check_output(['go','tool','nm',str(args.host)],text=True)
    retained={m[1] for line in nm.splitlines()
              if (m:=re.search(r'/code/(p[0-9]+\.(?:F_[A-Za-z0-9_]+|Fn[0-9]+))(?:\.abi0)?$',line))}
    definitions={}
    for row in original['retained_symbols'].values():
        matches={i:n for i,n in names.items() if re.search(row['pattern'],n)}
        native=[]
        generated_count=0
        for i,n in matches.items():
            entry=locations.get(str(i))
            if entry is None:
                continue
            if entry['symbol'] != n:
                raise ValueError('generated source symbol differs from the audited Wasm map')
            name=entry['go_name']
            path=ROOT/GENERATED_CODE/entry['file']
            if path not in definitions:
                definitions[path]=set(DEFINITION.findall(path.read_text()))
            if name not in definitions[path]:
                raise ValueError('generated definition differs from the audited function locations')
            generated_count += 1
            if entry['package']+'.'+name in retained:
                native.append({'index':i,'symbol':n,'generated_file':path.relative_to(ROOT).as_posix(),
                               'generated_function':name,'host_symbol_retained':True})
        if not native:
            raise ValueError('missing positive retained-function evidence')
        row.update(named_matches=len(matches),generated_definitions=generated_count,
                   host_named_definitions=len(native),examples=native[:3])
    buildinfo=subprocess.check_output(['go','version','-m',str(args.host)],text=True)
    revision=re.search(r'vcs.revision=([0-9a-f]{40})',buildinfo)
    source_commit=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
    if not revision or revision[1] != source_commit or 'vcs.modified=false' not in buildinfo:
        raise ValueError('host lacks clean source identity')
    original['audit_source_commit']=revision[1]
    original['generated_provenance_sha256']=digest(ROOT/(GENERATED / 'provenance.json'))
    original['audited_image_metadata_sha256']=digest(ROOT/GENERATED/'image/layout.json')
    original['result']='PASS: positive retained-function evidence for every recorded component family'
    original['method']='Pinned Binaryen133 symbol map reproduces guest bytes; actual canonical Go definitions and clean-source native host symbols re-audited.'
    original['host_check']={'source_commit':revision[1],'sha256':digest(args.host),
                            'buildinfo':buildinfo.replace(str(args.host),'mariamem-host'),
                            'note':'Diagnostic attribution, not new release approval.'}
    args.output.parent.mkdir(parents=True,exist_ok=True)
    args.output.write_text(json.dumps(original,indent=2)+'\n')
    print('Retained-library evidence reproduced:',args.output)


if __name__=='__main__':main()
