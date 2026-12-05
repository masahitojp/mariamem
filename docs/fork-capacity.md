# How many child databases can I open?

A Fork slot belongs to one Snapshot. It counts a child starting up, in use or
still awaiting disposal. It does **not** count SQL connections or set how many
tests the test runner schedules.

| How you create children | If you omit the limit | Where to set or read it |
| --- | --- | --- |
| Go prepared-test helper (`mariamemtest.Run` or `New`) | **2 per fixture**; `0` also selects 2, not automatic sizing | Set `mariamemtest.Options.MaxForks`. The helper passes that limit to its private Snapshot. |
| Go `Database.Snapshot` | **Automatic**; `SnapshotOptions.MaxForks: 0` also selects automatic sizing | Read `snapshot.MaxForks()` after capture. |
| Python `db.snapshot()` | **Automatic**; `max_forks=None` also selects automatic sizing. `0` is invalid. | Read `baseline.max_forks` after capture. |
| Supplied pytest fixtures | **Automatic per worker's Snapshot**; `mariamem_max_forks` defaults to `None` | Override `mariamem_max_forks` with a positive integer; read `mariamem_snapshot.max_forks` in the worker. |

## How automatic sizing works

At capture, the Go host takes the **smallest usable memory limit** it can see:
physical RAM, the Linux cgroup memory limit, or the Go runtime memory limit.
On Linux it considers both `sysinfo` and `/proc/meminfo` for physical RAM;
a missing reading does not discard the others. With a usable limit:

```
slots = floor((memory limit / 4) / 256 MiB)
```

The result is clamped to 1–2,147,483,647. Only if **no** usable memory limit
is visible does the host use `GOMAXPROCS` instead, with the same bounds. An
explicit positive limit within those bounds skips automatic sizing.

**Example:** a worker sees 16 GiB of host RAM and a 4 GiB cgroup limit, with no
lower Go limit. Its budget is 4 GiB / 4 = 1 GiB, so its Snapshot allows **4
children**. Two xdist workers seeing those limits get **4 slots each**, not 4
shared. Independent roots and other Snapshots do not draw from the same budget.

This is a sizing heuristic, not reserved RAM or a guarantee against OOM. The
limit does not change as free memory changes. If a container limit is hidden,
or several workers share one memory budget, set a smaller explicit cap per
worker rather than relying on each worker's view of host RAM.
