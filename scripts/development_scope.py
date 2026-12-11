#!/usr/bin/env python3
"""Select local development checks from the event diff, never release receipts.

Unknown inputs conservatively require source checks + representative smoke.
This selector produces an execution plan, not reusable runtime or final-artifact qualification evidence.
"""
import argparse
from fnmatch import fnmatchcase
from functools import lru_cache
import json
import os
from pathlib import Path
import subprocess

from git_identity import require_commit
from check_benchmark_evidence import known_inert, maintained
from check_development_docs import current_release_notes_path

ROOT = Path(__file__).resolve().parents[1]
V047_ARCHIVE_COMMIT = '3831bd3c9cfa82931b0ae6956ac3dbdb9ffa9d3d'
V047_EVIDENCE_PREFIX = 'benchmarks/v047-upstream-evidence/'
# Original tree for retired development records. Only exact deletions of blobs
# in these reviewed groups qualify; current consumer/acceptance receipts don't.
REVIEW_ARCHIVE_COMMIT = '541db12ce0da1d19263c0744145910179b3afdea'
REVIEW_PREFIX = 'docs/reviews/'
RETIRED_REVIEW_GROUPS = (
    'macos-platform-cache-evidence', 'snapshot-owned-root-productization-evidence',
    'v06x-prepared-p[1-4]-*', 'v06x-prepared-call-*', 'v06x-prepared-long-data-*',
    'v06x-prepared-param-*', 'v06x-prepared-execute-evidence',
)
V047_RETAINED_DOCS = {
    'benchmarks/v047-product-validation.md',
    'benchmarks/v047-upstream-evidence/README.md',
    'benchmarks/v047-upstream-evidence/SHA256SUMS',
}
PYTHON_README = 'python/README.md'
# Every maintained workflow has a reviewed classification. New workflow paths
# remain conservative until assigned here; the inventory test catches omissions.
WORKFLOW_SCOPES = {
    ".github/workflows/additional-v062-build.yml": "python",
    ".github/workflows/linux-wheel.yml": "python",
    ".github/workflows/windows-boundary.yml": "python",
    ".github/workflows/macos-native-candidate.yml": "python",
    ".github/workflows/prepared-output-installed.yml": "python",
    ".github/workflows/prepared-output-product.yml": "python",
    ".github/workflows/prepared-output-acceptance.yml": "python",
    '.github/workflows/dict-wait-experiment.yml': 'python',
    '.github/workflows/issue123-layout.yml': 'python',
    '.github/workflows/disconnect-notify.yml': 'python',
    '.github/workflows/shutdown-candidate.yml': 'python',
    '.github/workflows/check.yml': 'python',
    '.github/workflows/release-candidate-ready.yml': 'python',
    ".github/workflows/go-series-release.yml": "python",
    '.github/workflows/v044-product-validation.yml': 'python',
    '.github/workflows/live-host.yml': 'python',
    '.github/workflows/dump-import-productization.yml': 'python',
    '.github/workflows/django-lifecycle.yml': 'python',
    '.github/workflows/connection-routing.yml': 'python',
    '.github/workflows/preparation-migration.yml': 'python',
    '.github/workflows/worker-failure.yml': 'python',
    '.github/workflows/uca-canonical.yml': 'python',
    '.github/workflows/lexer-canonical-input.yml': 'python',
    '.github/workflows/startup-cap-candidate.yml': 'python',
    '.github/workflows/timer-product.yml': 'python',
}
# Explicit tooling boundaries; do not classify every .py file as runtime-free.
TOOLING = {
    "scripts/additional_v062.py",
    "scripts/check_benchmark_evidence.py",
    "tests/workflow_model.py", "tests/workflow-requirements.txt",
    "tests/routing_acceptance/unit-requirements.txt",
    # Historical test relocation does not change current runtime behavior.
    'tests/historical/test_v04_direct_link_report.py',
    'tests/historical/test_ubuntu_product_performance.py',
    # Classification metadata is consumed only by the source inventory test.
    'release/wasix-host-stubs.json',
    # Archived measurement recipes; reproduction explicitly checks out its
    # pinned source and does not execute these in runtime/release qualification.
    'docs/benchmarks/go126-vs-go127-evidence/build.py',
    'docs/benchmarks/go126-vs-go127-evidence/profile.py',
    'docs/benchmarks/go126-vs-go127-evidence/summarize.py',
    'tests/verify_alpha.py', 'tests/consumer/run_gorm.py', 'tests/consumer/run_sqlalchemy.py',
    'scripts/generated_release_acceptance.py', 'scripts/release_generated_ci.py', 'scripts/release_runtime.py',
    'scripts/validate_product_candidate.py', 'scripts/guest_smoke/main.go',
    'benchmarks/ownedprepared/test_tools.py',
    'scripts/published_assets.py', 'benchmarks/measurement_summary.py',
    'benchmarks/v04_candidate.py',
    'scripts/development_scope.py', 'scripts/check_development_docs.py',
    'scripts/check_public.py', 'scripts/check_version.py',
    'scripts/git_identity.py', 'scripts/experiment_workspace.py', 'scripts/experiment_disk.py',
    'scripts/release_features.py', 'scripts/release_prepare.py', 'scripts/release_version.py', 'scripts/release_plan.py',
    'scripts/release_candidate_preview.py',
    'scripts/release_preparation_checks.py', 'scripts/runtime_validation.py',
    'scripts/ci_release_reuse.py', 'scripts/ci_release_publish.py',
    'scripts/pypi_release.py', 'scripts/pypi_smoke.py',
    'release/baselines/v0.6.2.json',  # immutable publication identity; no runtime build input
    'scripts/ci_release_summary.py', 'scripts/check_release.py',
    'scripts/resume_after_ci.py',  # optional local PR notifier, not executed by Actions
    'scripts/distribution_licenses.py', 'scripts/audit_generated_licenses.py',
    'scripts/update_evidence_records.py', 'release/attribution-tolerance.json',
    'scripts/consumer_module.py', 'scripts/consumer_acceptance.py',
    '.agents/skills/release/SKILL.md',
    '.agents/skills/experiment-workspace/SKILL.md',
    '.agents/skills/review/SKILL.md',
    '.agents/skills/create-issue/SKILL.md',
    '.agents/skills/polish-issue/SKILL.md',
}
# Only already-owned non-real-host suites are runtime-free. New test files are
# unknown until deliberately assigned a responsibility, even if named .py.
PURE_TESTS = {
    "tests/test_benchmark_evidence.py",
    "tests/test_generate_review_go.py",
    "tests/test_layout.py", "tests/test_evidence_retention.py",
    "tests/test_static_image_workflow.py", "tests/test_canonical_toolchain_pins.py",


    "tests/test_additional_v062.py",
    "tests/test_workflow_model.py",
    'tests/test_ci_efficiency.py', 'tests/test_ci_efficiency_summary.py',
    'tests/test_ci_runtime_selection.py', 'tests/test_live_ci_workflow.py',
    'tests/test_dump_ci_workflow.py', 'tests/test_django_recipe_workflow.py',
    'tests/test_routing_ci_workflow.py', 'tests/test_release_runtime.py',
    'tests/test_measurement_summary.py', 'tests/test_published_assets.py',
    'tests/test_benchmark_inputs.py',
    'tests/test_ci_publication_workflow.py', 'tests/test_publication_handoff.py', 'tests/test_publication_handoff.py',
    'tests/test_ci_release_publish.py', 'tests/test_pypi_release.py',
    'tests/test_ci_release_reuse.py',
    'tests/test_release_candidate_preview.py',
    'tests/test_competitive_benchmark.py',
    'tests/test_consumer_acceptance.py',
    'tests/test_deployment.py',
    'tests/test_development_cleanup.py',
    'tests/test_development_scope.py',
    'tests/test_check_development_docs.py',
    'tests/test_distribution_licenses.py', 'tests/test_update_evidence_records.py',
    'tests/test_experiment_workspace.py', 'tests/test_resume_after_ci.py',
    'tests/test_final_latency.py',
    'tests/test_generated_default.py',
    'tests/test_generated_release.py',
    'tests/test_generated_runtime_inventory.py',
    'tests/test_git_identity.py',
    'tests/test_go_isolation.py',
    'tests/test_guest_auth_hooks.py',
    'tests/test_guest_provenance.py',
    'tests/test_guest_repro_tools.py',
    'tests/test_guest_startup_timing.py',
    'tests/test_startup_concurrency.py',
    'tests/test_init_diagnostics.py',
    'tests/test_isolation_baseline.py',
    'tests/test_memory_envelope.py',
    'tests/test_native_target.py',
    'tests/test_owned_snapshot_unit.py',
    'tests/test_packaging_license_mirrors.py',
    'tests/test_practical_suites.py',
    'tests/test_prepared_auth_keys.py',
    'tests/test_python_diagnostics.py',
    'tests/test_release_docs.py',
    'tests/test_release_features.py', 'tests/test_release_plan.py',
    'tests/test_release_prepare.py',
    'tests/test_release_tools.py',
    'tests/test_release_version.py',
    'tests/test_runtime_sources.py',
    'tests/test_runtime_validation.py',
    'tests/test_snapshot_copy.py',
    'tests/test_verification_report.py',
    'tests/test_vet_generated.py',
}


