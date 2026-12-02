"""Paired original P1 process wall times and per-load stock time."""
from collections import Counter
import json
import os
from pathlib import Path
import platform
import re
import resource
from statistics import median
import subprocess
import time
import sys

evidence = Path(os.environ["MARIAMEM_EXPERIMENT_EVIDENCE"])
scratch = Path(os.environ["MARIAMEM_EXPERIMENT_TEMP"])
suite = "^Test(ListOrders|GetOrder|TopProducts|SearchProducts|RevenueByCategory|CreateOrder|CancelOrder|ShipOrder|DeleteUser|ApplyDiscount)$"
arms = tuple(sys.argv[1:])
assert arms in (("v1-off", "v1-on", "v2-off", "v2-on"), ("arm-off", "arm-on"))
suppressed = ("MARIAMEM_", "MODELCASE_", "MARIA_", "GO", "STOCK_", "REVENUE_", "AIO_", "SEED_", "WAIT_NOTIFY", "IO_GATE")
environment = {k: v for k, v in os.environ.items() if not k.startswith(suppressed)}
settings = dict(GOMAXPROCS="8", GOGC="100", MODELCASE_MATCHED="1", MARIA_AUDIT_OF="1",
                REVENUE_PREAGG="1", MARIA_ASYNC_CLOSE="0")
environment.update(settings)
if platform.system() == "Darwin":
    cpu = subprocess.check_output(["sysctl", "-n", "machdep.cpu.brand_string"], text=True).strip()
    os_version = "macOS " + platform.mac_ver()[0]
else:
    cpu = next(line.split(":", 1)[1].strip() for line in Path("/proc/cpuinfo").read_text().splitlines()
               if line.startswith("model name"))
    os_version = platform.freedesktop_os_release()["PRETTY_NAME"]
machine = dict(os=os_version, platform=platform.platform(), cpu=cpu, architecture=platform.machine())
builds = {}
for arm in arms:
    package = json.loads((scratch / f"package-{arm}.json").read_text())
    asm = sorted(name for name in package.get("SFiles", []) if name.startswith("simd_asm_"))
    assert bool(asm) == (not arm.startswith("v1-")), (arm, asm)
    info = (evidence / f"build-{arm}.txt").read_text()
    assert "go1.27.4" in info and "CGO_ENABLED=0" in info
    if arm.endswith("-on"):
        assert "GOEXPERIMENT=simd" in info
    else:
        assert "GOEXPERIMENT=simd" not in info
    dep = (evidence / f"deps-{arm}.txt").read_text().splitlines()
    builds[arm] = dict(mariamem_simd_asm=asm, go_simd_dependency=[x for x in dep if x == "simd" or x.startswith("simd/")])
rows = []
known_lanes = None

def cpu_seconds():
    usage = resource.getrusage(resource.RUSAGE_CHILDREN)
    return usage.ru_utime + usage.ru_stime

