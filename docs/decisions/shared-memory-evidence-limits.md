# Do not infer general shared-memory correctness from selected guest checks

**Accepted limitation, not a correctness proof.** The project accepted the
finite scalar/SIMD, writer and lifetime comparisons on their recorded sources.
For the InnoDB purge head/view question, the bounded Wasm/Go comparison did
not justify a translation fix. The protection and ordering assumption was not
verified in the real guest; the proposed extra tracing campaign was not
approved. Neither result establishes that all guest accesses are safe, that
all generated code is race-detector clean, or that a new candidate passed.

Keep the existing failure controls. Revisit the specific path if a concrete
source change or reproducible concurrent workload challenges its assumption;
do not start a full census or treat that risk as a demonstrated defect.
See the [original decision ledger](https://github.com/masahitojp/mariamem/blob/541db12ce0da1d19263c0744145910179b3afdea/docs/reviews/v05x-remaining-items.md)
for the decision and its limits, and [current architecture](../architecture.md#build-inputs-and-validation)
for today's verification boundary.
