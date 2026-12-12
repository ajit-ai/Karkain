# Karkain Language Specification

**Version:** 1.2.0
**Status:** Production — extracted from the reference compiler (`pkg/lexer`, `pkg/parser`, `pkg/sema`, `pkg/codegen`, `pkg/ir/ssa`)
**Date:** 2026-12-12

> This document is the **single source of truth** for the Karkain programming
> language. It is derived from the working Go compiler, and the Phase 88
> self-hosted compiler (`src/compiler/*.kark`) must conform to it. Where this
> spec and the reference compiler disagree, the reference compiler wins until
> the spec is corrected — both must eventually converge.

## Section Status Legend

| Badge | Meaning |
|-------|---------|
| ✅ **Implemented & tested** | Compiles via the Go reference compiler; covered by unit/E2E tests |
| 🟡 **Partial / unstable** | Syntax parsed; codegen or semantics incomplete |
| 📝 **Draft** | Declared in AST/parser, not implemented or unstable |
| 🚫 **Declared only** | In roadmap/README, not yet present in the compiler |

---

## 0. Conformance & Versioning

- Karkain follows semantic versioning for the **language spec itself**.
- A **conforming implementation** must accept every program accepted by the
  reference compiler (`cmd/karkain`) and reject programs it rejects, for all
  features marked ✅.
- Features marked 🟡 / 📝 / 🚫 are informational and not conformance-bound until
  they reach ✅.
- Conformance test corpus: `conformance/*.kark` (E2E) + `examples/*` (golden corpus) + `pkg/*/*_test.go` (unit).
  The legacy `self_host_*_test.kark` fixtures were retired during the 1.0.0
  repository cleanup (superseded by `src/compiler/` + the phase gates).

### Version history

| Spec version | Compiler phase | Notes |
|--------------|----------------|-------|
| 0.14.0 | 55d | KPM package manager integrated; SSA backend; string/slice types; closures |
| 1.0.0 (superseded) | 90 | Historical record, **superseded** — the Phase 91 "release ready" claim was retracted (see `docs/audit/PHASE-91-FINAL-REPORT.md`) |
| 0.115.0 | 115 | Developer Preview: language foundation corpus, stdlib v2, module system, capability status model, complete example corpus, developer-preview readiness |
| 0.117.0 | 117 | Beta 1: stable core defined, Go/kcc parity hardened (while, semantic gating), parse-error hardening, numeric error codes, stdlib edge-case gates, Beta documentation |
| 1.0.0 | 119 | Karkain 1.0.0 (Stable): public repository finalization and preparation — cleanup of superseded artifacts, unified v1.0.0 identity, release documentation, master QA gate and full QA battery |
| 1.1.0 | 142 | Karkain 1.1.0 (Stable): GA-3 platform track — stdlib networking/database/web (125A), first-class fn values (133), local registry (135), LSP v2 (136), concurrency parity (137), accelerator kernels (138), cross-compilation expansion + WASM GC surface (139), debugger integration (140), optimizer/memory/profiling (141); unified v1.1.0 identity |
| 1.2.0 | 151+ | Karkain 1.2.0 (Native Independence): kcc owns all three C-free native targets (Windows PE, Linux ELF, macOS Mach-O PIE), KIR-backed native lowering, memory model slices, TLS/HTTPS, concurrent HTTP, UDP/WebSocket, SQLite, JSON DOM, OS metrics; see `docs/release/KARKAIN-1.2-RELEASE-NOTES.md` |

---

## 1. Lexical Structure

### 1.1 Character set
Source is UTF-8 encoded text. The lexer operates on bytes; identifiers consist
of ASCII letters, digits, and underscore. Keywords are ASCII lowercase except
`Some`, `Ok`, `Err`.

### 1.2 Tokens

| Category | Tokens |
|----------|--------|
| Words | `func`, `print`, `println`, `let`, `var`, `return`, `if`, `else`, `import`, `matrix`, `alloc`, `free`, `addr`, `qreg`, `gate`, `measure`, `actor`, `spawn`, `receive`, `channel`, `send`, `macro`, `quote`, `unquote`, `comptime`, `while`, `for`, `type`, `struct`, `bool`, `bigint`, `bigfloat`, `true`, `false`, `kernel`, `device`, `global_id`, `barrier`, `mut`, `raw`, `move`, `Some`, `None`, `Ok`, `Err`, `match`, `linear`, `packed`, `enum`, `fn`, `in`, `break`, `continue` |
| Operators | `=`, `==`, `!=`, `<`, `<=`, `>`, `>=`, `+`, `-`, `*`, `/`, `%`, `&&`, `\|\|`, `!`, `&`, `\|`, `^`, `<<`, `>>`, `@`, `.`, `?`, `=>` |
| Delimiters | `(`, `)`, `{`, `}`, `[`, `]`, `,`, `:`, `;` |
| Literal kinds | integer, float64, bigint, bigfloat, string, bool |
| Others | identifier (`IDENT`), `EOF`, `ILLEGAL` |

### 1.3 Comments
Line comments begin with `//` and run to end of line. Block comments use
`/* ... */`; nesting is supported by the Go front end only, not by the
self-hosted `kcc` engine (see `docs/source/reference/syntax.rst`).

### 1.4 Literals

| Literal | Example | Notes |
|---------|---------|-------|
| Integer | `42`, `-7` | Stored as `int` (64-bit on target) |
| Float | `3.14`, `1e9` | `float64` |
| BigInt | `12345678901234567890123` | Arbitrary precision; linked via GMP |
| BigFloat | `1.234567890123456789e100` | Arbitrary precision float |
| String | `"hello"` | Double-quoted; escaped sequences |
| Bool | `true`, `false` | |

---

## 2. Types

### 2.1 Primitive types ✅

| Type | Description |
|------|-------------|
| `int` | 64-bit signed integer |
| `float64` | IEEE 754 double-precision float |
| `bool` | Boolean (`true` / `false`) |
| `string` | UTF-8 string (immutable) |
| `bigint` | Arbitrary-precision integer (GMP-backed) |
| `bigfloat` | Arbitrary-precision float (GMP-backed) |

### 2.2 Composite types

