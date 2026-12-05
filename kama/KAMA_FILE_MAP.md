# KAMA file map — verified inventory

Baseline: `main` = `3b40ba5`, `VERSION` = 1.2.0. Classifications are from the
actual source and gates, not filenames or documentation.

| Current path | Actual functionality | Language / form | Production path | Tests | Missing behavior | KAMA action |
|---|---|---|---|---|---|---|
| `src/compiler/checker.kark` | two-pass checker; ownership slots for moved locals, linear-use counts, shared/exclusive borrow state, exhaustive match, for/block scopes | native `.kark` | kcc default check/build/run | `TestPhaseV1244B/C/D/F_`, `TestPhaseV1223_` | lifetime escapes and deterministic destruction are not modeled here | foundation for KAMA compiler/ownership; keep in place |
| `pkg/sema/borrow_checker.go` | scopes, move, borrow, linear types, use-after-scope-end, reference-return lifetime checks, exhaustive match | Go | Go engine + kcc Go-side preflight | `pkg/sema/borrow_checker_test.go`, `TestPhaseV1244*` | richer than kcc checker in lifetime detail; not native | reference oracle only during migration |
| `pkg/sema/borrow_checker_test.go` | Go unit tests for the above | Go test | CI Go unit job | runs | no `.kark` fixture coverage | keep as oracle tests; add kama fixtures separately |
| `pkg/parser/escape.go` | marks `VarDeclStmt.Escapes` when a local is passed, returned, captured or stored in a container | Go | Go front end | located unit coverage to be checked; no KAMA gate | no KIR/native escape decisions; no region eligibility | reference; migrate behavior into native checks in Slice 3 |
| `src/compiler/rc_runtime.kark` | emits the C23 RC header/implementation as generated strings (`rc_new`, `retain`, `release`, weak upgrade, no cycle collection) | `.kark` containing emitted C23 text, **not native RC** | kcc C23 path when `rc_*` builtins are used | `TestPhaseV1224B_RC*` | no native RC, no native weak refs, no cycle policy | replace with native `.kark` RC in Slice 6; keep generator as reference |
| `src/compiler/arena_runtime.kark` | emits C23 region allocator header/implementation (bump alloc, reset, capacity/used, free) | `.kark` containing emitted C23 text, **not native arena** | kcc C23 path when `arena_*` builtins are used | `TestPhaseV1225B_Arena*` | no native region lifetime or invalidation semantics | replace with native arenas/regions in Slice 7 |
| `pkg/codegen/rc_runtime.go` | Go-side C23 RC emitter and builtin recognition | Go | Go engine C23 path | `TestPhaseV1224B_RC*` | not native | reference oracle only |
| `pkg/codegen/arena_runtime.go` | Go-side C23 arena emitter and builtin recognition | Go | Go engine C23 path | `TestPhaseV1225B_Arena*` | not native | reference oracle only |
| `runtime/rc/c/karkain_rc.c` | C source of truth copied into generated C23 strings | C | C23 builds via generated strings | fresher gate on generated mapping | not native; no cycle collection | retain as reference; Slice 6 must not call it |
| `runtime/arena/c/karkain_arena.c` | C source of truth for region allocator | C | C23 builds via generated strings | fresher gate on generated mapping | not native; no region integration | retain as reference; Slice 7 must not call it |
| `runtime/freestanding/karkain_memory.c` | C arena allocator for freestanding runtime (Phase 101/102) | C | freestanding/C23 runtime | `TestPhase101*`, `TestPhase102*` | not native; not managed by ownership checker | retain; no KAMA ownership until Slice 5 proves a native allocator |

## Accounting rule

A `.kark` file that emits C23 text is **not** a native Karkain implementation of
the runtime behavior. A KAMA slice is native only when the behavior is executed
from `.kark` logic on the compiler/runtime path and a gate proves no Go/C
implementation supplied that behavior.
