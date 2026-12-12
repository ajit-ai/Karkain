# Karkain Specification Gap Report

**Status:** documentation-only audit. It authorizes no implementation, opens no
version and does **not** change `VERSION` (`1.2.0`). The `v1.2.x` line stays
append-only. `v1.2.53` (self-bootstrap proof) and `v1.2.54` (full QA battery)
remain **OPEN, postponed** until the 12 GB RAM upgrade.

**Baseline:** the main checkout at `develop` `73e88bb`, `VERSION` `1.2.0`.
Where a document was read from an active worktree this is stated in the text.

**Method:** every specification-bearing document was read, then statements were
cross-checked against each other and against recorded gates/PRs. No tests were
run. A gap is only called *stale* when a recorded measurement contradicts it;
when two documents simply disagree and no measurement settles it, the gap is
marked **B (contradictory - resolution required)** rather than guessing.

---

## 1. Executive summary

Karkain does **not** lack a specification. It has **six**, written at different
times, each claiming authority, and they disagree about the language.

| Measure | Result |
|---|---|
| Documents claiming to specify Karkain | **6** (`SPEC.md`, the RST reference, the extension, the V1.3 contract, KAMA, the completeness model) |
| Documents that are current enough to be normative | **1** (`docs/source/reference/stable-api.rst`, the 1.2.0 snapshot) - and even it has one stale row |
| Cross-document contradictions found | **31 distinct topics** |
| Areas specified nowhere | **7** (abstract machine, UB policy, concurrency memory model, integer widths/overflow, Unicode policy, external conformance suite, errata process) |
| Areas specified but with no conformance test | **9** |

**The ten most serious gaps:**

1. **Ownership/borrowing is described as four different things** - ✓ and current
   (`SPEC.md` §5), "Declared only" (`SPEC.md` §16.9), "no ownership or borrow
   model" (V1.3 contract §3.1), and a complete architecture with lifetimes,
   `Rc`/`Arc`, drop and regions (`kama/KAMA_SPEC.md`).
2. **Integer model contradicts itself** - `int` is 32-bit with `long`/`short`/
   `byte`/`char` in `language/variables.rst`, but 64-bit with only `int` in
   `language/types.rst` and `SPEC.md` §2.1.
3. **Enum payloads** - `language/enums.rst` documents payload variants and
   `Shape.Circle(r)` destructuring; `SPEC.md` §3.5 and `control-flow.rst` say
   destructuring is rejected by both parsers and payloads are dropped.
4. **Closures** - `language/functions.rst` says they are not lowered;
   `compatibility.rst` says no first-class values; `SPEC.md` §3.7 says they work
   fully with first-class values (Phase 133).
5. **`while` condition** - `control-flow.rst` says parentheses are required;
   `syntax.rst` and Phase 117 say a bare condition is accepted by both engines.
6. **Bitwise operators** - `operators.rst` says none exist; `SPEC.md` §4.1.1
   documents them as implemented in 151P0 (and they were once silently wrong).
7. **No abstract machine or evaluation order** - `SPEC.md` never defines how a
   value is stored, when operands are evaluated, or what a program's observable
   order is. The extension gives left-to-right as prose; nothing gates it.
8. **No concurrency memory model** - no data-race definition, no ordering
   guarantees. The contract says only "no data-race detection".
9. **Authority is undefined** - `SPEC.md`, `keywords.rst`, the V1.3 contract and
   the extension each claim to be the single source of truth.
10. **Conformance is defined as "whatever the reference compiler does"**
    (`SPEC.md` lines 7-11, 27-29), which makes the implementation the standard.

The rest of this report is the register.

---

## 2. Corpus inventory

