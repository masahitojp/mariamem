"""Bind the accepted WASIX allocation ABI to the handwritten completion owner.

This adapter adds one private Module field and a pre-allocator free handoff.
Never edit generated output. Reject changed allocation/entry/reclaimer code
before installing the handoff; this is a single-guest binding, not a generic ABI.
"""
import hashlib
import re

from named_go_functions import function_body, resolve, restore_numeric_names

# Exact MariaDB 12.3.4 guest binding, preserving the reviewed P6/J1 ownership
# transforms. Full bodies/data are checked against pinned fixtures; the prior
# guest is not an alternate accepted identity. No fuzzy matching is permitted.
GUEST_SHA256 = "d4eb1205742a8238a4f273e222a556b95bfce3cc9d4bcec5230aa3d85910fede"
FUNCTIONS = {
    "code/p3/p3_pure.go": ("Fn151", "50a4067f3646c041ada8b5daa9f0914a156daa47c73c320f7aa8e5f516057cb3"),
    "code/p5/p5_pure.go": ("Fn521", "4de2487806073d04492b1e32a242f3259ef667872f0fffbf12670d56569ddb05"),
    "code/p8/p8_pure.go": ("Fn129", "8dde085a66cd7422bd9974506308d77fbdf3a6d4ebe386fb1b9b0649d203b707"),
}


SYMBOLS = {"151": "dlfree", "521": "wasi_thread_start", "129": "sched_yield"}


def function_bindings(locations):
    if locations is None:
        return [(path, name, name, expected) for path, (name, expected) in FUNCTIONS.items()]
    bindings = []
    for old_name, expected in FUNCTIONS.values():
        index = old_name.removeprefix("Fn")
        entry = resolve(locations, index, SYMBOLS[index])
        bindings.append(("code/" + entry["file"], entry["go_name"], old_name, expected))
    return bindings


def validate_inputs(guest_sha256, candidate_files, locations=None):
    required = {"generated/base/base.go", *("generated/" + p.removeprefix("code/")
                                              for p, _, _, _ in function_bindings(locations))}
    if guest_sha256 != GUEST_SHA256 or not required <= set(candidate_files):
        raise ValueError("unreviewed guest/worker allocation binding inputs")


def function(text, name):
    starts = list(re.finditer(r"(?m)^func " + name + r"\(", text))
    if len(starts) != 1:
        raise ValueError("thread allocation binding missing/duplicate: " + name)
    tail = text[starts[0].start():]
    following = re.search(r"\nfunc Fn\d+\(", tail)
    return tail[:following.start()] if following else tail


def apply(name, text, locations=None):
    if name == "code/base/base.go":
        anchor = re.compile(r"(?m)^\s*ThreadStart\s+func\(\*Module, int32, int32\)\n")
        if len(anchor.findall(text)) != 1 or re.search(r"(?m)^\s*ThreadLifetime\s+\*ThreadLifetime", text):
            raise ValueError("thread allocation Module shape changed")
        yield_body = "func (w *WasiStubs) Sched_yield(m *Module) int32 {\n\truntime.Gosched()\n\treturn _wasiESUCCESS\n}"
        if yield_body not in text or not re.search(r"_wasiESUCCESS\s+int32\s*=\s*0\b", text):
            raise ValueError("stackless reclaimer requires successful memory-free host yield")
        return anchor.sub(lambda m: m[0] + "\tThreadLifetime *ThreadLifetime\n", text, count=1)
    for path, fn, old_name, expected in function_bindings(locations):
        if path != name:
            continue
        body = function_body(text, fn) if locations is not None else function(text, fn)
        numeric = restore_numeric_names(body, locations) if locations is not None else body
        if hashlib.sha256(re.sub(r"\s+", "", numeric).encode()).hexdigest() != expected:
            raise ValueError("accepted WASIX thread/reclaimer function changed: " + fn)
        if old_name == "Fn151":
            anchor = f"func {fn}(m *base.Module, l0 int32) {{\n"
            if body.count(anchor) != 1:
                raise ValueError("allocation free handoff anchor changed")
            patched = body.replace(anchor, anchor + "\tif base.DeferThreadAllocationFree(m, l0) { return }\n", 1)
            text = text.replace(body, patched, 1)
    return text
