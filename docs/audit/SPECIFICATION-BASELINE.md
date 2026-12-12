# Specification Baseline (Phase 0)

**Status:** documentation-only baseline for the specification track. It
authorizes no implementation, opens no version, and does **not** change
`VERSION`. The `v1.2.x` line stays append-only: new work takes the next free
number; nothing is renumbered.

**Owner direction (2026-12-12):** the capacity-bound items `v1.2.53`
(self-bootstrap proof) and `v1.2.54` (full QA battery) are **postponed, not
closed**, until the 12 GB RAM upgrade arrives. They remain **OPEN**. The
specification work proceeds in parallel because it needs no host capacity.

**Slice number:** unassigned. The owner numbers slices; the next free number is
`v1.2.57`. This document does not claim a number.

---

## 1. Purpose

Phase 0 of the specification track answers one question before any normative
text is written:

> What does Karkain's specification actually contain today, which parts are
> authoritative, which contradict the implementation or each other, and what is
> missing entirely?

It does not fix anything. Contradictions are recorded, not silently corrected.

## 2. Corpus and method

| Artifact | Lines / scope | Read | Role |
|---|---|---|---|
| `SPEC.md` | 914 lines, read in full | Yes | Primary target |
| `KARKAIN_LANGUAGE_SPEC_EXTENSION.md` | planning extension, dated 2026-10-29 | Partly | Companion (itself stale - see F-21) |
| `docs/audit/LANGUAGE_SPECIFICATION_AUDIT.md` | historical audit | Yes | Companion (targets SPEC v0.14.0 - see F-21) |
| `docs/source/language/*.rst` | language guides | Selected (`constants.rst`) | Secondary evidence |
| `docs/source/status/feature-matrix.rst` | capability ledger | Excerpts | Secondary evidence |
| `docs/release/v1.3.0-CHECKLIST.md` | release conditions | Yes | Secondary evidence |
| `docs/architecture/V1.3-LANGUAGE-AND-COMPILER-CONTRACT.md` | design contract | Referenced | Secondary evidence |

**Evidence rule.** Every finding cites a location. A finding is:

- **evidence** - two documents, or a document and a measurement, disagree;
- **hypothesis** - plausible but not yet measured, and must be verified before
  it is acted on;
- **non-authorized finding** - a gap that is real but not in the current scope.

**Classification legend for sections:**

- **NORMATIVE** - states requirements a conforming implementation must satisfy.
- **INFORMATIVE** - describes without binding.
- **DRAFT** - explicitly marked planned, partial or unstable.
- **STALE** - contradicted by the current state.
- **CONTRADICTORY** - contradicts another part of the same corpus.
- **MISSING** - a standard-grade specification needs it and it is absent.

---

## 3. Section-by-section classification