| Document | Version / date | Authority it claims | Verdict |
|---|---|---|---|
| `SPEC.md` (root) | 1.1.0 / 2026-09-23 | "single source of truth" | **STALE + CONTRADICTORY**: version behind, §14 contradicts §15, §5 contradicts §16, mojibake encoding |
| `docs/source/reference/*.rst` | unversioned | "authoritative answers" (`index.rst`); `keywords.rst` claims lexer authority | **PARTLY CURRENT + CONTRADICTORY**: some pages newer than SPEC, others stale |
| `docs/source/reference/stable-api.rst` | 1.2.0 | "authoritative 1.2.0 API snapshot" | **MOST CURRENT**, but one stale native-ownership row |
| `KARKAIN_LANGUAGE_SPEC_EXTENSION.md` | 1.1.0 / 2026-10-29 | extends SPEC; "SPEC wins until corrected" | **STALE**: KIR, TLS, registry natively all outdated |
| `docs/architecture/V1.3-LANGUAGE-AND-COMPILER-CONTRACT.md` | 1.3.0 draft / 2026-11-20 | "single reference every backend must agree on" | **PROPOSED (unsigned) + STALE ROWS**: says no Result/Option, no borrow model, no SBOM |
| `kama/KAMA_SPEC.md` | unversioned | memory architecture for Karkain | **DESIGN TARGET, NOT CURRENT LANGUAGE**: describes lifetimes, RAII, `Rc`/`Arc`, regions that do not exist |
| `docs/architecture/KARKAIN-LANGUAGE-COMPLETENESS.md` | target | "architecture target, not roadmap" | **TARGET MODEL**, correctly labelled |
| `docs/source/language/*.rst` | unversioned | teaching guide | **STALE in 6 of 14 pages** (variables, functions, control-flow, enums, strings, collections) |
| `docs/source/reference/compatibility.rst` | unversioned | engine parity matrix | **STALE** (closures, concurrency, cross-compilation, WASM) |
| `docs/source/reference/diagnostics.rst` | unversioned | diagnostic contract | **INCOMPLETE** (error codes, exit codes) |
| `docs/source/reference/operators.rst` | unversioned | operator semantics | **STALE** (bitwise) + precedence differs from SPEC |
| `docs/source/reference/syntax.rst` | unversioned | lexical/statement reference | **PARTLY CURRENT** (block comments) |

---

## 3. Gap classes

| Class | Meaning |
|---|---|
| **A** | Unspecified anywhere |
| **B** | Contradictory - two documents state different rules; resolution required |
| **C** | Stale - the implementation or a measured record has moved past the document |
| **D** | Spec ahead of implementation - describes what does not exist, without a draft label |
| **E** | Unverified - specified but no gate proves it |
| **F** | Process gap - no conformance suite, clause IDs, errata, or single authority |
| **G** | Interoperability standard not declared |

---

## 4. Gap register

