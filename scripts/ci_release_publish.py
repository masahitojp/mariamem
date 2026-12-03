#!/usr/bin/env python3
"""Publish only the exact READY candidate; never rebuild, overwrite, or roll back."""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import tempfile

from generated_release import require, check_aggregate, expected_names, CONTRACT, version, write, stage
from ci_release_reuse import GitHub
from release_generated_ci import _restore_all_inputs
from release_plan import ready_bundle
from common import ROOT, digest


def command(args, root):
    result = subprocess.run(args, cwd=root, text=True, capture_output=True)
    if result.returncode:
        raise RuntimeError(f"{args[0]} {args[1]} failed: {result.stderr.strip()[-2000:]}")
    return result.stdout.strip()


def release_exists(repository, tag, root):
    result = subprocess.run(["gh", "api", f"repos/{repository}/releases/tags/{tag}"],
                            cwd=root, text=True, capture_output=True)
    if result.returncode == 0:
        return True
    if "HTTP 404" in result.stderr:
        return False
    raise RuntimeError("cannot check existing release: " + result.stderr.strip())


def restore_for_publication(root, commit, repository, candidate_run, evidence_run):
    """Authenticate aggregate READY and inputs; prepare() owns the one final guard."""
    require(all(type(run) is int and run > 0 for run in (candidate_run, evidence_run)),
            'publication requires exact candidate and evidence run IDs')
    ready_path = root / 'build/release/publication-ready.json'
    sums = root / 'build/release/SHA256SUMS'
    require(not ready_path.exists() and not sums.exists(), 'refuse replacing publication READY inputs')
    require(not any(p.is_symlink() for path in (ready_path, sums) for p in (path, *path.parents)),
            'symlink publication READY destination')
    api = GitHub(repository, os.environ.get('GITHUB_TOKEN') or os.environ.get('GH_TOKEN'))
    with tempfile.TemporaryDirectory(prefix='mariamem-publication-ready-') as temporary:
        archive = Path(temporary).resolve() / 'ready.zip'
        api.artifact(evidence_run, 'release-ready-' + commit, commit, archive)
        ready, reference = ready_bundle(archive, commit, version(root))
    require(reference is not None and reference['candidate_run'] == candidate_run
            and reference['evidence_run'] == evidence_run, 'publication qualification references differ')
    _restore_all_inputs(root, commit, candidate_run, evidence_run, api)
    write(ready_path, ready)
    sums.write_text(''.join(f'{sha}  {name}\n' for name, sha in sorted(ready['assets'].items())))
    return ready_path


def checked_notes(root, notes, version):
    if notes is None:
        suffix = f"{version['STAGE']}.{version['SERIAL']}" if version["STAGE"] else version["GIT_TAG"]
        notes = root / "release" / f"NOTES-{suffix}.md"
    notes = notes.resolve()
    require(notes.is_relative_to(root) and notes.is_file(), "release notes must belong to candidate checkout")
    require(not command(["git", "status", "--porcelain", "--", str(notes.relative_to(root))], root),
            "release notes are modified")
    require(command(["git", "ls-files", "--", str(notes.relative_to(root))], root),
            "release notes must be tracked")
    require(re.search(r"^#{1,6}\s+.*" + re.escape(version["GIT_TAG"]) + r"(?:\s|$)",
                      notes.read_text(), re.MULTILINE), "release notes heading does not identify canonical tag")
    return notes


