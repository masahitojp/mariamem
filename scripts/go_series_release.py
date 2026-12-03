"""Verify a Go distribution from an external workspace and bind its module tags."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import zipfile

from common import ROOT
from consumer_module import FIXED_MODULE, MODULE, distribution_files, module_directory, module_versions, prepare_proxy
from git_identity import require_commit
from layout import GENERATED

TARGETS = {"default": MODULE, "mariadb12": FIXED_MODULE}
GUEST = MODULE + '/' + GENERATED.as_posix()
VERSION = re.compile(r'v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)(?:-(?:alpha|beta|rc)\.(?:0|[1-9][0-9]*))?')


def command(argv, cwd, env=None):
    return subprocess.check_output(argv, cwd=cwd, env=env, text=True).strip()


def require(condition, message):
    if not condition:
        raise ValueError(message)


def guest_version(root):
    inputs = json.loads((root / "release/inputs.lock.json").read_text())["inputs"]
    guest, = (item["version"] for item in inputs if item.get("name") == "mariadb")
    return guest


def guest_sha(root):
    return json.loads((root / GENERATED / 'provenance.json').read_text())['guest_sha256']


def tag_refs(root, target, version):
    require(VERSION.fullmatch(version), 'expected a versioned Go release tag')
    module = TARGETS[target]
    versions = module_versions(root, version, module=module)
    if target == "mariadb12":
        versions.pop(MODULE + "/internal/control", None)
    refs = {}
    for name, ver in versions.items():
        directory = module_directory(name)
        tag = ver if directory == Path('.') else f'{directory.as_posix()}/{ver}'
        refs[tag] = directory
    # Push dependencies first so an installer never observes an incomplete graph.
    package_tag = version if target == 'default' else target + '/' + version
    last = refs.pop(package_tag)
    refs[package_tag] = last
    return refs


def verify_cache(cache, expected_sha, candidate=None, *, target=MODULE):
    project_cache = cache / "cache/download" / MODULE
    guest_archives = []
    for archive in sorted(project_cache.rglob("*.zip")):
        with zipfile.ZipFile(archive) as zipped:
            prefix = archive.parent.parent.relative_to(project_cache).as_posix()
            module_path = MODULE if prefix == '.' else f'{MODULE}/{prefix}'
            version = archive.stem
            root = f'{module_path}@{version}/'
            contents = {name[len(root):]: name for name in zipped.namelist() if name.startswith(root)}
            for filename in contents:
                if filename.endswith('guest_identity.go') or filename == 'provenance.json' or filename.startswith('internal/generatedgo/'):
                    require(module_path == GUEST, f'guest source in unexpected module: {module_path}')
            if candidate is not None and (module_path != MODULE or target == MODULE):
                for relative, expected in distribution_files(candidate, module_path).items():
                    name = relative.as_posix()
                    require(name in contents and zipped.read(contents[name]) == expected.read_bytes(),
                            f'Go module source differs: {module_path}/{name}')
            if module_path != GUEST:
                continue
            require('provenance.json' in contents and 'guest_identity.go' in contents,
                    'guest module provenance is missing')
            provenance = json.loads(zipped.read(contents['provenance.json']))
            require(provenance['guest_sha256'] == expected_sha, 'guest ZIP identity differs')
            require(expected_sha.encode() in zipped.read(contents['guest_identity.go']),
                    'guest ZIP compiled identity differs')
            guest_archives.append(str(archive.relative_to(project_cache)))
    require(len(guest_archives) == 1, 'expected exactly one selected guest ZIP')
    return guest_archives[0]


def smoke(root, target, version, mode):
    require(VERSION.fullmatch(version), 'expected a versioned Go release tag')
    expected_version = guest_version(root)
    expected_sha = guest_sha(root)
    module = TARGETS[target]
    require(not command(['git', 'status', '--porcelain'], root), 'Go distribution requires exact clean source')
    revision = command(['git', 'rev-parse', 'HEAD'], root)
    with tempfile.TemporaryDirectory(prefix="mariamem-go-series-") as directory:
        work = Path(directory).resolve()
        env = dict(os.environ, GOWORK='off', GOENV='off', GOFLAGS='-modcacherw', GONOPROXY='none',
                   GOMODCACHE=str(work / 'modcache'), MARIAMEM_EXPECT_GUEST=expected_version,
                   GIT_TERMINAL_PROMPT='0')
        if mode == 'candidate':
            proxy = prepare_proxy(root, work, version, module=module,
                                  discovery_tag=version if target == 'mariadb12' else None, revision=revision)
            upstream = os.environ.get("MARIAMEM_TEST_DEPENDENCY_PROXY", "https://proxy.golang.org")
            env.update(GOPROXY=proxy.as_uri() + ',' + upstream, GONOSUMDB=MODULE)
        else:
            env.update(GOPROXY='https://proxy.golang.org,direct', GONOSUMDB='', GOSUMDB='sum.golang.org')
        project = work / "consumer"
        project.mkdir()
        command(['go', 'mod', 'init', 'example.com/go-series-consumer'], project, env)
        for source in (root / 'tests/go_series_consumer').glob('*.go.txt'):
            text = source.read_text().replace(MODULE + '"', module + '"').replace(
                MODULE + '/mariamemtest"', module + '/mariamemtest"')
            (project / source.stem).write_text(text)
        command(['go', 'get', f'{module}/mariamemtest@{version}'], project, env)
        modules = command(['go', 'list', '-m', 'all'], project, env).splitlines()
        require(f'{module} {version}' in modules, 'requested distribution was not selected')
        if target == 'mariadb12':
            require(not any(line.split()[0] == MODULE for line in modules), 'fixed release depends on default')
        if mode == 'published':
            resolved = json.loads(command(['go', 'list', '-m', '-json', f'{module}@{version}'],
                                           project, dict(env, GOPROXY='direct')))
            require(resolved.get('Origin', {}).get('Hash') == revision, 'published module commit differs')
        archive = verify_cache(Path(env['GOMODCACHE']), expected_sha, root, target=module)
        subprocess.run(['go', 'test', '-trimpath', '-vet=off', '-count=1', '-v', '.'],
                       cwd=project, env=env, check=True, stdout=None)
        return {'target': target, 'module': module, 'version': version, 'mariadb': expected_version,
                'guest_sha256': expected_sha, 'guest_archive': archive,
                'source_commit': revision}


def ensure_tags(root, target, version, repository, *, include_target):
    commit = require_commit(root, command(['git', 'rev-parse', 'HEAD'], root)).source_commit
    require(re.fullmatch(r'[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+', repository), 'invalid repository')
    remote = f'https://github.com/{repository}.git'
    refs = tag_refs(root, target, version)
    public_tag = next(reversed(refs))
    planned = [(tag, directory) for tag, directory in refs.items() if include_target or tag != public_tag]
    missing = []
    for tag, directory in planned:
        ref = f'refs/tags/{tag}'
        rows = command(['git', 'ls-remote', '--tags', remote, ref, ref + '^{}'], root).splitlines()
        existing = {name: sha for sha, name in (row.split() for row in rows)}
        remote_commit = existing.get(ref + '^{}', existing.get(ref))
        if not remote_commit:
            missing.append(ref)
            continue
        require(remote_commit == commit or tag != public_tag, f'release tag target differs: {tag}')
        # An already-published dependency can be shared by later product versions
        # when its exact module contents match the selected candidate.
        if remote_commit != commit:
            subprocess.run(['git', 'fetch', '--no-tags', remote, remote_commit], cwd=root, check=True)
            prefix = directory.as_posix()
            tree = command(['git', 'rev-parse', f'{commit}:{prefix}'], root)
            require(command(['git', 'rev-parse', f'{remote_commit}:{prefix}'], root) == tree,
                    f'internal tag contents differ: {tag}; advance its module version')
    for ref in missing:
        subprocess.run(['git', 'push', remote, f'{commit}:{ref}'], cwd=root, check=True)
    return list(refs)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('operation', choices=['candidate', 'published', 'tags'])
    parser.add_argument('--root', type=Path, default=ROOT)
    parser.add_argument('--target', choices=TARGETS, required=True)
    parser.add_argument('--version', required=True)
    parser.add_argument('--repository')
    args = parser.parse_args()
    if args.operation == 'tags':
        if args.target != 'mariadb12' or not args.repository:
            parser.error('tags requires the fixed Go target and repository')
        print(json.dumps(ensure_tags(args.root, args.target, args.version, args.repository, include_target=True)))
    else:
        print(json.dumps(smoke(args.root, args.target, args.version, args.operation), sort_keys=True))


if __name__ == '__main__':
    main()