| Section | Lines | Class | Evidence |
|---|---|---|---|
| Header + status legend | 1-21 | **STALE** | Spec version `1.1.0`, date 2026-09-23 while `VERSION` is `1.2.0`; badges render as mojibake (F-01, F-02) |
| 0. Conformance & Versioning | 24-46 | **CONTRADICTORY** | Conformance is defined as "accept what the reference compiler accepts"; version history ends at 1.1.0 and has two 1.0.0 rows (F-03, F-18) |
| 1. Lexical Structure | 49-81 | **NORMATIVE-SKETCH** | Token table mixes implemented and declared keywords; no full identifier/whitespace/numeric/escape grammar; block comments "not yet defined" (F-12) |
| 2. Types | 83-136 | **MIXED** | 2.1-2.3 informative-normative with documented parity gaps; 2.4 linear/packed partial; `bigint`/`bigfloat` unverified (F-24, F-25) |
| 3. Grammar | 138-279 | **PARTIALLY NORMATIVE** | 3.4-3.7 are detailed and valuable; 3.1-3.3 are sketches with no expression grammar (F-13, F-23) |
| 4. Expressions | 281-372 | **MIXED** | 4.1 and 4.1.1 are strong; 4.2 is an informative list; 4.3-4.5 are drafts and 4.5 does not match the implemented async lowering (F-14) |
| 5. Memory Model | 374-401 | **CONTRADICTORY** | Marked ✓ and states ownership/move/borrow rules as facts, while §16.9 says they are "Declared only" (F-04) |
| 6. Functions & builtins | 403-472 | **INCOMPLETE / STALE** | Partial builtin list; 6.2b lists five stdlib modules and excludes modules that now exist (F-08) |
| 7. Backends | 476-531 | **MIXED** | 7.1 pipeline omits KIR/native layers; 7.2-7.3 drafts; 7.4 carries stable gated content under a draft badge; 7.5 draft (F-11) |
| 8. Macros & Metaprogramming | 533-549 | **DRAFT / UNVERIFIED** | `comptime`, `reflect`, `derive`, `tag` are listed with no gate or completion record cited (F-15) |
| 9. Generics & Traits | 551-564 | **NORMATIVE-CURRENT** | Matches the 146 records; omits the later `std.generics` collections (minor) |
| 10. Package Manager | 566-601 | **MIXED** | Manifest/semver content is real; `audit`/`verify`/`login`/registry endpoint overclaim (F-10) |
| 11. C Interop | 604-613 | **NORMATIVE / OVERCLAIM** | `import { ... }` syntax disagrees with the implemented `import "C" { ... }`; ✓ despite a recorded invalid-C defect (F-11) |
| 12. Tooling | 616-630 | **STALE** | Omits most current CLI commands; LSP called partial though LSP v2 shipped; targets listed as `native, wasm32-wasi` only (F-09) |
| 16. Memory Safety Model | 633-742 | **DRAFT + CONTRADICTORY** | Says no memory-safety guarantees exist until v1.3.0; `unsafe` blocks described as planned; numbered before §13-15 (F-04, F-05, F-06) |
| 13. Known Gaps | 744-758 | **INFORMATIVE** | Honest but incomplete: no Unicode, integer-width, ARM64, DAP or data-race rows |
| 14. Capability Summary | 761-804 | **STALE** | `const` N, visibility N, closures note outdated, stdlib not represented (F-07) |
| 15. Module System v2 | 807-863 | **NORMATIVE** | Detailed and consistent with Phase 103; one of the strongest sections |
| Appendix A: Keywords | 866-894 | **STALE / INCOMPLETE** | Missing `public`, `async`, `await`, `select`, `co`, `yield`, `gospawn`, `derive`, `tag`; `import` described as C interop only (F-16) |
| Appendix B: Pipeline Validation | 897-914 | **STALE** | `examples/*.kark` flat glob no longer matches the reorganized corpus; test command predates many packages (F-17) |

### Summary

| Class | Sections |
|---|---|
| NORMATIVE (fully usable) | §15 |
| NORMATIVE-CURRENT (minor staleness) | §9 |
| PARTIALLY NORMATIVE | §3, §4 |
| MIXED / INCOMPLETE | §2, §6, §7, §10 |
| STALE | Header, §12, §14, Appendix A, Appendix B |
| CONTRADICTORY | §0, §5, §16 |
| DRAFT / UNVERIFIED | §8, §16 |
| INFORMATIVE | §13 |

---

## 4. Findings

### F-01 - Encoding corruption in SPEC.md (evidence, high)

Status badges and punctuation are mojibake, e.g. line 17 renders as
`Ã¢Å"â€¦` instead of a check mark, and line 11 shows `Ã¢â‚¬â€`. The file is a
double-encoded UTF-8 artifact. A normative document whose status markers are
unreadable cannot be reliably reviewed, and any tool parsing the badges will
fail.

### F-02 - Stale version identity (evidence, medium)

Line 3 says `Version: 1.1.0`, line 5 says `Date: 2026-09-23`, while `VERSION`
is `1.2.0` and the v1.2.x line has continued since. The §0 version history
(line 38-45) ends at 1.1.0.

### F-03 - Conformance defined against the reference compiler (evidence, high)

Lines 7-11: "Where this spec and the reference compiler disagree, the reference
compiler wins". Lines 27-29: a conforming implementation must accept every
program the reference compiler accepts. This makes the implementation, not the
specification, the standard. A standard-grade specification must be
independent of any implementation; the two engines can then be *checked
against* it.

### F-04 - §5 and §16 contradict each other (evidence, high)

