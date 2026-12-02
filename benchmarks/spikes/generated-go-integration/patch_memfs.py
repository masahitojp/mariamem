"""No-op under wasm2go v0.6.6: BlockMemFS is injected via WASIConfig.FS without editing base.go."""


def apply(text):
    return text
