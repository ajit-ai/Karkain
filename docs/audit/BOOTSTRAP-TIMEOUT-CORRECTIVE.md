# Corrective change - Stage-2/3 transpile timeout (not a new increment)

Recorded under the Governance rule of `AGENTS.md`. No phase number, no version
change, no compiler-source change.

## Owning layer

`pkg/bootstrap/bootstrap.go` - the Go-side bootstrap harness. Specifically:

- `runCmdOutputLabel` (the fixed-cap child runner) and its new
  `runCmdOutputLabelTimeout` / `runCmdOutputTimeout` variants;
- `runCompileStage`, which now resolves the transpile cap before any work and
  passes it to the transpile child.

No `src/compiler/*.kark` file, emitted C byte, native image, KIR pin, K127
threshold or `ci.yml` behaviour is changed.

## Why it is required (demonstrated failure, not preference)

Three dispatched Stage-2 diagnostic runs died with `signal: killed` exactly
300 seconds after `[Stage 2] Transpiling ...`:

| Run | Stage 2 start | SIGKILL | Delta |
|---|---|---|---|
| `50502276088` | 2026-12-19T15:02:38Z | 15:07:38Z | 300 s |
| `50508598553` | 2026-12-19T16:04:30Z | 16:09:30Z | 300 s |
| `50756973882` | 2026-12-21T08:07:30Z | 08:12:30Z | 300 s |

`runCmdOutputLabel` used `exec.CommandContext` with
`context.WithTimeout(context.Background(), 5*time.Minute)`. The log heartbeat
label `[run karkain-compiler1]` is `runCmd`'s label, so that context governs the
Stage-2 transpile child; `exec.CommandContext` sends SIGKILL on expiry. The
third run also captured a 330-sample whole-tree RSS trace peaking at
~2.65 GiB against ~14 GiB free, zero swaps and no K127 refusal, so the kill was
not memory exhaustion. Full evidence is in
`docs/audit/P0-A2-BOOTSTRAP-DIAGNOSTICS.md`.

The `GOMEMLIMIT=4GiB` arm produced no benefit and was killed earlier at the
runner level (exit 143), a separate class that this change does not address.

## What changed

- `defaultTranspileTimeout = 20 * time.Minute` for the Stage-2/3 self-hosted
  transpile only; overridable by `KARKAIN_BOOTSTRAP_TRANSPILE_TIMEOUT` (a Go
  duration string). A malformed or non-positive override is an explicit error,
  never silently swallowed. The effective value is printed in the Stage log.
- Ordinary bootstrap children (stage-1 `go build`, all gcc links) keep the
  historical `childTimeout = 5 * time.Minute`, so a hang there is still caught
  in five minutes.
- The K127 memory guard still runs first in `runCompileStage`, unchanged at
  1,536 MiB free.

## Downstream behaviour preserved

Only the wall-clock cap for the Stage-2/3 transpile child changed. Stage 1,
the generated C, linked binaries, their hashes, the witness text and the
exit-code contract are untouched. A transpile that still exceeds the new cap
is killed exactly as before. No correctness or resource check is weakened.

## Gate and evidence

New gate `pkg/cli`-independent: `pkg/bootstrap/phase_timeout_test.go`
(`TestBootstrap_*`), five tests:

1. default and override values (including a value above 5 m);
2. rejection of malformed/zero/negative overrides, naming the variable;
3. wiring presence - `runCompileStage` must pass the resolved `tmo` and must
   not still call the fixed-cap `runCmdOutput` for the compiler binary;
4. the ordinary child cap remains exactly 5 m;
5. behavioural, with a positive control - a 200 ms cap kills a 2 s helper well
   under 1.5 s, while a generous cap lets the same helper finish.

Measured: all five PASS (4.17 s). **Mutation-verified**: restoring the default
to 5 m fails test 1 with `default transpile timeout 5m0s must exceed ...`; the
constant was then restored and the gate re-run green (4.08 s). `go build
./pkg/bootstrap/` and `go vet ./pkg/bootstrap/` are clean.

The heavyweight Stage-2/3 end-to-end tests remain host-gated by K127 and were
not run on this ~4 GB host; the CI diagnostic workflow is where the new cap is
measured end to end. No result from this corrective change is claimed until
that measurement exists.

## Status

Corrective change against the frozen bootstrap baseline; recorded here, not as
a new phase. Conditions 5/6 of v1.2.0 stay UNMET and increment 154 stays
`implemented, unverified` until an actual `stage2 == stage3` witness is
produced. No K127 threshold change, compiler instrumentation or static-GMP
change is authorized by this change.