def run(arm, block=None, oracle_name=None):
    mode = "default"
    global known_lanes
    local = dict(environment, MODELCASE_STATS_MODE=mode)
    trace, probe = scratch / "trace.json", scratch / "stock.json"
    timed = block is not None
    if timed:
        trace.unlink(missing_ok=True)
        probe.unlink(missing_ok=True)
        local.update(MODELCASE_TRACE=str(trace), MODELCASE_UPDATE_PROBE=str(probe))

    cpu_before = cpu_seconds()
    start = time.perf_counter_ns()
    process = subprocess.run(
        [str(scratch / f"{arm}.test"), "-test.run=" + (suite if timed else f"^{oracle_name}$"),
         "-test.parallel=1", "-test.timeout=35s", "-test.v"],
        cwd=scratch, env=local, capture_output=True, text=True, timeout=45,
    )
    elapsed_ms = (time.perf_counter_ns() - start) / 1e6
    cpu_ms = (cpu_seconds() - cpu_before) * 1000
    if not timed or process.returncode:
        label = f"oracle-{oracle_name}" if not timed else f"failed-{block}"
        (evidence / f"{label}-{mode}-{arm}.log").write_text(process.stdout + process.stderr)
    process.check_returncode()

    if not timed:
        assert f"--- PASS: {oracle_name}" in process.stdout
        if oracle_name == "TestMatchedSemantics":
            return None
        assert "UPDATE_ORACLE=500 stocks; 40 totals; 100 lines; 40 audits; Fork isolation" in process.stdout
        result = json.loads(re.search(r"^STATS_SETTINGS=(.+)$", process.stdout, re.M)[1])
        assert (result["use_stat_tables"] == "NEVER") == (mode == "never")
        return result

    data = json.loads(trace.read_text())
    spans = data["spans"]
    kinds = Counter(span["kind"] for span in spans)
    names = Counter(span["name"] for span in spans)
    assert (kinds["read"], kinds["write"], names["sample"], names["fork"], names["final_cleanup"]) == (50, 20, 21, 20, 1)
    lanes = sorted((span["kind"], span["lane"]) for span in spans if span["kind"] in ("read", "write"))
    assert len(lanes) == len(set(lanes)) == 70
    if known_lanes is None:
        known_lanes = lanes
    assert known_lanes == lanes
    loads = json.loads(probe.read_text())["Loads"]
    assert len(loads) == 21 and all(load["Calls"] == 100 and load["Nanos"] > 0 for load in loads)
    row = dict(block=block, mode=mode, arm=arm, process_ms=elapsed_ms, cpu_ms=cpu_ms,
               suite_ms=data["elapsed_ms"], stock_ms_per_100=median(load["Nanos"] for load in loads) / 1e6,
               sample_ms=median(s["end_ms"] - s["start_ms"] for s in spans if s["name"] == "sample"),
               fork_ms=median(s["end_ms"] - s["start_ms"] for s in spans if s["name"] == "fork"),
               stock_exec_calls=2100, cases=len(lanes))
    rows.append(row)
    with (evidence / "pairs.jsonl").open("a") as output:
        output.write(json.dumps(row, separators=(",", ":")) + "\n")
    print(f"{mode} block {block + 1} {arm:9} wall={elapsed_ms:.1f}ms stock={row['stock_ms_per_100']:.2f}ms/100", flush=True)

(evidence / "pairs.jsonl").write_text("")
oracle = {}
for arm in arms:
    run(arm, oracle_name="TestMatchedSemantics")
    oracle[arm] = run(arm, oracle_name="TestUpdateFixtureOracle")
assert all(value == oracle[arms[0]] for value in oracle.values())

if len(arms) == 2:
    orders = [arms, arms[::-1]] * 3
    comparisons = [(arms[0], arms[1])]
else:
    rotations = [arms[i:] + arms[:i] for i in range(len(arms))]
    orders = [item for order in rotations for item in (order, order[::-1])]
    comparisons = [("v1-off", "v1-on"), ("v2-off", "v2-on"), ("v1-off", "v2-off"), ("v1-on", "v2-on")]
for block, order in enumerate(orders):
    for arm in order:
        run(arm, block)

keys = ("process_ms", "cpu_ms", "suite_ms", "stock_ms_per_100", "sample_ms", "fork_ms")
matched = [{row["arm"]: row for row in rows if row["block"] == block} for block in range(len(orders))]
assert all(set(pair) == set(arms) for pair in matched)
summary = {}
for reference, comparison in comparisons:
    metrics = {}
    for key in keys:
        a, b = ([pair[arm][key] for pair in matched] for arm in (reference, comparison))
        deltas = [y - x for x, y in zip(a, b, strict=True)]
        metrics[key] = dict(baseline_median=median(a), candidate_median=median(b),
                            paired_median_delta=median(deltas), faster_pairs=sum(d < 0 for d in deltas),
                            baseline_adjacent_spread=median(abs(y - x) for x, y in zip(a, a[1:])),
                            paired_deltas=deltas)
    summary[f"{reference}_to_{comparison}"] = metrics
    print(reference, comparison, metrics["process_ms"], flush=True)
(evidence / "result.json").write_text(json.dumps(
    dict(machine=machine, builds=builds, settings=settings, oracle=oracle,
         summary=summary, rows=rows, lanes=known_lanes), indent=2) + "\n")
