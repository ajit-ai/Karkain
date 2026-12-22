# Corrective change - KIR-decoded binary expression source line

Recorded under the Governance rule of `AGENTS.md`. No new phase number, no
version change. Supersedes the initial `parsePrint` hypothesis recorded in PR
#213's first commit: that hypothesis broke the frozen byte-identity gate
`TestPhase151A9I_LinuxELFIsByteIdenticalToOracle/index_inside` on CI run
`51099738836` and was replaced after measuring the exact byte difference.

## Owning layer

`src/compiler/native_kir.kark`, `nkParseExpr` binary-expression branch
(previously `makeBinary(op, args2[0], args2[1], line)`). The downstream
consumers are the KIR-driven native AST for `kcc build`/`run` (v1.2.39/40) and
the Phase-100 reporter `natCheckedIntDiv` -> `natDivReporter`, which passes
`binaryLine(e)` in R8 to `karkain_runtime_error`.

No Go source, `parsePrint`, native emitter, K127 threshold or generated C code
was changed.

## Why it is required (demonstrated failure)

`develop` CI run `51071084472`, step *Run kcc run stdout parity gate*,
`TestKCCRun_FailureStillReportsAndExitsNonZero` on `ubuntu-latest`:

```
kcc_run_parity_test.go:188: kcc run omitted the source location:
    runtime error: integer division by zero at boom.kark:2
```

The fixture is `func main() {\n    let z = 0\n    print(10 / z)\n}`, so the
division is on **line 3**. Both the Go engine and the kcc C23 path report
`boom.kark:3`; only the KIR-fed native path reported `boom.kark:2`.

Measured locally on a clean `origin/develop` tree with a fresh kcc:

- `kcc kir boom.kark` → `print (/ 10 z) line: 2` (KIR v1 records ONE line per
  statement, using `parsePrint`'s statement-line convention);
- native ELF reporter call sites: two occurrences of `41 b8 02 00 00 00 e8`
  (`mov r8d, 2; call karkain_runtime_error`);
- `kcc build boom.kark --target c23` →
  `karkain_checked_div(make_int(10), z, "boom.kark", 3)` (correct).

### Why `parsePrint` was NOT the defect (measured disproof)

Changing `parsePrint` to capture the `print` token's line made `boom.kark`
report 3, but CI run `51099738836` failed
`TestPhase151A9I_LinuxELFIsByteIdenticalToOracle/index_inside`:

```
kcc: 1189 bytes sha cbafcd58...  go: 1189 bytes sha 0b9387c1...
```

Measured byte diff on the same fixture locally: exactly **one byte** at offset
1044 — `41 b8 06 00 00 00` (kcc, line 6) vs `41 b8 05 00 00 00` (Go, line 5).
`native_kir.kark:450` already applies `line + 1` to KIR-decoded `index`
expressions with the explicit comment: *"KIR v1 records one line per STATEMENT;
the parser gives the index EXPRESSION the following line... Restore that offset
so the KIR-driven image is byte-identical to the AST-driven one. KIR v2 should
carry expression-level lines instead of reconstructing them here."* The
`NAT-DIV` addition of `natCheckedIntDiv(..., binaryLine(e), ...)` missed the
same reconstruction for binary expressions. The `parsePrint` edit was reverted.

## Change

`nkParseExpr`'s binary branch now applies the same `line + 1` reconstruction as
the `index` branch, with a comment citing the KIR v1 statement-line contract
and KIR v2 as the proper long-term fix. The KIR statement line itself is
unchanged, so every frozen byte-identity gate stays green.

## Downstream behaviour preserved

- Native Phase-100 division/modulo diagnostics now report the expression line
  (3 for `boom.kark`), matching the Go engine and the kcc C23 path.
- Native array-bounds diagnostics keep their `line + 1` reconstruction and
  remain byte-identical to the Go oracle (all 7
  `TestPhase151A9I_LinuxELFIsByteIdenticalToOracle` subtests PASS, 66.48 s).
- C23 codegen, KIR text, the whole-tree KIR pin, K127, timeouts and `ci.yml`
  acceptance gates are unchanged. No KIR pin re-measurement is required.

## Gate

`pkg/cli/phase_print_line_test.go`
(`TestPhasePrintLine_KIRAndNativeAndC23Agree`), wired as CI step *Run kcc
print-statement source-line gate*. Platform-independent (does not depend on
Windows native stderr): it builds kcc fresh from `src/compiler/*.kark` and
asserts on the same fixture that

1. `kcc kir` renders the KIR v1 statement line `print (/ 10 z) line: 2`;
2. `kcc build --target c23` emits
   `karkain_checked_div(make_int(10), z, "boom.kark", 3)`;
3. the native Linux ELF contains exactly two `41 b8 03 00 00 00 e8` reporter
   call sites (zero divisor and overflow), and no `41 b8 02 00 00 00 e8`.

Measured: PASS 46.64 s. **Mutation-verified**: reverting `line + 1` to `line`
in `nkParseExpr` fails with `native reporter line-3 call sites = 0, want 2 (hex
contains old line-2 form: true)`; the fix was restored and both gates re-run
green.

## Related measurement (same session)

Dispatch `51091700540` of `.github/workflows/bootstrap-diag.yml` from `main`
with `target_ref=develop` confirmed `target_ref=develop`,
`checked_out_sha=e369be6b6b3116be05b03af46b6d982ee8ba5a61` and
`[Stage 2] transpile timeout: 20m0s`. Stage 2 reached 225 s, then the hosted
runner killed the step with **exit 143** at ~4 m 28 s (REL-002/B2 runner class)
before the 20 m timeout could fire. No artifact or `stage2 == stage3` witness
was produced. Self-hosting remains UNVERIFIED.