def prepare(root, commit, notes, ready_path=None):
    require(re.fullmatch(r"[0-9a-f]{40}", commit) is not None, "candidate must be a full SHA")
    require(command(["git", "rev-parse", "HEAD"], root) == commit, "checkout is not exact candidate")
    require(not command(["git", "status", "--porcelain", "--untracked-files=no"], root),
            "candidate checkout has tracked changes")
    ready = json.loads((ready_path or root / "build/release/ci-ready.json").read_text())
    require(ready.get("version") == 3, "publication requires generated-Go aggregate platform READY")
    require(ready.get('contract') == CONTRACT, 'unknown aggregate artifact contract')
    checked = check_aggregate(root, commit)
    asset_names = expected_names
    require(ready == checked and ready.get("result") == "READY", "READY evidence differs from current guard")
    version = runpy.run_path(str(root / "python/mariamem/_version.py"))
    require(ready["source_commit"] == commit and ready["git_tag"] == version["GIT_TAG"]
            and ready["python_version"] == version["PYTHON_VERSION"], "release identity differs")
    require(set(ready["assets"]) == asset_names(version["PYTHON_VERSION"]), "unexpected release asset names")
    checksums = root / "build/release/SHA256SUMS"
    # JSON sorting may reorder assets; compare records, never tolerate duplicate names.
    entries = [line.split("  ") for line in checksums.read_text().splitlines()]
    require(len(entries) == len(ready["assets"]) and {name: sha for sha, name in entries} == ready["assets"],
            "SHA256SUMS differs from READY artifacts")
    notes = checked_notes(root, notes, version)
    # A CI handoff has no staged assets yet. Stage only after the complete guard
    # equals the authenticated aggregate receipt. Existing staging is never repaired.
    if not (root / 'build/release/publish').exists():
        stage(root, checked)
    paths = {name: root / "build/release/publish" / name for name in ready["assets"]}
    for name, path in paths.items():
        require(path.is_file() and digest(path) == ready["assets"][name], "artifact hash differs: " + name)
    staging = root / "build/release/publish"
    staging.mkdir(parents=True, exist_ok=True)
    for name, path in paths.items():
        if path.resolve() != (staging / name).resolve():
            shutil.copyfile(path, staging / name)
    shutil.copyfile(checksums, staging / "SHA256SUMS")
    hashes = {name: digest(staging / name) for name in [*ready["assets"], "SHA256SUMS"]}
    require(all(hashes[name] == sha for name, sha in ready["assets"].items()), "staged bytes differ")
    return {"version": ready['version'], **({'contract':ready['contract']} if ready['version']==3 else {}), "source_commit": commit, "git_tag": ready["git_tag"],
            "python_version": ready["python_version"], "assets": hashes,
            "prerelease": version["STAGE"] in {"alpha", "beta", "rc"},
            "platforms": ready["platforms"],
            "status": "PREPARED"}, staging, notes


def prepare_six_targets(root, commit, repository, notes, workflow, run, attempt, reuse):
    from release_candidate_preview import CONTRACT as SIX_TARGET_CONTRACT, stage_publication

    metadata = version(root)
    staging = root / 'build/release/publish'
    staging.parent.mkdir(parents=True, exist_ok=True)
    notes = checked_notes(root, notes, metadata)
    api = GitHub(repository, os.environ.get('GITHUB_TOKEN') or os.environ.get('GH_TOKEN'))
    qualification_run = reuse['run_id'] if reuse else run
    reference = stage_publication(api, qualification_run, commit, workflow, root, staging,
                                  current_attempt=None if reuse else attempt, expected_reference=reuse)
    return {'contract': SIX_TARGET_CONTRACT, 'source_commit': commit, 'git_tag': metadata['GIT_TAG'],
            'python_version': metadata['PYTHON_VERSION'], 'qualification': reference,
            'assets': {path.name: digest(path) for path in staging.iterdir()},
            'prerelease': metadata['STAGE'] in {'alpha', 'beta', 'rc'}, 'status': 'PREPARED'}, staging, notes


