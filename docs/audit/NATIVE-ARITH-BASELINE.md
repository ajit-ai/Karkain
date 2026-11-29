# Native arithmetic chunk — signed `/`, `%` and comparison-as-value

**Status:** implemented, executed, not yet merged (own PR, separate from the merged PR #77).

## What changed in `.kark`

| File | Change | Why |
|---|---|---|
| `src/compiler/native_emit.kark` | +38 lines: `natIDivReg`, `natSetcc`, `natMovzxRegReg8` | `idiv r/m64` (`F7 /7`) for signed division/remainder; `setcc` + `movzx` to materialise a comparison as a 1/0 value. No `natMask` selector was renumbered; `F7` and `0F` already existed. |
| `src/compiler/native_value.kark` | +51/−3: scanner accepts `/`, `%` and all six comparisons in value position; literal zero divisor refused before emission; `natEmitIntExpr` lowers `cqo`+`idiv`, the RDX→RAX move for `%`, and `cmp`+`setcc`+`movzx`; refusal text updated. | The condition path (`natEmitIntCond`) is unchanged — it still branches and leaves no value. A literal zero divisor is a named K145; a dynamic zero divisor raises the CPU's #DE trap, never a wrong answer. |

New fixture: `examples/native_arith/main.kark`.

## Evidence (2026-11-29, windows/amd64, fresh kcc built from the edited `.kark`)

| Check | Result |
|---|---|
| `17/5`, `17%5`, `-7/3`, `-7%3`, `100/10/2` from emitted PE | `3`, `2`, `-2`, `-1`, `5`, exit 0 |
| `1 / 0` from emitted PE | `error[K145] division by zero (literal divisor)`, no image |
| `3>2`, `2>3`, `3==3`, `3!=3`, `2<5`, `5<=5`, `5>=6` from emitted PE | `1`, `0`, `1`, `0`, `1`, `1`, `0`, exit 0 |
| Recursion (`fact(5)`, `fact(6)`) | `120`, `720` — already worked; **no code change**; the feature matrix row was stale |
| Combined fixture through the real CLI with `--engine kcc --target native-x86_64-windows` | exact stdout `3/2/-2/1/0/1`, exit 0 |

CI step: *Run native arithmetic chunk gate* (`shell: bash`, host-native target), added in the same change. No Go gate file was created, per the owner's instruction.

## First-CI corrective (2026-11-29, PR #78, no new increment)

CI run `46213654368`, Phase 122 job reported `whole-tree kir text = 21028 lines, want 20989` and `kir verify = 21028`. The pin was stale, not wrong in the new code: the +39 comes from executable statements in `native_emit.kark` / `native_value.kark`, while KIR renders the AST and ignores comments. Both assertion sites (`phase122_pipeline_ownership_test.go` and `phase151a5_win_test.go`) were re-pinned to **21028 from that CI measurement only**, with the historical comment chains extended rather than rewritten. No value was predicted locally — whole-tree verification crashes on this ~4 GB host in the documented class.

A later CI run failed `TestKCCRun_FailureStillReportsAndExitsNonZero`: `let z = 0; print(10 / z)` now took the native default (v1.2.38) and `idiv` raised #DE, which the CLI reports as `signal: floating point exception (core dumped)` — the Phase-100 source-located `division by zero at boom.kark:3` diagnostic was lost. The scanner now refuses a **non-literal divisor** by name, so such programs stay on the C23 path. Literal divisors (including negative literals) still lower natively. Verified: fresh kcc refuses `10 / z` with error[K145] and writes no image; the failing gate passes locally (112.020 s); the arithmetic fixture still prints `3/2/-2/1/0/1`.

CI then reported `whole-tree kir text = 21031 lines, want 21028` (verify 21031) after the dynamic-divisor scanner fix; both assertion sites were re-pinned to **21031 from that measurement only**, with the chains extended. No value was predicted locally.

The next CI run failed `TestPhase151D_LinuxRefusesUnsupportedPrograms/unsupported_division` with "kcc ACCEPTED a program it cannot lower (exit 0)" — that row pinned the old refusal. Three more frozen refusal rows were found by inspection before they reached CI: `phase151a9c_driver_test.go` (`1 / 2`), `phase151e_call_test.go` (division, modulo, comparison in a callee) and `phase151g_if_test.go` (`6 / 2 < 4` in a condition). Every row was **replaced**, never deleted, with a construct measured to still be refused (map literal, float literal, `||`, `&&`), so each table keeps proving "a shape this driver cannot lower is refused by name and writes no image". The four gate families were re-run locally: `ok karkain/pkg/cli 46.659s`.

## Boundaries

- No byte-identity claim: the Go oracle still refuses `/` and `%` in its native backend, so there is nothing to compare against. The contract is the executed value.
- Float statements are **not** part of this chunk: `print_float` needs six rodata entries and Windows IAT relocation sites that the whole-program driver does not yet emit. Starting it half-wired would produce images that load and print wrong bytes.
- No KIR pin prediction. No version bump, tag or release.
