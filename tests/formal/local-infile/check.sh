#!/bin/sh
set -eu

jar=${1:?usage: sh check.sh /absolute/path/to/tla2tools.jar}
case "$jar" in
    /*) [ -r "$jar" ] || { echo "cannot read $jar" >&2; exit 2; } ;;
    *) echo 'use an absolute path to tla2tools.jar' >&2; exit 2 ;;
esac
cd "$(dirname "$0")"
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
cp LocalInfile.tla LocalInfileScope.tla "$scratch/"
cd "$scratch"

check_model() {
    model=$1 name=$2 variant=$3 assertions=$4 expected=$5
    printf 'SPECIFICATION Spec\nCONSTANT Variant = "%s"\n%s\nCHECK_DEADLOCK FALSE\n' \
        "$variant" "$assertions" > Case.cfg
    status=0
    java -XX:+UseParallelGC -cp "$jar" tlc2.TLC -workers 1 -metadir "states-$name" \
        -config Case.cfg "$model.tla" > "$name.log" 2>&1 || status=$?
    printf '\n=== %s ===\n' "$name"
    if [ "$expected" = pass ]; then
        [ "$status" -eq 0 ] && grep -Fq 'Model checking completed. No error has been found.' "$name.log" \
            || { cat "$name.log"; exit 1; }
        grep -E '^Model checking completed|^[0-9]+ states generated' "$name.log"
    else
        [ "$status" -ne 0 ] && grep -Fq "$expected" "$name.log" \
            || { cat "$name.log"; exit 1; }
        grep -F "$expected" "$name.log"
    fi
}

check_model LocalInfile upload-reference reference 'INVARIANTS TypeOK RequestRequiresServerOptIn RequestRequiresCapability OnlyAllowedFileSendsBytes NoLocalFallback ReuseOnlyAfterFinal ObservedCutLeavesNoRows ObservedCutIsLocal
PROPERTY RetirementProgress' pass

for invariant in NotLoaded NotServerDisabled NotCapabilityDenied NotClientDenied NotRetiredAfterUpload NotReusedAfterClientRefusal; do
    check_model LocalInfile "reach-$invariant" reference "INVARIANT $invariant" "Invariant $invariant is violated"
done

check_model LocalInfile ignores-off ignore-off 'INVARIANT RequestRequiresServerOptIn' 'Invariant RequestRequiresServerOptIn is violated'
check_model LocalInfile ignores-capability ignore-capability 'INVARIANT RequestRequiresCapability' 'Invariant RequestRequiresCapability is violated'
check_model LocalInfile ignores-file-permission ignore-file-permission 'INVARIANT OnlyAllowedFileSendsBytes' 'Invariant OnlyAllowedFileSendsBytes is violated'
check_model LocalInfile local-fallback fallback 'INVARIANT NoLocalFallback' 'Invariant NoLocalFallback is violated'
check_model LocalInfile early-reuse reuse-early 'INVARIANT ReuseOnlyAfterFinal' 'Invariant ReuseOnlyAfterFinal is violated'
check_model LocalInfile partial-commit partial-commit 'INVARIANT ObservedCutLeavesNoRows' 'Invariant ObservedCutLeavesNoRows is violated'
check_model LocalInfile poisoned-peer poison-peer 'INVARIANT ObservedCutIsLocal' 'Invariant ObservedCutIsLocal is violated'
check_model LocalInfile stalled-retirement no-retire 'PROPERTY RetirementProgress' 'Temporal property RetirementProgress was violated.'

check_model LocalInfileScope scope-reference reference 'INVARIANTS TypeOK LocalToInstance' pass
for invariant in NotForkOffWhileSourceOn NotIndependentForkEnable; do
    check_model LocalInfileScope "reach-$invariant" reference "INVARIANT $invariant" "Invariant $invariant is violated"
done
for variant in shared-switch reset-on-keep inherit-switch; do
    check_model LocalInfileScope "$variant" "$variant" 'INVARIANT LocalToInstance' 'Invariant LocalToInstance is violated'
done
