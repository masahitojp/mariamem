"""Index emitted definitions by the converter's resolved Wasm function names."""
import json
from pathlib import Path, PurePosixPath
import re

FILE = "function-locations.json"
DEFINITION = re.compile(r"^func ((?:F_|Fn)\w+)\([^\n]*\{", re.M)
IDENTIFIER = re.compile(r"(?:F_[A-Za-z0-9_]+|Fn[0-9]+)")


def write_locations(root, names_file):
    names = json.loads(names_file.read_text())
    by_name = {entry["go_name"]: (index, entry["symbol"]) for index, entry in names.items()}
    if len(names) != len(by_name):
        raise ValueError("converter repeated a Go function name")
    locations = {}
    for path in sorted(root.rglob("*.go")):
        for name in DEFINITION.findall(path.read_text()):
            if name not in by_name:
                raise ValueError(f"converter did not identify emitted function {name}")
            index, symbol = by_name[name]
            if index in locations:
                raise ValueError(f"duplicate emitted definition for Wasm function {index}")
            relative = path.relative_to(root)
            locations[index] = {"symbol": symbol, "go_name": name,
                                "package": relative.parent.name, "file": relative.as_posix()}
    if not locations:
        raise ValueError("converter emitted no function definitions")
    (root / FILE).write_text(json.dumps(locations, indent=2, sort_keys=True) + "\n")


def load_locations(path):
    values = json.loads(Path(path).read_text())
    if not isinstance(values, dict) or not values:
        raise ValueError("empty or invalid generated function locations")
    seen = set()
    for index, entry in values.items():
        if (not isinstance(entry, dict) or set(entry) != {"symbol", "go_name", "package", "file"} or
                not all(isinstance(value, str) for value in entry.values())):
            raise ValueError(f"invalid generated location for Wasm function {index}")
        file = PurePosixPath(entry["file"])
        if (not re.fullmatch(r"0|[1-9][0-9]*", index) or
                not IDENTIFIER.fullmatch(entry["go_name"]) or entry["go_name"] in seen or
                len(file.parts) != 2 or not re.fullmatch(r"p[0-9]+", file.parts[0]) or
                file.parts[0] != entry["package"] or file.suffix != ".go" or
                file.as_posix() != entry["file"] or "\\" in entry["file"]):
            raise ValueError(f"invalid generated location for Wasm function {index}")
        seen.add(entry["go_name"])
    return values


def function_body(text, name):
    matches = re.findall(r"^func " + re.escape(name) + r"\([^\n]*\{\n.*?^\}", text, re.M | re.S)
    if len(matches) != 1:
        raise ValueError(f"missing or duplicate generated definition for {name}")
    return matches[0]


def restore_numeric_names(body, locations):
    names = {entry["go_name"]: "Fn" + index for index, entry in locations.items()}
    return re.sub(r"\bF_[A-Za-z0-9_]+(?=\()", lambda match: names[match[0]], body)


def resolve(locations, index, symbol):
    entry = locations.get(index)
    if entry is None or entry["symbol"] != symbol:
        raise ValueError(f"unexpected generated symbol for Wasm function {index}: expected {symbol}")
    return entry
