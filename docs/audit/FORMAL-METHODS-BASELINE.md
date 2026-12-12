# Formal Methods Baseline and the Extended Pre-GA Queue

**Status:** planning record, documentation only. It authorizes no
implementation, opens no version and does **not** change `VERSION` (`1.2.0`).
The `v1.2.x` line stays append-only: `x` keeps incrementing; no existing number
is renumbered, reused or reset.

**Owner direction (2026-12-12):** the specification and formal-methods work is
to be scheduled as `v1.2.x` increments **before** v1.3.0 GA. The next free
number is `v1.2.57`, because `v1.2.47`-`v1.2.56` are already assigned.

**Capacity note:** `v1.2.53` (self-bootstrap proof) and `v1.2.54` (full QA
battery) remain **OPEN, postponed** until the 12 GB RAM upgrade. Nothing in
this document closes them.

**Companion records:** `SPECIFICATION-BASELINE.md` (Phase 0 audit),
`SPECIFICATION-GAP-REPORT.md` (gap register), `v1.3.0-CHECKLIST.md` (release
conditions).

---

## 1. What this document does and does not do

It does:

- append twelve proposed slices (`v1.2.57`-`v1.2.68`) to the pre-GA queue;
- record the formal-methods register (`FM-*`) and map it to those slices;
- state dependencies and the execution order.

It does not:

- renumber `v1.2.47`-`v1.2.56` or change their definitions;
- move `VERSION`, open v1.3.0, or create a v1.4/v1.5 line;
- authorize any slice: each still needs its own baseline, gate, PR and review;
- close the two capacity-bound items.

**Execution order is dependency-ordered, not numeric.** `v1.2.55` (release prep)
and `v1.2.56` (GA closeout) keep their numbers but execute **last**, after the
appended slices. Numbers are immutable; order is not.

---

## 2. The pre-GA queue as adjusted

| # | Slice | Track | Before GA? | Depends on | State |
|---|---|---|---|---|---|
| v1.2.47 | Status reconciliation | GA | - | - | merged |
| v1.2.48 | Native `str_split` + full no-C `stdlib_v2` | GA cond 2 | - | - | merged |
| v1.2.49 | Both-engine OS stdlib gates | GA cond 1 | - | - | merged |
| v1.2.50 | Executable atomic litmus | GA cond 7 | - | - | merged |
| v1.2.51 | PM ownership (`deps`, `list`, `tree`) | GA cond 4 | - | - | merged |
| v1.2.52 | Native sockets POSIX (+ 52c-52g) | GA cond 3 | - | - | merged |
| **v1.2.52b** | Windows `ws2_32` native sockets | GA cond 3 | **Yes** | - | **open, implementable now** |
| **v1.2.53** | Self-bootstrap proof (`stage2 == stage3`) | GA cond 9 | Yes | RAM | **postponed (12 GB)** |
| **v1.2.54** | Full QA battery, one green run | GA cond 10 | Yes | 47-52, 57-68 | **postponed (12 GB)** |
| **v1.2.55** | Release prep (version + docs flip) | Ceremony | Yes, last | all above | not started |
| **v1.2.56** | GA closeout (tag/release/Pages) | Ceremony | Yes, last | v1.2.55 | owner-only |
| **v1.2.57** | Spec-1a truth-up of stale pages | Spec | Yes | - | proposed |
| **v1.2.58** | Spec-1b contradiction register resolution | Spec | Yes | v1.2.57 | proposed |
| **v1.2.59** | Spec-2 authority/model decision | Spec | Yes | v1.2.58 | proposed (owner) |
| **v1.2.60** | FM-1 machine-readable grammar + differential | Formal | Yes | v1.2.59 | proposed |
| **v1.2.61** | Spec-3 structure, clause IDs, abstract-machine skeleton | Spec | Yes | v1.2.60 | proposed |
| **v1.2.62** | FM-2 core abstract machine and small-step semantics | Formal | Yes | v1.2.61 | proposed |
| **v1.2.63** | FM-3 typing rules and soundness statement | Formal | Yes | v1.2.58, v1.2.62 | proposed |
| **v1.2.64** | FM-6 KCATS manifest and both-engine runner | Formal | Yes | v1.2.61 | proposed |
| **v1.2.65** | FM-4 memory-discipline model | Formal | Recommended | v1.2.62, v1.2.58 | proposed |
| **v1.2.66** | FM-5 concurrency memory model + litmus | Formal | Recommended | v1.2.65 | proposed |
| **v1.2.67** | Spec-7 interoperability conformance statement | Spec | Yes | v1.2.59 | proposed |
| **v1.2.68** | Spec-8 errata/RFC process and spec versioning | Spec | Yes | v1.2.59 | proposed |

Relative sizes: S (one or two sessions), M (several), L (multi-week). They are
estimates, not commitments.

