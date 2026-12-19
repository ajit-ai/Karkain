# P0-A2 - Controlled Stage-2 Bootstrap Diagnostics

Status: diagnostic workflow added, dispatched and measured on 2026-12-19 in
both configurations; the closure proof was NOT achieved in either (see
"Measured 2026-12-19"). No bootstrap claim is made.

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
| CPU time, wall clock, peak RSS of the LARGEST SINGLE waited process | `/usr/bin/time -v` (rusage `ru_maxrss`); NOT a summed process-tree total |
| Exit code | pipeline status captured explicitly with `set +e` + `set -o pipefail` into `stage2_pipeline_exit`, then logged under `continue-on-error` |
| Cgroup cap and OOM counter | `/sys/fs/cgroup/memory.max`, `memory.peak`, `memory.events` (`oom_kill`) read before and after the test; cgroup-v1 fallbacks included |
| Whole-process-tree RSS | a 1-second sampler sums RSS over the step shell's entire descendant tree into `tree-rss.log`; `ru_maxrss` alone sees only the largest single child |
| Guard refusal vs external kill | the summary greps `K127`/`insufficient` against `signal`/`killed`/`exit status` |
| Completion witness | greps `phase154 witness` |
| Pass/fail verdict | `Verify diagnostic evidence`: a missing log, a missing `stage2_pipeline_exit`, a missing or zero-byte witness, `--- SKIP:`, `--- FAIL:`, K127 or an external-kill signature all FAIL the job |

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
- `memory.events` `oom_kill` > 0 (or cgroup-v1 `failcnt` rising) -> a real
  cgroup OOM kill; `oom_kill` = 0 with a SIGKILL means the kill came from
  outside that cgroup. Compare the sampled tree RSS peak with `memory.max`:
  tree peak near the cap supports an infra memory limit, while a tree peak
  far below the cap rules one out. `ru_maxrss` is NOT usable for this
  comparison because it covers only one process.
- Different outcome between A and B -> the Go heap limit is the constraint,
  which points at AST/KIR lifetime reduction (option A) rather than runner
  configuration (option E).

## Measured 2026-12-19 - first pair (before status-capture fix)

| | A: `GOMEMLIMIT` unset | B: `GOMEMLIMIT=4GiB` |
|---|---|---|
| Run | `50502276088` | `50502276214` |
| Runner | ubuntu-26.04, 15,983 MiB total / 14,674 MiB available | ubuntu-26.04, 15,700 MiB total / 14,404 MiB available |
| Stage 1 | clean: `compiler1` 3,856,184 bytes, SHA prefix `e69fe450e20e4653`, 22.0 s | clean: byte-identical `compiler1`, same SHA, 16.1 s |
| Stage 2 | started 15:02:38Z, heartbeats to 270 s; at 322.18 s `karkain transpile failed: signal: killed` and `--- FAIL: TestPhase154_PinRetired` | started 15:02:46Z, heartbeats to 180 s; at 15:06:10Z the runner killed the step with exit 143 |
| `/usr/bin/time -v` | wall 5:31.20, user 366.82 s, sys 11.57 s, `ru_maxrss` 2,316,692 KB (~2.21 GiB), 0 swaps, exit 1 | none captured (the step was killed first) |
| Artifact | `bootstrap-diag-default` | none produced |
| Witness | absent | absent |

**Classification.** Neither run produced `stage2 == stage3 bitwise identical`;
closure conditions 5/6 remain UNMET and increment 154 stays
`implemented, unverified`. GOMEMLIMIT showed no demonstrated benefit: both
configurations failed, and they ran on DIFFERENT runner machines, so this is
not a controlled A/B. Run A's SIGKILL is **not proven OOM** — K127 did not fire,
~14 GiB was free at start, and the largest single process peaked at ~2.21 GiB
with zero swaps; a tree-wide figure was never measured. Run B's exit 143 is the
documented hosted-runner shutdown class, not an OOM claim. The Stage-2 kill
remains UNCLASSIFIED.

**Harness defects found by these runs and corrected here.** GitHub runs steps
under `bash -e`; with `set -o pipefail` the failing pipeline aborted the step
before the old `echo "stage2_pipeline_exit=$?"`, so neither log contained a
captured status (only the echoed command), and `continue-on-error` made Run A's
job green despite a failing test. The old table also called `ru_maxrss` a
process-tree figure and claimed the exit code was captured. The workflow now
disables `-e` for that one step, records the status explicitly, and adds a
verification step that fails on a missing status, a missing or zero-byte
witness, a skip, a guard refusal or an external-termination signature.

## Measured 2026-12-19 - second pair (corrected capture, same runner label)

Both dispatched with `runner=ubuntu-latest` from `main` at `e8a7d2c`, so the
only intended input difference is `GOMEMLIMIT`.

| | A: unset | B: `4GiB` |
|---|---|---|
| Run | `50508598553` | `50508598521` |
| Runner | ubuntu-26.04, 15,983 MiB total / 14,664 MiB available | ubuntu-26.04, 15,983 MiB total / 14,688 MiB available |
| Stage 1 | clean: `compiler1` 3,856,184 bytes, `e69fe450e20e4653`, 21.1 s | clean, same compiler bytes |
| Stage 2 | SIGKILL at 321.32 s: `karkain transpile failed: signal: killed`, `--- FAIL: TestPhase154_PinRetired` | runner killed the step at ~3m30s with exit 143 (heartbeats reached 180 s) |
| `stage2_pipeline_exit` | **1** (captured; the old workflow recorded nothing) | not captured: the runner killed the step before the echo |
| `/usr/bin/time -v` | wall 5:30.30, user 365.21 s, sys 11.87 s, `ru_maxrss` 2,687,132 KB (~2.56 GiB), 0 swaps | none captured |
| Verify step | FAIL: no witness + external-termination signature | FAIL: job terminated before upload |
| Artifact | `bootstrap-diag-default` | none produced |

**This settles the "4 GB RAM" question: it is NOT host RAM exhaustion on CI.**
Both runners had ~14.3 GiB free and 3 GiB of unused swap at start; K127 never
fired; the largest single process peaked at ~2.2–2.6 GiB with zero swaps.
`GOMEMLIMIT=4GiB` produced no benefit and died *earlier*. A is an external
SIGKILL and B is the documented hosted-runner shutdown (exit 143) — neither is
a proven OOM, and the Stage-2 kill remains UNCLASSIFIED.

Cgroup cap and whole-tree RSS evidence were added after this pair and will be
collected by the next dispatch: `memory.events` `oom_kill` decides whether a
job-level cgroup OOM occurred, and the sampled tree peak compared with
`memory.max` decides whether an infra cap below the host's 16 GB was hit.

## Deliberately NOT done

- No K127 threshold change.
- No compiler instrumentation inside `src/compiler/*.kark`: a timing print moves
  the whole-tree KIR pin and every frozen byte-identity gate. Stage markers from
  the existing bootstrap log give stage-level timing first; finer phases only if
  the stage evidence is insufficient.
- No static-GMP build-path change (the archive path is developer-specific; see
  the separate measured increment).

## Next step

Two pairs have been dispatched and classified above; neither produced a
witness. The next dispatch collects cgroup `memory.events`/`memory.max` and the
whole-tree RSS peak, which decides between an infra-level cap, an external
runner kill and an unproven cause. That decides whether to pursue option A
(AST/KIR lifetime), B (modular units), D (native codegen/linker) or E (CI
configuration). No K127 threshold change, compiler instrumentation or
static-GMP change is authorized by this diagnosis.
