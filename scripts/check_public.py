#!/usr/bin/env python3
"""Check the explicitly selected public source files (not local build outputs)."""
import ast
import json
import os
from pathlib import Path
import re
from common import ROOT, digest

TOP_FILES = {".gitignore", ".gitattributes", "README.md", "CONTRIBUTING.md", "LICENSE", "NOTICE",
             "THIRD_PARTY_LICENSES", "go.mod", "go.sum", "go.work", "go.work.sum", "mariamem.go", "mariamem_test.go", "disconnect_test.go",
             "close_operation.go", "close_operation_test.go", "connection.go", "errors.go", "snapshot.go", "live.go", "live_test.go", "native_version.go"}
TOP_DIRS = {"cmd", "internal", "mariamemtest", "mariadb12", "python", "guest", "scripts", "tests", "docs", "licenses", "release", ".github", "benchmarks"}
EXCLUDED = {"__pycache__", ".pytest_cache", "_native"}
# Repository guidance is public on GitHub but is not part of corresponding source.
REPOSITORY_ONLY_FILES = {"AGENTS.md", ".agents/skills/release/SKILL.md",
                         ".agents/skills/experiment-workspace/SKILL.md",
                         ".agents/skills/review/SKILL.md",
                         ".agents/skills/create-issue/SKILL.md",
                         ".agents/skills/polish-issue/SKILL.md"}


def public_files(root=None):
    root = ROOT if root is None else Path(root)
    found = []
    for directory, dirs, files in os.walk(root):
        base = Path(directory)
        for name in list(dirs):
            path = base / name
            rel = path.relative_to(root)
            ignored = (name in EXCLUDED or name.endswith(".egg-info") or
                       rel.parts in ((".git",), ("build",), (".venv",), ("python", "build"),
                                     ("tests", "runs"), ("tests", "evidence"), ("benchmarks", "results")))
            if ignored:
                dirs.remove(name)
            elif path.is_symlink():
                raise ValueError(f"symlink in publication set: {rel}")
        for name in files:
            path = base / name
            rel = path.relative_to(root)
            # Linked worktrees use a root .git file rather than a directory.
            if rel.parts == (".git",):
                continue
            if name == ".DS_Store" or path.suffix == ".pyc":
                continue
            if rel.as_posix() in REPOSITORY_ONLY_FILES:
                continue
            if rel.parts[0] not in TOP_DIRS and rel.as_posix() not in TOP_FILES:
                raise ValueError(f"unexpected file outside publication allowlist: {rel}")
            if path.is_symlink():
                raise ValueError(f"symlink in publication set: {rel}")
            if path.suffix in (".pyc", ".wasm", ".wasmu", ".whl", ".zip", ".gz", ".log"):
                raise ValueError(f"generated/binary file in publication set: {rel}")
            if path.name.endswith(".zip.base64") or (rel.parts[:2] == ("docs", "reviews") and path.suffix == ".base64"):
                raise ValueError(f"encoded CI archive in publication set: {rel}")
            found.append(path)
    return sorted(found)


# #158: these literals describe selection/test inputs, never load review files.
REVIEW_LITERAL_OWNERS = {
    "scripts/check_benchmark_evidence.py",  # storage inventory, never an executable review input
    "tests/test_benchmark_evidence.py",  # synthetic evidence paths

    "scripts/check_public.py",  # this lint's own path vocabulary
    "scripts/development_scope.py",  # changed-path classification
    "tests/test_development_scope.py",  # synthetic changed-path cases
    "tests/test_evidence_retention.py",  # synthetic forbidden-input cases
}


def review_input_references(text):
    """Find literal Python review paths, excluding prose, URLs and docstrings.

    This is a source-boundary lint, not dataflow analysis: dynamically constructed
    paths still require author review. Recognize both full and Path / fragments.
    """
    tree = ast.parse(text)
    docstrings = set()
    for node in ast.walk(tree):
        if isinstance(node, (ast.Module, ast.ClassDef, ast.FunctionDef, ast.AsyncFunctionDef)):
            if node.body and isinstance(node.body[0], ast.Expr):
                value = node.body[0].value
                if isinstance(value, ast.Constant) and isinstance(value.value, str):
                    docstrings.add(id(value))

    def literal(node):
        if isinstance(node, ast.Constant) and isinstance(node.value, str):
            return node.value
        if isinstance(node, ast.BinOp) and isinstance(node.op, (ast.Div, ast.Add)):
            left, right = literal(node.left), literal(node.right)
            return left + ("/" if isinstance(node.op, ast.Div) else "") + right
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id == "Path":
            return "/".join(literal(arg) for arg in node.args)
        return ""

    # A fixed historical URL is metadata, including a statically concatenated
    # URL. Do not mistake its component string literals for local inputs.
    url_nodes = set()
    for node in ast.walk(tree):
        if re.match(r"https?://", literal(node)):
            url_nodes.update(id(child) for child in ast.walk(node))

    return sorted({node.lineno for node in ast.walk(tree)
                   if id(node) not in docstrings | url_nodes
                   and literal(node) != "docs/reviews/go.mod"  # module boundary, not review data
                   and re.search(r"(?:^|/)docs/reviews(?:/|$)",
                                 literal(node).replace("\\", "/"))})


def check(root=None):
    root = ROOT if root is None else Path(root)
    errors = []
    paths = public_files(root)
    for path in paths:
        rel = path.relative_to(root).as_posix()
        try:
            text = path.read_text()
        except UnicodeDecodeError:
            errors.append(f"non-text file: {rel}")
            continue
        if (rel.startswith(("scripts/", "tests/")) and path.suffix == ".py"
                and rel not in REVIEW_LITERAL_OWNERS):
            lines = review_input_references(text)
            if lines:
                errors.append(f"review path in maintained Python input: {rel}:{lines}; move the input to its fixture owner")
        # Generic checks avoid embedding the developer's personal path in this tool.
        patterns = (r"/Users/[^\s/]+/", r"/home/[^\s/]+/", r"(?i)-----BEGIN .*PRIVATE KEY-----",
                    r"\bgh[pousr]_[A-Za-z0-9]{30,}\b", r"\bgithub_pat_[A-Za-z0-9_]{30,}\b")
        if rel != "scripts/check_public.py" and any(re.search(pattern, text) for pattern in patterns):
            errors.append(f"local path or credential-like content: {rel}")
        if rel != "scripts/check_public.py" and re.search(r"(?:investigation|experiments)/", text):
            errors.append(f"reference to non-product workspace: {rel}")
    if errors:
        raise ValueError("\n".join(errors))
    return {"passed": True, "files": {p.relative_to(root).as_posix(): digest(p) for p in paths}}


if __name__ == "__main__":
    from check_benchmark_evidence import main as check_evidence
    check_evidence()
    result = check()
    (ROOT / "build").mkdir(exist_ok=True)
    (ROOT / "build/public-source-check.json").write_text(json.dumps(result, indent=2) + "\n")
    print(f"Public source check passed: {len(result['files'])} files")