| Type | Status | Syntax | Description |
|------|--------|--------|-------------|
| Array | ✅ | `[v1, v2, v3]` | Homogeneous list |
| Map | ✅ | `{k1: v1, k2: v2}` | Key-value store |
| Slice | ✅ | `arr[start:end]` | View over an array (open-ended with nil end) |
| Struct | ✅ | `struct Name { f: T, ... }` | Named field record |
| Enum | ✅ | `enum Name { A, B(int) }` | Algebraic data type with payload variants |
| Matrix | ✅ | `matrix Name[rows, cols] of float64` | Continuous row-major 2D array, AVX2-optimized |
| Tensor | 📝 | `Tensor<f32, [32, 3]>` | Parametric N-D tensor with shape |
| Pointer | ✅ | `*T` | Raw C pointer |
| Reference | ✅ | `&T` / `&mut T` | Safe immutable/mutable borrow |

### 2.3 Option / Result ✅

| Type | Constructors | Purpose |
|------|--------------|---------|
| `Option` | `Some(v)`, `None` | Presence/absence (no null) |
| `Result` | `Ok(v)`, `Err(e)` | Fallible operations (no exceptions) |

`Option` and `Result` are written **without type arguments** — the generic
`Option<T>` / `Result<T,E>` spelling is not implemented; annotation is bare
(`func parse(s: string) -> Result`).

Exhaustive `match` is required, and the compiler rejects incomplete patterns:
the Go front end reports `non-exhaustive match on Result: missing pattern(s): ...`
when a `Result` match omits `Ok` or `Err` (likewise `Some`/`None` for
`Option`). The self-hosted kcc checker does not yet implement this check, so an
incomplete match passes `kcc check`; at runtime an unmatched match evaluates to
the matched value itself, because that is what the generated code initialises
the result to before testing any arm.

### 2.4 Linear & packed types 🟡

| Modifier | Example | Meaning |
|----------|---------|---------|
| `linear` | `linear type FileHandle { fd: int }` | Value must be consumed exactly once |
| `packed` | `packed struct Point { x: float32, y: float32 }` | No struct padding |

---

## 3. Grammar (concrete syntax)

### 3.1 Program structure ✅

```
program    := statement*
statement  := funcDecl | varDecl | print | return | if | while | for
            | forIn | matrixDecl | alloc | free | addr | importBlock
            | qregDecl | gateApply | measure | actorDecl | spawn | receive
            | send | macroDecl | comptime | match | lambda (fn)
            | break | continue | exprStmt | block
```

`func` / `fn` both declare functions; `fn` also introduces lambdas and there is
a `TokenFn` for function-pointer expressions.

### 3.2 Functions ✅

```
func name(p1: T1, p2: T2) -> R { stmt* }
fn   name(p1: T1, p2: T2) -> R { stmt* }
```

Parameter types are optional. `-> R` return type. Function bodies are statement
lists.

### 3.3 Variables ✅

```
let  x = expr          // inferred type
let  x: T = expr       // explicit type (and *T pointer types)
var  x = expr          // alternative to `let`
matrix M[rows, cols] of T   // matrix variable
```

### 3.4 Control flow ✅

```
if cond { ... } else { ... }
while cond { ... }
for init; cond; post { ... }        // C-style
for x in iterable { ... }           // Phase 47 for-in
for k, v in map { ... }             // Phase 48 map iteration
break
continue
return expr
```

`for-in` iterates arrays (element) and maps (key/value) by iterable type.

A C-style `for` ends a scope: its init binding and any name first declared in
its body are not visible after the loop. Reading one after the loop is a
name-resolution error (Go `error[K002]`, kcc `error[K102]`) on both engines.
`for-in`, `while`, `if` and `Block` bodies do **not** create that boundary in
the checker; their declarations remain visible after the construct.

### 3.5 Match ✅

```
match value {
  pattern1 => expr,
  pattern2 => expr,
  ...
}
```

Patterns: `Some(binding)`, `None`, `Ok(binding)`, `Err(binding)`, literals,
and wildcard. Arms are comma-separated (the trailing comma is optional).

v1.2.44 slice 6: a `match` over an `Option` or `Result` must cover both
variants. Both engines reject a missing `Some`/`None` or `Ok`/`Err` with the
same `error[K003]` diagnostic; an exhaustive match still builds. Gate:
`TestPhaseV1244F_`.

Enum variant patterns are `EnumName.Variant` (tag-only — payload variants are
matched on their tag, with no binding; payload destructuring
`Shape.Circle(r)` is not part of the language and is rejected by both parsers
with `expected '=>' in match arm`). The pattern must be followed by `=>`
exactly. On both engines the self-hosted checker validates enum patterns at
check time: an undeclared enum type in a pattern or construction raises
`error[K106]`, and an unknown variant raises `error[K113]` (the Go resolver
defers those two to the C compiler instead; go check passes and the build
fails on the undeclared tag constant).

### 3.6 Error propagation 🟡

```
func mayFail() -> Result { ... }
let v = mayFail()?    // unwraps Ok(v), or returns Err(e) early
```

`?` desugars to `match expr { Ok(v) => v, Err(e) => return Err(e) }`. The
operand is evaluated exactly once. `?` is a postfix operator and requires the
enclosing function to return a `Result` or an `Option`; using it in `main` is a
compile error on **both** engines (parity, not a gap).

### 3.7 Lambdas & closures ✓

```
fn(a, b) { return a + b }      // lambda
let add = fn(x: int, y: int) { return x + y }
```

Lambdas capture free variables from the enclosing scope (Phase 54). Captures
are recorded on the AST and lowered with the SSA backend. `let f = fn(...)`
desugars to a named function value: captured variables are passed through a
per-closure environment struct (mutable pointer-sharing semantics) and the
call routes as `f(args)`. Lambda syntax accepts an optional return type before
the body opener (`fn(a, b) int { ... }`). Multiple let-bound lambdas in one
body are emitted as sibling definitions. Nested lambdas capture through the
outer env (pointer copy of outer captures, plain address of outer locals).

Capture mutation (Phase 130): a closure body may ASSIGN to a captured `var`;
the assignment writes through the env pointer alias and the enclosing scope
observes the mutation immediately after the call returns — byte-identical on
both engines (pinned by `examples/closures/00_capture_mutation.kark`, golden
`1/2/2/3/3`; nested in `examples/closures/01_nested.kark`, golden `32/28`),
alongside `examples/01-fundamentals/15_closures.kark`.