### 4.1 Lexical

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-LX-01 | No Unicode identifier policy; ASCII is the de facto rule | A/G | `SPEC.md` 1.1; `syntax.rst` identifier regex | Declare Unicode version and UAX #31 policy or state ASCII-only normatively |
| G-LX-02 | Block comments: "not defined" vs defined; nesting Go-only | B/C | `SPEC.md` 1.3 says not defined; `syntax.rst` 53-62 and `fundamentals.rst` 29-37 define them | One normative rule, including the engine divergence |
| G-LX-03 | Literal grammar incomplete and inconsistent: hex ints in `syntax.rst` but not SPEC; no escape table; `bigint`/`bigfloat` status unverified | A/B/E | `syntax.rst` 31-42; `SPEC.md` 1.4; `types.rst` 50-52 | Write the full lexical grammar; verify bigint/bigfloat |
| G-LX-04 | Three keyword lists disagree: `nil`, `const`, `public`, `assert`, `actorSend` | B | `SPEC.md` App. A; `fundamentals.rst` 42-49; `keywords.rst` 13-103 | One authoritative list (the lexer's) |

### 4.2 Types

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-TY-01 | Integer model: `int` 32-bit + `long`/`short`/`byte`/`char` vs `int` 64-bit only | B | `language/variables.rst` 23-28 vs `language/types.rst` 13-18 and `SPEC.md` 2.1 | Resolve by measurement (literal width, arithmetic) |
| G-TY-02 | Struct declaration syntax: `struct X` vs `type X struct`; `;` vs `,` field separator | B | `language/structs.rst` 11-22; `SPEC.md` 14 line 782; `types.rst` 35-38 | One grammar |
| TY-03 | Struct representation: map-based (C path) vs fixed field area (native) | B | `language/structs.rst` 56-61; `types.rst` 35-38; contract 2.3 | State per-backend representation explicitly |
| G-TY-04 | Map key domain: string keys vs int keys vs homogeneous | B | `types.rst` 32-34; contract 2.1; `language/types.rst` 31-32 | Normative key rules per backend |
| G-TY-05 | Option/Result: bare type vs `Option<T>`; kcc lacks exhaustiveness; unmatched match yields the scrutinee | B/C | `SPEC.md` 2.3, 121-127; `errors.rst` 80-92 | Either fix kcc or label the behavior a known deviation |
| G-TY-06 | Enum payload semantics: documented destructuring vs rejected | B | `language/enums.rst` 17-24, 41-46 vs `SPEC.md` 3.5 and `control-flow.rst` 74-76 | Decide payload support; align every document |
| G-TY-07 | Conversion surface: `float()` exists vs `float64()`/`bool()`/`string()` not accepted | B | `types.rst` 87-108; `language/types.rst`; `SPEC.md` 14 line 799 | One conversion table with exact names |
| G-TY-08 | Slice status: ✓ in SPEC 2.2 vs "not implemented" in extension | B | `SPEC.md` 2.2; extension C2.3 | Verify per backend and record |
| G-TY-09 | No overflow semantics for `int` | A | No document states wrap/trap/checked | State the rule and gate it |
| G-TY-10 | `bigint`/`bigfloat` marked as primitives but GMP is an isolated boundary | E | `SPEC.md` 2.1; `types.rst` 50-52; Phase 101/109 records | Verify or downgrade the status |

### 4.3 Expressions

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-EX-01 | Two precedence tables disagree (relational vs equality; bitwise absent from one) | B | `SPEC.md` 4.1 vs `operators.rst` 119-146 | One table, generated into both documents |
| G-EX-02 | Bitwise operators: "none" vs implemented | C | `operators.rst` 7-8, 145-146 vs `SPEC.md` 4.1.1 (151P0) | Correct `operators.rst` |
| G-EX-03 | Short-circuit of `&&`/`||`: no short-circuit (operators), "not guaranteed" (extension), silent (SPEC) | B/A | `operators.rst` 76-78; extension C3.1 | Normative rule + gate |
| G-EX-04 | Evaluation order unspecified | A | extension C3.1 prose only; `SPEC.md` only for `?` | Define and gate |
| G-EX-05 | Unary operator set and precedence incomplete | A | `SPEC.md` 4.1 line 297; `syntax.rst` 182-187 lists only `!` | Complete the table |
| G-EX-06 | Match as expression vs statement; payload binding rules differ between `errors.rst` and `control-flow.rst` | B | `control-flow.rst` 78-99; `errors.rst` 45-78 | One rule for Option/Result binding |

### 4.4 Statements and scope

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-ST-01 | `while` parentheses: required vs optional | B/C | `control-flow.rst` 31-32 vs `syntax.rst` 124-131 and Phase 117 | Precise rule + parser tests on both engines |
| G-ST-02 | Scope model: C-style `for` ends a scope, but `if`/`while`/`for-in`/block do not | B | `SPEC.md` 3.4 lines 188-192; `variables.rst` 47-59 says blocks scope | Decide; this is surprising and differs between engines' checkers |
| G-ST-03 | Match exhaustiveness for enums undefined (`enums.rst` allows fallthrough) | A | `language/enums.rst` 51-52 | State the rule |
| G-ST-04 | Non-exhaustive match evaluates to the scrutinee on kcc | B/C | `SPEC.md` 121-127; `errors.rst` 87-92 | Fix or document as deviation |

### 4.5 Functions

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-FN-01 | Closures: "not lowered" vs "no first-class values" vs fully working | C/B | `functions.rst` 63-69; `compatibility.rst` 88-101; `SPEC.md` 3.7 | Correct the stale pages |
| G-FN-02 | Parameter syntax has three forms: `a int`, `a: int`, untyped `a` | B | `functions.rst` 13-30; `SPEC.md` 3.2; `syntax.rst` 89 | One grammar |
| G-FN-03 | Return syntax `-> R` vs `: R` | B | `SPEC.md` 3.2 vs `functions.rst` 13 | One grammar |
| G-FN-04 | `func(T) R` / `fn(T) R` type syntax: "no such syntax" vs "supported (133)" | B | `SPEC.md` 3.7 lines 271-274 vs extension C2.5 | Resolve by measurement |

### 4.6 Modules

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-MD-01 | Import syntax: `import { ... }` vs `import "C" { ... }`; `import` described as C-only in SPEC App. A | B | `SPEC.md` 11 line 607 and 878; extension C1.1 | One normative forms table |
| G-MD-02 | Test driver cross-module resolution: "known limitation" in `modules.rst` vs workspace/test support elsewhere | B/E | `language/modules.rst` 57-61; `stable-api.rst` 100-111 | Verify and record |
| G-MD-03 | Module identity and nesting not defined (flat siblings only) | A | `SPEC.md` 15 | Define for the package system |

### 4.7 Memory and safety

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-MEM-01 | Ownership/borrow status stated four ways | B | `SPEC.md` 374-399 vs 730-740; contract 3.1; `KAMA_SPEC.md` 5-17; `memory-model.rst` 41-52 | One measured status table |
| G-MEM-02 | `unsafe` blocks described as existing/planned while none are implemented and the capability model is undecided | B/D | `SPEC.md` 16.2, 16.8; extension C4.6 "no explicit unsafe keyword/block yet" | State "not part of the language" everywhere until decided |
| G-MEM-03 | Lifetimes: full annotations (KAMA) vs partial (SPEC 16.3) vs none (contract) | B | `KAMA_SPEC.md` 47-52; `SPEC.md` 666-687; contract 2.3 | One honest level |
| G-MEM-04 | RC/`Rc`/`Arc`/drop/regions described as architecture; implementation is phased | D | `KAMA_SPEC.md` 5-17; v1.2.24/25 rows | Label as target, not current |
| G-MEM-05 | No language-level layout/ABI contract; struct representation differs per backend | A | contract 5.1-5.2 | Normative layout rules (or per-backend statement) |
| G-MEM-06 | No concurrency memory model: data-race definition, ordering, happens-before absent | A | extension C4.8, C5.7; contract 3.4 | Write and gate a model |

### 4.8 Concurrency

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-CON-01 | Atomic surface: "std.sync planned" vs shipped `@atomic_*` + litmus gate; native refuses | C | extension C5.4; v1.2.13/50 records | Correct and state per target |
| G-CON-02 | async/await: "keywords exist, no runtime" vs lowering shipped | C | extension C5.3; v1.2.31 record | Correct |
| G-CON-03 | Scheduler guarantees (fairness, ordering, close semantics) only prose | E | `concurrency.rst` 152-164 | Add guarantees + tests |
| G-CON-04 | `cancel`/`join_timeout` contract | - | `concurrency.rst` 41-71 | **Already well specified** - keep as the model |

### 4.9 FFI and ABI

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-FFI-01 | `import "C"` syntax and typed-call defect; dynamic FFI unsupported | C/E | `SPEC.md` 11; `stable-api.rst` 263-267 | Correct the ✓ and document the boundary |
| G-FFI-02 | No language ABI for exported Karkain functions | A | contract 5.1 (internal only) | Specify or state unsupported |
| G-FFI-03 | Safety model for `@raw`, pointers, `alloc`/`free` undefined | A | `SPEC.md` 5.3 | Define the unsafe boundary |

### 4.10 Diagnostics

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-DIAG-01 | `diagnostics.rst` lists a small subset of codes and exit codes 0-3 only | C | `diagnostics.rst` 47-104; `stable-api.rst` 269-291 | Generate the table from `explain` |
| G-DIAG-02 | **K113 means two different things**: const reassignment and unknown enum variant | B | `diagnostics.rst` 84-86; `SPEC.md` 3.5; `syntax.rst` 161-164 | Renumber one of them |
| G-DIAG-03 | K106 used for undefined struct and undefined enum type | B | `SPEC.md` 3.5; `diagnostics.rst` 69-71 | Clarify one meaning |
| G-DIAG-04 | Message text stability undefined (are messages API?) | A | `stable-api.rst` 269-274 | State which parts are contractual |

### 4.11 Standard library

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-STD-01 | Module inventory differs across documents (5 in SPEC 6.2b, 23 in stable-api, more in the verdict ledger) | B/C | `SPEC.md` 428-447; `stable-api.rst` 125-190 | One generated inventory |
| G-STD-02 | Function names differ in docs (`to_upper` vs `str_to_upper`, `keys_of` vs `map_keys`, `length` vs `len`) | C | `strings.rst` 69-70; `collections.rst` 79; `SPEC.md` 6.2b | Correct the pages |
| G-STD-03 | Native vs C23 availability inconsistent | B | multiple pages | Per-module target column |
| G-STD-04 | Public registry claimed (SPEC names an endpoint) vs "no public registry" (stable-api) | B | `SPEC.md` 599-600; `stable-api.rst` 112-115; v1.2.29 record | State client vs operated service |

### 4.12 Specification process

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-SPEC-01 | Multiple authority claims | F | `SPEC.md` 7-11; `keywords.rst` 9-11; contract 17-24; extension 8 | Owner decision: one normative source |
| G-SPEC-02 | No spec version scheme tied to releases (spec 1.1.0, product 1.2.0) | F | `SPEC.md` 3 | Version the specification separately |
| G-SPEC-03 | No abstract machine, clause IDs or UB policy | A/F | `SPEC.md` throughout | Spec structure slice |
| G-SPEC-04 | Conformance defined against the reference compiler | F | `SPEC.md` 27-29 | Define conformance against the spec |
| G-SPEC-05 | No external conformance suite; earlier audit's recommendation never executed | F | `LANGUAGE_SPECIFICATION_AUDIT.md` 42-45 | KCATS |
| G-SPEC-06 | No errata or RFC process | F | - | Add |
| G-SPEC-07 | Encoding defects in the primary spec (mojibake badges) | C | `SPEC.md` 17-20 etc. | Repair |
| G-SPEC-08 | No machine-readable grammar | A/F | `SPEC.md` 3 | Grammar slice |

### 4.13 Interoperability standards

| ID | Gap | Class | Evidence | Action |
|---|---|---|---|---|
| G-INT-01 | Unicode version / identifier / grapheme policy not declared | G | - | Conformance statement |
| G-INT-02 | IEEE 754 conformance level not declared (formatting, NaN, rounding) | G | `SPEC.md` 2.1 | Declare |
| G-INT-03 | ABI (System V / Win64) is internal documentation, not a language contract | G | contract 5.1 | Declare or keep internal explicitly |
| G-INT-04 | No conformance statement listing JSON/HTTP/TLS/WS RFCs, LSP/DAP versions, SemVer, SBOM format | G | docs | Publish one |
| G-INT-05 | WASM/WASI version not stated | G | `SPEC.md` 14 | State |
| G-INT-06 | SQL dialect (SQLite) not stated in the language spec | G | `SPEC.md` 14 | State |

---

## 5. Cross-document contradiction matrix (top topics)

| Topic | Documents saying A | Documents saying B | Resolution |
|---|---|---|---|
| Ownership/borrow status | `SPEC.md` §5 (✓), `memory-model.rst` (lexical ownership) | `SPEC.md` §16.9 (declared only), V1.3 contract §3.1 (none) | Measure the checker, then one status |
| `int` width | `variables.rst` (32-bit + long) | `types.rst`, `SPEC.md` (64-bit) | Measurement |
| Closures | `functions.rst` (not lowered) | `SPEC.md` §3.7, Phase 130/133 gates | Correct the page |
| Bitwise ops | `operators.rst` (none) | `SPEC.md` §4.1.1 + 151P0 gate | Correct the page |
| Block comments | `SPEC.md` §1.3 (not defined) | `syntax.rst`, `fundamentals.rst` | One rule |
| `while` parens | `control-flow.rst` (required) | `syntax.rst`, Phase 117 | Parser measurement |
| Enum payloads | `enums.rst` (destructuring) | `SPEC.md` §3.5, `control-flow.rst` | Decide |
| Option/Result exhaustiveness | `errors.rst`, `SPEC.md` (Go enforces, kcc not) | `types.rst` (says "must be exhaustive") | Fix kcc or label deviation |
| `unsafe` | `SPEC.md` §16 (planned) | Extension C4.6 (not yet), capability study | Decide |
| Public registry | `SPEC.md` §10 (endpoint) | `stable-api.rst` (no public registry) | Client vs service |

---

## 6. Coverage by language area

| Area | Specified | Contradictory | Gated | Verdict |
|---|---|---|---|---|
| Lexical | Partial | Yes | Partly | Needs one grammar |
| Types | Partial | Yes | Yes | Needs one model |
| Expressions | Partial | Yes | Yes | Precedence/eval order first |
| Statements | Partial | Yes | Yes | Scope model first |
| Functions | Partial | Yes | Yes | Fix stale closure page |
| Modules | Yes (§15) | Minor | Yes | Strongest area |
| Memory | Fragmented | Yes | Partly | Status table first |
| Concurrency | Good for tasks | Minor | Yes | Memory model missing |
| FFI/ABI | Weak | Yes | Partly | Boundary statement |
| Diagnostics | Partial | Yes | Yes | Generate from source |
| Stdlib | Ledger exists | Yes | Yes | Generate inventory |
| Process | Weak | Yes | n/a | Authority decision |

---

## 7. What is NOT a gap (deliberate boundaries)

To keep this register from reading as "nothing works": the following are
recorded design decisions, not gaps.

- No garbage collector (hybrid/arena model is the design).
- No exceptions (`Result` + `?` is the error model).
- Native backend is x86-64 only; ARM64 is out of the v1.3.0 scope.
- The C23 path is retained permanently; the Go engine is kept as a differential
  oracle.
- Task cancellation is cooperative; preemption is a non-goal.
- GPU/quantum are experimental; WASM is compile-only today.
- No `unsafe` block is a **decision gap**, not yet a defect - but it must be decided.

---

## 8. Prioritized remediation plan

| Slice | Deliverable | Gate |
|---|---|---|
| **Spec-1a - Truth-up** | Correct the clearly stale pages: `operators.rst` (bitwise), `functions.rst` (closures), `strings.rst`/`collections.rst` (names), `compatibility.rst`, `SPEC.md` version/encoding/duplicate rows | Sphinx `-W`; every changed row cites a gate or record |
| **Spec-1b - Contradiction register** | Resolve each row of §5 by measurement where possible; escalate the rest to owner | One-page resolution table with evidence |
| **Spec-2 - Authority decision** | Owner signs off ONE normative source and the role of the others | Signed decision record |
| **Spec-3 - Structure** | Clause IDs, abstract machine, UB policy, terminology, conformance section | Clause index parses; every clause has an ID |
| **Spec-4 - Grammar** | Machine-readable grammar derived from the parser | Corpus differential |
| **Spec-5 - Semantics** | Normative chapters for the stable core | Every clause cites a test, every test a clause |
| **Spec-6 - KCATS** | External conformance suite with manifest and both-engine runner | Suite runs on Go and kcc; coverage report |
| **Spec-7 - Interop statement** | Conformance statement for Unicode, IEEE 754, ABI, RFCs, LSP/DAP, SemVer, SBOM | Published and linked from the spec |
| **Spec-8 - Governance** | Errata + RFC process and spec versioning | Process documented |

Spec-1a and Spec-1b are the only ones that can start immediately. They are
docs-only and do not compete with the capacity-bound `v1.2.53`/`v1.2.54`.

The owner-directed pre-GA numbering for this plan is recorded in
`FORMAL-METHODS-BASELINE.md` (`v1.2.57`-`v1.2.68`). Numbers are append-only and
do not renumber `v1.2.47`-`v1.2.56`.

---

## 9. Verification limits

- No tests were run; this is a document cross-check plus recorded evidence.
- G-TY-01, G-TY-04, G-TY-08, G-FN-04, G-MD-02, G-MEM-01 belong to class B and
  must be settled by measurement before any normative text is written.
- One worktree document (`feature-matrix.rst`) may be newer than the main
  checkout; its `Deque`/`Set` rows are flagged where they conflict with
  `stable-api.rst` (which lists only `Stack`/`Queue`).
- Where this report and a later measured record disagree, the measured record
  wins and this report must be corrected rather than cited.
- Nothing here changed `VERSION`, opened a version, authorized an increment, or
  closed `v1.2.53`/`v1.2.54`.