- §5 is titled "Memory Model, Ownership & Borrowing ✓" (line 374) and states
  ownership, move semantics and borrow rules as current facts (lines 379-399).
- §16.9 (lines 730-740) marks Ownership model, Borrow checking, Lifetime
  analysis, Initialization safety and Concurrency safety as **"Declared only"**.
- §16's preamble (lines 635-639) says "Until it reaches Implemented & tested,
  no memory safety guarantees are provided by the language" - contradicting the
  shipped bounds checks, checked arithmetic and stack traces that §16.9 itself
  lists as implemented (lines 732-734).

One of these must yield to the other, after measurement.

### F-05 - §16 is numbered out of order (evidence, low)

§16 appears at line 633, between §12 (line 616) and §13 (line 744). A normative
document needs stable, ordered section numbers.

### F-06 - `unsafe` described as planned while no unsafe block exists (evidence, medium)

§16.2 and §16.8 (lines 663-664, 720-726) describe `unsafe { ... }` semantics.
The recorded project state is that no `unsafe` block is authorized or shipped
and the capability model is an undecided feasibility study (v1.2.33 PARTIAL).
The draft must say "proposed, not part of the language" in every place it
mentions it.

### F-07 - Capability Summary contradicts §15 and the shipped state (evidence, high)

In the same file:

- line 801: `const` declarations **N** - but `const` exists since Phase 112 and
  integer const folding since v1.2.43 (`docs/source/language/constants.rst`).
- line 803: Visibility rules **N** - but §15.1 (line 815) documents `public`,
  and Phase 103 shipped it.
- line 800: closures note ends "first-class fn values / higher-order calls
  documented post-130" - but Phase 133 shipped them.

### F-08 - Standard library surface in §6.2b is stale (evidence, high)

Lines 428-447 list five modules (`std.string`, `std.collections`, `std.io`,
`std.encoding`, `std.crypto`) and state `stdlib/{core,math,system,gpu,async}`
remain outside the importable surface. The current stdlib has roughly 25
modules, and the verdict ledger records `std.core`, `std.math` and `std.system`
as VERIFIED with executing gates.

### F-09 - Tooling table in §12 is stale (evidence, medium-high)

Lines 618-630 omit `fmt`, `lint`, `explain`, `bench`, `prof`, `coverage`,
`dap`, `sbom`, `pkg`, `registry`, `workspace`, `kir` and the native link
commands. Line 625 calls the LSP partial, but LSP v2 (semantic tokens,
definition, hover, completion) shipped in Phase 136. Line 629 lists targets as
`native, wasm32-wasi`, but three native OS containers are kcc-owned.

### F-10 - Package Manager section overclaims (evidence, medium)

Lines 570-573 list `audit`, `verify`, `login`, `logout`, `whoami`, and line 600
names `https://registry.karkain.dev`. Measured state: `pkg audit` and
`verify --signatures` were corrected to report "not implemented"; the local
registry is the proven one and no remote registry service is operated (a
remote registry *client* is a separate gated feature). The spec must state the
same distinction the CLI does.

### F-11 - C interop syntax and status (evidence, medium)

Line 607 documents `import { <raw C code> }`, while the implemented form is
`import "C" { ... }`. The section is marked ✓, but a typed `import "C"` call
was measured to generate invalid C (recorded in the control documents), so
static C FFI is not proven to link. Dynamic FFI is decided as unsupported on
every target.

### F-12 - Lexical section is incomplete (evidence, medium)

No identifier start/continuation rule beyond "ASCII letters, digits,
underscore", no whitespace definition, no numeric-literal grammar (hex,
underscores, suffixes), no string escape table, no block comment definition
(lines 67-68 say block comments are not defined). The token table (line 60)
mixes implemented keywords with declared-only ones (`bigint`, `bigfloat`,
`qreg`, `gate`, `measure`, `macro`, `comptime`, `packed`, `linear`, ...) without
per-token status.

### F-13 - Grammar is a sketch, not a grammar (evidence, high)

§3.1 (lines 142-149) lists statement alternatives, but there is no expression
grammar, no type grammar, no module/import grammar, and no integration with the
precedence table in §4.1. A conformance suite cannot be derived from it.

