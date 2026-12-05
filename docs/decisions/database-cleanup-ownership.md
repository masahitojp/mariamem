# Keep ownership of a database until its resources are released

**Decision in use.** A Go database can stop accepting work before its memory
and Fork slot are released. `Close()` still waits for cleanup. `CloseAsync`
lets callers do other work after execution stops; it does not let them reuse
a slot early. See [Go usage](../go.md#asynchronous-cleanup) for the API.

- All callers join one close operation. Its first cleanup result is stable:
  `Wait` returning an error does not become a success because a later attempt
  reclaims the resource. `Disposed` answers the separate reclamation question.
- A canceled waiter does not cancel the owner's cleanup. Keep the owner and
  Fork reservation through failed or uncertain release, including failures
  discovered after startup or Snapshot capture. An execution error alone is
  not proof that memory or descriptors remain allocated.
- Do not blindly retry a failed native descriptor close: the descriptor might
  already have been released. A retry needs resource-specific evidence that it
  is safe. Do not promise forced reclamation, a faster synchronous Close, or
  that the same API exists on a Python process host.

[Ownership integration](https://github.com/masahitojp/mariamem/pull/216) and
[async API integration](https://github.com/masahitojp/mariamem/pull/217) were
separate decisions. The unused temporary directory was removed, not the cleanup
owner. The [original comparison](https://github.com/masahitojp/mariamem/blob/f42e9274724030521ca6d4c7f40a37a3d4bf803e/benchmarks/async-close-product/README.md)
found small benefits with spare capacity and no consistent benefit at saturation.
It was not a fix for the unexplained long observations in [#162](https://github.com/masahitojp/mariamem/issues/162).
A recurrence needs the exact source, workload and timing before attribution.
The [original design records](https://github.com/masahitojp/mariamem/tree/541db12ce0da1d19263c0744145910179b3afdea/docs/design)
retain the controlled failure tests and measurement limits, not current tasks.
