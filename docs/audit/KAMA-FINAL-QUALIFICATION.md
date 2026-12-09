# KAMA — final qualification evidence (v1.2.46 workstream)

Status: **KAMA workstream qualified; v1.3.0 GA NOT achieved by this report**.

This is the final evidence report for the Karkain Adaptive Memory
Architecture. It aggregates Slices 1–9 from measured records, states the
safety-defect verdict, and gives the exact scope of "release gates green".
It does **not** flip `VERSION`, close a checklist condition, or perform the
owner-only tag/release ceremony.

## 1. Slice ledger

| Slice | Deliverable | Gate | CI step | Merge |
|---|---|---|---|---|
| 1 | Foundation, inventory, native ownership/borrow fixtures | `TestKAMASlice1_` | Run KAMA Slice 1 ownership gate | PR #129 |
| 2 | kcc reference bindings, lifetime escapes, shadow-aware scope ends | `TestKAMASlice2_` | Run KAMA Slice 2 lifetime gate | PR #130 |
| 3 | Escape eligibility ledger (`kcc escape`) | `TestKAMASlice3_` | Run KAMA Slice 3 escape analysis gate | PR #132 |
| 4 | Exactly-once destruction plan (`kcc destroy`) | `TestKAMASlice4_` | Run KAMA Slice 4 deterministic destruction gate | PR #134 |
| 5 | Allocator metadata/failure plan (`kcc alloc-plan`) | `TestKAMASlice5_` | Run KAMA Slice 5 allocator metadata gate | PR #135 |
| 6 | RC/weak plan with cycle limits (`kcc rc-plan`) | `TestKAMASlice6_` | Run KAMA Slice 6 reference-count plan gate | PR #136 |
| 7 | Arena/region plan (`kcc arena-plan`) | `TestKAMASlice7_` | Run KAMA Slice 7 arena plan gate | PR #137 |
| 8 | Adaptive strategy selection (`kcc strategy`) | `TestKAMASlice8_` | Run KAMA Slice 8 strategy planner gate | PR #138 |
| 9 | Native parity/safety verification + benchmarks | `TestKAMASlice9_` | Run KAMA Slice 9 native parity and safety qualification gate | PR #139 |
| 10 | This final evidence report + mechanical verification | `TestKAMASlice10_` | Run KAMA Slice 10 final qualification gate | pending |

Each slice has its own baseline note under `docs/audit/V1.2.46-KAMA-SLICE*-BASELINE.md`.
A gate is a test file **plus** a `ci.yml` step; both are present for all ten.

## 2. What was actually implemented

Everything in Slices 3–8 is a **non-emitting analysis surface written in
native `.kark`**: `escape.kark`, `destroy.kark`, `allocator.kark`,
`rc_plan.kark`, `arena_plan.kark` and `strategy.kark`, exposed through
`kcc escape` / `destroy` / `alloc-plan` / `rc-plan` / `arena-plan` /
`strategy`. Slices 1–2 changed the checker (ownership/lifetime diagnostics).
Slice 9 added no runtime code. **No new language syntax, builtin, runtime
function or traced collector was introduced**, and no Go/C implementation
became a permanent KAMA runtime.

## 3. Safety-defect verdict — no critical KAMA-introduced defect

- Every KAMA gate exercises a real compiler and real fixtures; several gates
  found and corrected defects **in their own new modules** before merge
  (Slice 2's shadowed `srcOff` false positive; Slice 4's cross-branch `int j`
  scope error and native `?` representation; Slice 5's C-inspection after both
  builds; Slice 7's reset/free invalidation reason). None reached main.
- The only KAMA-adjacent defect is **pre-existing and loud**: `alloc int[n]`
  counts the allocation as zero slots, so `p[0] = …` exits 1 with
  `array index out of range` on both engines. Slice 5 reproduced it live and
  pinned it as REPRODUCED, not fixed. It is not a silent wrong-code class and
  is carried as a known limitation.
- The managed `free(p)` no-op cast is explicitly preserved (Slice 5 gate).
- No tracing GC exists or is authorized in any KAMA document.

Verdict: **no critical safety defect introduced by KAMA**. The pre-existing
`alloc int[n]` limitation is recorded, not silently inherited.

## 4. "Release gates green" — exact scope

- All ten KAMA gates have dedicated CI steps in both test jobs. Every merged
  slice's final push was CI-green; the latest required run (`47655956249`,
  PR #139) reports `Test` and `kcc whole-tree self-check (Phase 122)` pass.
- Whole-tree KIR pin is **24799**, CI-measured on PR #138 run `47652043913`.
  Slices 9–10 changed no `.kark` source, so it stays.
- Benchmarks: C23 median 1039.3 ms vs native 717.4 ms on
  `kama/tests/strategy/stack.kark` (5 runs each), recorded in
  `docs/inventory/kama-native-benchmarks.json`. CI checks the artifact's
  schema, not timings. **No speed claim** is generalized.
- **Not green:** the v1.3.0 full QA battery (checklist condition 10) has no
  single all-green run; conditions 1–3, 5, 7–9 remain partial/open in
  `docs/release/v1.3.0-CHECKLIST.md` §2.1. This report does not close any of
  them.

"Release gates green" therefore means **the KAMA workstream's own gates**,
not the v1.3.0 GA gate set.

## 5. Final verdict

KAMA is qualified at **workstream level**: ownership/borrowing/lifetime rules
are enforced on both engines, six read-only analyses explain escape,
destruction, allocation eligibility, RC, regions and strategy selection, the
native path is proven used with Go/C retained as references where needed, and
no tracing GC was introduced.

**v1.3.0 GA is not achieved by this report.** The version checklist remains
PREPARED, `VERSION` is unchanged, and the owner-only tag/archive/release
ceremony is outstanding. Slice 10 must not be read as a release-readiness
claim for anything beyond the KAMA workstream.

## Correction (v1.2.x KAMA runtime verification, 2026-12-09)

An earlier claim in this record — that `alloc int[n]` "counts the allocation as
zero slots" and reports `array index out of range` — is **withdrawn**. The
spelling was never valid Karkain. The real grammar is `alloc(int, n)`, and
`let p = alloc(int, 2); p[0] = 42; print(p[0])` prints `42` on both engines
(measured again by `TestPhaseKAMARuntime_AllocationRegression`). The historical
text is retained above so the correction is auditable; no compiler defect is
reopened and no fix was manufactured.
