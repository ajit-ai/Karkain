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

## Added after the first batch entry

| Capability | Chunk | Evidence |
|---|---|---|
| `os_signal_ignore` / `os_signal_default` via Linux `rt_sigaction` (13) | B | fresh kcc: Linux emits a 572-byte ELF and reports `[ok]`; Windows refuses with `error[K145]`. CI executes ignore(SIGINT)→raise(SIGINT)→print(42); execution is CI-only on this host. |

New file: `src/compiler/native_signal.kark`. The struct is zeroed with 19 quadword stores and the syscall argument order (RDI=sig, RSI=act, RDX=oldact, R10=sigsetsize) is stated explicitly to avoid the clock_gettime swapped-argument failure.

CI (PR #84) measured `whole-tree kir text = 21439` against 21340; both assertion sites were re-pinned to **21439 from that measurement only**, with the chains extended. No value was predicted locally.

## NOT delivered - do not read this as completion

- **A**: floats as statements; full strings/maps/structs inside loops.
- **B**: arena, atomics (`lock` prefix), concurrency scheduler. (signal ignore/default is now implemented; see above)
- **C**: crypto beyond SHA-256, net, HTTP, TLS, JSON, DB, full `math` surface.
- **D/E**: untouched.

Why not: TLS and a database engine are multi-week ports; concurrency needs an atomic primitive and a scheduler; floats need `print_float`'s six rodata entries and IAT patch list wired into the whole-program driver. Claiming these as done in one batch would be dishonest.

## No PR created

Per the owner's instruction, no PR is opened until A, B and C are complete. They are not. This branch is local and unpushed; the work is committed so it is not lost. The next step is either to keep implementing the remaining items or to reopen per-chunk PRs so each is CI-validated.