@lru_cache(maxsize=8)
def archive_blobs(root, commit, prefix):
    """Index only the named paths at an immutable source commit."""
    actual = subprocess.check_output(
        ['git', '-C', str(root), 'rev-parse', '--verify', commit + '^{commit}'],
        stderr=subprocess.PIPE,
    ).decode().strip()
    if actual != commit:
        raise ValueError('archive commit identity mismatch')
    out = subprocess.check_output(
        ['git', '-C', str(root), 'ls-tree', '-rz', commit, '--', prefix],
        stderr=subprocess.PIPE,
    )
    blobs = {}
    for row in out.split(b'\0'):
        if row:
            meta, raw = row.split(b'\t', 1)
            path = raw.decode()
            if prefix == REVIEW_PREFIX:
                group, sep, _ = path.removeprefix(prefix).partition('/')
                if not sep or not any(fnmatchcase(group, pattern) for pattern in RETIRED_REVIEW_GROUPS):
                    continue
            blobs[path] = meta.split()[2].decode()
    return blobs


def verified_archive_deletions(root, base, candidate):
    """Only reviewed, unmodified historical inputs may take the docs-only path."""
    root_str = str(Path(root).resolve())
    archive = {}
    for commit, prefix in ((V047_ARCHIVE_COMMIT, V047_EVIDENCE_PREFIX),
                           (REVIEW_ARCHIVE_COMMIT, REVIEW_PREFIX)):
        try:
            archive.update(archive_blobs(root_str, commit, prefix))
        except (ValueError, subprocess.CalledProcessError):
            continue  # No proof for this archive; leave its paths conservative.
    proc = subprocess.run(
        ['git', 'diff', '--raw', '--no-renames', '--no-abbrev', '-z', base, candidate, '--'],
        cwd=root, check=True, capture_output=True,
    )
    tokens = proc.stdout.split(b'\0')
    verified = set()
    i = 0
    while i + 1 < len(tokens):
        header = tokens[i]
        if not header:
            i += 1
            continue
        path = tokens[i + 1].decode('utf-8')
        i += 2
        if not header.startswith(b':'):
            continue
        parts = header[1:].decode('ascii').split()
        if len(parts) < 5:
            continue
        old_sha, status = parts[2], parts[4]
        if (status == 'D' and archive.get(path) == old_sha
                and not (path.startswith(V047_EVIDENCE_PREFIX) and maintained(path))):
            verified.add(path)
    return frozenset(verified)


