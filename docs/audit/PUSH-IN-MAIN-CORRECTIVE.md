# Corrective change — `push()` in the kcc native driver's `main()`

**Status: COMPLETE.** This is a corrective change against the frozen
NAT-FORIN baseline, not a new increment. No version number, `VERSION`, phase
number or KIR pin prediction was introduced by it.

## 1. Owning layer and demonstrated failure

Owning layer: `src/compiler/native_value.kark`, in `natNativeLower`'s
declaration lowering — specifically the arm that dispatches a `NODE_CALL()` in
a `let` binding.

The frozen NAT-FORIN baseline recorded a "PE patch guard" refusal for every
valid `push()` program and **explicitly did not claim a fix**. The gate
`TestPushMain_ProgramsAreRefusedByThePEPatchGuard` pinned that refusal. The
refusal was real, but the diagnosis in the baseline was wrong: the patch
position was not the defect. The generic string-call arm (added later for
`trim`, the codec builtins and `sha256_hex`) matched **every** `NODE_CALL()`,
including `push()`. It staged both arguments as string units and emitted a
call to the label `fn_push`, which no function marks. The encoder then
answered:

```
error[K117]: native encoder: undefined label 'fn_push' referenced by a rel32 fixup at byte 1702
```

This was measured live on the gate's own fresh-CLI/fresh-kcc path, not
inferred. The dedicated `push()` lowering below the string arm was dead code.

## 2. The fix

One condition in `src/compiler/native_value.kark`:

```diff
-            } else if (nodeType(v) == NODE_CALL()) {
+            } else if (nodeType(v) == NODE_CALL() && callFunc(v) != "push") {
```

plus a comment explaining why a construct the plan types as an ARRAY must
never reach the string-call emitter. No Go source changed, no new builtin, no
new opcode, no runtime change.

## 3. Downstream behaviour — preserved and pinned

Native `push()` keeps its documented value model: it allocates a **new** arena
array, copies the old elements, appends the value, and leaves the source array
untouched. It does **not** store `len+1` back into the source header.

The native/C23 divergence is deliberate and is asserted, not hidden:

| case | native (PE, LF) | C23 (CRLF-normalised) |
| --- | --- | --- |
| `push_source_unchanged` | `10\n20\n2\n10\n30\n3\n` | `10\n20\n3\n10\n30\n3\n` |

Five other programs agree byte for byte on both engines. All six goldens were
measured by executing kcc-produced PEs on this host after rebuilding kcc from
the working tree.

The emitted image bytes are unchanged for every program that does not use
`push()`; the fix only makes an existing lowering reachable. No generated C or
image byte outside the push path moved.

## 4. Gates

`pkg/cli/phase_push_main_test.go` was rewritten. It is a **differential and
execution gate, not a golden of the defect**:

* `TestPushMain_NativeProgramsExecuteWithExactBytes` — six different sources,
  each built through `native-ast`, validated with the ORACLE's `ParsePE` and
  relocation decoder, executed as a PE on Windows (exact stdout bytes, no
  trimming), and checked for pairwise image distinctness. POSIX validates
  structurally and skips execution honestly.
* `TestPushMain_C23AgreementAndTheSourceDivergence` — five exact agreements and
  the explicitly pinned source-unchanged divergence.
* `TestPushMain_RefusalsAreByName` — wrong arity, non-array receiver, non-int
  element, undefined receiver.
* `TestPushMain_NoGoFallback` — a `karkain build --engine kcc --target native-*`
  traced with gcc/go PATH shims: empty log, kcc provenance echoed, image
  validated by the ORACLE parser; the C23 path with the same shims is the
  positive control.
* `TestPushMain_CIWiring` — CI step *Run push-in-main native gate* exists.

**Non-vacuity (mutation-verified).** Reverting the one-line exclusion
reproduces the exact pre-fix signature on all six cases (five `undefined label
'fn_push'` K117 refusals and one slot-scan failure). The file was restored
byte-identically (SHA-256 `461BCDBF86EE75E5CED0677E6B0610B79ADC6027E4C859EC61BCBA8444F6AE91`)
and the full `TestPushMain_` family re-ran green (67.010 s).

Frozen gates corrected, never weakened:

* `phase151a9i_forin_test.go` — the `fn_push` refusal row was **replaced** with
  a still-refused wrong-arity push program.
* `phase151l_strstage_test.go` — the two push cases now take the ordinary frame
  and execution path; their Linux ELF images are byte-identical to the Go
  oracle. The `driverRefused` / `refused` fields and the PE-only special case
  were removed from this gate.
* `native-feature-matrix.json` — the push row is now `supported` with the new
  gate; the stale "refused by the PE patch guard" limitation was rewritten.
* `phase151h_qualification_test.go` — its positive control passed an empty
  target, which since v1.2.35 slice 2 is the native default; it now passes an
  explicit `c23` target so the control actually reaches gcc. Without this the
  empty native trace would prove nothing.

## 5. Evidence

* `TestPushMain_` — PASS 25.578 s (full family), PASS 67.010 s after mutation
  restore.
* `TestPhase151A9I_RefusalsAreByName` — PASS 37.35 s.
* `TestPhaseNATStrStage_` — PASS 48.497 s (push cases `byteIdentity=true`).
* `TestPhaseV127ArenaScope_` — PASS 113.748 s (nested push remains refused).
* `TestPhaseNATQual_` — PASS 7.259 s after the control fix.
* Regression sweep `TestPhaseP02_|TestPhaseV1239_|TestPhaseW08_|TestPhaseV1241_|
  TestPushMain_|TestPhase151A9I_|TestPhaseNATStrStage_` — PASS 290.311 s.
* `pkg/native` — PASS 29.481 s; `go build ./...`, `go vet` clean.

## 6. Not claimed

* No byte-identity with the Go backend's `push()` lowering is claimed for the
  PE; the contract is the executed VALUE. The two Linux ELF push cases in the
  strstage corpus happen to be byte-identical, and that is recorded as an
  observation, not generalised.
* No change to C23 `push()` semantics (it still mutates in place).
* No KIR pin value: `src/compiler/native_value.kark` changed, so the whole-tree
  pin moves. Local whole-tree verification crashes on this host in the
  documented class; CI must re-measure and re-pin both assertion sites. No
  value was predicted locally.
* `push()` inside a loop, string keys, and non-int elements remain refused by
  name, as before.
