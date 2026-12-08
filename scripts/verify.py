#!/usr/bin/env python3
"""Small local entry points for development, integration, release, and benchmarks."""
from layout import BENCHMARKS as BENCHMARK_ROOT, GENERATED

import argparse
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
from build_feedback import go_environment, run as observed_run


ROOT = Path(__file__).resolve().parents[1]
# Existing source-only oracles run before generated-Go compilation. The later
# broad pytest invocation excludes these owners, not their guarantees.
SOURCE_TESTS = ["tests/test_generated_runtime_inventory.py",
                "tests/test_distribution_licenses.py",
                "tests/test_packaging_license_mirrors.py",
                "tests/test_timer_source.py",
                "tests/test_uca_copy_source.py", "tests/test_dictionary_wait_source.py", "tests/test_dictionary_wait_runtime.py"]
BENCHMARKS = {
    "envelope": "memory_envelope.py",
    "competitive": "testcontainers_compare.py",
    "go-isolation": "go_isolation.py",
    "isolation": "isolation_baseline.py",
    "ready": "ready_to_query.py",
    "seeded": "seeded_database.py",
    "parallel": "parallel_databases.py",
    "memory": "memory_scaling.py",
}


def run(argv, *, env=None):
    print("+", " ".join(map(str, argv)), flush=True)
    outputs = ([argv[argv.index('-o')+1]] if argv[:2] == ['go', 'build'] and '-o' in argv else [])
    observed_run([str(arg) for arg in argv], cwd=ROOT, env=go_environment(env), check=True,
                 phase='verify:'+str(argv[0])+':'+str(argv[1]), outputs=outputs,
                 inputs=[ROOT/'go.mod', ROOT/'release/generated-go-inputs.json',
                         ROOT/(GENERATED / 'provenance.json')])


MODULE_PACKAGES = ["./internal/...", "./internal/control/...", "./internal/generatedgo/...", "./mariadb12/..."]
DAILY_GO_PACKAGES = [".", "./cmd/...", "./mariamemtest/...", *MODULE_PACKAGES]


def check(scope="full", *, profile="full"):
    if profile not in ("daily", "full"):
        raise ValueError("unknown verification profile")
    if scope not in ("full", "python", "docs"):
        raise ValueError("unknown check scope")
    if scope != "full":
        run([sys.executable, "scripts/check_version.py"])
        if scope == "python":
            env = os.environ.copy()
            env.pop("MARIAMEM_TEST_HOST", None)
            env.pop("MARIAMEM_ROUTING_HOST", None)
            env.pop("MARIAMEM_NATIVE_DIR", None)
            env["PYTHONPATH"] = str(ROOT / "python")
            run([sys.executable, "-m", "pytest", "tests", "--ignore=tests/consumer",
                 "--ignore=tests/historical", "-q"], env=env)
        run([sys.executable, "scripts/check_public.py"])
        run(["git", "diff", "--check"])
        return
    run([sys.executable, "scripts/check_version.py"])
    run([sys.executable, "scripts/verify_generated_runtime.py"])
    run([sys.executable, "scripts/generate_go_series.py", "--series", "12", "--check"])
    env = os.environ.copy()
    env.pop("MARIAMEM_TEST_HOST", None)
    env.pop("MARIAMEM_ROUTING_HOST", None)
    env.pop("MARIAMEM_NATIVE_DIR", None)
    env["PYTHONPATH"] = str(ROOT / "python")
    run([sys.executable, "-m", "pytest", *SOURCE_TESTS, "-q"], env=env)
    packages = DAILY_GO_PACKAGES if profile == "daily" else ["./...", *MODULE_PACKAGES]
    # Both profiles have an explicit vet owner below; avoid the default subset.
    run(["go", "test", "-p", "1", "-vet=off", *packages])
    # wasm2go emits dead structured-control fallthrough. Retain every other
    # analyzer there; handwritten runtime/shim/API packages retain full vet.
    tool_dir = subprocess.check_output(["go", "env", "GOTOOLDIR"], cwd=ROOT,
                                      env=go_environment(), text=True).strip()
    env = dict(os.environ, MARIAMEM_VET_TOOL=str(Path(tool_dir)/"vet"), MARIAMEM_VET_PROFILE=profile)
    run(["go", "vet", "-p", "1", "-vettool="+str(ROOT/"scripts/vet_generated.py"), *packages], env=env)
    # Opt-in real-host pytest cases must stay skipped in the ordinary check,
    # even if a developer has a native bundle configured in their shell.
    env = os.environ.copy()
    env.pop("MARIAMEM_TEST_HOST", None)
    env.pop("MARIAMEM_ROUTING_HOST", None)
    env.pop("MARIAMEM_NATIVE_DIR", None)
    env["PYTHONPATH"] = str(ROOT / "python")
    run([sys.executable, "-m", "pytest", "tests", "--ignore=tests/consumer", "--ignore=tests/historical",
         *("--ignore=" + path for path in SOURCE_TESTS), "-q"], env=env)
    if profile == "full":
        # Native component controls belong to Release, not Python/tooling PRs.
        # Missing compilers must fail that owner rather than silently skip.
        run([sys.executable, "-m", "pytest", "tests/native", "-q"],
            env=dict(env, MARIAMEM_REQUIRE_PREPARED_C="1"))
    run([sys.executable, "scripts/check_public.py"])