First-class function values (Phase 133, both engines byte-identical):
closures are `TYPE_FUNC` Value cells `{canonical wrapper, heap env}`.
A call through any computed callee (`ops[0](5)`, `get_fn()(1)`) dispatches
through the cell; a call through a local name holding a cell dispatches too
(the `fn` annotation is accepted but not required). Calling a non-function
value or passing the wrong arity is a file:line runtime error (exit 1).
Captures stay by-ref with per-binding heap envs, so rebinding and recursion
observe the current frame (pinned by `examples/closures/04_factory.kark`
and `05_recursion.kark`, goldens `101/102/21/21/21` and `300`).
Higher-order parameters (`func apply_twice(g fn, v int)`), aliases
(`let h fn = inc`), and pure factories (`func mk() fn`) all run identically
on both engines (`02_higher_order.kark` golden `11/22/6`).

Documented boundaries (both engines, NOT defects). Returning a closure that
captures function-local state is rejected at check (Go `error[K002]` / kcc
`error[K114]`, exit 3): captures are by-ref into the dying frame, so the
value would dangle — only non-capturing closures may return. A closure VARIABLE free-captured by another closure resolves through the
env (pointer to the binding's cell), so reassignment IS observed through
the capturing closure (verified: reassigning `apply` flows into `twice`).
No `func(T) R` type syntax (bare `fn` suffices; arity is enforced at
runtime). Loop-body bindings share one C slot across iterations, so
closures created in a loop observe the last iteration's values after the
loop. `func(T) R` signatures, capture snapshots, and WASM indirect calls
(`error[K108]`) remain Planned. Do not run probes from a directory
littered with other `.kark` files: sibling-join assembles them into one
unit (pre-existing CLI behavior, not a language rule).

---

## 4. Expressions

### 4.1 Operator precedence ✅

| Precedence | Operators | Associativity |
|-----------|-----------|---------------|
| 0 | `=` (assignment, handled at precedence 0) | right |
| 0 | `\|\|` | left |
| 1 | `&&` | left |
| 2 | `\|` | left |
| 3 | `^` | left |
| 4 | `&` | left |
| 5 | `== != < <= > >=` | left |
| 6 | `<< >>` | left |
| 7 | `+ -` | left |
| 8 | `* / %` | left |
| unary | `- ! & @` | — |

A HIGHER number binds TIGHTER. The bitwise and shift levels (2-4 and 6)
were added in increment 151P0 and the table matches C, because Karkain
compiles to C and a user who reasons in one must get the same grouping and
the same results in the other. Two consequences worth stating, because both
are the classic C grouping surprises and a reader will otherwise assume the
more intuitive reading:

- `1 << 3 + 1` is `1 << (3 + 1)` = **16**, not `(1 << 3) + 1` = 9.
- `1 | 2 == 2` is `1 | (2 == 2)` = **1**, not `(1 | 2) == 2` = 0.

### 4.1.1 Bitwise and shift semantics (increment 151P0)

`&`, `|`, `^`, `<<` and `>>` operate on 64-bit signed integers. Before
151P0 these five operators were **not implemented at all**, and on the
reference engine they failed *silently*: a program using `a & b` compiled,
exited 0, and printed a wrong answer.

Because the corresponding C operators are undefined for out-of-range
shift counts, Karkain gives every edge a defined answer:

| case | result |
|---|---|
| shift count < 0 | `0` |
| shift count >= 64 | `0` |
| `<<` overflows 64 bits | wraps (performed unsigned, no UB) |
| `>>` on a negative value | arithmetic, sign-preserving |
| float, string or bigint operand | `0` |
| bool operand | accepted and coerced, as in arithmetic |

`&` in **prefix** position remains the borrow/reference operator (`&x`,
`&mut T`); in **infix** position it is bitwise-and. Position separates the
two, exactly as it does in Rust.

Out of scope and still unimplemented: compound assignment (`&=`, `<<=`),
and `~` (bitwise not).

### 4.2 Expression forms ✅

- Primary: literals, identifiers, parenthesized expressions
- Call: `name(args...)`, `C.func(args)` C interop, `ops.*` tensor ops, `qpu.*` quantum ops
- Index: `arr[i]`, `mat[r, c]`, `t[i, j, k]`
- Slice: `arr[start:end]`
- Dot: `obj.field`, nested `a.b.c`
- Binary / Unary as per precedence
- Borrow: `&x`, `&mut x`
- Raw access: `@raw(addr)`, `@raw(addr, val)`
- Move: `move(x)`
- Address-of: `@addr(x)` (via `TokenAddr`)
- Alloc/Free: `alloc(int, n)`, `free(ptr)`
- Option/Result: `Some(v)`, `None`, `Ok(v)`, `Err(v)`
- Enum variant: `Color.Red`, `Ok(42)`
- Match (expression)

### 4.3 GPU expressions 📝

- `global_id(0|1|2)` — thread index per dimension
- `barrier()` — thread-block sync
- `ops.*` tensor operations: `matmul`, `relu`, `softmax`, `conv2d`, `transpose`
- `shape_of(x)` — query tensor shape

### 4.4 Quantum expressions 📝

- `measure q[i]`
- `qpu.h(q[i])`, `qpu.cx(q[i], q[j])`, `qpu.rx(theta, q[i])`

### 4.5 Coroutine/async expressions 📝

- `co name(params) { ... }` — coroutine declaration
- `async { ... }`, `await(expr)`, `yield(value)`
- `ch <- value` (send), `<-ch` (receive), `chan<T>(bufsize)` (create)
- `select { case ... }`
- `gospawn(fn(...))`, `await_all(f1, f2, ...)`

---

## 5. Memory Model, Ownership & Borrowing ✅

Karkain targets **safe by default, unsafe with `@raw`**.

### 5.1 Ownership rules
- Every value has exactly one owner at a time.
- Copying a value into a function parameter or return transfers ownership
  (move semantics) — the source binding becomes unusable.
- Escape analysis (`pkg/parser/escape.go`, Phase 49) marks variables that
  escape their scope (passed to funcs, returned, or captured by a lambda).

### 5.2 Borrowing
- `&x` — immutable borrow; multiple immutable borrows allowed, no mutation.
- `&mut x` — exclusive mutable borrow; no other borrows while active.
- The borrow checker (`pkg/sema/borrow_checker.go`, Phase 51) enforces lexical
  scoping of borrows.

v1.2.44 slice 4: the self-hosted engine lowers `&x` / `&mut x` transparently
like the Go front end and enforces the same aliasing rules with `error[K003]`
and identical phrases (exclusive-over-shared, two exclusive, read while
exclusively borrowed, borrow of a moved local). Borrows introduced in a block
end with the block. Gate: `TestPhaseV1244D_`.


### 5.4 KAMA runtime (measured, v1.2.x)

The KAMA analysis commands (`escape`, `destroy`, `alloc-plan`, `rc-plan`,
`arena-plan`, `strategy`) are **non-emitting planners**: they produce decisions
and metadata, not executable memory management. The executable surface is
`std.kama` (v1.2.x), a pure `.kark` module over the C23 runtime builtins:

- reference-counted boxes: `kama_rc_new`, `kama_rc_get`, `kama_rc_count`,
  `kama_rc_retain`, `kama_rc_release` (destroys at zero);
- region arenas: `kama_arena_new`, `kama_arena_alloc`, `kama_arena_capacity`,
  `kama_arena_used`, `kama_arena_reset`, `kama_arena_free`;
- null and exhaustion return `0`; individual arena frees are not supported;
  no tracing garbage collector exists.

The C23 path is byte-equivalent in observable behaviour on both engines and
gated by `TestPhaseKAMARuntime_`. C-free native targets refuse these builtins
by name with `error[K145]` and write no image. The real allocation grammar is
`alloc(int, n)`; the earlier `alloc int[n]` spelling in documentation never
parsed and is not a compiler defect.
### 5.3 Raw memory
- `@raw(addr)` read, `@raw(addr, val)` write — escapes safety checks, target of
  hardware/FFI access.
- `alloc(T, n)` / `free(ptr)` — manual heap management.
- `addr`, `*T` pointer types for C interop.

v1.2.44 slice 5: memory is runtime-managed. `alloc T[n]` builds a managed
array; `free(p)` lowers to a no-op cast on both engines, so a second `free` is
safe and the value remains usable. Real C `free()` is deliberately not emitted
(it would introduce use-after-free and double-free). The pre-existing `alloc`
indexing defect is recorded separately. Gate: `TestPhaseV1244E_`.

### 5.4 Linear types 🟡
Values of `linear` types must be consumed exactly once — resource safety
(file handles, allocations).

v1.2.44 slice 3: both engines enforce exactly-once consumption with the same
K160 wording, including the type name. A single `move(x)` consumes the binding
once; reading a moved value afterwards is rejected with K003 and K160 on both
engines. A linear type used as a function *parameter* type is still rejected by
kcc (`error[K102]`) while Go accepts it; this separate signature gap is
recorded in `docs/audit/V1.2.44-MEMORY-SAFETY-BASELINE.md`.

---

## 6. Functions & Standard Builtins

### 6.1 Builtin callables ✅ (`pkg/codegen/lower.go`)

| Builtin | Description |
|---------|-------------|
| `len(x)` | Length of array/map/string |
| `sqrt(x)` | Square root |
| `pow(x,y)` | Power |
| `hasKey(map, k)` | Map membership |
| `readFile(p)` / `writeFile(p, d)` | File I/O |
| `trim(s)` | Trim whitespace |
| `contains(s, sub)` | Substring check |
| `split(s, sep)` | Split string |
| `appendArray(arr, x)` / `push(arr, x)` | Append (mutating) |
| `delete(map, k)` | Delete key (mutating) |

### 6.2 Runtime functions (`.kark` runtime supported) ✅
`getArgs`, `openFile`, `readLine`, `closeFile`, `createFile`, `writeToFile`,
`system`, `removeFile`, `substr`, `replaceExtension` (self-hosted compiler uses
these; runtime provided by `runtime.c` supporting the compiler itself).

> The general-purpose standard library beyond the above is still being
> formalized (Phases 60).

### 6.2b Standard Library v2 (Phase 109)

The importable standard library surface (`import std.<name>`, both engines,
byte-identical) comprises:

| Module | Surface |
|--------|---------|
| `std.string` | `str_len`, `str_empty`, `str_concat`, `str_repeat`, `str_starts_with`, `str_ends_with`, `str_contains`, `str_index_of`, `str_last_index_of`, `str_sub`, `str_slice`, `str_trim`, `str_trim_left`, `str_trim_right`, `str_split`, `str_to_upper`, `str_to_lower`, `str_replace`, `str_reverse`, `str_char_at`, `str_to_int`, `str_from_int`, `str_from_float`, `str_is_empty`, `str_count`, `str_join` |
| `std.collections` | `array_contains`, `array_contains_str`, `array_index_of`, `array_reverse`, `array_reverse_str`, `array_copy`, `array_fill`, `array_slice`, `array_remove`, `array_remove_at`, `array_insert`, `array_unique`, `array_flatten`, `array_sum`, `array_min`, `array_max`, `map_keys` |
| `std.io` | `io_open_write`, `io_append`, `io_create_file`, `io_file_exists`, `io_delete_file`, `io_is_file`, `io_is_dir`, `io_write`, `io_writeln`, `io_read_line`, `io_read_lines`, `io_read_all`, `io_close`, `io_list_files`, `io_path_sep`, `io_home_dir` |
| `std.encoding` | `hex_encode`, `hex_decode`, `base64_encode`, `base64_decode`, `utf8_valid`, `utf8_encode`, `utf8_decode` |
| `std.crypto` | `sha256`, `sha512` |

Strings are UTF-8 byte strings: `len()` is the byte length and indexing is
byte-wise; case conversion is ASCII-only and leaves multibyte text untouched.
Malformed hex/base64 raise the Phase 100 runtime-error model
(`runtime error: invalid hex string at <file>:<line>`, exit non-zero) rather
than returning incorrect data. Digests are hex-lowercase, deterministic and
verified against NIST vectors. This table is the Phase 109 surface and is no
longer the complete inventory: `std.core`, `std.math`, `std.system` and others
now exist. The authoritative importable surface is
`docs/source/reference/stable-api.rst` and `docs/source/stdlib/index.rst`.

### 6.3 SIMD & vector types (Phase 106)
Lane-vector variables are declared with array-of-scalar annotations
`[N]f32` / `[N]f64` / `[N]i32` / `[N]i64`. Supported widths:

| Annotation | C lane type | x86 lowering |
|---|---|---|
| `[4]f32` / `[8]f32` | `karkain_f32x4` / `karkain_f32x8` | `__m128` / `__m256` (`-mavx` auto-appended) |
| `[2]f64` / `[4]f64` | `karkain_f64x2` / `karkain_f64x4` | `__m128d` / `__m256d` (`-mavx` for 4) |
| `[4]i32` / `[8]i32` | `karkain_i32x4` / `karkain_i32x8` | GNU `vector_size` (int) |
| `[2]i64` / `[4]i64` | `karkain_i64x2` / `karkain_i64x4` | GNU `vector_size` (int) |

Builtins (lower to portable `karkain_simd_*` C helpers using GNU vector
operators; integer mul/div and `@simd_sum` reduce lane-wise):

| Builtin | Meaning |
|---------|---------|
| `@simd_splat(x, n)` | broadcast scalar `x` into `n` lanes of an elementwise vector |
| `@simd_add(a, b)` / `@simd_sub(a, b)` / `@simd_mul(a, b)` / `@simd_div(a, b)` | elementwise lane arithmetic |
| `@simd_sum(v)` | reduce a lane vector to a scalar value (f32/f64 → float, i32/i64 → int) |
| `@simd_load` / `@simd_store` | Phase 70 SSE memory round-trip (legacy) |

Lane vectors are local-declaration and operand values; scalar-only programs
keep the Phase 70 behavior unchanged. Full parity of the self-hosted (`kcc`)
engine for these builtins is post-106 (its parser already accepts `@simd_*`).

---

## 7. Heterogeneous Backends

### 7.1 Compiler pipeline ✅

```
.kark → lexer → parser (AST) → SSA IR → optimizer → verifier → C23 → GCC/Clang/MSVC → binary
```

- **Primary path (SSA):** `pkg/ir/ssa` — block-param CFG (no phis), variable
  memory cells, ops `{Const, BinOp, UnOp, Call, CallVoid, Br, Jmp, Ret,
  IndexGet, IndexSet, Print, RawC, OpLoad, OpStore}`.
- **Fallback path:** legacy direct AST → C (`pkg/codegen/codegen.go`) used when
  SSA lowering fails (safety net).
- Verified by `pkg/ir/ssa/verify.go`.

### 7.2 GPU kernel → WGSL/OpenCL/SPIR-V 📝

- `kernel` functions, `global_id`, `barrier` emit through
  `pkg/codegen/{wgsl,gpu,spirv}.go`.
- Host launcher auto-generation via `gpu_host.go`.
- Tensor ops emit to WGSL (`tensor_wgsl.go`).

### 7.3 Quantum → OpenQASM 3 / QIR 📝

- Bare gate syntax: `H q[0]`, `CNOT q[0], q[1]`, `Rx(θ) q[2]`
- Emitters: `pkg/codegen/{qasm,qir,openpulse}.go`
- Safety analysis: `pkg/sema/quantum.go` (no-cloning theorem, measurement
  collapse, gate-after-measurement).
- Noise simulation, error correction, distribution planner present in sema.

### 7.4 Actor distributed concurrency 📝

- `actor`/`spawn`/`receive`/`channel`/`send` (phases 16/37), runtime
  `pkg/runtime/actor_system.go`.
- `join(task)` waits for completion and returns the task's value.
- `cancel(task)` returns `true` on the first accepted cancellation request and
  `false` for a completed, already-cancelled or non-task handle, so repeated
  calls are safe. A queued task never runs and joins as `-4`
  (`KARKAIN_TASK_CANCELLED`). A running task is **not** preempted: the request
  is cooperative state the program may observe, and the running body's result
  stands. Implementation: one atomic request flag per task, no scheduler
  redesign.
- v1.2.45 package 1: `@atomic_load/store/fetch_add/fetch_sub/exchange/cas`
  are a C23-only surface on both engines, emitting C11 stdatomic calls with
  identical memory-order spelling (default `seq_cst`). Native targets refuse
  with `error[K145]` naming `atomic`; gate `TestPhaseV1245A_`.
- v1.2.50: the first argument of every `@atomic_*` operation is an int naming
  one of **64 bounded shared cells** (`idx % 64`), and each operation returns
  an int `Value` (a `store` returns `0`). Programs using atomics therefore
  compile and execute; executed litmus goldens are gated by `TestPhaseV1250_`.
- `join_timeout(task, ms)` returns `true` when the task completed within the
  budget and `false` on timeout. A timeout **does not cancel** the task, which
  keeps running and stays joinable; `0` is a non-blocking completion check;
  negative timeouts and non-task handles are rejected safely. Timing uses a
  monotonic deadline recomputed each wait iteration, so there is no busy-wait.
- Both task-control builtins are available on the Go and kcc engines and are
  gated by `pkg/cli/phase_p02_task_cancel_test.go`.

### 7.5 Coroutine / green-thread scheduler 🟡

- `co` declarations, `async`/`await`/`yield`, channels, `select`, `gospawn`
  (Phase 38), runtime `pkg/runtime/coroutine.go`.

---

## 8. Macros & Metaprogramming 🟡

| Form | Syntax | Notes |
|------|--------|-------|
| Macro declaration | `macro name(params) { ... }` | Hygienic |
| Macro expansion | `name(args)` | Via `macro.go` expander |
| Quote | `` \(`quote expr`) `` | |
| Unquote | `unquote expr` | |
| Comptime | `comptime var x = ...` / `comptime { ... }` | Compile-time evaluation |
| Reflect | `reflect` on type | |
| Derive | `derive(Trait)` | |
| Tag | `tag` | Field/type tags |

GPU kernel auto-generics (Phase 26) and tensor autodiff
(`pkg/sema/autodiff.go`) extend metaprogramming.

---

## 9. Generics & Traits

| Feature | Status | Syntax |
|---------|--------|--------|
| Monomorphized generic functions | Stable | `func id[T](x)` + `id[int](v)` — both engines (146C) |
| Monomorphized generic structs | Stable | `type Point[T] struct { ... }` + `Point[int]{...}` — both engines (146C) |
| Trait declarations / impls | Planned | syntax stubs only; no dispatch (146 non-goal) |
| Constraint annotations (`T: Numeric`) | Partial | parse and store; unchecked in v1 |
| Explicit type arguments | Stable | square brackets `f[int]`; no inference (146A) |
| K115 misuse diagnostics | Stable | bare/arity errors both engines; `explain K115` |

Instantiation is monomorphic (compile-time per concrete type argument).

---

## 10. Package Manager (KPM) ✅

`karkain pkg ...` subcommands (all in the single `karkain.exe` binary):

- Project: `init`, `add`, `remove`, `update`, `upgrade`, `fetch`, `deps`
- Registry: `search`, `info`, `publish`, `login`, `logout`, `whoami`
- Security: `audit`, `audit --licenses`, `verify`
- Cache: `cache list`, `cache clean`, `cache clean --stale`, `cache path`
- Workspace: `workspace init`, `workspace add`, `workspace build`, `workspace test`

### 10.1 Manifest `karkain.toml`

```toml
[package]
name = "my-project"
version = "1.0.0"
author = "Name"
description = "..."
license = "MIT"

[dependencies]
math = { version = "^1.0.0", source = "registry" }

[features]
default = ["std"]
```

### 10.2 Version syntax (semver) ✅

`1.2.3` exact · `^1.2.3` compatible · `~1.2.3` patch · `>=1.0 <2.0` range ·
`1.2.x` wildcard · `*` any.

Lock file `karkain.lock`, SHA-256 integrity checks (`pkg/pm/integrity.go`),
auth token at `~/.karkain/auth.json`. Registry endpoint:
`https://registry.karkain.dev` (override `KARKAIN_REGISTRY`).

---

## 11. C Interop ✅

```
import { <raw C code> }
```

C import blocks are embedded verbatim and emitted into generated C. Native C
function calls use the `C.` prefix (`C.sqrt(...)`). FFI package
(`pkg/sema/ffi.go`, `pkg/codegen/native.go`) provides binding generation.

---

## 12. Compiler Diagnostics & Tooling

| Tool | Status | Notes |
|------|--------|-------|
| `run` | ✅ | Compile & execute |
| `build` | ✅ | Native executable |
| `transpile` | ✅ | Emit C (keeps `.c`) |
| `check` | ✅ | Parse + semantic validation |
| `test` | ✅ | Discover/run `*_test.kark` |
| `lsp` | ✅ | LSP over stdio (`pkg/lsp`): diagnostics, semantic tokens, hover, definition, completion (Phase 136) |
| `jit` | 🟡 | `pkg/jit` JIT/FFI |
| Debug mode | ✅ | `-g` emits `#line` + `-line N "file.kark"` directives; native pipeline emits DWARF 4 sections `.debug_info`/`.debug_abbrev`/`.debug_str`/`.debug_line` (`pkg/codegen/dwarf.go` + self-hosted `dwarf_parse.go` reader) |
| Verbose | ✅ | `--verbose` pipeline logging |
| Targets | 🟡 | C23 (all hosts), native x86-64 (Windows PE, Linux ELF, macOS Mach-O), wasm32-wasi (compile-only); see `docs/source/targets/host-targets.rst` |

---

## 13. Known Gaps & Non-conformances

| Area | Gap | Tracking |
|------|-----|----------|
| Self-hosted compiler | `self_host_parser_test.kark` (retired in 1.0 cleanup); `src/compiler/*.kark` now complete (99+ gates) | Phase 88 → 99+ |
| Enum payload variants | Payloads are recorded but semantically dropped at construction (the tag is observable); payload destructuring in match patterns is not part of the language | Phase 123 |
| Struct codegen | Certain codegen paths incomplete | BUG-1 |
| Option/Result match arms | Codegen edge cases | BUG-2 |
| Index assignment | Specific patterns | BUG-3 |
| GPU/quantum backends | Parsers exist; full emitters not conformance-tested | Phases 58-59 |
| Concurrency stdlib | Actor/coroutine runtimes partial | Phases 57, 63 |
| wasm32-wasi | Compile-only, no runtime execution | — |

| Capability summary | See section 14 (Language Foundation) | Phase 102-F |

---

## 14. Capability Summary (Language Foundation)

Status legend: **Y** = works identically on both engines (Go front end and the
self-hosted `kcc` engine); **N** = not supported on either engine (kept out of
the foundation corpus; parity preserved). Golden-output corpus:
`examples/language_foundation/` (13 targets incl. `modules/` and `application/`),
gated by `pkg/cli/phase102_foundation_test.go`.

| Capability | Status | Notes |
|------------|--------|-------|
| Variables, `let`/`var` | Y | int/float/bool/string scalar typing |
| Literals & arithmetic | Y | `+ - * / %`, precedence, comparisons |
| Functions & returns | Y | params, named returns, multiple call sites |
| Recursion | Y | factorial / fibonacci / fib-sum probes |
| Arrays | Y | literal, `push`/`pop`/`get`/`set`, length, index assign |
| Strings | Y | concat, index, length, prefix check |
| `if` / `elif` / `else` | Y | incl. unparenthesized condition |
| Loops | Y | `while`; C-style `for` with empty init; `for (let i = ...)` |
| `match` | Y | int and string discriminants, enum-variant arms, wildcard arm |
| Enums (ADT) | Y | `enum Name { A, B(int) }`; `EnumName.Variant` construction, equality, tag-only match arms; kcc checker K106/K113 (Phase 123) |
| Maps | Y | literal, get/set/has, default-value semantics |
| Structs | Y | `type T struct { ... }`, `,` and `;` field separators |
| Records as methods | Y | record-as-first-argument idiom (no receiver syntax) |
| Multi-file modules | Y | sibling assembly in one directory; qualified access `math.twice(21)` (Phase 103) |
| Application layout | Y | parts of a project across files call each other |
| Module `import` (sibling) | Y | `import math` qualifies calls within an assembly unit (Phase 103); no external package import |
| Visibility (`public`) | Y | `public func/type/enum`; private cross-module calls rejected, exit 3 (Phase 103) |
| Runtime error diagnostics | Y | div/mod-by-zero, array/string OOB (Phase 100) |
| Stack traces on runtime error | Y | identical frames on both engines (Phase 101) |
| Multi-error reporting | Y | ALL recoverable parse + resolve diagnostics in one invocation, exit 3, on both engine paths (Phase 105) |
| HTTPS / TLS (C23 path) | Y | `https_request(method, host, port, path, body, verify)` builtin + `std.http` `https_get`/`https_post` on both engines; WinHTTP/Schannel on Windows, OpenSSL on POSIX; `verify=1` validates chain and hostname, `verify=0` disables cert checks for loopback tests only; native/WASM have no sockets (v1.2.17) |
| Concurrent HTTP server (C23 path) | Y | `std.http` `http_serve_echo(host, port)` accepts in a loop and `spawn`s the named `http_echo_worker` per connection; both engines; native/WASM excluded by the socket/concurrency boundaries (v1.2.18) |
| OS metrics / process enumeration (C23 path) | Y | `std.os` wrappers over `os_*` builtins: current PID, CPU count, total/available memory, monotonic uptime and a sorted 64-entry `"pid:name"` process list containing self; both engines; native/WASM excluded (v1.2.19) |
| Portable OS/process control (C23 path) | Y | `std.env` `env_get/set/unset/has/path/temp_dir`, `std.filesystem` `fs_exists/is_dir/stat_size/stat_mtime/mkdir/remove` and `std.process` `proc_spawn_pid/kill_pid/wait_pid` wrappers over internal `osctl_*` builtins; both engines; native/WASM excluded (v1.2.34) |
| JSON DOM (C23 path) | Y | `std.json` `json_dom_*` wrappers over `json_*` builtins: recursive parse to a Value tree, type inspection, dotted/indexed path query, escaped serialization and deterministic error strings; both engines; native/WASM excluded (v1.2.20) |
| UDP / WebSocket (C23 path) | Y | `std.net` `udp_*` wrappers send/receive datagrams; `std.http` `ws_connect`/`ws_send`/`ws_recv` perform RFC 6455 handshake and masked text frames over `ws://`; both engines; native/WASM excluded (v1.2.21) |
| Real SQLite driver (C23 path) | Y | `std.db` `db_sqlite_*` wrappers over vendored SQLite 3.46.1: open in-memory/file DB, exec SQL, query arrays of rows, close, deterministic errors; both engines; native/WASM excluded (v1.2.22) |
| Incremental build | Y | `karkain build --incremental` dependency-aware content cache; `karkain clean` purges (Phase 105) |
| `float64()` / `bool()` / `string()` casts | N | not accepted by either engine |
| Closures / `fn` codegen | Y | `let f = fn(...)` lambdas incl. captures, siblings, nested, optional return type, capture MUTATION (Phase 130); byte-identical on both engines (pinned `examples/01-fundamentals/15_closures.kark` + `examples/closures/`) ; first-class fn values and higher-order calls shipped in Phase 133 |
| `const` declarations | Y | Phase 112: immutable bindings with K113 reassignment rejection; v1.2.43 B1: integer const expressions (literals, earlier const refs, unary `-`, `+/-/*`) fold at compile time on both engines to `make_int(N)` (SPEC §3.2) |
| `let mut` / `var` bindings | Y | v1.2.43 B2: `let mut` accepted on both engines; `var` is a deprecated alias for `let mut`; plain `let` stays mutable this release (D-3). Binding-level mutability only (D-5); no mutable public exports (D-6). Deprecation *warnings* and plain-`let` immutability enforcement are deferred — see `docs/source/language/mutability.rst` |
| Structured type values | Y | v1.2.43 D4: the Go front end uses `sema.Type` and kcc uses an equivalent `[kind, name, elem]` value; `primitiveTag` derives from it, so canonical `float64` and its aliases are handled identically. Closes a measured gap where kcc accepted `float64 x = "hi"`. Full inference, generics and user-visible `Type` expressions remain deferred |
| `move(x)` | Y | v1.2.44 slices 1–2: accepted on both engines and lowered to its operand with zero runtime cost; use-after-move (`use of moved value: 'x'`) and double-move (`cannot move 'x' — already moved`) are rejected on both engines (K003 on kcc, borrow-check diagnostic on Go) |
| User `import` | N | deferred; sibling/module assembly only |
| Visibility rules | Y | `public` on func/type/enum; private cross-module calls rejected (Phase 103; SPEC §15) |

---

## 15. Module System v2 (Core) — Phase 103

Multi-file programs are compiled as a single assembly unit (sibling files in
one directory, dependency files first, root file last). Within a unit,
files form modules by name and calls resolve through the module contract.

### 15.1 `public` export modifier

`public` may prefix `func`, `type`, or `enum` declarations. It is the gate for
cross-module access: a declaration without `public` is private to its file and
cannot be called by another module.

```
# math.kark
public func twice(x int) int { return x * 2 }
func secret(x int) int { return x * 3 }   # private

# main.kark
import math
func main() {
    println(math.twice(21))     # 42
}
```

`public` before `let`/`var` is a parse error on both engines (only
func/type/enum are exportable in the Core phase). Stdlib files are exempt from
the private rule: stdlib functions are framework API surface. Phase 109
(Standard Library v2) ships the importable `std.*` modules without physical
`public` markers — the exemption is retained and physical markers are deferred
to a future stdlib hardening phase.

### 15.2 Qualified calls

`module.function(args)` — in expression and statement position — binds to the
named module's public export. The self-hosted engine lowers qualified calls to
the same flat user-function symbol as bare calls; record-idiom receiver calls
(`acc.deposit(10)`) use the same AST shape and are interchangeable in codegen.
`C.*` remains reserved for C interop (dotted, not module-resolved).

### 15.3 Diagnostics (exit 3)

| Condition | Diagnostic |
|-----------|------------|
| caller lacks `import module` | `module 'm' is not imported; add 'import m'` |
| qualifier is not a unit file | `module 'm' is not part of the compile unit` |
| undefined function | `function 'x' is not defined` |
| wrong module | `function 'x' is not exported by module 'm' (defined in '...')` |
| private | `function 'x' in module 'm' is private and cannot be called by another module` |
| collision | existing flat-unit duplicate-definition diagnostic |

### 15.4 Deferred to Module System v2.1

Re-exports (`import math.expose ...`), aliasing (`import math as m`),
`public let/var` value exports, and cross-module qualified *construction* of
private types (parsing records `.Public` on struct/enum; check stays
conservative in Core).

---

## 16. Memory Safety Model (Draft — v1.3.0)

> **Status:** Draft. This section defines the memory safety model that Karkain
> will implement in v1.3.0. Until it reaches **Implemented & tested**, no memory
> safety guarantees are provided by the language. See
> `docs/architecture/V1.3-LANGUAGE-AND-COMPILER-CONTRACT.md` section 3 and
> `docs/audit/KARKAIN-V1.3.0-ENGINEERING-REQUIREMENTS.md` objective 1.

### 16.1 Ownership model (planned)

Every allocated value has exactly one owner. Ownership transfers on assignment,
function call, and return. The owner is responsible for deallocation.

- **Owned values:** Heap-allocated values (`alloc`, containers, strings from
  concatenation) have a single owner.
- **Copy types:** Primitive types (`int`, `float`, `bool`) are implicitly
  copied. Ownership does not transfer.
- **Move types:** Allocated values move on assignment. The source becomes
  invalid after the move.
- **Borrowed values:** A borrow (`&T` shared, `&mut T` exclusive) grants
  temporary access without transferring ownership.

### 16.2 Borrow checking (planned)

- **Shared borrow (`&T`):** Multiple concurrent shared borrows allowed.
- **Exclusive borrow (`&mut T`):** Only one exclusive borrow at a time; no
  concurrent shared borrows.
- **Borrow scope:** A borrow must not outlive the data it references.
- **Cross-function:** Borrows may be passed to functions; the callee's lifetime
  is bounded by the caller's.
- **Unsafe boundary:** `unsafe { ... }` blocks bypass borrow checking. The
  programmer assumes responsibility for memory safety within unsafe blocks.

### 16.3 Lifetime analysis (partial — Phase 1.2)

**Implemented (Go checker):**
- `return &local` and `return &mut local` are rejected when `local` is a
  non-parameter, non-escaping binding. Error: `cannot return reference to
  local variable '<name>' — the reference would outlive the data it points at`.
- Intermediate bindings (`let r = &x; return r`) are tracked via
  `borrowsFrom` and rejected when `x` is a non-escaping local.
- Parameters and escaping (heap-backed) values are exempt.

**Not implemented:**
- Lifetime tracking through struct fields or array elements.
- Cross-function lifetime propagation (borrow passed to function and stored).
- Self-hosted checker parity (the self-hosted parser does not produce a
  distinct Borrow node; lifetime checks run on the Go side only).

**Planned:**
- References cannot outlive their data.
- Stack-allocated values are invalidated when their scope ends.
- Heap-allocated values are invalidated on deallocation.
- The compiler rejects programs where a reference could outlive its data
  (compile-time where provable; runtime check otherwise).

### 16.4 Bounds safety

- **Array index:** Runtime check; out-of-bounds produces
  `runtime error: index out of range at <file>:<line>` (C23 path) or `Int3`
  trap (native target).
- **String index:** Same as array index.
- **Slice bounds:** Same as array index.
- **Static proof:** Where the index is a compile-time constant, the compiler
  may reject OOB access at compile time.

### 16.5 Initialization safety (planned)

- Reading an uninitialized variable is a compile-time error where provable.
- Struct fields must be fully initialized before use.
- Array elements must be initialized before read (or default-initialized).

### 16.6 Type safety

- **No invalid casts:** `int` → `float` and `float` → `int` are explicit;
  no implicit narrowing.
- **No layout violations:** Struct field access is bounds-checked against the
  declared layout.
- **No type confusion:** Tagged unions (where used) carry their tag; untagged
  reinterpretation requires `unsafe`.

### 16.7 Concurrency safety (planned)

- Shared mutable state across tasks requires synchronization (channels, actors).
- Data races in safe code are compile-time errors (planned).
- `unsafe` blocks may bypass concurrency checks.

### 16.8 Unsafe boundary

- `unsafe { ... }` blocks may perform raw pointer arithmetic, unchecked
  casts, and direct memory access.
- Operations inside `unsafe` are not checked by the compiler.
- The programmer assumes full responsibility for memory and concurrency safety.
- `unsafe` code must be explicitly marked and auditable.

### 16.9 Current status (v1.2.0)

| Feature | Status |
|---------|--------|
| Bounds checking (array/string index) | Implemented & tested |
| Checked arithmetic (div/mod by zero) | Implemented & tested |
| Stack traces on runtime error | Implemented & tested |
| Ownership model | Declared only |
| Borrow checking | Declared only |
| Lifetime analysis | Declared only |
| Initialization safety | Declared only |
| Concurrency safety (data races) | Declared only |
| `unsafe` blocks | Declared only |

---

## Appendix A: Keyword Reference Table

| Keyword | Token | Domain |
|---------|-------|--------|
| `func` / `fn` | FUNC / FN | functions, lambdas |
| `print` / `println` | PRINT | output |
| `let` / `var` | LET / VAR | variables |
| `return` | RETURN | control |
| `if` / `else` | IF / ELSE | control |
| `while` / `for` / `in` | WHILE / FOR / IN | loops |
| `break` / `continue` | BREAK / CONTINUE | loops |
| `match` | MATCH | ADT |
| `import` | IMPORT | module import (`import math`, `import std.x`) and C interop blocks (`import "C" { ... }`) |
| `struct` / `type` / `enum` | STRUCT / TYPE / ENUM | types |
| `bool` / `bigint` / `bigfloat` | BOOL / BIGINT / BIGFLOAT | types |
| `true` / `false` | TRUE / FALSE | literals |
| `alloc` / `free` / `addr` | ALLOC / FREE / ADDR | memory |
| `matrix` | MATRIX | matrix |
| `mut` / `raw` / `move` | MUT / RAW / MOVE | memory safety |
| `linear` / `packed` | LINEAR / PACKED | type modifiers |
| `Some` / `None` / `Ok` / `Err` | SOME / NONE / OK / ERR | Option/Result |
| `macro` / `quote` / `unquote` / `comptime` | MACRO / QUOTE / UNQUOTE / COMPTIME | meta |
| `kernel` / `device` / `global_id` / `barrier` | KERNEL / DEVICE / GLOBAL_ID / BARRIER | GPU |
| `qreg` / `gate` / `measure` | QREG / GATE / MEASURE | quantum |
| `actor` / `spawn` / `receive` / `channel` / `send` | ACTOR / SPAWN / RECEIVE / CHANNEL / SEND | concurrency |

Contextual (not lexer keywords, recognized by parser in context): `simd`,
`derive`, `tag`.

`const` and `public` are also reserved words (see
`docs/source/reference/keywords.rst`); this table predates them.

---

## Appendix B: Pipeline Validation

To verify the spec matches reality, run:

```
go build ./...
go vet ./pkg/... ./cmd/...
go test ./pkg/lexer/... ./pkg/parser/... ./pkg/codegen/... ./pkg/pm/... -count=1
```

and the example corpus through its own verifier (a flat `examples/*.kark` glob
no longer matches the categorized layout):

```
.\scripts\verify-examples.ps1
go test ./pkg/cli -run TestPhase114_ -count=1
```

---

*This is a living document. Sections transition from 📝→🟡→✅ as the compiler
implements them, and conformance tests are added.*
