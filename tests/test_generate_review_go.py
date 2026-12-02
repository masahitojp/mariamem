"""Input and output boundaries for optional review Go generation."""

import json
from pathlib import Path
import sys
from types import SimpleNamespace

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "scripts"))

import development_scope
import generate_review_go as review
from common import digest
from layout import GENERATED


@pytest.fixture
def inputs(tmp_path, monkeypatch):
    root = tmp_path / "repo"
    release = root / "release"
    release.mkdir(parents=True)
    monkeypatch.setattr(review, "ROOT", root)
    wasm = tmp_path / "guest.wasm"
    wasm.write_bytes(b"test guest")
    symbol_map = tmp_path / "function.map"
    symbol_map.write_text("0:query\n")
    (release / "generated-license-evidence.json").write_text(json.dumps({
        "guest_sha256": digest(wasm),
        "symbol_map_sha256": digest(symbol_map),
    }))
    return SimpleNamespace(
        wasm=wasm, wasm_sha256=digest(wasm), symbol_map=symbol_map,
        symbol_map_sha256=digest(symbol_map), chunks=9, output=tmp_path / "review",
    )


def test_incorrect_map_bytes_fail_without_output(inputs):
    inputs.symbol_map.write_text("0:changed\n")
    with pytest.raises(ValueError, match="SHA-256"):
        review.generate(inputs)
    assert not inputs.output.exists()


def test_canonical_wasm_rejects_another_maps_valid_checksum(inputs):
    inputs.symbol_map.write_text("0:another_build\n")
    inputs.symbol_map_sha256 = digest(inputs.symbol_map)
    with pytest.raises(ValueError, match="recorded canonical symbol map"):
        review.generate(inputs)
    assert not inputs.output.exists()


def test_existing_and_canonical_output_paths_are_protected(inputs):
    inputs.output.mkdir()
    original = inputs.output / "keep.txt"
    original.write_text("keep")
    with pytest.raises(ValueError, match="output must be fresh"):
        review.generate(inputs)
    assert original.read_text() == "keep"
    inputs.output = review.ROOT / GENERATED / "unoccupied"
    with pytest.raises(ValueError, match="outside the canonical generation paths"):
        review.generate(inputs)
    assert not inputs.output.exists()


def test_shared_converter_inputs_select_runtime_verification():
    paths = ("scripts/generate_review_go.py", "scripts/review_go_symbol_map.go.txt",
             "scripts/named_go_symbols.go.txt", "scripts/named_go_functions.py")
    assert all(development_scope.boundary(path) == "runtime" for path in paths)
    assert development_scope.select(paths)["integration"]


def test_generated_locations_ignore_linkname_declarations_and_reject_duplicate_bodies(tmp_path):
    from named_go_functions import FILE, load_locations, write_locations

    names = tmp_path / "names.json"
    names.write_text(json.dumps({"12": {"symbol": "query", "go_name": "F_query"}}))
    output = tmp_path / "generated"
    (output / "p2").mkdir(parents=True)
    (output / "p3").mkdir()
    (output / "p2" / "query.go").write_text("package p2\nfunc F_query() {\n}\n")
    alias = output / "p3" / "alias.go"
    alias.write_text("package p3\nfunc F_query()\n")
    write_locations(output, names)
    assert load_locations(output / FILE) == {
        "12": {"symbol": "query", "go_name": "F_query", "package": "p2", "file": "p2/query.go"},
    }
    alias.write_text("package p3\nfunc F_query() {\n}\n")
    with pytest.raises(ValueError, match="duplicate emitted definition"):
        write_locations(output, names)
