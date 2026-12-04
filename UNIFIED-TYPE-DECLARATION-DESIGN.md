# Unified Type & Declaration Design

**Status: APPROVED — owner sign-off on D-1..D-6 recorded 2026-12-04 (see §7).**  
This document defines the unified type/declaration model for Karkain v1.2.x. It is an architecture target specification, not implementation authority. No implementation may begin until every decision below has an explicit owner resolution recorded here.

---

## 1. Motivation

The type/declaration surface has accumulated piecemeal across v1.2.x:

- `let` / `var` bindings (mutable by default in the checker; no `const` semantics enforced)
- `const` decl nodes exist in the AST (`NODE_CONST_DECL`, 94) but have no semantic teeth
- Struct/enum field annotations record `int` / `string` / `float` text but no optionality or mutability
- Generic type params parse and store (`GenericParams`) but are unchecked
- No `mut` keyword, no immutability enforcement, no escape/hatch distinction

The goal of this design is a single coherent surface: one declaration story for locals, fields, parameters, constants and generics, with mutability as an explicit, opt-in, checker-enforced property.

---

## 2. Scope (in this design)

| In scope | Out of scope |
|---|---|
| `let` / `var` / `const` binding syntax and semantics | Trait/impl declarations |
| `mut` keyword and immutability enforcement | Variance / higher-kinded types |
| Local, parameter, field, constant declaration rules | Ownership / borrow checking beyond mutability |
| Generic type-arg syntax (`f[T](args)`) checking | Memory model / escape analysis |
| `public` visibility interaction with mutability | Conditional compilation |

---

## 3. Decisions requiring owner sign-off

Each decision below is labeled D-1 through D-6. The design records the two options considered and the consequences of each, but **makes no choice**. Implementation authority rests on the owner's resolution recorded against each decision.

### D-1: Adopt `let mut` syntax?

**Question:** Does Karkain add `let mut x = ...` as the mutable-binding form, while plain `let x = ...` becomes immutable?

**Option A (adopt `let mut`):** `let` is immutable by default; `let mut` introduces a mutable binding. Applies to locals, parameters, and fields. `var` is deprecated in favor of `let mut`.

**Option B (keep `var`):** `let` remains mutable (status quo). `var` is kept as the mutable form (or removed, per D-2). No `mut` keyword.

**Consequences:** Option A is a breaking change to every binding site in the corpus; Option B preserves the status quo but leaves `let`/`var` semantics confusing.

### D-2: Keep `var` as a deprecated alias, or remove it?

**Question:** After D-1 is decided, what happens to `var`?

**Option A (keep deprecated):** `var x = ...` remains valid but emits a deprecation warning; maps to `let mut` (Option A) or `let` (Option B).

**Option B (remove):** `var` becomes a hard parse error; all `var` sites must migrate to `let` or `let mut`.

**Consequences:** Option A preserves backward compatibility but carries permanent debt; Option B is cleaner but breaks every `var` site in the corpus.

### D-3: When does `let` become immutable?

**Question:** If D-1 adopts `let mut`, when does plain `let` become immutable — immediately, or is there a transition?

**Option A (immediate):** `let x = ...` is immutable from this release; reassignment is `error[K145]` / `K101`.

**Option B (deferred / phased):** `let` remains mutable in this release but is flagged as deprecated in favor of `let mut`; immutability is enforced at a later boundary (e.g. v1.3.0 or v2.0.0).

**Consequences:** Option A is breaking and affects frozen corpus `T9` (see §5); Option B preserves compatibility but delays the semantic goal.

### D-4: Does the string annotation get replaced by real type values?

**Question:** Field annotations currently record `int` / `string` / `float` as text. Do these become first-class type values that flow into generics and generic type args?

**Option A (real type values):** Fields/params/declarations carry resolved `Type` values; generics can be constrained against them; `type Name[T]` works.

**Option B (text annotations stay):** Field/param annotations remain descriptive text; generics remain parse-and-store but unchecked (current state).

**Consequences:** Option A is the foundation for generics v2 and generic type args; Option B keeps the status quo but leaves generics half-implemented.

