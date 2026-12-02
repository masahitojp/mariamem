#!/usr/bin/env bash
set -euo pipefail
scratch=$MARIAMEM_EXPERIMENT_TEMP
out=$MARIAMEM_EXPERIMENT_EVIDENCE
tooling=$(cd "$(dirname "$0")" && pwd)
source=$(git rev-parse --show-toplevel)
main_sha=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["source_commit"])' "$tooling/source-main.json")
test "$(git rev-parse HEAD)" = "$main_sha"
python3 "$source/scripts/git_identity.py" inspect HEAD > "$out/source-main.json"
cp "$tooling/source-harness.json" "$tooling/plan.json" "$out/" 2>/dev/null || test "$tooling" = "$out"
python3 - "$tooling" <<'PY'
import hashlib
from pathlib import Path
import sys
tooling = Path(sys.argv[1])
assert hashlib.sha256((tooling / "harness.tar.gz").read_bytes()).hexdigest() == (tooling / "harness-archive.sha256").read_text().strip()
PY
tar -xf "$tooling/harness.tar.gz" -C "$scratch"
python3 - "$scratch/harness/go.mod" "$source" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
p.write_text(p.read_text().replace("<MARIAMEM_SOURCE>", sys.argv[2]))
PY
harness="$scratch/harness"
python3 "$tooling/prepare_stats_ab.py" "$harness"
cp "$tooling/update_oracle_test.go.txt" "$harness/store/update_oracle_test.go"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOWORK=off GOENV=off GOMAXPROCS=8
case "$(uname -s)/$(uname -m)" in
  Linux/x86_64) arms=(v1-off v1-on v2-off v2-on) ;;
  Darwin/arm64) arms=(arm-off arm-on); export GOARM64=v8.0 ;;
  *) echo "Unexpected runner architecture"; exit 3 ;;
esac
go version
cd "$harness"
GOEXPERIMENT=nosimd go mod tidy
cp go.sum "$out/harness-go.sum"
for arm in "${arms[@]}"; do
  case "$arm" in
    v1-*) export GOAMD64=v1 ;;
    v2-*) export GOAMD64=v2 ;;
  esac
  case "$arm" in
    *-off) export GOEXPERIMENT=nosimd ;;
    *-on) export GOEXPERIMENT=simd ;;
  esac
  printf 'Building %s\n' "$arm"
  go list -json github.com/masahitojp/mariamem/internal/generatedgo/code/base > "$scratch/package-$arm.json"
  go list -deps ./store > "$out/deps-$arm.txt"
  go test -c -p 4 -o "$scratch/$arm.test" ./store
  go version -m "$scratch/$arm.test" > "$out/build-$arm.txt"
done
python3 "$tooling/measure.py" "${arms[@]}"