def integration(host=None):
    if host is not None:
        from git_identity import verify_go_binary
        host = Path(host).resolve()
        commit = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
        verify_go_binary(ROOT, host, commit)
    shared_host = host
    env = os.environ.copy()
    env.pop("MARIAMEM_NATIVE_DIR", None)
    env.pop("MARIAMEM_RUNTIME", None)
    env["MARIAMEM_TEST_DEFAULT"] = "1"
    env["PYTHONPATH"] = str(ROOT / "python")
    # v0.4 keeps handwritten/runtime race coverage. Full generated guest races
    # are a documented shared-memory-model limitation, not a release gate.
    run(["go", "test", "-race", "-p", "1", "./internal/artifacts", "./internal/serveropt", "./internal/generatedgo/code/base",
         "./internal/generatedgo", "./internal/generatedgo/image", "./internal/generatedgo/imagelayout", "./internal/nativewire", "./internal/host",
         "./internal/snapshot", "./internal/live", "./internal/control", "./internal/prepared", "./mariamemtest", ".", "-count=1"], env=env)
    command = ["go", "test"]
    run([*command, "-tags=integration", "./tests/gointegration",
         "-count=1", "-timeout=3m"], env=env)
    # These tests deliberately clear native overrides and execute the full guest.
    run(["go", "test", "-tags=integration", "./tests/godefault",
         "-count=1", "-timeout=3m"], env=env)
    # Guest OOB failures must trap without terminating the host process.
    run(["go", "test", "-p", "1", "-tags=integration", "./tests/generatedmemory",
         "-count=1", "-timeout=3m"], env=env)
    run(["go", "test", "-p", "1", "-tags=integration", "./internal/generatedgo",
         "-run=^Test(WorkerTrapActualGuestNotifiesAndIsolatesPeer|DictionaryWaitActualGuest|ShutdownModeFailureActualGuest)$", "-count=1", "-timeout=3m"], env=env)
    with tempfile.TemporaryDirectory(prefix="mariamem-integration-") as temporary:
        host = shared_host or Path(temporary) / "mariamem-host"
        if shared_host is None:
            run(["go", "build", "-p", "1", "-o", host, "./cmd/mariamem-host"], env=env)
        env["MARIAMEM_TEST_HOST"] = str(host)
        # Reuse the integration host/cache; full browser/native/installed acceptance
        # belongs to Release CI.
        run([sys.executable, "tests/live_acceptance/smoke.py", "--host", host], env=env)
        run(["go", "run", "./tests/live_acceptance/go_consumer", "-source-smoke"], env=env)
        timeout_test = "tests/test_python_timeout.py::test_normal_close_is_idempotent"
        print("Forced query-timeout reclamation remains a separate diagnostic; "
              "normal Close remains required.", flush=True)
        run([sys.executable, "-m", "pytest", timeout_test,
             "tests/test_python_multiclient.py", "tests/test_python_wire.py",
             "tests/test_owned_snapshot.py", "tests/test_routine_runtime.py",
             "tests/test_text_multi_runtime.py", "tests/test_python_server_options.py", "-q"], env=env)
        run([sys.executable, "tests/snapshots.py"], env=env)
        run([sys.executable, "scripts/check_prepared_consumers.py", "--host", host,
             "--output", Path(temporary)/"prepared-consumers"], env=env)


