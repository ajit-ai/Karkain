# Specification Contradiction Register (v1.2.58)

**Status:** documentation-only. It authorizes no implementation, opens no
version and does **not** change `VERSION` (`1.2.0`). The `v1.2.x` line stays
append-only. `v1.2.53`/`v1.2.54` remain **OPEN, postponed** for the 12 GB RAM
upgrade.

**Depends on:** `v1.2.57` (SPEC truth-up, PR #195). This slice is stacked on it
and rebases if #195 merges first.

**Companion records:** `SPECIFICATION-BASELINE.md` (Phase 0),
`SPECIFICATION-GAP-REPORT.md` (gap register), `FORMAL-METHODS-BASELINE.md`
(queue).

---

## 1. Method

- The probe CLI was built from this branch's parent commit (`42b9bf6`) with the
  Go toolchain and run with an explicit `--engine go`.
- Each probe lives in its own directory, so the sibling-assembly rule cannot
  adopt unrelated sources.
- **The self-hosted `kcc` engine was NOT measured locally**: building it on this
  ~4 GB host is the documented OOM class, and no fresh binary exists in this
  worktree. kcc-specific positions below come from recorded gates/documents and
  are marked **RECORDED**, never inferred from the Go result.
- **Host flake ruled out:** in the first probe run, six programs failed with the
  generic `C compilation failed`. Four (`hello`, `while_bare`,
  `struct_type_first`, `enum_payload_tag`) passed on re-run - the documented
  intermittent gcc kill on this host - and are NOT recorded as language
  failures. Only failures that reproduced are recorded.
- Sphinx is unavailable on this host, so the docs gate runs in CI only.

**Verdict vocabulary:** `CONFIRMED` (position A reproduced), `CONTRADICTED`
(position A not reproduced), `BOTH-PARTLY` (parser accepts both/every form),
`BACKEND-DEPENDENT`, `UNMEASURED`, `OWNER-DECISION`.

---

## 2. Register

| ID | Topic | Position A | Position B | Measured | Verdict |
|---|---|---|---|---|---|
| CR-01 | `while` parentheses | `control-flow.rst`: required, bare condition mis-parses | `syntax.rst`, Phase 117: bare accepted | `while i < 3 { ... }` checks and runs `0 1 2` | **CONTRADICTED** (A). Complex conditions still unprobed |
| CR-02 | Struct declaration | `structs.rst`: `struct A { x: int }` | `SPEC.md` §15 / examples: `type B struct { ... }` | `struct A` -> 15 parse errors; `type B struct` checks and runs | **CONTRADICTED** (A) |
| CR-03 | Struct field separator | `structs.rst`: `;`, not commas | `SPEC.md` §14: both | `{ a int; b int }` and `{ a int, b int }` both run `1 2` | **CONTRADICTED** (A) |
| CR-04 | Parameter syntax | `functions.rst`: `a: int` | `SPEC.md`: `a int`; untyped `a` also shown | all three check-pass | **BOTH-PARTLY** - needs one normative rule |
| CR-05 | Return type syntax | `SPEC.md` §3.2: `-> R`; docs: `: R` | examples: bare `) R` | `-> int` fails; `: int` fails; `) int` works | **CONTRADICTED** (both A and B; only the bare form is accepted) |
| CR-06 | C import block | `SPEC.md` §11: `import { ... }` | extension / compiler: `import "C" { ... }` | quoted form checks; brace-only form -> `expected module name or "C"` | **CONTRADICTED** (A) |
| CR-07 | `nil` | `fundamentals.rst`: reserved keyword | `keywords.rst`: NOT a keyword | `let x = nil` check-passes but C compilation fails (`nil` is not a usable value) | **CONTRADICTED** as a feature; keyword status unresolved |
| CR-08 | `fn(T) R` type syntax | extension C2.5: supported (133) | `SPEC.md` §3.7: no such syntax | `g fn` works; `g fn(int) int` -> parse error | **CONFIRMED** (B); extension wrong |
| CR-09 | Enum payload destructuring | `enums.rst`: `Shape.Circle(r)` | `SPEC.md` §3.5 / `control-flow.rst`: rejected | `expected '=>' in match arm, got '('` | **CONFIRMED** (B); `enums.rst` wrong |
| CR-10 | Enum payload construction | `enums.rst`: payload variants | `SPEC.md`: payload dropped | `Shape.Circle(2.0)` checks and the tag match runs | **BOTH-PARTLY**: construction works, payload is dropped |
| CR-11 | Option/Result exhaustiveness | `errors.rst` / `SPEC.md` §2.3: Go enforces | kcc does not | non-exhaustive `Option` and `Result` matches pass Go check and run | **CONTRADICTED** (A) for the Go engine |
| CR-12 | Map key domain | `types.rst`: string keys only | contract: int keys in native v1 | `{"a":1}` -> `1`; `{1:2}` -> `2` on Go | **BACKEND-DEPENDENT**; A wrong for Go |
| CR-13 | Slices | extension C2.3: not implemented | `SPEC.md` §2.2: supported | `a[1:3]` -> len `2`, first element `2` | **CONTRADICTED** (A) on Go |
| CR-14 | Conversions | `types.rst`: `float()` exists | `SPEC.md` §14: `float64()/bool()/string()` unsupported | `float(42)` -> `42`; `float64(42)` emits invalid C; `bool(1)` parse error; `string(42)` undefined function | **BOTH-PARTLY**: only `float()` works end to end |
| CR-15 | Block comments | `SPEC.md` §1.3: not defined | `syntax.rst`: `/* */`, nesting Go-only | nested block comment checks on Go | **CONTRADICTED** (A) |
| CR-16 | Closures / first-class | `functions.rst`: not lowered | `SPEC.md` §3.7: supported | closure capture runs `3`; `let f = inc` emits invalid C (`inc` undeclared) | **CONFIRMED** for closures; alias boundary real |
| CR-17 | `&&` / `||` short-circuit | `operators.rst`: both sides evaluated | - | `false && side()` and `true || side()` never print `SIDE` | **CONTRADICTED** on Go for both operators |
| CR-18 | `int` width | `variables.rst`: 32-bit, plus `long`/`short`/`byte`/`char` | `types.rst` / `SPEC.md`: 64-bit only | `1 << 40` -> `1099511627776`; `4294967296` preserved | **CONTRADICTED** (A) |
| CR-19 | Integer overflow | no document states a rule | - | `9223372036854775807 + 1` -> `-9223372036854775808` (wrap) | **UNSPECIFIED** - behavior measured, needs a normative rule |
| CR-20 | Precedence | `SPEC.md` §4.1 | `operators.rst` table | `1 << 3 + 1` -> `16`; `1 \| 2 == 2` -> `1` | **CONFIRMED** (`SPEC.md`) for both cases |
| CR-21 | `bigint`/`bigfloat` | `SPEC.md`: primitives | GMP boundary records | not probed | **UNMEASURED** |
| CR-22 | Test-driver cross-module imports | `modules.rst`: known limitation | workspace/test rows | not probed | **UNMEASURED** |
| CR-23 | Registry | `SPEC.md` §10 names an endpoint | `stable-api.rst`: no public registry | v1.2.29 shipped a remote-registry *client*; no service is operated | **OWNER-DECISION**: state client vs service |
| CR-24 | Match arm body forms | `errors.rst`: block, print or bare expression | - | only block arms probed | **UNMEASURED** for bare/print arms |
| CR-25 | `unsafe` blocks | `SPEC.md` §16 describes them | extension C4.6: none yet; v1.2.33 capability study | not implemented | **OWNER-DECISION** (design) |

---

## 3. Exact probe evidence

All probes used `--engine go` on the CLI built from `42b9bf6`.

| Probe | Source (essence) | Observed |
|---|---|---|
| `while_bare` | `while i < 3 { print(i); i = i + 1 }` | check 0; run `0 1 2` |
| `struct_bare` | `struct A { x: int }` | check 3: `unexpected token 'struct' at top level` |
| `struct_type_first` | `type B struct { y int }` | check 0; run `2` |
| `param_plain` / `param_colon` / `param_untyped` | `f(a int)` / `f(a: int)` / `f(a)` | all check 0 |
| `return_arrow` | `func f() -> int` | check 3: `unexpected token '>'` |
| `return_colon_typedparam` | `func f(x: int): int` | check 3: 2 parse errors |
| `import_c_quoted` | `import "C" { ... }` | check 0 |
| `import_c_brace` | `import { ... }` | check 3: `expected module name or "C"` |
| `nil_run` | `let x = nil; print(x)` | check 0; run 1: C compilation failed |
| `fn_bare_param` | `g fn` | check 0 |
| `fn_typed_param` | `g fn(int) int` | check 3: parse errors |
| `enum_payload_destr` | `Shape.Circle(r) =>` | check 3: `expected '=>' in match arm, got '('` |
| `enum_payload_tag` | `Shape.Circle =>` after `Shape.Circle(2.0)` | check 0; run 0 |
| `match_nonexhaustive` / `result_nonexhaustive` | only `Some` / only `Ok` arm | check 0; run 0 (`1`) |
| `map_string_key` / `map_int_key` | `{"a":1}` / `{1:2}` | run `1` / `2` |
| `slice` | `a[1:3]` | run `2`, `2` |
| `conv_float` | `float(42)` | run `42` |
| `conv_float64` | `float64(42)` | check 0; run 1; generated C: `'float64' undeclared` |
| `conv_bool` / `conv_string` | `bool(1)` / `string(42)` | parse error / `undefined function 'string'` |
| `block_comment_nested` | `/* a /* b */ c */` | check 0 |
| `closure` | `let f = fn(x) { return x + n }` | run `3` |
| `firstclass_alias` | `let f = inc; f(5)` | check 0; run 1; generated C: `'inc' undeclared` |
| `shortcircuit` / `or_shortcircuit` | `false && side()` / `true \|\| side()` | `F` / `T`, never `SIDE` |
| `int_width` | `1 << 40`, `4294967296` | `1099511627776`, `4294967296` |
| `overflow` | `9223372036854775807 + 1` | `-9223372036854775808` |
| `precedence_shift` / `precedence_or_eq` | `1 << 3 + 1` / `1 \| 2 == 2` | `16` / `1` |

---

## 4. Owner decisions required

| ID | Decision | Why it cannot be mine |
|---|---|---|
| E-01 | Integer model: keep one 64-bit `int`, or add fixed-width types | Language design; affects the whole surface |
| E-02 | Map key domain per backend (string on C23, int on native) or one rule | Semantics |
| E-03 | Enum payloads: implement destructuring, or declare tag-only permanent | Semantics |
| E-04 | `unsafe`/capability model | Safety model (v1.2.33 is a feasibility study) |
| E-05 | Registry statement: client feature vs operated service | Product scope |
| E-06 | Authoritative specification source and its versioning | Standardization model |
| E-07 | Overflow policy: wrap, trap or checked | Semantics |
| E-08 | Conversion surface: make `float64()`/`bool()`/`string()` real, or remove/rename to `float()` | Surface design |

---

## 5. What remains unmeasured

- Every kcc-specific behavior in the register (no kcc build on this host).
- Complex `while` conditions (the Phase 110 note about mis-parsing).
- `bigint`/`bigfloat` (`CR-21`).
- Test-driver cross-module imports (`CR-22`).
- Bare-expression and print match arms (`CR-24`).
- Whether `&&`/`||` short-circuit in all operand shapes, not only the two probed.
- Struct layout and map-backed vs native representation per backend.

Each is recorded as **unmeasured**, not as resolved.

---

## 6. Effect on the gap report

- Class-B rows now **measured**: CR-01..CR-20 (15 distinct topics).
- Class-B rows now **owner decisions**: CR-23, CR-25 and E-01..E-08.
- Rows still **unmeasured**: CR-21, CR-22, CR-24 and the kcc half of every parity row.
- The register does not close the gap report; it replaces "documents disagree"
  with "documents disagree, and here is what the implementation actually does"
  for the probed subset.
