# KAMA implementation roadmap

One slice at a time; each slice needs a baseline note, executable gate, CI step,
docs, and a CI-measured KIR re-pin if `.kark` changes.

| Slice | Work | Depends on | Exit condition |
|---|---|---|---|
| 1 | Foundation, inventory, ownership/borrowing qualification | existing compiler | `.kark` fixtures execute on both engines; negatives rejected by name; gate CI-wired |
| 2 | Borrowing and lifetime analysis | 1 | nested scopes, returns, aliases, mutable borrows; accepted and rejected programs |
| 3 | Escape analysis | 2 | stack/heap/arena/region eligibility; no outliving references |
| 4 | Deterministic destruction | 2, 3 | exactly-once cleanup on scope exit, early return, `?`, nested values |
| 5 | Native allocator | 3 | metadata, failure behavior, allocator metadata and failure behaviour; no silent `free` change |
| 6 | Reference counting + weak refs | 4, 5 | native retain/release/upgrade/invalidation; cycle limits documented |
| 7 | Arenas + regions | 3, 5 | nested regions, bulk reclamation, invalid escapes refused |
| 8 | Adaptive allocation planner | 2–7 | safe strategy selection with diagnostics; no semantic drift |
| 9 | Native parity and safety qualification | 1–8 | native path proven used; Go/C reference-only where retained; benchmarks measured |
| 10 | v1.3.0 GA qualification | 1–9 | final evidence report; no critical safety defects; release gates green |

Slices 2–10 are **not started** by the current authorization. No v1.4.x
language-development series is created.

## v1.2.x native memory foundation (measured)

RC boxes and region arenas execute on the C-free native target from `.kark`
policy; gates `TestPhaseNativeKAMA_` and
`TestPhaseKAMARuntime_NativeBoundary`. The `std.kama` wrappers also execute
there: runtime sizes are validated before allocation and null handles return
0. Native cycle collection and tracing GC are not implemented.
