# A/B/C batch — progress record (no PR yet)

The owner asked for chunks A, B and C to be done in one batch with a PR only at the end. This file records exactly what this batch delivered and what it did **not** deliver. It is not a completion claim.

## Delivered in this batch (branch `feature/abc-batch`)

| Capability | Chunk | Evidence |
|---|---|---|
| `math_isqrt(n)` via `sqrtsd` | C (math) | PE executed on this host: `144→12`, `17→4`, `0→0` |
| `os_random_int()` via Linux `getrandom` (318) | C (random) | fresh kcc: Linux accepts, Windows refuses by name |

Files: `src/compiler/native_emit.kark` (`natSqrtSdXmm`), `native_math.kark` (new), `native_random.kark` (new), `native_abi.kark`, `native_value.kark`, `sema.kark`, `checker.kark`, two fixtures, CI step.

## Already delivered before this batch (recorded for the overall A/B/C picture)

- A: signed `/`, `%`, comparison-as-value (PR #78, merged).
- B: ABI, file write, PID, kill/signal, `time(2)` clock, sysinfo metrics (PRs #79/#80/#81/#82, merged).

## NOT delivered — do not read this as completion

- **A**: floats as statements; full strings/maps/structs inside loops.
- **B**: signal ignore/default (`rt_sigaction`), arena, atomics (`lock` prefix), concurrency scheduler.
- **C**: crypto beyond SHA-256, net, HTTP, TLS, JSON, DB, full `math` surface.
- **D/E**: untouched.

Why not: TLS and a database engine are multi-week ports; concurrency needs an atomic primitive and a scheduler; floats need `print_float`'s six rodata entries and IAT patch list wired into the whole-program driver. Claiming these as done in one batch would be dishonest.

## No PR created

Per the owner's instruction, no PR is opened until A, B and C are complete. They are not. This branch is local and unpushed; the work is committed so it is not lost. The next step is either to keep implementing the remaining items or to reopen per-chunk PRs so each is CI-validated.
