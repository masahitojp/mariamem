"""Consume the shared wheel and run installed Python / external-module Go acceptance."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT=Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'scripts'))
from consumer_module import MODULE, module_versions, prepare_proxy
from release_version import GIT_TAG


def run(argv,**kwargs):
    print('+',' '.join(map(str,argv)),flush=True)
    return subprocess.run(list(map(str,argv)),check=True,text=True,**kwargs)


def resolve_modules(project, versions, proxy, env):
    # Prefetch every first-party ZIP locally. A missing dependency must not be
    # satisfied by a published module with the same version or by direct Git.
    cache = Path(env['GOMODCACHE']).resolve()
    for name, version in versions.items():
        info = json.loads(run(['go', 'mod', 'download', '-json', f'{name}@{version}'],
                              cwd=project, env=dict(env, GOPROXY=proxy.as_uri()),
                              stdout=subprocess.PIPE).stdout)
        if (info['Path'] != name or info['Version'] != version or not info.get('Sum')
                or not Path(info['Dir']).resolve().is_relative_to(cache)):
            raise ValueError(f'wrong candidate download for {name}')
    run(['go', 'mod', 'tidy'], cwd=project, env=env)
    # A required module with no imported packages (e.g. internal/control) may
    # have no Dir in `go list`; the explicit ZIP download above proves its source.
    rows = run(['go', 'list', '-m', '-f',
                '{{.Path}}\t{{.Version}}\t{{if .Replace}}replace{{end}}', *versions],
               cwd=project, env=env, capture_output=True).stdout.splitlines()
    selected = {}
    for row in rows:
        name, version, replace = row.split('\t')
        if replace:
            raise ValueError(f'consumer replaced {name}')
        selected[name] = version
    if selected != versions:
        raise ValueError(f'wrong candidate module versions: {selected}')
    return selected


def go_consumer(out, revision):
    with tempfile.TemporaryDirectory(prefix='mariamem-installed-live-') as tmp:
        work = Path(tmp).resolve()
        if work.is_relative_to(ROOT):
            raise ValueError('Live Go consumer must run outside the source checkout')
        proxy = prepare_proxy(ROOT, work, GIT_TAG, revision=revision)
        project = work / 'consumer'
        project.mkdir()
        shutil.copyfile(Path(__file__).with_name('go_consumer') / 'main.go', project / 'main.go')
        (project / 'go.mod').write_text('module example.com/live-consumer\n\ngo 1.26.0\n\n'
                                        f'require {MODULE} {GIT_TAG}\n')
        shutil.copyfile(ROOT / 'go.sum', project / 'go.sum')
        env = dict(os.environ, GOWORK='off', GOENV='off', GOFLAGS='-modcacherw',
                   GOMODCACHE=str(work / 'cache'), GONOPROXY='none', GONOSUMDB=MODULE,
                   GOSUMDB='sum.golang.org', GOPROXY=proxy.as_uri() + ',https://proxy.golang.org')
        selected = resolve_modules(project, module_versions(ROOT, GIT_TAG), proxy, env)
        with (out / 'go.txt').open('w') as log:
            run(['go', 'run', '-mod=readonly', '.'], cwd=project, env=env, stdout=log, stderr=subprocess.STDOUT)
        receipt = json.loads((out / 'go.txt').read_text().splitlines()[-1])
        assert receipt['result'] == 'PASS_EXTERNAL_GO_LIVE'
        return dict(receipt, modules=selected)


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);parser.add_argument('--expected-source-commit',required=True)
    parser.add_argument("--skip-go", action="store_true", help="Python-only run; another interpreter owns Go acceptance")
    args=parser.parse_args();out=args.output.resolve();out.mkdir(parents=True)
    from git_identity import require_commit
    require_commit(ROOT,args.expected_source_commit)
    assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()==args.expected_source_commit
    from release_runtime import stage
    wheel, _ = stage(ROOT, args.expected_source_commit)
    venv=out/'venv';run([sys.executable,'-m','venv',venv])
    python=venv/'bin/python'
    run([python,'-m','pip','install','--no-index','--no-deps',wheel])
    # Use the already installed, pinned PyMySQL without any network or source SDK.
    import pymysql
    site=Path(subprocess.check_output([python,'-c','import sysconfig; print(sysconfig.get_paths()["purelib"])'],text=True).strip())
    shutil.copytree(Path(pymysql.__file__).parent,site/'pymysql')
    shutil.copy2(Path(__file__).with_name('installed_python.py'),out/'installed_python.py')
    env=os.environ.copy();env.pop('PYTHONPATH',None)
    with (out/'python.txt').open('w') as log:run([python,out/'installed_python.py'],cwd=out,env=env,stdout=log,stderr=subprocess.STDOUT)
    py=json.loads((out/'python.txt').read_text().splitlines()[-1])
    assert py['result']=='PASS_INSTALLED_PYTHON_LIVE' and str(site) in py['module']
    go=dict(result='NOT_RUN', reason='Go acceptance belongs to the first interpreter')
    if not args.skip_go:
        go=go_consumer(out, args.expected_source_commit)
    result='PASS_INSTALLED_PYTHON_LIVE' if args.skip_go else 'PASS_INSTALLED_LIVE'
    (out/'result.json').write_text(json.dumps(dict(result=result,source_commit=args.expected_source_commit,wheel_sha256=hashlib.sha256(wheel.read_bytes()).hexdigest(),python=py,go=go),indent=2)+'\n')
    # These are recreatable consumer environments, not durable evidence.
    shutil.rmtree(venv)
    return 0


if __name__=='__main__':raise SystemExit(main())
