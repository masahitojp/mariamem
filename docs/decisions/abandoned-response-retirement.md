# Abandoned responses retire one session

## Decision — 2026-12-05

When a client disappears while the server is writing a response, or after the
server requested a `LOAD DATA LOCAL INFILE` file and before the client answers,
the guest now retires **only that physical connection**. The instance itself
continues to serve other and new connections. The instance still falls back to
fatal termination when the worker cannot retire within the session deadline,
which is the same policy as bounded-input overflow
([pipelining decision](issue94-bounded-pipeline.md)).

This replaces the earlier mid-response rule, which poisoned the whole instance
through `peer_output_error` for any such loss. The Human approved the
replacement for [#308](https://github.com/masahitojp/mariamem/issues/308) after
the local comparison described below.

## Why

MySQL Connector/Python 9.5.0 with the pure Python implementation refuses a file
that is outside `allow_local_infile_in_path` and then, when the application
reuses that connection, loses it. The guest already could not deliver the
pending exchange. Under the old rule, a single refused file also stopped
unrelated connections on the same instance; official MariaDB 12.3.4 kept them
usable. The driver-level refusal itself is unchanged and remains authoritative.

## What did not change

- `local_infile` still defaults to off, and the standard `SET GLOBAL` opt-in is
  still required.
- The client still decides which files it authorizes; mariamem adds no
  allow-list, path hook, API or CLI flag.
- Unauthorized or refused transfers insert no rows, and non-`LOCAL` file access
  keeps its existing guest filesystem and `secure_file_priv` behavior.
- A worker that cannot retire by the deadline still terminates the instance.

## Evidence limits

The ruling was measured locally on macOS arm64 with the direct TCP path,
synthetic CSV files, MySQL Connector/Python 9.5.0 (C extension and pure Python)
and official MariaDB 12.3.4 as the comparison. The canonical guest was built
twice on Linux arm64 with identical linked WASM, optimized WASM and symbol map;
the generated Go and the retained-symbol attribution were re-audited for the
changed guest. These results do not establish a maximum CSV size, cover every
driver or disconnect timing, or cover connection routing. Which implementation
a given application actually selects is still unconfirmed, so the change is
worded to be safe for both.

See [protocol limits](../mysql-protocol.md#abandoned-responses-retire-one-session)
and the [CSV import scope](../compatibility.md#csv-files-and-load-data).
