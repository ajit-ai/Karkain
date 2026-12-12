# NAT-DIV-RUNTIME Baseline

**Status:** implementation record, 2026-12-12. Increment number **unassigned**
(owner assignment pending). It does not change `VERSION` (`1.2.0`), opens no
version and authorizes no release.

**Authority:** owner implementation authorization, 2026-12-12, for
runtime-divisor integer `/` and `%` on Karkain native targets.

**Branch:** `impl/nat-div-runtime`, based on `origin/develop` `3d13f57`.

---

## 1. Scope

Before this slice the self-hosted native driver refused every non-literal
divisor by name:

> `division by a non-literal is not lowered by the native driver (the runtime
> diagnostic is unavailable)`

(`src/compiler/native_value.kark`, the `NODE_BINARY` arm of
`natNativeScanIntExpr`). The reason was real: x86 `idiv` raises `#DE` on a
zero divisor, and a hardware fault carries no source location, so the Phase-100
diagnostic was lost. Since NAT-RODATA / D5 / D8 the native runtime reporter
exists and is exercised by the array-bounds path, so the reason no longer
holds for a guarded division.

This slice lowers `/` and `%` for runtime divisors on all kcc-owned native
targets (`native-x86_64-{windows,linux,macos}`), with the same diagnostic the
C23 backend produces.

## 2. Design

Entered with the dividend in `RAX` and the divisor in `RCX` -- the existing
staging, unchanged.

```
        test rcx, rcx          ; zero divisor?
        jz   zero
        cmp  rcx, -1           ; the only divisor that can overflow
        jnz  go
        ; divisor == -1
        neg  rax               ; sets OF exactly for INT64_MIN
        jo   overflow          ; (/)
        jmp  done
        ; or, for %: xor rax, rax ; jmp done   (x % -1 is 0 for every x)
go:
        cqo
        idiv rcx
        ; %: mov rax, rdx
        jmp  done
zero:
        <reporter>("integer division by zero" | "integer modulo by zero")
overflow:
        <reporter>("integer division overflow")
done:
```

- **Reporter reuse.** The argument convention is `natArrayIndex`'s:
  kind `(RDI, RSI)`, file `(RDX, RCX)`, line `(R8)`, then
  `call karkain_runtime_error`. `natDivReporter` emits it; no new helper and
  no new error code.
- **`INT64_MIN / -1`.** Karkain has no overflow rule yet (owner decision
  E-07), so the slice does not silently wrap. It reports
  `integer division overflow`. The C23 route is C undefined behaviour and
  traps on x86; the native route is the defined one.
- **`INT64_MIN % -1`.** The remainder is `0` for every `x`, so the modulo path
  returns it without dividing. That is correct arithmetic, not an overflow
  choice.
- **Literal divisors keep the frozen sequence** (`cqo; idiv rcx`), so no
  previously shipped bytes move for a program that already compiled.
- **Rodata.** Three diagnostics are appended at the END of the section (the
  bool-word precedent), only when the program contains a runtime divisor, and
  their offsets are read back OUT of `natRodataSection`'s offset array (the
  NAT-RODATA rule: a list position is not an offset).
- **Detector.** `natNativeProgramUsesDynDiv` walks main and every callee with
  the same coverage as the index detector, deliberately over-approximating:
  over-detection only appends unused strings, under-detection would emit a
  call to an unmarked reporter label.
- **Emitter state** grows additively from 21 to 24 slots for the three
  diagnostic offsets; `natNewEmitter` remains the only constructor.

## 3. Semantic contract

| Shape | Native result | C23 result |
|---|---|---|
| `n / d`, `d != 0`, not the minimum case | signed quotient, truncating toward zero | same |
| `n % d`, `d != 0`, not the minimum case | signed remainder, sign of the dividend | same |
| `d == 0` | runtime error, exit 1, no value | runtime error (`integer division/modulo by zero`) |
| `INT64_MIN / -1` | runtime error `integer division overflow` | C undefined behaviour; traps on x86 |
| `INT64_MIN % -1` | `0` | C undefined behaviour; traps on x86 |
| literal divisor | the pre-slice sequence | checked helper |

Measured corpus values are recorded in §5 once executed. None are
hand-computed.

## 4. Defects found and fixed while landing the slice

1. `natXorRegReg` takes ONE register (it zeroes it); the first draft passed
   two. Caught by the kcc build of the compiler sources.
2. The first draft materialised `INT64_MIN` as a `movabs` immediate. C cannot
   spell that constant without an unsigned literal, and the generated C warned
   ("integer constant is so large that it is unsigned"). Replaced by
   `neg` + `jo`, which detects the case with no huge immediate at all.
   `natJo` is a new primitive appended as mask selector 76 -- appended,
   never inserted.
3. The gate used the 2-value form of `native.ParseMachO`, which returns 3.
   Caught by `go vet`.
