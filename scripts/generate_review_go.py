#!/usr/bin/env python3
"""Generate an isolated Go module for reviewing a MariaDB Wasm guest."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import urllib.request

from named_go_functions import write_locations

from common import ROOT, digest, extract
from layout import BENCHMARKS, GENERATED

GO_VERSION = "go1.26.11"
MODULE = "mariamem.review/guest"
SYMBOL_MAP_ADAPTER = Path(__file__).with_name("review_go_symbol_map.go.txt")
SYMBOL_NAMES_ADAPTER = Path(__file__).with_name("named_go_symbols.go.txt")


LAYOUT_PATCH_DIR = ROOT / BENCHMARKS / "spikes/wasm2go/named-layout"
GROUP_FILENAME_CAP_PATCH = LAYOUT_PATCH_DIR / "cap-group-filename.patch"
NAMED_CHUNKS = 9

FORK_PATCHES = {
    "d69f3d5a3b5dc18a885ca7b542396bcba46b0c3d": "39484d3a1472823c07353d8985f60f75408e8fc7d02012c50b783a1d78fa04a6",
    "73e4ccc623ab6ac0f616f31a45da3ecdf3b83bc8": "aec34cd047ef45c6d0bdc03ce3e185b6bf086c6ce0599c779fcb18e5f9e60c8e",
    "fd02ee4700e71737852a1ef2c6a71e13bdab7e15": "347f3ca08c54da3a74c50e800ad967ddd4e0500b8d732b8f5c56523280aaa3f4",
    "721c2fb192abde7f0daf122daa00fd6e50b9ef21": "203278515fa9a8e3283f7449195a1c7c999c42c1be145c5019c9993812d6fd62",
}


def download(url, path):
    with urllib.request.urlopen(url, timeout=60) as source, path.open("xb") as target:
        shutil.copyfileobj(source, target)


def verify(path, expected):
    actual = digest(path)
    if actual != expected:
        raise ValueError(f"{path}: SHA-256 {actual}, expected {expected}")


def layout_diff(path, commit):
    diff = path.read_text()
    if not diff.startswith(f"From {commit} "):
        raise ValueError(f"{path}: unexpected fork source identity")
    return diff


def prepare_converter(archive, patches, destination, translation):
    verify(archive, translation["converter_archive_sha256"])
    extract(archive, destination)
    source = destination / f"wasm2go-{translation['converter_commit']}"
    if not source.is_dir():
        raise ValueError("converter archive does not contain the pinned source directory")
    env = dict(os.environ, GIT_CEILING_DIRECTORIES=str(destination))
    for name, checksum in translation["patches_sha256"].items():
        patch = ROOT / BENCHMARKS / "spikes/wasm2go" / name
        verify(patch, checksum)
        subprocess.run(["git", "apply", "--unidiff-zero", str(patch)], cwd=source, env=env, check=True)
    for commit, checksum in FORK_PATCHES.items():
        patch = patches / f"{commit[:12]}.patch"
        verify(patch, checksum)
        subprocess.run(["git", "apply", "--exclude=README.md", "--exclude=README_ABOUT_FORK.md", "-"],
                       cwd=source, env=env, text=True, input=layout_diff(patch, commit), check=True)
    cap_patch = patches / GROUP_FILENAME_CAP_PATCH.name
    if "group_filename_cap_patch_sha256" in translation:
        verify(cap_patch, translation["group_filename_cap_patch_sha256"])
    subprocess.run(["git", "apply", "--unidiff-zero", str(cap_patch)], cwd=source, env=env, check=True)
    for key, adapter in (("symbol_map_adapter_sha256", SYMBOL_MAP_ADAPTER),
                         ("symbol_names_adapter_sha256", SYMBOL_NAMES_ADAPTER)):
        if key in translation:
            verify(adapter, translation[key])
    add_map_input(source)
    return source


def add_map_input(source):
    command = source / "cmd/wasm2go"
    entry = command / "main.go"
    text = entry.read_text()
    flag_anchor = "\tflag.Parse()"
    map_anchor = "\t// SPIKE ONLY: expose imported-memory metadata to the existing emitter."
    multi_anchor = "\twantsMulti := total > multiFileThreshold"
    if any(text.count(anchor) != 1 for anchor in (flag_anchor, map_anchor, multi_anchor)):
        raise ValueError("unexpected pinned wasm2go CLI")
    text = text.replace(flag_anchor, '''\tmapPath := flag.String("review-symbol-map", "", "Binaryen function symbol map")
\tlocationsPath := flag.String("function-names-out", "", "write resolved function names as JSON")
\tflag.Parse()''')
    text = text.replace(map_anchor, '''\tif *mapPath != "" {
\t\tdata, err := os.ReadFile(*mapPath)
\t\tif err != nil {
\t\t\tfail("read symbol map: %v", err)
\t\t}
\t\tmod.FuncNames, err = parseMap(data, uint64(mod.NumImportedFuncs)+uint64(len(mod.Functions)))
\t\tif err != nil {
\t\t\tfail("parse symbol map: %v", err)
\t\t}
\t\tif *locationsPath != "" {
\t\t\tif err := writeFunctionNames(*locationsPath, mod); err != nil {
\t\t\t\tfail("record function names: %v", err)
\t\t\t}
\t\t}
\t\t// Keep the layout strategy unchanged even for a small module.
\t\tdefer transpile.SetMultiPackageThreshold(0)()
\t}

''' + map_anchor)
    text = text.replace(multi_anchor, "\twantsMulti := *mapPath != \"\" || total > multiFileThreshold")
    entry.write_text(text)
    shutil.copyfile(SYMBOL_MAP_ADAPTER, command / "function_map.go")
    shutil.copyfile(SYMBOL_NAMES_ADAPTER,
                    source / "internal/codegen/mariamem_symbols.go")


def named_flags(symbol_map, names, chunks):
    return ["-symbol-names", "-group-files", "-chunks", str(chunks),
            "-review-symbol-map", str(symbol_map), "-function-names-out", str(names)]


def generate(args):
    if args.chunks < 1:
        raise ValueError("--chunks must be positive")
    if args.output.is_symlink():
        raise ValueError("--output must be a fresh directory")
    output = args.output.resolve()
    canonical_paths = (ROOT / GENERATED, ROOT / "build/generated-release",
                       ROOT / "build/release-regeneration")
    if output.exists() or any(output.is_relative_to(path.resolve()) for path in canonical_paths):
        raise ValueError("--output must be fresh and outside the canonical generation paths")

    for path, expected in ((args.wasm, args.wasm_sha256), (args.symbol_map, args.symbol_map_sha256)):
        verify(path, expected)
    audit = json.loads((ROOT / "release/generated-license-evidence.json").read_text())
    if args.wasm_sha256 == audit["guest_sha256"] and args.symbol_map_sha256 != audit["symbol_map_sha256"]:
        raise ValueError("the canonical Wasm requires the recorded canonical symbol map")
    translation = json.loads((ROOT / "release/generated-go-translation.json").read_text())
    env = dict(os.environ, GOTOOLCHAIN=GO_VERSION, GOWORK="off", GOENV="off", GOFLAGS="", GOEXPERIMENT="")
    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix=".review-go-", dir=output.parent) as temp:
        scratch = Path(temp)
        # Use the same bytes for validation and conversion even if inputs are replaced.
        wasm, symbols = scratch / "guest.wasm", scratch / "function.map"
        shutil.copyfile(args.wasm, wasm)
        shutil.copyfile(args.symbol_map, symbols)
        verify(wasm, args.wasm_sha256)
        verify(symbols, args.symbol_map_sha256)
        archive = args.converter_archive
        if archive is None:
            pin = json.loads((ROOT / "release/generated-go-toolchain.json").read_text())["archives"]["converter"]
            archive = scratch / pin["file"]
            download(pin["url"], archive)
        patches = args.fork_patches
        if patches is None:
            patches = LAYOUT_PATCH_DIR
        source = prepare_converter(archive, patches, scratch / "source", translation)
        binary = scratch / "wasm2go"
        subprocess.run(["go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                        "-o", str(binary), "./cmd/wasm2go"], cwd=source, env=env, check=True)

        module = scratch / "module"
        module.mkdir()
        (module / "go.mod").write_text(f"module {MODULE}\n\ngo 1.26.0\n")
        names = scratch / "function-names.json"
        subprocess.run([str(binary), "-pure", *named_flags(symbols, names, args.chunks), "-i", str(wasm), "-out-dir", str(module / "generated"),
                        "-pkg", "generated", "-import", f"{MODULE}/generated"], check=True)
        if not (module / "generated/generated.go").is_file():
            raise ValueError("converter did not emit the root generated Go package")
        write_locations(module / "generated", names)
        manifest = {
            "format": "mariamem-review-go-v1",
            "wasm_sha256": args.wasm_sha256,
            "symbol_map_sha256": args.symbol_map_sha256,
            "converter_commit": translation["converter_commit"],
            "converter_archive_sha256": translation["converter_archive_sha256"],
            "mariamem_patches_sha256": translation["patches_sha256"],
            "layout_patches_sha256": FORK_PATCHES,
            "group_filename_cap_patch_sha256": digest(patches / GROUP_FILENAME_CAP_PATCH.name),
            "function_map_adapter_sha256": digest(SYMBOL_MAP_ADAPTER),
            "symbol_names_adapter_sha256": digest(SYMBOL_NAMES_ADAPTER),
            "generator_sha256": digest(Path(__file__)),
            "go_toolchain": GO_VERSION,
            "chunks": args.chunks,
            "files_sha256": {path.relative_to(module).as_posix(): digest(path)
                             for path in sorted(module.rglob("*")) if path.is_file()},
        }
        (module / "review-manifest.json").write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n")
        # Reserve the name without overwriting a directory created by another run.
        output.mkdir()
        try:
            module.rename(output)
        except OSError:
            output.rmdir()
            raise
    print(output)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--wasm", required=True, type=Path)
    parser.add_argument("--wasm-sha256", required=True)
    parser.add_argument("--symbol-map", required=True, type=Path)
    parser.add_argument("--symbol-map-sha256", required=True)
    parser.add_argument("--chunks", type=int, default=NAMED_CHUNKS, help="fixed package count across generations (default 9)")
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--converter-archive", type=Path, help="use a local copy of the pinned archive")
    parser.add_argument("--fork-patches", type=Path, help="use a local directory of the four pinned .patch files")
    args = parser.parse_args()
    try:
        generate(args)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        parser.exit(1, f"generate review Go: {error}\n")


if __name__ == "__main__":
    main()
