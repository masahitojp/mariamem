# Cache only a successful macOS platform check

**Decision in use.** On macOS arm64 the Go process checks the host version
before allowing startup. Reuse a successful result for that process rather
than launching `sw_vers` for every Fork. Only one probe runs at a time;
callers can cancel their own waits. A new process checks again. This does
not cache wheel integrity checks or make a failed check pass.

**Alternatives not adopted.** Removing the outer check would move early
rejection and still repeat the inner check. Caching every result with
`sync.Once` would let one cancellation or transient error disable later
starts. Concurrent duplicate probes would still fork multiple processes on
parallel first use. Instead a later caller can retry after failure.

The trade-off is that changing `sw_vers` or its output *after success* is not
detected in the running process. Revisit if detecting such a change becomes a
requirement. The [implementation](../../internal/artifacts/platform_cache.go)
and [shipped behavior](../../release/NOTES-v0.5.3.md) are distinct from the
[original comparison and results](https://github.com/masahitojp/mariamem/blob/541db12ce0da1d19263c0744145910179b3afdea/docs/reviews/macos-platform-cache-results.md).
That comparison measured later Forks on macOS arm64; cold Python startup and
some parallel observations varied. It is not a performance guarantee.