def require_local_infile_smoke(env):
    name = "TestLoadDataLocalTCP"
    command = ["go", "test", "-p", "1", "-vet=off", "-tags=integration", "-json",
               "./tests/gointegration", "-run", "^" + name + "$", "-count=1", "-timeout=45s"]
    print("+", " ".join(command), flush=True)
    result = observed_run(command, cwd=ROOT, env=go_environment(env), text=True,
                          stdout=subprocess.PIPE, phase="verify:go:local-infile-smoke")
    print(result.stdout, end="")
    result.check_returncode()
    if not any(row.get("Test") == name and row.get("Action") == "pass"
               for row in map(json.loads, result.stdout.splitlines())):
        raise ValueError("LOCAL INFILE smoke test did not pass (missing or skipped)")


def smoke():
    """Representative source runtime checks without browser/native/ORM campaigns."""
    env = os.environ.copy()
    env.pop("MARIAMEM_NATIVE_DIR", None)
    env.pop("MARIAMEM_RUNTIME", None)
    env["PYTHONPATH"] = str(ROOT / "python")
    with tempfile.TemporaryDirectory(prefix="mariamem-smoke-") as temporary:
        host = Path(temporary) / "mariamem-host"
        run(["go", "build", "-p", "1", "-o", host, "./cmd/mariamem-host"], env=env)
        from pypi_smoke import native_platform
        from release_version import PYTHON_VERSION
        run([sys.executable, "scripts/pypi_smoke.py", PYTHON_VERSION,
             native_platform(), "--host", host], env=env)
        run([sys.executable, "tests/live_acceptance/smoke.py", "--host", host], env=env)
        run(["go", "run", "./tests/live_acceptance/go_consumer", "-source-smoke"], env=env)
    # Same-process Go transport shares the core session/ownership boundary.
    run(["go", "test", "-p", "1", "-vet=off", "-tags", "integration",
         "./tests/godefault", "-run", "^TestInProcess", "-count=1"], env=env)

    # Exercise shutdown-purpose selection and nonzero SQL timing on Fresh/Forks
    # through the public API in normal CI, including both TCP and Pipe.
    run(["go", "test", "-p", "1", "-vet=off", "-tags", "integration",
         "./tests/gointegration", "-run", "^(TestShutdownModeSnapshotAndResnapshot|TestAnalyzeTimerFreshAndFork)$",
         "-count=1"], env=env)
    require_local_infile_smoke(env)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    checks = commands.add_parser("check", help="source checks; full includes generated Go compile/vet")
    checks.add_argument("--profile", choices=("full", "daily"), default="full")
    checks.add_argument("--scope", choices=("full", "python", "docs"), default="full")
    commands.add_parser("smoke", help="daily source DB/Live representative checks")
    integrations = commands.add_parser("integration", help="release guest acceptance, focused runtime race and Python lifecycle checks")
    integrations.add_argument("--host", type=Path, help="use a verified exact-source host instead of rebuilding")
    release = commands.add_parser("release-check", help="release guard; verify a local or CI candidate")
    release.add_argument("--ci-candidate-sha")
    release.add_argument("--platform", choices=("darwin-arm64", "ubuntu24.04-x86_64"))
    release.add_argument("--candidate-root", type=Path, help="exact CI candidate checkout")
    bench = commands.add_parser("bench", help="run one optional lifecycle benchmark")
    bench.add_argument("workload", choices=BENCHMARKS)
    args, extra = parser.parse_known_args()
    if args.command != "bench" and extra:
        parser.error("unexpected arguments: " + " ".join(extra))
    if args.command == "check":
        check(args.scope, profile=args.profile)
    elif args.command == "smoke":
        smoke()
    elif args.command == "integration":
        integration(args.host)
    elif args.command == "release-check":
        if args.ci_candidate_sha:
            command = [sys.executable, "scripts/release_generated_ci.py", "guard",
                       "--candidate-sha", args.ci_candidate_sha]
            if args.candidate_root:
                command.extend(["--root", args.candidate_root])
            if args.platform:
                command.extend(["--platform", args.platform])
            run(command)
        else:
            if args.candidate_root or args.platform:
                parser.error("candidate root/platform requires --ci-candidate-sha")
            run([sys.executable, "scripts/check_release.py"])
    else:
        run([sys.executable, ROOT / BENCHMARK_ROOT / BENCHMARKS[args.workload], *extra])


if __name__ == "__main__":
    main()