def publish(root, commit, repository, notes=None, dry_run=False, ready_path=None, *,
            candidate_run=None, evidence_run=None, six_target=False):
    root = Path(root).resolve()
    require(re.fullmatch(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+", repository) is not None,
            "invalid GitHub repository")
    report_path = root / "build/release/ci-publication.json"
    report = {"source_commit": commit, "repository": repository, "status": "FAILED", "stage": "guard"}
    try:
        if six_target:
            require(candidate_run is None and evidence_run is None and ready_path is None,
                    'six-target publication obtains qualification from this workflow')
            report, staging, notes = prepare_six_targets(
                root, commit, repository, Path(notes) if notes else None, os.environ['WORKFLOW_SHA'],
                int(os.environ['GITHUB_RUN_ID']), int(os.environ['GITHUB_RUN_ATTEMPT']),
                json.loads(os.environ.get('PREVIEW_REUSE') or 'null'))
        else:
            if candidate_run is not None or evidence_run is not None:
                require(ready_path is None, 'remote publication cannot override authenticated READY')
                report['stage'] = 'restore'
                ready_path = restore_for_publication(root, commit, repository, candidate_run, evidence_run)
                report['stage'] = 'guard'
            report, staging, notes = prepare(root, commit, Path(notes) if notes else None, ready_path)
        report.update(repository=repository, stage="remote-preflight")
        tag = report["git_tag"]
        remote = f"https://github.com/{repository}.git"
        local_tag = bool(command(["git", "tag", "--list", tag], root))
        remote_tag = bool(command(["git", "ls-remote", "--tags", remote,
                                   f"refs/tags/{tag}", f"refs/tags/{tag}^{{}}"], root))
        existing_release = release_exists(repository, tag, root)
        if six_target and dry_run:
            report['existing_destination'] = {'local_tag': local_tag, 'remote_tag': remote_tag,
                                              'github_release': existing_release}
        else:
            require(not local_tag, "release tag already exists locally")
            require(not remote_tag, "release tag already exists remotely")
            require(not existing_release, "GitHub release already exists")
        exposed = json.loads(command(["gh", "api", f"repos/{repository}/commits/{commit}"], root))
        require(exposed.get("sha") == commit, "exact candidate is not remotely available")
        if dry_run:
            report.update(status="DRY_RUN", stage="complete")
            return report
        if (root / "mariadb12/go.mod").is_file():
            from go_series_release import ensure_tags
            report["stage"] = "go-dependency-tags"
            report["go_tags"] = ensure_tags(root, "default", tag, repository, include_target=False)
        report["stage"] = "tag"
        command(["git", "tag", "-a", tag, commit, "-m", f"mariamem {tag}"], root)
        require(command(["git", "rev-parse", tag + "^{commit}"], root) == commit, "local tag target differs")
        # Push only the tag to the explicitly checked repository, never a branch.
        command(["git", "push", remote, f"refs/tags/{tag}:refs/tags/{tag}"], root)
        target = command(["git", "ls-remote", "--tags", remote, f"refs/tags/{tag}^{{}}"], root)
        require(target.split()[:1] == [commit], "published tag target differs")
        report["stage"] = "draft-upload"
        args = ["gh", "release", "create", tag, "--repo", repository, "--verify-tag", "--target", commit,
                "--title", f"mariamem {tag}", "--notes-file", str(notes), "--draft"]
        if report["prerelease"]:
            args.append("--prerelease")
        args.extend(str(staging / name) for name in report["assets"])
        command(args, root)
        report["stage"] = "uploaded-hashes"
        with tempfile.TemporaryDirectory(prefix="mariamem-published-") as temporary:
            command(["gh", "release", "download", tag, "--repo", repository, "--dir", temporary], root)
            require({path.name for path in Path(temporary).iterdir()} == set(report["assets"]),
                    "uploaded asset names differ")
            for name, sha in report["assets"].items():
                require(digest(Path(temporary) / name) == sha, "uploaded artifact hash differs: " + name)
        report["stage"] = "publish"
        command(["gh", "release", "edit", tag, "--repo", repository, "--draft=false"], root)
        release = json.loads(command(["gh", "api", f"repos/{repository}/releases/tags/{tag}"], root))
        require(release.get("tag_name") == tag and release.get("draft") is False
                and release.get("prerelease") == report["prerelease"], "published release metadata differs")
        require({asset["name"] for asset in release["assets"]} == set(report["assets"])
                and len(release["assets"]) == len(report["assets"]), "published asset names differ")
        report.update(status="PUBLISHED", stage="complete", release_url=release["html_url"])
        return report
    except Exception as error:
        report.update(status="FAILED", error=str(error))
        raise
    finally:
        report_path.parent.mkdir(parents=True, exist_ok=True)
        report_path.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=ROOT)
    parser.add_argument("--candidate-sha", required=True)
    parser.add_argument("--repository", required=True)
    parser.add_argument("--notes", type=Path)
    parser.add_argument("--ready", type=Path)
    parser.add_argument("--candidate-run", type=int)
    parser.add_argument("--evidence-run", type=int)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--six-target", action="store_true")
    args = parser.parse_args()
    notes = (args.notes if args.notes.is_absolute() else args.root / args.notes) if args.notes else None
    try:
        print(json.dumps(publish(args.root, args.candidate_sha, args.repository, notes, args.dry_run, args.ready,
                                 candidate_run=args.candidate_run, evidence_run=args.evidence_run,
                                 six_target=args.six_target), indent=2))
    except (ValueError, RuntimeError, OSError, KeyError) as error:
        print("Publication stopped: " + str(error))
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
