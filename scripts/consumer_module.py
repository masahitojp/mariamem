"""Build private Go module fixtures from candidate source."""
from layout import GENERATED
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import zipfile

MODULE = 'github.com/masahitojp/mariamem'
FIXED_MODULE = MODULE + '/mariadb12'
SUBMODULES = ('internal', 'internal/control', GENERATED.as_posix(), 'mariadb12')


def module_directory(module):
    if module == MODULE:
        return Path('.')
    if not module.startswith(MODULE + '/') or module[len(MODULE) + 1:] not in SUBMODULES:
        raise ValueError('unknown mariamem module: ' + module)
    return Path(module[len(MODULE) + 1:])


def module_versions(root, tag, *, module=MODULE):
    root = Path(root)
    versions = {module: tag}
    for directory in ('.', *SUBMODULES):
        go_mod = root / directory / 'go.mod'
        if not go_mod.is_file():
            continue
        for name, version in re.findall(
                rf'^\s*(?:require\s+)?({re.escape(MODULE)}/\S+)\s+(v\S+)\s*(?://.*)?$',
                go_mod.read_text(), re.M):
            module_directory(name)
            if versions.setdefault(name, version) != version:
                raise ValueError(f'inconsistent module version for {name}')
    return versions


def source_files(root):
    """Return verifyable source bytes for a root or an already selected module."""
    root = Path(root)
    if not (root / 'internal/go.mod').is_file() and not re.search(
            rf'^\s*(?:require\s+)?{re.escape(MODULE)}/internal\s', (root / 'go.mod').read_text(), re.M):
        paths = sorted(p for base in (root, root / 'internal', root / 'mariamemtest') for p in
                       (base.glob('*.go') if base == root else (p for suffix in ('*.go', '*.s') for p in base.rglob(suffix)))
                       if not p.name.endswith('_test.go'))
        paths += sorted((root / (GENERATED / 'image')).glob('layout.json'))
    else:
        paths = sorted(p for p in (*root.glob('*.go'), *(root / 'mariamemtest').glob('*.go'))
                       if not p.name.endswith('_test.go'))
    return paths + [root / name for name in ('go.mod', 'go.sum', 'LICENSE', 'release/inputs.lock.json')]


def source_identity(root):
    files = {p.relative_to(root).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
             for p in source_files(root)}
    return hashlib.sha256(json.dumps(files, sort_keys=True).encode()).hexdigest()


def distribution_files(root, module):
    base = root / module_directory(module)
    if module == MODULE:
        return {p.relative_to(root): p for p in source_files(root)}
    files = {}
    for path in base.rglob('*'):
        relative = path.relative_to(base)
        if not path.is_file() or path.is_symlink() or 'vendor' in relative.parts:
            continue
        if any((base / parent / 'go.mod').is_file() for parent in relative.parents if parent != Path('.')):
            continue
        if path.suffix in {'.go', '.s'} or path.name in {'go.mod', 'go.sum', 'LICENSE', 'layout.json', 'provenance.json'}:
            files[relative] = path
    files.setdefault(Path('LICENSE'), root / 'LICENSE')
    return files


def prepare_proxy(root, work, tag, *, module=MODULE, discovery_tag=None, revision=None):
    root = Path(root)
    versions = module_versions(root, tag, module=module)
    if discovery_tag is not None:
        versions[MODULE] = discovery_tag
    vcs_root = root
    if revision is not None:
        if (root / '.git').is_file():
            # x/mod expects a .git directory. The shared clone holds no checkout
            # and points at this worktree's exact immutable objects.
            vcs_root = work / 'git'
            subprocess.run(['git', 'clone', '--quiet', '--shared', '--no-checkout',
                            str(root), str(vcs_root)], check=True)
        packer = work / ('go-module-zip.exe' if os.name == 'nt' else 'go-module-zip')
        subprocess.run(['go', 'build', '-o', str(packer), '.'],
                       cwd=root / 'scripts/go_module_zip', env={**os.environ, 'GOWORK': 'off'},
                       check=True)
    for name, version in versions.items():
        directory = work / 'proxy' / name / '@v'
        directory.mkdir(parents=True)
        source = root / module_directory(name)
        (directory / f'{version}.mod').write_bytes((source / 'go.mod').read_bytes())
        info = json.dumps({'Version': version, 'Time': '2026-09-29T00:00:00Z'})
        (directory / f'{version}.info').write_text(info)
        (directory / 'list').write_text(version + '\n')
        archive_path = directory / f'{version}.zip'
        if revision is not None:
            relative = source.relative_to(root).as_posix()
            subprocess.run([str(packer), str(archive_path), name, version, str(vcs_root),
                            revision, '' if relative == '.' else relative], check=True)
            continue
        with zipfile.ZipFile(archive_path, 'w', zipfile.ZIP_DEFLATED) as archive:
            for relative, path in distribution_files(root, name).items():
                archive.write(path, f'{name}@{version}/{relative.as_posix()}')
    return work / 'proxy'