def safe_current_release_notes_path(root):
    version_file = Path(root) / 'python/mariamem/_version.py'
    if not version_file.is_file():
        return None
    return current_release_notes_path(root)


def safe_known_inert(path, root):
    try:
        return known_inert(path, root=root)
    except (ValueError, subprocess.CalledProcessError):
        return False


def boundary(path, *, root=ROOT, verified_deletions=frozenset()):
    if safe_known_inert(path, root):
        return 'docs'
    if path in verified_deletions:
        return 'docs'
    p = Path(path)
    if p.is_absolute() or '..' in p.parts:
        return 'runtime'
    # Reviewed, inert measurement data only. Other docs inputs/extensions still
    # fail closed; this is not a blanket exemption for documentation directories.
    if any(path.startswith(prefix) for prefix in (
            'docs/benchmarks/go126-vs-go127-evidence/',
            'docs/reviews/memfs-discovery-evidence/')) and (
            p.suffix in ('.json', '.csv', '.txt') or p.name == 'SHA256SUMS'):
        return 'docs'
    current_notes = safe_current_release_notes_path(root)
    if path == PYTHON_README or path in V047_RETAINED_DOCS or (current_notes is not None and path == current_notes):
        return 'docs'
    # Explicit inert historical documents; do not exempt active release inputs
    # or benchmark programs by directory or suffix.
    if path in ('README.md', 'CONTRIBUTING.md', 'AGENTS.md',
                'benchmarks/README.md', 'benchmarks/fast-tranche-baseline.md',
                'release/NOTES-v0.4.6-draft.md', 'release/NOTES-v0.5.3.md', 'release/NOTES-v0.6.0.md',
                'docs/reviews/v044-runtime-validation-intent.json',
                'docs/reviews/v045-p1-evidence.json') or (path.startswith('docs/') and p.suffix == '.md'):
        return 'docs'
    if path in WORKFLOW_SCOPES:
        return WORKFLOW_SCOPES[path]
    if path in TOOLING:
        return 'python'
    if path in PURE_TESTS:
        return 'python'
    return 'runtime'


