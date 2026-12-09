# KAMA specification

## Purpose

KAMA defines the memory-safety and allocation guarantees Karkain enforces at
compile time and, where the native backend owns the behavior, at runtime.
This specification records **existing verified behavior plus the bounded
target**; it does not invent syntax.

## Language-level contract (already shipped)

| Guarantee | Owner | Evidence |
|---|---|---|
| `move(x)` is a compile-time ownership fact | `src/compiler/checker.kark` (Go reference: `pkg/sema/borrow_checker.go`) | `TestPhaseV1244_`, `TestPhaseV1244B_` |
| use-after-move and double-move are rejected | both checkers | `TestPhaseV1244B_` |
| linear types are consumed exactly once (`error[K160]`) | both checkers | `TestPhaseV1244C_` |
| shared `&T` / exclusive `&mut T` rules | both checkers | `TestPhaseV1244D_` |
| exhaustive `match` on `Option`/`Result` | both checkers | `TestPhaseV1244F_` |
| source-located runtime errors | Go C23 runtime and native reporter | `TestPhase100_*` |
| escape eligibility ledger (`stack` / `escaping` per `var`) | `src/compiler/escape.kark`, `kcc escape` (non-emitting) | `TestKAMASlice3_` (differential vs `parser.MarkVarEscaping`) |
| exactly-once destruction plan (scope exit / return / `?` / nested) | `src/compiler/destroy.kark`, `kcc destroy` (non-emitting) | `TestKAMASlice4_` (stated plans + exactly-once property) |
| allocator metadata/failure plan (non-emitting); real grammar `alloc(int, n)` pinned by a 42 golden | `src/compiler/allocator.kark`, `kcc alloc-plan` (non-emitting) | `TestKAMASlice5_` (defect + free-contract differential + stated plans) |
| retain/release/upgrade/invalidation plan; cycle limits | `src/compiler/rc_plan.kark`, `kcc rc-plan` (non-emitting) | `TestKAMASlice6_` (C23 parity + native refusal + stated plans) |
| region nesting, bulk reclamation, invalid-escape plan | `src/compiler/arena_plan.kark`, `kcc arena-plan` (non-emitting) | `TestKAMASlice7_` (C23 parity + native refusal + stated plans) |
| adaptive strategy selection with reasons | `src/compiler/strategy.kark`, `kcc strategy` (non-emitting) | `TestKAMASlice8_` (stated decisions + no-semantic-drift goldens) |

No `unsafe {}` capability, tracing GC, inline asm or new ownership syntax is
part of this contract.

## Runtime contract (current decision)

- C23 path: tagged `Value`, heap-managed containers, arena helpers; `free(p)`
  is a deliberate no-op cast (Phase 121 decision, gated by `TestPhaseV1244E_`).
- Native path: unboxed 8-byte units, frame slots, compile-time-bounded bump
  arena, checked indexing, named refusals for unsupported constructs.
- `std.rc` and `std.arena` builtins currently emit C23 runtime from generated
  strings in `src/compiler/{rc,arena}_runtime.kark`; that is compiler-generated
  C23, **not** a native `.kark` implementation.

## KAMA target (slices 2–9)

1. complete borrowing and lifetime validation on both engines;
2. escape analysis integrated with allocation eligibility — Slice 3 delivers
   the non-emitting eligibility ledger; using it to choose an allocation
   strategy remains a later slice;
3. compiler-generated deterministic destruction through verified compiler
   capabilities only — Slice 4 delivers the exactly-once cleanup PLAN; emitting
   and executing it is a later slice;
4. native allocator metadata and failure behavior — Slice 5 delivers the plan
   and pins the real `alloc(int, n)` grammar with a 42 golden; emitting/executing a native
   allocator remains a later slice;
5. native reference counting and weak references — Slice 6 delivers the plan
   and records cycle limits; a native RC runtime and a cycle collector remain
   later work;
6. native arenas and regions with safe bulk invalidation — Slice 7 delivers
   the nesting/reclamation/invalid-escape plan; a native region runtime is
   later work;
7. an adaptive allocation planner — Slice 8 delivers deterministic strategy
   selection with reasons over the five analyses; emitting a selected strategy
   is later work;
8. native parity and safety qualification — Slice 9 verifies the unchanged
   native path, named refusals and measured benchmarks; Go/C remain reference
   implementations where retained.

Tracing GC is outside this plan unless separately approved.
