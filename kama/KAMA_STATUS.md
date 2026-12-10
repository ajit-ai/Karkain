# KAMA Status

## Slice 1: Foundation & Ownership Integration - COMPLETE (gated)

| Task | Status |
|------|--------|
| kama/ directory structure | Complete |
| KAMA_SPEC.md, MEMORY_MODEL.md, KAMA_ROADMAP.md, KAMA_FILE_MAP.md | Complete |
| Governance amendment recorded (control doc 4.4 / 8, version plan) | Complete |
| Source/dependency inventory | Complete (`KAMA_FILE_MAP.md`) |
| Native .kark ownership/borrowing qualification programs | Complete (`kama/compiler/ownership/qualification.kark`) |
| Negative fixtures (use-after-move, double-move, mut-after-shared, read-while-exclusive) | Complete (`kama/tests/ownership/`) |
| Gate wired into CI (both jobs) | Complete (`Run KAMA Slice 1 ownership gate`) |
| Gate executed | PASS - `go test ./pkg/cli/ -run 'TestKAMASlice1_'` |

## Slice 2: Borrowing & Lifetime - COMPLETE (gated, merged)

| Task | Status |
|------|--------|
| Reference bindings + owner tracking in kcc checker (slots 22/23) | Complete |
| Use-after-scope-end detection with shadow-aware dead set (slot 24) | Complete |
| Six native .kark fixtures under `kama/tests/lifetime/` | Complete |
| Gate `TestKAMASlice2_` (both engines, `--target c23`) | PASS 69.976s |
| CI step in both jobs (`Run KAMA Slice 2 lifetime gate`) | Complete |
| Whole-tree KIR re-pinned from CI measurement | 23586 (run 47612401099) |
| Merged | PR #130 -> main at `555167b` (required checks green) |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE2-BASELINE.md`. The CI-found false
positive on the compiler's own `srcOff` (a block-local shadowing a parameter)
is fixed and pinned by `param_shadow_after_block.kark`.

## Slice 3: Escape Analysis - COMPLETE (gated, merged)

| Task | Status |
|------|--------|
| Native `src/compiler/escape.kark` classifier (stack / escaping) | Complete |
| `kcc escape <file>` non-emitting subcommand | Complete |
| Six `kama/tests/escape/` fixtures + `TestKAMASlice3_` gate | PASS 51.100s |
| Ledger differential against `parser.MarkVarEscaping` | Complete |
| CI step in both jobs (`Run KAMA Slice 3 escape analysis gate`) | Complete |
| Whole-tree KIR re-pin | 23859 (CI run 47622279455, text=verify=23859) |
| Merged | PR #132 -> main at `3dca474` (required checks green) |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE3-BASELINE.md`. The classifier mirrors
the Go oracle's known quirk for hoisted closures; it is an eligibility ledger
only — no allocator, destructor or emitted-byte claim.

## Slice 4: Deterministic Destruction - IMPLEMENTED (gated, PR pending)

| Task | Status |
|------|--------|
| Native `src/compiler/destroy.kark` cleanup planner | Complete |
| `kcc destroy <file>` non-emitting subcommand | Complete |
| Five `kama/tests/destroy/` fixtures + `TestKAMASlice4_` gate | PASS 84.881s |
| Exact plans, exactly-once, determinism, rejection negative | Complete |
| CI step in both jobs (`Run KAMA Slice 4 deterministic destruction gate`) | Complete |
| Whole-tree KIR re-pin | 24152 (CI run 47635465854, text=verify=24152) |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE4-BASELINE.md`. Planning only — no
destructor call is emitted and no runtime change is made.

## Slice 5: Native Allocator - IMPLEMENTED (gated, PR pending)

| Task | Status |
|------|--------|
| Native `src/compiler/allocator.kark` metadata/failure planner | Complete |
| `kcc alloc-plan <file>` non-emitting subcommand | Complete |
| `alloc int[n]` defect reproduced on both engines | PASS (exit 1, exact diagnostic) |
| `free(p)` no-op contract re-pinned on both engines | PASS (42 + no-op cast) |
| Four `kama/tests/allocator/` fixtures + `TestKAMASlice5_` gate | PASS 57.824s |
| CI step in both jobs (`Run KAMA Slice 5 allocator metadata gate`) | Complete |
| Whole-tree KIR re-pin | 24256 (CI run 47639224242, text=verify=24256) |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE5-BASELINE.md`. Metadata only — the
zero-slot defect is pinned as reproduced, not fixed; no native allocation is
emitted.

## Slice 6: Reference Counting - IMPLEMENTED (gated, PR pending)

