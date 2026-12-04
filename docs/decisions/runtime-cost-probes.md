# Two host-runtime cost probes were not adopted

These decisions apply to the tested approaches, not all synchronization or
memory optimizations. Both comparisons used source
`4cf4393d1a9193b5b3a2d074e51f792164ecf7bd`, Go 1.27.4 on macOS arm64,
and `./tests/gointegration`. They are not measurements of current `main`
or evidence for Linux.

## Go futex wait and wake fast paths (#286)

**Status: Not adopted.** Keep the existing synchronization behavior rather
than ship the tested `AtomicWait` / `ThreadPool.wake` fast paths. Across five
runs per arm, reported futex mutex delay fell by about 77%, but median wall
time went from 6.48 s to 6.72 s and CPU did not improve. The investigation
traced much of the wait/wake activity to MariaDB's guest thread pool. Lower
host mutex delay did not answer the question of faster tests. See the
[comparison](https://github.com/masahitojp/mariamem/issues/286#issuecomment-7362638406)
and [maintainer decision](https://github.com/masahitojp/mariamem/issues/286#issuecomment-7362881427).

Revisit only with a concrete source of avoidable wakes and a representative
current workload showing a repeatable wall-time or CPU improvement. Preserve
wake delivery and shutdown/cancellation behavior. Changing the guest thread
pool would require a separate decision; it was not rejected or authorized here.

## Reducing `mprotect` during memory growth (#287)

**Status: Not adopted.** Keep the generated runtime's existing memory
protection. A diagnostic that skipped growth-time `mprotect` removed about
0.65 s of sampled syscall CPU, but about 0.59 s appeared at the allocator's
first write to freshly mapped pages. Across three alternating pairs, median
user plus system time was 9.91 s versus 9.93 s. The diagnostic relaxed the
protection boundary; it was not a safe product candidate. See the
[upper-bound probe](https://github.com/masahitojp/mariamem/issues/287#issuecomment-7362980570)
and [follow-up and closure](https://github.com/masahitojp/mariamem/issues/287#issuecomment-7363288712).

Revisit only if a concrete approach preserves guards, trap and zero-initialization
semantics, and a representative current workload shows a repeatable wall-time or
CPU gain without increasing the memory footprint. This conclusion does not
rule out different allocation designs or behavior on other platforms.