### F-14 - Precedence table is incomplete and ambiguous (evidence, medium)

Line 287 puts `=` at precedence 0 and line 288 also puts `||` at 0. Postfix
`.`, call and index are absent. Unary operators are listed with no level. The
bitwise/shift rows are correct and well explained (lines 299-330), which makes
the missing rows more conspicuous.

### F-15 - Macro surface is unverified (hypothesis, medium)

§8 (lines 535-544) lists hygienic macros, quote/unquote, `comptime`, `reflect`,
`derive` and `tag`. No gate or completion record for `comptime`, `reflect`,
`derive` or `tag` is cited in this baseline's corpus. This is a hypothesis: it
must be checked against the parser and tests before the section is trusted or
cut.

### F-16 - Keyword appendix is incomplete (evidence, low-medium)

Missing from Appendix A: `public`, `async`, `await`, `select`, `co`, `yield`,
`gospawn`, `derive`, `tag`, `simd`. Line 878 describes `import` as C interop
only, though `import math` is the module form.

### F-17 - Pipeline-validation appendix is stale (evidence, low)

Line 908 runs `examples/*.kark`, but the examples were reorganized into
dash-named category directories (Phase 116), so the glob no longer matches the
corpus. Line 902 lists four packages; the test surface is much larger now.

### F-18 - Duplicate version-history rows (evidence, low)

Lines 41 and 44 both record `1.0.0` with different notes.

### F-19 - Missing normative content (evidence, high)

A standard-grade specification needs, and this one lacks:

- an abstract machine (values, store, evaluation order);
- an undefined/unspecified/implementation-defined behavior policy;
- a concurrency memory model (data-race definition, atomic ordering);
- value layout and ABI (struct layout, calling convention, FFI contract);
- an integer-width and overflow policy (there is one `int`, 64-bit);
- a Unicode policy beyond ASCII identifiers (normalization, graphemes);
- a string escape and numeric literal grammar;
- package/version semantics beyond §15;
- a conformance test suite runnable outside this repository's Go tests.

### F-20 - Status badges are emoji and inconsistent (evidence, medium)

The legend (lines 13-20) uses emoji that are corrupted (F-01), and the badges
are applied inconsistently: §7.4 carries a draft badge over a stable gated
contract, while §5 carries ✓ over content §16 calls declared-only. Emoji are
not machine-checkable; a textual status keyword would be.

### F-21 - Companion specification documents are stale (evidence, medium)

- `KARKAIN_LANGUAGE_SPEC_EXTENSION.md` (v1.1.0, 2026-10-29) says KIR is "not
  yet consumed by backend" (line 108) though it is now the production input
  (v1.2.40); says TLS is "not implemented" (line 77) though v1.2.17 shipped it;
  says there is no public registry (line 22) though the remote registry client
  shipped in v1.2.29; describes the native backend as Go (line 116) though kcc
  owns all three targets.
- `docs/audit/LANGUAGE_SPECIFICATION_AUDIT.md` targets SPEC v0.14.0 and pre-1.0
  defects (BUG-2/4/5, "generics not parsed"), so it is a historical record, not
  a current audit.

Three documents that each claim specification authority, two of them stale,
is itself a finding.

### F-22 - Struct syntax inconsistency (evidence, low-medium)

§2.2 (line 103) writes `struct Name { f: T }`, while §14 (line 782), §15 (line
821) and the examples use `type T struct { ... }`.

### F-23 - Match pattern rules may be inconsistent (hypothesis, medium)

§3.5 (line 204) lists `Some(binding)`, `Ok(binding)`, `Err(binding)` as
patterns, while lines 207-210 say payload variants are matched tag-only with no
binding. Either Option/Result bindings are a deliberate special case that the
text must state, or the two statements disagree. Verify against both parsers.

### F-24 - `bigint` / `bigfloat` status unverified (hypothesis, medium)

§1.4 and §2.1 present them as real primitive types. The Phase 101 and 109
records describe GMP as an intentional isolated boundary. Verify whether they
are implemented, partial or declared-only before the spec marks them ✓.

### F-25 - A parity gap is written as accepted semantics (evidence, medium)

