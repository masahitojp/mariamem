"""Exercise Live's real Go module resolution with tiny local ZIPs and no network."""
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import zipfile

import pytest

HERE = Path(__file__).parent
spec = importlib.util.spec_from_file_location('live_installed', HERE/'live_acceptance/installed.py')
live = importlib.util.module_from_spec(spec)
spec.loader.exec_module(live)


@pytest.mark.parametrize('missing', [False, True])
def test_live_resolves_all_candidate_zips_before_allowing_external_dependencies(tmp_path, missing):
    module = live.MODULE
    dep = module + '/internal'
    versions = {module: 'v0.8.0', dep: 'v0.1.0'}
    proxy, fallback, cache, project = [tmp_path / key for key in ('proxy', 'fallback', 'cache', 'app')]
    for name, version in versions.items():
        mod = f'module {name}\n\ngo 1.20\n'
        src = 'package fixture\n'
        if name == module:
            mod += f'\nrequire {dep} {versions[dep]}\n'
            src += f'import _ "{dep}"\n'
        directory = proxy / name / '@v'
        directory.mkdir(parents=True)
        (directory/f'{version}.mod').write_text(mod)
        (directory/f'{version}.info').write_text(json.dumps({'Version': version, 'Time': '2026-01-01T00:00:00Z'}))
        with zipfile.ZipFile(directory/f'{version}.zip', 'w') as z:
            for filename, data in [('go.mod', mod), ('fixture.go', src)]:
                z.writestr(f'{name}@{version}/{filename}', data)
    # A healthy fallback has the exact same version: downloading a missing
    # first-party ZIP from it would make the acceptance result a false pass.
    shutil.copytree(proxy, fallback)
    project.mkdir()
    (project/'main.go').write_text(f'package main\nimport _ "{module}"\nfunc main() {{}}\n')
    (project/'go.mod').write_text(f'module example.com/test\n\ngo 1.20\n\nrequire {module} {versions[module]}\n')
    env = dict(os.environ, GOPROXY=proxy.as_uri()+','+fallback.as_uri(), GOWORK='off',
               GOENV='off', GOTOOLCHAIN='local', GOFLAGS='-modcacherw', GOMODCACHE=str(cache),
               GONOPROXY='none', GONOSUMDB=module, GOSUMDB='sum.golang.org')
    if missing:
        (proxy/dep/'@v'/'v0.1.0.zip').unlink()
        with pytest.raises(subprocess.CalledProcessError) as error:
            live.resolve_modules(project, versions, proxy, env)
        assert error.value.cmd[:3] == ['go', 'mod', 'download']
    else:
        assert live.resolve_modules(project, versions, proxy, env) == versions