### D-5: Field-level mutability and `mut` on parameters?

**Question:** Can individual fields be `mut` while the record is immutable? Can parameters be `mut`?

**Option A (yes):** `type Point { mut x: int; y: int }` — `y` is immutable even through a mutable record; `fn f(mut x: int)` allows reassignment inside `f`.

**Option B (no):** Mutability is binding-level only; a `mut` record makes all fields mutable; parameters are immutable unless the whole binding is `mut`.

**Consequences:** Option A is more expressive but adds checker complexity; Option B is simpler but less flexible.

### D-6: Is `public let mut` ever legal?

**Question:** Can a top-level exported binding be mutable? `public let mut x = ...` or `public var x = ...`?

**Option A (no):** All top-level `public` bindings are immutable; mutability is dropped on export.

**Option B (yes):** `public let mut` / `public var` exports a mutable binding usable across modules.

**Consequences:** Option A is safer (no cross-module mutable aliasing surprises); Option B is more flexible but requires the borrow/ownership model to reason about.

---

## 4. Frozen corpus impact (T9)

The frozen gated corpus contains `let x = 1; x = 2` reassignment (reassignment of a `let` binding). This is exercised in the 151A Step 2b corpus and is part of the native value-model acceptance.

- If D-3 Option A (immediate immutability) is chosen, this corpus **must** be rewritten to `let mut` before the change can land, and the gate updated.
- If D-3 Option B (deferred) is chosen, the corpus is unaffected in this release.

This is recorded here so the corpus impact is visible before D-3 is decided, not discovered during implementation.

---

## 5. Non-goals

- No ownership model or borrow checker in this design (future work).
- No `mut` on return types or struct type declarations themselves (only fields).
- No const-folding or compile-time evaluation beyond `const` binding syntax; that is v1.2.43's evaluator work, separate from this declaration model.
- No `const` generics or associated types.

---

## 6. Implementation plan (after sign-off)

Once D-1..D-6 are resolved here, the implementation proceeds as:

1. **Parser:** Accept `let mut`, `const`, and field/parameter `mut` annotations.
2. **Checker:** Enforce immutability (no reassignment of `let` bindings), track mutability through fields and parameters.
3. **Codegen:** Emit mutable/immutable bindings consistently; no runtime cost for immutable locals.
4. **Stdlib + corpus:** Migrate `var` / `let` bindings per the chosen options; update frozen corpus `T9` if D-3 Option A.
5. **Gates:** New negative gates for immutable reassignment; update existing gates that rely on `let` reassignment.

---

## 7. Owner resolution (to be filled in)

| Decision | Resolution | Date | Recorded by |
|---|---|---|---|
| D-1 | **Option A** — Adopt `let mut`; plain `let` immutable, `let mut` mutable | 2026-12-04 | Ajit Kumar (owner) |
| D-2 | **Option A** — Keep `var` as deprecated alias (maps to `let mut` under D-1) | 2026-12-04 | Ajit Kumar (owner) |
| D-3 | **Option B** — Deferred / phased: `let` stays mutable this release, flagged deprecated; immutability enforced at a later boundary | 2026-12-04 | Ajit Kumar (owner) |
| D-4 | **Option A** — Replace string annotations with real first-class `Type` values | 2026-12-04 | Ajit Kumar (owner) |
| D-5 | **Option B** — Binding-level mutability only; no per-field or parameter `mut` | 2026-12-04 | Ajit Kumar (owner) |
| D-6 | **Option A** — `public` bindings are immutable; no `public let mut` / `public var` exports | 2026-12-04 | Ajit Kumar (owner) |

All six decisions are recorded with a date, so this design is **APPROVED** and v1.2.43 implementation is authorized. D-3 Option B means frozen corpus `T9` is unaffected (no `let mut` rewrite required this release). D-1 Option A with D-3 Option B means `let mut` is accepted as syntax but plain `let` remains mutable with a deprecation flag — the immutability enforcement is deferred. D-4 Option A establishes real `Type` values as the foundation for generics v2.