§2.3 (lines 121-127) states that kcc does not perform the exhaustive-match
check and that an unmatched match evaluates to the matched value. That may be
the current behavior, but the spec should label it a **known deviation**, not
define it as the language's semantics, otherwise a bug becomes the standard.

---

## 5. What is already usable as a normative core

These passages are detailed, current and evidence-backed enough to promote
into a normative specification early:

| Passage | Why |
|---|---|
| §3.4 loop-scope statement (lines 188-192) | Precise, engine-specific diagnostics, measured on both engines |
| §3.5 enum-pattern validation | States which engine checks what |
| §3.6 `?` desugaring and once-evaluation | Normative shape with a parity note |
| §3.7 closures and first-class fn values | The most complete section: semantics plus named boundaries |
| §4.1.1 bitwise/shift edge semantics | Every edge has a defined answer |
| §5.1-5.3 ownership/borrow rules | Real content, pending the F-04 reconciliation |
| §7.4 task control | Matches the gated P0.2 contract |
| §9 generics v1 | Matches the 146 records |
| §15 module system v2 | Consistent with Phase 103 |
| §16.4 bounds safety | Matches the runtime error model, aside from numbering |

---

## 6. Recommended next slices

Ordered so that cheap truth-up work comes before structural work. Numbers are
proposals only; the owner assigns them, starting at the next free number.

| Slice | Deliverable | Gate |
|---|---|---|
| **Spec-1 (truth-up)** | Fix F-01 (encoding), F-02 (version/date), F-05 (section order), F-18 (duplicate rows), and the stale rows F-07/F-08/F-09, with every correction citing current evidence | Sphinx `-W`; a diff in which every changed row cites a gate or record |
| **Spec-2 (model decision)** | Owner decision record: specification model, normative keywords, UB policy, spec versioning, errata/RFC process | Owner sign-off; no code |
| **Spec-3 (structure)** | Split `SPEC.md` into `docs/spec/` with stable clause IDs, an abstract machine, terminology and a conformance section | Every clause has an ID; a JSON clause index parses; `SPEC.md` remains an entry point |
| **Spec-4 (grammar)** | Machine-readable grammar derived from the parser | Grammar corpus: every accepted corpus program parses; every rejected fixture fails with its documented diagnostic |
| **Spec-5 (semantics)** | Normative chapters for the stable core (§5, §9, §15, §3.4-3.7, §4.1.1) | Every normative clause cites at least one test, and every test cites a clause |
| **Spec-6 (KCATS)** | External conformance suite with a manifest and both-engine runner | Manifest schema check; suite runs on Go and kcc; coverage report per clause |

Spec-1 is the only one that can start immediately and is purely corrective.
Spec-3 onward should not be attempted until the F-04 memory-model
reconciliation is measured, because a clause written for behavior that changes
becomes an obstacle.

---

## 7. Explicit non-changes

- `VERSION` is untouched (`1.2.0`).
- No `v1.3.0`, `v1.4.0` or `v1.5.0` increment is created or authorized.
- No existing `v1.2.N` number is renumbered or reused.
- `v1.2.53` and `v1.2.54` remain **OPEN**, postponed by owner decision, not closed.
- No compiler, runtime, stdlib or gate is changed by this document.
- No tag or release is made.

---

## 8. Verification limits

- No tests were run for this baseline; it is a reading of the corpus plus
  existing records.
- Findings marked **hypothesis** (F-15, F-23, F-24) require a parser/test check
  before they are acted on.
- Not every `docs/source/language/*.rst` page was read; only `constants.rst` was
  used as secondary evidence.
- Where this baseline and a later measured record disagree, the measured
  record wins and this document must be corrected rather than cited.

---

## 9. Correction (Phase 0b, 2026-12-12): the specification corpus is larger than SPEC.md

**Trigger:** owner review noted that the specification is already established
in the repository. Re-checked against `docs/source/reference/*.rst`,
`docs/source/language/memory-model.rst`,
`docs/architecture/V1.3-LANGUAGE-AND-COMPILER-CONTRACT.md` and the existing
`LANGUAGE_SPECIFICATION_AUDIT.md`.

