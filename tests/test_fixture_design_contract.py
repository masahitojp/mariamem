"""Active fixture/resource/wire contracts; historical adoption is a manual audit."""
import copy
import json
from pathlib import Path
import sys

import pytest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'scripts'))
from check_fixture_design import CONTRACT, validate_current_contract as validate, validate_p1_notices


def test_current_contract_never_claims_runtime_acceptance_or_new_authorization():
    assert validate(json.loads(CONTRACT.read_text())) == {
        'result': 'FIXTURE_CONTRACT_LINT_PASS', 'runtime': 'NOT_RUN'}


@pytest.mark.parametrize('mutation', [
    'unbounded', 'connections', 'timing', 'resources', 'core_error_loss',
    'consume', 'fallback_rationale', 'e2e_stop', 'physical_retirement',
    'e2e_parallel', 'transient_children', 'wire_commands', 'wire_hash',
    'fixture_hash', 'wire_source_identity', 'fake_runtime_pass', 'unrecorded_fallback'])
def test_current_contract_mutations_are_rejected(mutation):
    plan = copy.deepcopy(json.loads(CONTRACT.read_text()))
    if mutation == 'unbounded':
        plan['resources']['max_forks_default'] = 0
    elif mutation == 'connections':
        plan['resources']['child_pool_max_open'] = 0
    elif mutation == 'timing':
        plan['resources']['time_outcomes'].remove('second_test_edits')
    elif mutation == 'resources':
        plan['resources']['counter_requirements'].remove('fd_baseline_peak_final')
    elif mutation == 'core_error_loss':
        plan['diagnostics']['core_failure_guarantees'].remove('cleanup_error')
    elif mutation == 'consume':
        plan['capture_oracles'].remove('accepted_failure_consumed')
    elif mutation == 'fallback_rationale':
        plan['diagnostics']['fallback_requires'].remove('concrete_obstacle')
    elif mutation == 'e2e_stop':
        plan['e2e']['required_hooks'].remove('StopReap')
    elif mutation == 'physical_retirement':
        plan['e2e']['quiesce_obligations'].remove('retire_physical_connections')
    elif mutation == 'e2e_parallel':
        plan['e2e']['one_case_per_owner'] = False
    elif mutation == 'transient_children':
        plan['e2e']['transient_children_per_live'] = 1
    elif mutation == 'wire_commands':
        plan['wire']['supported_commands'].remove(22)
    elif mutation == 'wire_hash':
        plan['wire']['source_sha256']['internal/mysqlwire/wire.go'] = '0' * 64
    elif mutation == 'wire_source_identity':
        historical = plan['wire']['historical_source_commit']
        assert historical != plan['wire']['source_commit']
        plan['wire']['source_commit'] = historical
    elif mutation == 'fixture_hash':
        plan['resources']['retention_input']['sha256'] = '0' * 64
    elif mutation == 'fake_runtime_pass':
        plan['future_runtime_status'] = 'PASS'
    elif mutation == 'unrecorded_fallback':
        plan['diagnostics']['selected_profile'] = 'basic-first'
        for row in plan['entries']: row['diagnostic_profile'] = 'basic-first'
    with pytest.raises(ValueError):
        validate(plan)


@pytest.mark.parametrize('mutation', ['env', 'bound', 'truncation', 'unknown', 'admission'])
def test_current_preparation_and_admission_contract_cannot_be_weakened(mutation):
    plan = copy.deepcopy(json.loads(CONTRACT.read_text()))
    p1 = plan['p1_approval']
    if mutation == 'env': p1['env_mode'] = 'REPLACE'
    elif mutation == 'bound': p1['output_tail_bytes_per_stream'] = 0
    elif mutation == 'truncation': p1['output_truncation'] = 'SILENT'
    elif mutation == 'unknown': p1['unknown_prepare'] = 'IGNORE'
    elif mutation == 'admission': p1['cleanup_debt'] = 'CONTINUE'
    with pytest.raises(ValueError): validate(plan)


def test_current_lint_does_not_replay_adoption_or_v060_placement():
    plan = copy.deepcopy(json.loads(CONTRACT.read_text()))
    for key in ('source_commit', 'entries', 'whole_scope_requires', 'django_policy',
                'first_delivery', 'delivery_scope', 'scope_status', 'implementation_authorized',
                'authorized_implementation_entries', 'reviewed_design_commit', 'p1_fixed_exit_acceptance'):
        del plan[key]
    for key in ('reviewed_design_commit', 'decision_commit', 'decision_record', 'decision_record_sha256', 'notice_paths'):
        del plan['p1_approval'][key]
    assert validate(plan) == {'result': 'FIXTURE_CONTRACT_LINT_PASS', 'runtime': 'NOT_RUN'}


@pytest.mark.parametrize('use_historical,reason', [
    (False, 'current wire inventory missing'),
    (True, 'historical wire inventory used as current'),
])
def test_wire_inventory_must_exist_and_not_be_the_older_wire_gap_record(use_historical, reason):
    plan = json.loads(CONTRACT.read_text())
    wire = plan['wire']
    wire['current_inventory'] = (wire['historical_inventory'] if use_historical
                                 else 'tests/fixtures/fixture-entry/missing.md')
    with pytest.raises(ValueError, match=reason):
        validate(plan)


def test_p1_notice_uses_accepted_revision_without_live_staging():
    assert not (ROOT / 'docs/release-notes/unreleased.md').exists()
    plan = json.loads(CONTRACT.read_text())
    validate_p1_notices(ROOT, plan['p1_fixed_exit_acceptance']['source_commit'],
                        plan['p1_approval']['historical_staging_sha256'])


@pytest.mark.parametrize('missing,reason', [
    ('16 KiB', 'P1 public API/admission/output notice missing'),
    ('## Prepared-entry cleanup failures', 'P1 public guide sections missing'),
])
def test_p1_historical_notice_does_not_cover_missing_current_guidance(monkeypatch, missing, reason):
    plan = json.loads(CONTRACT.read_text())
    read_text = Path.read_text

    def read_without_phrase(path, *args, **kwargs):
        text = read_text(path, *args, **kwargs)
        return text.replace(missing, '') if path == ROOT / 'docs/python.md' else text

    monkeypatch.setattr(Path, 'read_text', read_without_phrase)
    with pytest.raises(ValueError, match=reason):
        validate_p1_notices(ROOT, plan['p1_fixed_exit_acceptance']['source_commit'],
                            plan['p1_approval']['historical_staging_sha256'])


@pytest.mark.parametrize('missing,reason', [
    (True, 'P1 historical release notice missing'),
    (False, 'P1 historical release notice digest differs'),
])
def test_historical_p1_notice_requires_the_pinned_content(missing, reason):
    plan = json.loads(CONTRACT.read_text())
    source = '0' * 40 if missing else plan['p1_fixed_exit_acceptance']['source_commit']
    digest = plan['p1_approval']['historical_staging_sha256'] if missing else '0' * 64
    with pytest.raises(ValueError, match=reason):
        validate_p1_notices(ROOT, source, digest)


def test_contract_formatting_does_not_change_validation():
    plan = json.loads(CONTRACT.read_text())
    reformatted = json.dumps(plan, sort_keys=True, separators=(",", ":"))
    assert validate(json.loads(reformatted)) == validate(plan)
