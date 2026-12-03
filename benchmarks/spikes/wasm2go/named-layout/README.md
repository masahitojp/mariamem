# Named wasm2go layout patches

The four patches come from [shibukawa/wasm2go-fork](https://github.com/shibukawa/wasm2go-fork)
and are distributed with the corresponding source. The exact original patch
bytes and commit identities are verified by `scripts/generate_review_go.py`.
The recipe omits README-only hunks and a redundant export-wrapper change
because the pinned mariamem converter already handles export collisions.

`cap-group-filename.patch` is a mariamem-owned post-layout patch applied after
the four upstream patches to cap generated `.go` filename stems at 80 characters
(with a deterministic 12-hex-char SHA-256 suffix) so all checked-in paths remain
well below Windows `MAX_PATH` (260 characters).