**Correction:** sections 3 and F-19 were scoped to `SPEC.md` and therefore said
"missing" for content that **is established elsewhere**. The accurate statement
is:

| Item | Established where | Status |
|---|---|---|
| Identifier grammar | `syntax.rst`: `[a-zA-Z_][a-zA-Z0-9_]*` | established |
| Literal forms (incl. hex) | `syntax.rst` | established |
| Block comments | `syntax.rst` (`/* */`, nested only on Go) | established, with an engine divergence `SPEC.md` §1.3 does not record |
| Value representation | `language/memory-model.rst` | established |
| Ownership / no-GC statement | `language/memory-model.rst` | established |
| Concurrency primitives | `language/memory-model.rst` | established |
| Native calling convention / frame | V1.3 contract §5.1 | established (the contract is *Proposed*, not signed off) |
| No data-race detection | V1.3 contract §3.4 | stated |
| Keyword inventory | `keywords.rst` (claims lexer authority) | established |

**Still genuinely missing after widening the corpus:**

- an abstract machine and evaluation order;
- an undefined/unspecified/implementation-defined behavior policy;
- a concurrency memory model (a statement that no race detector exists is not
  a model that defines a race);
- integer widths and an overflow policy (one `int`, 64-bit; overflow unstated);
- a Unicode policy;
- **one** normative source, with a version and clause IDs;
- an external conformance suite.

### F-26 - The RST reference corpus is a second specification, partly more current than SPEC.md (evidence, high)

- `syntax.rst` documents identifiers, hex literals and block comments;
  `SPEC.md` §1.3 says block comments are "not yet defined".
- `operators.rst` says "there are no bitwise operators" and its precedence table
  omits them; `SPEC.md` §4.1.1 documents bitwise/shift as implemented (151P0).
- `operators.rst` ranks relational above equality; `SPEC.md` §4.1 gives all six
  comparisons one level.
- `operators.rst` states `&&`/`||` do **not** short-circuit; `SPEC.md` never says.
- `types.rst` documents string-keyed maps, map-based struct storage and a
  `float()` conversion; `SPEC.md` §14 marks the `float64()/bool()/string()`
  casts unsupported (different spelling) and gives no map-key rule.
- `keywords.rst` includes `const` and `public`; `SPEC.md` Appendix A omits both.

### F-27 - Authority is claimed in several places (evidence, high)

`keywords.rst` says it is "authoritative against the lexers"; `SPEC.md` calls
itself the "single source of truth"; the extension says `SPEC.md` wins; the V1.3
contract calls itself "the single reference that every backend, every runtime,
and every tool must agree on". Four documents claim authority over the same
facts.

### F-28 - `compatibility.rst` is stale (evidence, medium)

Rows that no longer match the records: closures listed with "no first-class
values" (Phase 133 shipped them), concurrency `kcc` "Partial" (Phase 137),
cross-compilation "No" on kcc (kcc now owns native targets), WASM "No" on kcc.
A compatibility matrix that is wrong is worse than none: it is the page a user
trusts.

### F-29 - `diagnostics.rst` is incomplete (evidence, medium)

The error-code table lists only K004 and a subset of K101-K113 (K113 described
as const reassignment), while `explain` documents K001-K116+. The exit-code
table lists only 0-3, while the CLI contract also uses 4-7.

### F-30 - The V1.3 contract is Proposed and carries stale rows (evidence, medium)

It is marked "Proposed - awaiting owner sign-off" and states "Result/Option Not
supported", "no ownership or borrow checking" and "KIR does not feed the native
backend", while other records say Option/Result are documented, the v1.2.x
memory model has borrow/linear gates, and KIR is the production native input
(v1.2.40). Either the contract or those records must be reconciled.

### F-31 - The earlier spec audit already made this recommendation and it was never executed (evidence, medium)

`LANGUAGE_SPECIFICATION_AUDIT.md` recommended a conformance matrix linking each
SPEC section to tests. It remains unimplemented - the strongest argument for
Spec-3/5/6.

**Revised conclusion.** The task is not "write a specification". It is
"consolidate several overlapping specifications into one normative source and
remove the contradictions". Spec-1 (truth-up) is therefore larger, and Spec-2
(the authority/model decision) is the gate before any structural work.