| Task | Status |
|------|--------|
| Native `src/compiler/rc_plan.kark` retain/release/weak planner | Complete |
| `kcc rc-plan <file>` non-emitting subcommand | Complete |
| C23 RC/weak observable contract on both engines | PASS (`2/1/7/1/0/1/1`) |
| Native target refuses RC by name | PASS (`error[K145]`) |
| Four `kama/tests/rc/` fixtures + `TestKAMASlice6_` gate | PASS 65.073s |
| CI step in both jobs (`Run KAMA Slice 6 reference-count plan gate`) | Complete |
| Whole-tree KIR re-pin | 24445 (CI run 47642792384, text=verify=24445) |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE6-BASELINE.md`. Planning only — no
native RC runtime, no emitted retain/release, no cycle collector. Cycles leak
by design and are named in every plan.

## Slice 7: Arenas & Regions - IMPLEMENTED (gated, PR pending)

| Task | Status |
|------|--------|
| Native `src/compiler/arena_plan.kark` region/bulk/invalidation planner | Complete |
| `kcc arena-plan <file>` non-emitting subcommand | Complete |
| C23 bulk reclamation on both engines | PASS (`128/16/0/32/42`) |
| Native target refuses arena by name | PASS (`error[K145]`) |
| Four `kama/tests/arena/` fixtures + `TestKAMASlice7_` gate | PASS 40.053s |
| CI step in both jobs (`Run KAMA Slice 7 arena plan gate`) | Complete |
| Whole-tree KIR re-pin | 24651 (CI run 47646601491, text=verify=24651) |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE7-BASELINE.md`. Planning only — no
native region allocation, reset or free is emitted.

## Slice 8: Adaptive Planner - IMPLEMENTED (gated, PR pending)

| Task | Status |
|------|--------|
| Native `src/compiler/strategy.kark` combining five KAMA ledgers | Complete |
| `kcc strategy <file>` non-emitting subcommand | Complete |
| Exact decisions for stack/arena/rc/region/refusal branches | PASS |
| No C23 semantic drift on both engines | PASS (stated goldens) |
| Native refusals unchanged (K139/K145 by name) | PASS |
| Seven `kama/tests/strategy/` fixtures + `TestKAMASlice8_` gate | PASS 104.539s |
| CI step in both jobs (`Run KAMA Slice 8 strategy planner gate`) | Complete |
| Whole-tree KIR re-pin | 24799 (CI run 47652043913, text=verify=24799) |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE8-BASELINE.md`. Decisions are plans,
not emitted allocations; selecting `arena`/`rc`/`region` does not make those
strategies available natively.

## Slice 9: Native Parity - COMPLETE (gated, PR pending)

| Task | Status |
|------|--------|
| Process-level native independence (empty shim log + positive control) | PASS |
| Oracle validation of the KAMA native image | PASS |
| KAMA builtins remain named native refusals | PASS (K139/K145) |
| Benchmarks measured and recorded (`kama-native-benchmarks.json`) | PASS |
| `TestKAMASlice9_` + CI step in both jobs | PASS 54.092s |
| KIR pin | unchanged (24799) — no `.kark` change |

Evidence: `docs/audit/V1.2.46-KAMA-SLICE9-BASELINE.md`. Verification only — no
new runtime, no emitted allocation, no speed target asserted.

## Slice 10: v1.3.0 GA qualification - COMPLETE (gated, PR pending)

| Task | Status |
|------|--------|
| Final evidence report (`KAMA-FINAL-QUALIFICATION.md`) | Complete |
| `TestKAMASlice10_` mechanical evidence check | PASS 1.889s |
| CI step in both jobs (`Run KAMA Slice 10 final qualification gate`) | Complete |
| KIR pin | unchanged (24799) — no `.kark` change |
| Verdict | KAMA workstream qualified; **v1.3.0 GA not achieved** (owner-only ceremony, checklist conditions unmet) |

## Slice Status Summary

| Slice | Status |
|-------|--------|
| 1. Foundation & Ownership | COMPLETE (gated, PR #129) |
| 2. Borrowing & Lifetime | COMPLETE (gated, PR #130) |
| 3. Escape Analysis | COMPLETE (gated, PR #132) |
| 4. Deterministic Destruction | IMPLEMENTED (gated, PR pending) |
| 5. Native Allocator | IMPLEMENTED (gated, PR pending) |
| 6. Reference Counting | IMPLEMENTED (gated, PR pending) |
| 7. Arenas & Regions | IMPLEMENTED (gated, PR pending) |
| 8. Adaptive Planner | IMPLEMENTED (gated, PR pending) |
| 9. Native Parity | COMPLETE (gated, PR pending) |
| 10. v1.3.0 GA qualification | COMPLETE (gated, PR pending) — workstream qualified; v1.3.0 GA not achieved |

## Evidence Notes

- The positive program prints `1\n7\n7\n` on BOTH engines (the borrow helper
  prints the borrowed value and returns it, so main prints it twice). The gate
  asserts that measured value.
- The negatives are qualifications of checker behavior already
  mutation-verified by the v1.2.44 gates; Slice 1 adds no compiler source, so
  the whole-tree KIR pin is unchanged.
- No tracing GC, no new syntax, no Go/C runtime replaced in this slice.

## Known Issues / Boundaries

- Existing RC/arena `.kark` runtimes still emit C23 text (recorded in the file
  map); native RC/arena/region work is Slices 6-7.
- Escape analysis remains Go-only (Slice 3).
## v1.2.x native memory foundation

The self-hosted driver now emits RC boxes and region arenas through its C-free
native backend from `.kark` policy (`src/compiler/native_value.kark`). Exact
execution evidence is gated by `TestPhaseNativeKAMA_` (direct builtins) and
`TestPhaseKAMARuntime_NativeBoundary` (the `std.kama` wrappers, including
runtime sizes and null handles); C23 remains the reference oracle. The Go
native backend still refuses these builtins by name. No tracing GC, native
cycle collector or OS `free` is claimed.