| Slice | Size |
|---|---|
| v1.2.57, v1.2.59, v1.2.67, v1.2.68 | S |
| v1.2.58, v1.2.60, v1.2.61, v1.2.62, v1.2.63, v1.2.64 | M |
| v1.2.65, v1.2.66 | L |

---

## 3. Dependency order

```text
v1.2.52b ──────────────────────────────┐ (code, independent)
v1.2.57 → v1.2.58 → v1.2.59 → v1.2.60 → v1.2.61 ─┬─→ v1.2.62 → v1.2.63
                                               ├─→ v1.2.64
                                               └─→ v1.2.67, v1.2.68
                             v1.2.62 + v1.2.58 → v1.2.65 → v1.2.66
v1.2.53, v1.2.54 (waiting on RAM) ─────┘
v1.2.55 → v1.2.56  (last)
```

Recommended working order until the RAM arrives:
`v1.2.52b` first (it closes a real GA condition and needs no RAM), then
`v1.2.57`-`v1.2.64` as docs-only slices, then `v1.2.65`-`v1.2.68`, then
`v1.2.53`/`v1.2.54` when the machine is upgraded, then `v1.2.55`/`v1.2.56`.

---

## 4. The formal-methods register

| ID | Gap | Closed by |
|---|---|---|
| FM-SYN-01 | No formal lexical grammar | v1.2.60 |
| FM-SYN-02 | No formal syntactic grammar | v1.2.60 |
| FM-STA-01 | No typing rules | v1.2.63 |
| FM-STA-02 | No scoping/name-resolution rule | v1.2.58, v1.2.63 |
| FM-STA-03 | No generics/traits rules | v1.2.63 |
| FM-DYN-01 | No abstract machine | v1.2.62 |
| FM-DYN-02 | No small-step semantics | v1.2.62 |
| FM-DYN-03 | No UB/unspecified policy | v1.2.61 |
| FM-MEM-01 | No ownership/borrow/linear/arena model | v1.2.65 |
| FM-MEM-02 | No concurrency model (happens-before, data race) | v1.2.66 |
| FM-FFI-01 | No ABI/layout contract | v1.2.67 (declare) + a later ABI slice |
| FM-CMP-01 | No compiler-correctness statement | post-GA |
| FM-EQV-01 | No Go↔kcc equivalence model | post-GA (empirical gates remain) |
| FM-CON-01 | No mechanized semantics | post-GA research |

**FM-CON-01 (mechanization in Lean 4 or Redex) is deliberately NOT scheduled
in v1.2.x.** A proof of the wrong rules is worse than no proof, and the rules
do not exist yet. It belongs to a future research track after v1.3.0.

---

## 5. Mapping to the ten GA conditions

These slices **do not replace** conditions 1-10; they strengthen conditions 8
and 10 and the "qualified" meaning of the release.

| Condition | Affected by the appended slices |
|---|---|
| 3 - native networking | `v1.2.52b` |
| 8 - zero Go-engine-only rows | `v1.2.48`-`v1.2.52`, `v1.2.52b` |
| 9 - self-bootstrap | `v1.2.53` (RAM) |
| 10 - full QA battery | `v1.2.54`, which must now run **after** the appended slices |
| "qualified spec" (not a numbered condition) | `v1.2.57`-`v1.2.68` |

**Owner note:** condition 10 is a full-battery run of the repository as it stands.
If `v1.2.57`-`v1.2.68` change the tree, the battery must run after them, which is
why `v1.2.54` executes late despite its lower number.

---

## 6. What I recommend keeping OUT of the pre-GA queue

- **FM-CON-01 mechanization** - research, not a release gate.
- **A full compiler-correctness proof** - the honest statement is a verified
  core plus differential testing, not CompCert-scale proofs of the C and native
  backends.
- **Formalizing the whole language at once** - only a core calculus is
  formalized; surface constructs are elaborations with clauses and tests.
- **Any new memory model** - FM-4/FM-5 *describe* the existing model; they do
  not invent a GC, exceptions or a new ownership scheme.

---

## 7. Risks

| Risk | Mitigation |
|---|---|
| The formal core diverges from the real compiler | Every rule cites a both-engine test, and KCATS runs on both engines |
| GA slips indefinitely by adding slices | The owner can declare any slice post-GA; the "Before GA?" column marks the recommended split |
| A contradiction is resolved in the wrong direction | v1.2.58 resolves only what measurement settles; the rest escalates to the owner |
| The memory model work expands without bound | v1.2.65/66 are scoped to the existing model, with an explicit "not specified" list for anything else |

---

## 8. Verification limits

- No tests were run for this document; it records a plan against existing records.
- The numbering is the mechanical continuation of the append-only rule; it takes
  effect only when the owner records it in the authoritative queue.
- If this document and `KARKAIN-IMPLEMENTATION-CONTROL.md` disagree, the control
  document governs and this one must be corrected, not cited.
- Nothing here changed `VERSION`, opened v1.3.0, authorized a slice, or closed
  `v1.2.53`/`v1.2.54`.
