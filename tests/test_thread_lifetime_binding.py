"""Fail-closed guest ABI/reclaimer installation, independent of runtime scheduling tests."""
import sys as _layout_sys
from pathlib import Path as _LayoutPath
_layout_sys.path.insert(0, str(_LayoutPath(__file__).resolve().parents[1] / 'scripts'))
from layout import FIXTURES, GENERATED
import importlib.util
import json
from pathlib import Path
import re
import pytest

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('thread_binding', ROOT/'scripts/runtime_thread_lifetime.py')
binding = importlib.util.module_from_spec(spec)
spec.loader.exec_module(binding)


from named_go_functions import FILE as LOCATIONS, function_body, load_locations


@pytest.fixture(scope='module')
def locations():
    return load_locations(ROOT/GENERATED/'code'/LOCATIONS)


def preimage(name, fn=None, old_name=None):
    text = (ROOT/GENERATED/name).read_text()
    # The independent regeneration command supplies the positive preimage oracle.
    if name == 'code/base/base.go':
        return re.sub(r'(?m)^\s*ThreadLifetime\s+\*ThreadLifetime\n', '', text)
    if old_name == 'Fn151':
        body = function_body(text, fn)
        original = re.sub(r'\n\s*if base.DeferThreadAllocationFree\(m, l0\) \{\s*return\s*\}', '', body, count=1)
        assert original != body
        return text.replace(body, original, 1)
    return text


@pytest.mark.parametrize('old_name', ['Fn151', 'Fn521', 'Fn129'])
def test_bound_function_change_is_rejected(old_name, locations):
    path, name, _, _ = next(row for row in binding.function_bindings(locations) if row[2] == old_name)
    text = preimage(path, name, old_name)
    binding.apply(path, text, locations)
    body = function_body(text, name)
    changed_body = body.replace('mBase := m.M', 'mBase := unsafe.Pointer(nil)', 1)
    assert body != changed_body
    with pytest.raises(ValueError, match='function changed'):
        binding.apply(path, text.replace(body, changed_body, 1), locations)


@pytest.mark.parametrize('old_name,address', [('Fn151', '18771404'), ('Fn521', '18769985')])
@pytest.mark.parametrize('earlier_same_literal', [False, True])
def test_another_address_relocation_is_not_accepted(old_name, address, earlier_same_literal, locations):
    path, name, _, _ = next(row for row in binding.function_bindings(locations) if row[2] == old_name)
    text = preimage(path, name, old_name)
    if earlier_same_literal:
        text = 'func Fn0(m *base.Module) { _ = '+address+' }\n\n'+text
    body = function_body(text, name)
    assert address in body
    changed_body = body.replace(address, str(int(address)+4), 1)
    changed = text.replace(body, changed_body, 1)
    assert function_body(changed, name) == changed_body
    with pytest.raises(ValueError, match='function changed'):
        binding.apply(path, changed, locations)


def test_named_allocation_binding_rejects_wrong_symbol(locations):
    mutated = dict(locations, **{'151': dict(locations['151'], symbol='another_function')})
    with pytest.raises(ValueError, match='unexpected generated symbol'):
        binding.function_bindings(mutated)


def test_duplicate_module_hook_is_rejected():
    text = binding.apply('code/base/base.go', preimage('code/base/base.go'))
    with pytest.raises(ValueError, match='Module shape changed'):
        binding.apply('code/base/base.go', text)


def test_late_yield_contract_change_is_rejected():
    text = preimage('code/base/base.go').replace('runtime.Gosched()\n\treturn _wasiESUCCESS\n}', 'runtime.Gosched()\n\treturn _wasiEIO\n}', 1)
    with pytest.raises(ValueError, match='memory-free host yield'):
        binding.apply('code/base/base.go', text)


def test_guest_and_required_file_identity(locations):
    files = {'generated/base/base.go', *('generated/'+p.removeprefix('code/')
             for p, _, _, _ in binding.function_bindings(locations))}
    binding.validate_inputs(binding.GUEST_SHA256, files, locations)
    with pytest.raises(ValueError, match='unreviewed'):
        binding.validate_inputs('0'*64, files, locations)
    for file in files:
        with pytest.raises(ValueError, match='unreviewed'):
            binding.validate_inputs(binding.GUEST_SHA256, files-{file}, locations)


@pytest.mark.parametrize('old_identity', ['baseline_guest_sha256', 'previous_guest_sha256', 'p1_guest_sha256', 'initial_p2_guest_sha256', 'type_repair_guest_sha256', 'p2_guest_sha256', 'p3_guest_sha256', 'long_data_guest_sha256', 'prior_alignment_guest_sha256', 'prior_uca_prepared_guest_sha256', 'prior_lexer_prepared_guest_sha256', 'prior_uca_copy_guest_sha256', 'prior_dictionary_guest_sha256', 'prior_prepared_output_guest_sha256'])
def test_old_guest_is_not_an_alternate_allowed_identity(old_identity):
    old=json.loads((ROOT/(FIXTURES / 'prepared-p2-binding/identity.json')).read_text())[old_identity]
    files={'generated/base/base.go',*('generated/'+p.removeprefix('code/') for p in binding.FUNCTIONS)}
    with pytest.raises(ValueError,match='unreviewed'):
        binding.validate_inputs(old,files)


@pytest.mark.parametrize('mutate_offset',[False,True])
def test_memory_initialization_binding(tmp_path,mutate_offset):
    import check_prepared_p1_binding as checker
    identity=json.loads((ROOT/(FIXTURES / 'prepared-p2-binding/identity.json')).read_text())
    body=(ROOT/(FIXTURES / 'prepared-p2-binding/memory-init.txt')).read_text()
    target=tmp_path/identity['memory_init']['file'];target.parent.mkdir(parents=True)
    target.write_text(body.replace('int32(8388608)','int32(8388612)',1) if mutate_offset else body)
    if mutate_offset:
        with pytest.raises(AssertionError,match='memory initialization changed'):
            checker.check_memory_initialization(tmp_path,identity)
    else:checker.check_memory_initialization(tmp_path,identity)