4. The first draft published the division offsets before
   `Value s = natNewEmitter(0)` existed in `natNativeProgramOS`; moved next
   to the string-index publication.

## 5. Evidence (measured 2026-12-12)

| Check | Command | Result |
|---|---|---|
| kcc rebuild from the modified sources | `karkain check --engine kcc src/compiler/main.kark` (build stage) | **PASS** - `kcc.exe` 8,022,264 bytes at 18:44:17, newer than every source |
| Whole-tree kcc self-check | same command | **NO VERDICT** - terminated after 55+ min at 100% CPU with 165 MiB free; more than double the documented worst case (1724 s), the documented slow/unreliable whole-tree class on this host. Not reported as a pass. |
| New gate | `go test ./pkg/cli -run 'TestPhaseNATDivRuntime_' -count=1` | **PASS** - `ok karkain/pkg/cli 75.436s` (8 tests; after `gofmt`) |
| Native arithmetic (CI's own pattern) | `karkain run examples/native_arith/main.kark --engine kcc --target native-x86_64-windows` | **PASS** - stdout `3 2 -2 1 0 1` exactly |
| Byte identity + frozen corpora | `go test ./pkg/cli -run 'TestPhaseD2_\|TestPhase151A_\|TestPhase151A2_\|TestPhase151A5_RegressionOraclePEUnchanged\|TestPhase151A9C_'` | **PASS** - `ok 20.634s`; no previously shipped byte moved |
| Compiler/CLI packages | `go test ./pkg/native ./pkg/parser ./pkg/lexer ./pkg/sema -p 1` | **PASS** - 43.5 s / 1.7 s / 1.6 s / 1.3 s |
| `go vet ./pkg/cli/` | - | **PASS** |
| `gofmt -l` on the gate | - | clean |
| `npx js-yaml ci.yml` | - | **PASS** |
| KIR pin | CI measurement only | **PASS** - CI measured `text=26564 verify=26564` in BOTH jobs of run `48985698012` (from 26376), and it was re-pinned in `pkg/cli/kir_pin_test.go` from that measurement only; never predicted locally |
| Pull-request CI | run `48986898183` | **PASS** - `Test` 19m25s (the NAT-DIV-RUNTIME step `completed/success`) and `kcc whole-tree self-check (Phase 122)` 6m35s |

Measured corpus (executed; native == C23 for every row):

| Program | stdout (hex) |
|---|---|
| exact_divisor | `350a` |
| non_exact_divisor | `330a` |
| remainder | `310a` |
| negative_dividend | `2d330a` |
| negative_divisor | `2d330a` |
| both_negative | `330a` |
| negative_remainder | `2d310a` |
| divisor_from_array | `330a` |
| divisor_from_call | `330a` |
| divisor_expression | `32300a` |
| divisor_in_loop | `31320a360a340a` |
| divisor_in_if | `320a` |
| divisor_in_callee | `350a` |
| two_divisions | `380a` |
| literal_div / literal_mod / literal_in_loop | `330a` / `310a` / `340a340a340a` |

Faults: `zero_divisor` exit 1, no stdout; `zero_modulo` exit 1, no stdout;
`zero_after_output` stdout `350a31300a` then exit 1; `INT64_MIN / -1` exit 1,
no stdout; `INT64_MIN % -1` stdout `300a`, exit 0. On Windows the reporter's
stderr is empty (the `GetStdHandle` limitation), so the diagnostic TEXT is
asserted only off Windows; on Linux CI it must contain the kind and
`probe.kark:<line>`.

## 6. Limitations

- Windows stderr from the native reporter may be empty (the
  `GetStdHandle` limitation), so diagnostic TEXT is asserted only where
  stderr is observable; exit status is the portable observable.
- Executable evidence is per host container: the Windows PE executes on
  Windows, the Linux ELF on Linux, and the Mach-O is validated structurally
  only (no macOS runner in normal CI).
- The whole-tree KIR pin moves with the compiler sources and is measured by
  CI only; it is never predicted locally.

## 7. Files

| File | Change | Kind |
|---|---|---|
| `src/compiler/native_value.kark` | scan, lowering, reporter, detector, rodata | implementation |
| `src/compiler/native_emit.kark` | slots 21-23, `natJo`, selector 76 | implementation |
| `pkg/cli/phase_natdiv_runtime_test.go` | `TestPhaseNATDivRuntime_` | test |
| `.github/workflows/ci.yml` | gate step | CI |
| `docs/source/status/feature-matrix.rst` | native division section | documentation |
| `docs/inventory/native-feature-matrix.json` | division/modulo rows | documentation |
| `docs/audit/NAT-DIV-RUNTIME-BASELINE.md` | this record | documentation |
| `AGENTS.md` | completion record (added at commit time) | documentation |