def select(paths, *, fallback=None, root=ROOT, verified_deletions=frozenset()):
    current_notes = safe_current_release_notes_path(root)
    scopes = {boundary(path, root=root, verified_deletions=verified_deletions) for path in paths}
    full = bool(fallback or not paths or 'runtime' in scopes)
    check_release_notes = not full and current_notes is not None and any(path == current_notes for path in paths)
    check_python_readme = not full and any(path == PYTHON_README for path in paths)
    check_v047_evidence = not full and any(
        path in V047_RETAINED_DOCS or (path.startswith(V047_EVIDENCE_PREFIX) and path in verified_deletions)
        for path in paths
    )
    both_snapshot_models = bool(fallback or not paths or any(path in {
        '.github/workflows/check.yml', 'scripts/development_scope.py', 'snapshot.go',
    } for path in paths))
    return {'version': 1, 'check_scope': 'full' if full else ('python' if 'python' in scopes else 'docs'),
            # Linux ABI/OS acceptance accompanies full runtime changes and direct
            # packaging changes; #172/#253 keep python/README.md on the sdist/Twine check.
            'linux_wheel': full or any((path.startswith('python/') and path != PYTHON_README) or path in {
                '.github/workflows/check.yml', '.github/workflows/linux-wheel.yml',
                'scripts/build_alpha.py', 'scripts/native_target.py', 'scripts/linux_wheel_acceptance.py',
                'scripts/wheel_metadata.py', 'scripts/pypi_smoke.py', 'scripts/development_scope.py',
                'tests/test_linux_distribution.py'} for path in paths),
            'integration': full,
            'snapshot_model': both_snapshot_models or any(
                path.startswith(('tests/formal/snapshot/', 'internal/nativewire/', 'guest/native/'))
                or path == 'tests/gointegration/capture_settle_test.go' for path in paths),
            'snapshot_admission_model': both_snapshot_models or any(
                path.startswith('tests/formal/snapshot-admission/')
                or path in {'mariamem.go', 'mariamem_test.go'} for path in paths),
            'check_release_notes': check_release_notes,
            'check_python_readme': check_python_readme,
            'check_v047_evidence': check_v047_evidence,
            'changed_paths': sorted(set(paths)),
            'reason': fallback or ('unknown/runtime input' if full else 'local changed-input classification')}


def event_base(event, name):
    if name == 'pull_request':
        return event.get('pull_request', {}).get('base', {}).get('sha')
    if name == 'push':
        return event.get('before')
    return None


def plan(root, candidate, base):
    # Candidate identity is never silently downgraded. No tag-object inputs.
    require_commit(root, candidate)
    if not base or base == '0' * 40:
        result = select([], fallback='event base unavailable; full verification', root=root)
    else:
        try:
            require_commit(root, base)
            proc = subprocess.run(['git', 'diff', '--name-only', '--no-renames', '-z', base, candidate, '--'],
                                  cwd=root, check=True, capture_output=True)
            paths = proc.stdout.decode('utf-8').split('\0')[:-1]
            deletions = verified_archive_deletions(root, base, candidate)
            result = select(paths, root=root, verified_deletions=deletions)
        except (ValueError, subprocess.CalledProcessError, UnicodeError):
            result = select([], fallback='event diff unavailable; full verification', root=root)
    return {**result, 'source_commit': candidate, 'base_commit': base}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, default=ROOT)
    parser.add_argument('--candidate-sha', required=True)
    parser.add_argument('--base-sha')
    parser.add_argument('--github-output', action='store_true')
    args = parser.parse_args()
    base = args.base_sha
    if base is None and os.environ.get('GITHUB_EVENT_PATH'):
        event = json.loads(Path(os.environ['GITHUB_EVENT_PATH']).read_text())
        base = event_base(event, os.environ.get('GITHUB_EVENT_NAME'))
    result = plan(args.root, args.candidate_sha, base)
    print(json.dumps(result, indent=2))
    if args.github_output:
        with Path(os.environ['GITHUB_OUTPUT']).open('a') as output:
            output.write('check_scope=' + result['check_scope'] + '\n')
            output.write('linux_wheel=' + str(result['linux_wheel']).lower() + '\n')
            output.write('integration=' + str(result['integration']).lower() + '\n')
            for key in ('snapshot_model', 'snapshot_admission_model'):
                output.write(f'{key}={str(result[key]).lower()}\n')
            output.write('check_release_notes=' + str(result['check_release_notes']).lower() + '\n')
            output.write('check_python_readme=' + str(result['check_python_readme']).lower() + '\n')
            output.write('check_v047_evidence=' + str(result['check_v047_evidence']).lower() + '\n')


if __name__ == '__main__':
    main()
