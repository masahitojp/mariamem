# mariamem v0.7.1

## New features

- **Take a snapshot and keep using the source database.** In Go, set
  `SnapshotOptions{KeepDatabase: true}`; in Python, call
  `db.snapshot(keep_database=True)`. The source and its idle sessions remain
  usable after capture, and Forks can be written independently. Without the
  option, capture still consumes the source. See the [capture requirements](https://github.com/masahitojp/mariamem/blob/v0.7.1/docs/go-reference.md#keepdatabase)
  (`#225`, `#226`).
- **Route existing `mysqlclient` connections to a test database.** Python
  routing now supports `MySQLdb` and SQLAlchemy's `mysql+mysqldb` dialect
  (`#264`).

## Fixes and compatibility

- The embedded database is now MariaDB **12.3.4**, up from 12.3.3 (`#227`).
- In Go, use keyed `SnapshotOptions` literals when upgrading: adding
  `KeepDatabase` changed the number of fields (`#225`).
- A Go `Database.Snapshot` call waiting behind another capture now returns
  when its context is canceled or its deadline expires (`#266`). A failed
  capture now reports its error without waiting for guest disposal; the
  parent's Fork slot is still held until disposal completes (`#268`). Busy
  snapshot errors now explain why capture cannot proceed (`#267`).
- Python callers waiting to submit a request are now woken when the managed
  host exits (`#262`).
- Optional Python driver and SQLAlchemy dependencies now accept compatible
  version ranges instead of exact pins (`#263`).
- The MySQL handshake now advertises `CLIENT_FOUND_ROWS` (`#230`).

## Internal changes

- MariaDB now handles the wire protocol through `internal/nativewire`, replacing
  `internal/guest`, `internal/mysqlwire` and `internal/preparedproto` (`#241`,
  `#251`). The Go MySQL driver dependency was updated to `v1.10.1` (`#230`).
- Guest control threads now use an event-driven writer and monitor and start
  the killer thread only when needed (`#265`). Binaryen optimization preserves
  atomic fences (`#262`), and linked guest I/O uses bounded in-process pipes
  (`#235`).

## Installation and release assets

Go requires 1.26.0 or later (release builds use Go 1.26.11). The Python
package is `mariamem==0.7.1` and requires Python 3.11 or later. Wheel builds
and release checks now cover six targets by default (`#245`, `#250`):

- **PyPI:** five wheels for macOS 15+ arm64 (`macosx_15_0_arm64`), portable
  Linux x86_64 and aarch64 (`manylinux_2_28` / `musllinux_1_2`), and Windows
  build 22000+ x86_64 and arm64 (`win_amd64` / `win_arm64`).
- **GitHub Release:** the same five wheels plus the Ubuntu 24.04 x86_64 wheel
  (`linux_x86_64`), corresponding source, provenance, license notices and
  `SHA256SUMS`.
