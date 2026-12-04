# NAT-ELSE-UNDEF-LABEL — corrective baseline: `fn_<name>` undefined-label on an `if/else` caller

**Slice:** corrective (NOT a new numbered phase; no new phase number assigned).
**Owning layer:** `src/compiler/native_kir.kark` (the KIR decoder `nkDecode`):
its `if` statement scanner for `else` was scanning past shallower statements
(function declarations at depth 0) and incorrectly claiming a later function's
`else`, which made the decoder drop the later function's declaration from the
reconstructed AST. **`src/compiler/native_value.kark`** (`natNativeEmitFunc`,
the whole-program native driver) and **`src/compiler/native_emit.kark`**
(`natMark`, `natRel32`, `natEncodeError`, `natFinish`) were NOT defective — they
correctly refused to write an image with an undefined label.
**Gate:** `pkg/cli/phase151d9_fn_undef_label_test.go` (`TestPhaseD9_*`), CI step
*Run Phase D9 fn-undefined-label corrective gate*.

## The defect

When a program's earlier-emitted user function carries an `if` **without** an
else, and a later-emitted user function carries an `if` **with** an else, and
`main` calls into the else-containing function, the self-hosted native driver
fails its own encoder with:

```
error[K117]: native encoder: undefined label 'fn_<callee>' referenced by a
rel32 fixup at byte <n>
```

and writes **no image**. The error is the driver's own honest refusal
(`natEncodeError` before `natFinish`) — the encoder detected that a `rel32`
fixup pointed at a label no mark ever defined.

## Root cause

The KIR decoder (`nkDecode` in `native_kir.kark`) scans forward from an `if`
statement looking for its matching `else` at the same indentation depth. The
scanner did **not** stop when it encountered a statement at a shallower depth
(e.g. a sibling `func` declaration at depth 0). As a result, f's `if` would
scan past `func g` (depth 0) and incorrectly claim g's `else` at depth 1. The
decoder then:

1. Assigned g's `else` to f's `if`, so f's `if` acquired an alternative it
   should not have.
2. Lowered g's `if` as `if`-only (its `else` had been "consumed" by f), but
   g's `else` body (`return 4`) was left dangling — it was never attached to
   any function declaration.
3. `natNativeFuncs` then did not see `g` as a separate `NODE_FUNC_DECL` in the
   decoded AST (the `else` had been stripped from its body context), so
   `fn_g` was never marked by `natNativeEmitFunc`, yet main's call to `g` still
   recorded a `rel32` fixup for `fn_g`. `natEncodeError` correctly refused:
   undefined label `fn_g`.

## Fix

In `native_kir.kark`'s `nkDecode`, the `if` statement's `else`-scanning loop
now stops when it encounters a statement at a shallower depth (`nkDepth < depth`),
because that means we've left the current function's body. The `else` can only
belong to the current function's `if`, so scanning stops there.

## Measured evidence

Minimal repro fixture:

```
func f(x) {
    if x > 100 { return 1 }
    return 2
}
func g(x) {
    if x > 100 { return 3 } else { return 4 }
}
func main() { print(g(1)) }
```

- **Pre-fix behaviour:** `error[K117]: native encoder: undefined label 'fn_g'
  referenced by a rel32 fixup at byte 639`, no image.
- **Post-fix behaviour:** image emitted, prints `4\n`, exit 0.
- **Control A (no else anywhere):** `f` has an `if`, `g` has an `if` only,
  main calls `g` → image emitted, exit 0. **PASSES.**
- **Control B (else, no preceding `if`):** only `g` has the `if/else`, main
  calls `g` → image emitted, exit 0. **PASSES.**
- **Control C (else-fn is first):** `g` (if/else) emitted before a plain `h`,
  main calls `g` → image emitted, exit 0. **PASSES.**
- **Control D (`if/else` earlier, `if`-only later):** `f` has `if/else`, `g`
  has `if`-only, main calls `g` → image emitted, exit 0. **PASSES.**

## Relationship to the else fix

The `else` decoder arm added in commit `0a019eb`
(`fix(kir): decode else / else-if chains in the KIR native backend`) let KIR
text carrying an `else line:` reach the driver, which previously refused with
`error[K139]: KIR native backend: unsupported statement 'else'`. The fn-undef
defect is downstream of that newly-reachable path: without `else` support,
`if/else` programs never reached the decoder's `if` arm, so the scanner bug
could not manifest. The checkpoint's own AST-path gates (`TestPhaseNATIf_`)
proved executed if/else goldens, but the KIR path's `else` decoder had this
scanner bug that only manifested with multi-function programs.

## Gate

`pkg/cli/phase151d9_fn_undef_label_test.go` (`TestPhaseD9_*`) executes the
kcc-produced PE on Windows with exact stdout bytes (never trimmed), covers the
defect shape plus all four controls, and validates the image structurally with
the oracle's `ParsePE`. CI step *Run Phase D9 fn-undefined-label corrective
gate*.

## Evidence discipline note

The byte position in the pre-fix diagnostic drifted across runs/fixtures
(`63`, `65`, `639`, `694`) — consistent with the repository's documented
unclassified kcc instability class. The final repro round was deterministic
(byte 639 twice), so the defect is treated as deterministic for the minimal
shape while the instability class remains open.

## Owner acceptance of the pre-existing CI failure (2026-12-04)

After this corrective landed on `develop` (commits `de98a78`, `f6e553e`,
`eac23bf`), CI still reports one failing gate: `TestPhaseNATCall_RefusalsAreByName`
(four subtests — `callee_binds_string`, `callee_binds_array`,
`callee_string_binding`, `builtin_in_callee` — emit a 3584-byte image with
exit 0 instead of a K145 refusal). This is **pre-existing on develop**, not a
regression from this corrective:

- CI run `46579904768` (2026-12-01, develop at `0729396`, before any of these
  commits) already failed on the same `callee_binds_string` and
  `callee_binds_array` subtests.
- A kcc binary built from a clean worktree at `0729396` (before all three
  commits) emits the same 3584-byte image with exit 0 for both fixtures.

The cause is the native driver's callee scanner (`natNativeScanFor` with
`isMain=0`) not rejecting a callee's string/array binding or builtin call —
a gap in the frozen `NAT-CALL` baseline, unrelated to this KIR decoder fix.

The owner (Ajit Kumar) has **accepted this pre-existing failure as a known
baseline defect** and authorized merging PR #103 with the fn_g fix and the
CI-measured KIR pin re-pin (22178 → 22215). No fix for the pre-existing
`NAT-CALL` refusal gap is included here: per AGENTS.md governance, a later
defect does not automatically reopen a completed increment; it requires its
own authorized corrective slice with its own baseline, gate, and record.