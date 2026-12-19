# P0-A2 - Controlled Stage-2 Bootstrap Diagnostics

Status: diagnostic workflow added; no measurement has been run yet (it requires
dispatching the workflow on GitHub). No bootstrap claim is made.

## What exists

`.github/workflows/bootstrap-diag.yml` - a MANUALLY triggered, isolated
diagnostic. It does not touch the normal CI acceptance path; `ci.yml` keeps its
own `phase154-closure` job with its 60-minute timeout.

The workflow runs the same opt-in proof as the closure job
(`KARKAIN_SEED_CLOSURE=1`, `go test ./pkg/bootstrap/ -run '^TestPhase154_PinRetired$'`)
but wraps it so the RESOURCE evidence survives a failure:

| Evidence | How |
|---|---|
| Runner identity, total/available memory before compilation | `uname`, `nproc`, `free -m`, `df -h` |
| Per-phase wall time | every log line is timestamped (`awk strftime`) before `tee` |
| CPU time, wall clock, peak RSS of the process tree | `/usr/bin/time -v` (rusage) |
| Exit code | captured with `continue-on-error` and logged |
| Guard refusal vs external kill | the summary greps `K127`/`insufficient` against `signal`/`killed`/`exit status` |
| Completion witness | greps `phase154 witness` |

Two resource configurations are dispatched by hand: `GOMEMLIMIT` unset and
`GOMEMLIMIT=4GiB`. Comparing them separates a Go-heap limit from a host or
runner limit. The K127 threshold is never changed to make a run pass.

## How to read a run

- Witness present, `stage2 == stage3 bitwise identical` -> the proof completed;
  the rusage numbers become the memory baseline.
- `K127`/`insufficient` line -> the compiler's own guard refused: a real host
  capacity limit (configuration A).
- No witness AND no guard line AND the log ends abruptly (or `exit status 143`)
  -> external termination, not (proven) OOM; compare the timestamped last line
  with the stage markers to see which phase was running.
- Different outcome between A and B -> the Go heap limit is the constraint,
  which points at AST/KIR lifetime reduction (option A) rather than runner
  configuration (option E).

## Deliberately NOT done

- No K127 threshold change.
- No compiler instrumentation inside `src/compiler/*.kark`: a timing print moves
  the whole-tree KIR pin and every frozen byte-identity gate. Stage markers from
  the existing bootstrap log give stage-level timing first; finer phases only if
  the stage evidence is insufficient.
- No static-GMP build-path change (the archive path is developer-specific; see
  the separate measured increment).

## Next step

Dispatch the workflow twice (A: default, B: `gomemlimit=4GiB`) and classify the
termination with the captured log before choosing between option A (AST/KIR
lifetime), B (modular units), D (native codegen/linker) or E (CI configuration).
