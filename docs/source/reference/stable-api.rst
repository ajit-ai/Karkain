===========================
Stable API Snapshot (1.2.0)
===========================

This is the authoritative 1.2.0 (Stable) API snapshot — the reference point
for the release-readiness evaluation. A feature belongs to the snapshot only
when a gate test exercises it through the real pipeline on both engines.
Anything not listed here is not part of the stable surface.

.. contents:: Sections
   :local:
   :depth: 1

Scope of the snapshot
=====================

The snapshot records five stable dimensions:

* Stable **syntax** — the language surface.
* Stable **CLI** — commands, options, exit codes.
* Stable **stdlib modules** — importable ``std.*`` modules and their
  backing builtins.
* Stable **diagnostic expectations** — error-code contract and runtime
  error model.
* Stable **target model** — the closed set of ``--target`` values and the
  host matrix.

Stable syntax
=============

.. list-table:: Stable language surface
   :widths: 34 66
   :header-rows: 1

   * - Surface
     - Items
   * - Declarations
     - ``let`` / ``let mut`` / ``var`` variables (``var`` is a deprecated alias
       for ``let mut``; plain ``let`` stays mutable this release), ``const``
       bindings with compile-time integer folding, ``func`` declarations with
       recursion, ``public`` module exports (immutable), ``struct`` (record)
       declarations, ``enum`` declarations, ``import module`` / ``import std.*``.
       Deprecation warnings and plain-``let`` immutability enforcement are
       deliberately deferred (v1.2.43 B2; see :doc:`/language/mutability`).
   * - Control flow
     - ``if`` / ``else``, ``while (cond)``, C-style ``for``,
       ``for-in`` over arrays, ``break`` / ``continue`` / ``return``,
       ``match`` over literals and ``Option``.
   * - Values
     - Integers, floats, booleans, strings, ``None`` / ``Option``, arrays,
       maps, struct values, lambda-free function calls, parenthesized
       expressions, arithmetic/comparison/logical operators.
   * - Concurrency
     - ``spawn`` / ``join`` / ``channel`` / ``actor`` with full ``kcc``
       parity (Phase 137), plus task control on both engines: ``cancel(task)``
       returns ``true`` on the first accepted request (``false`` for a
       completed, already-cancelled or non-task handle) and is cooperative -
       a queued task never runs, a running task is not preempted;
       ``join_timeout(task, ms)`` returns ``true`` if the task completed
       within the budget and ``false`` on timeout, never cancels, leaves the
       task joinable, treats ``0`` as a non-blocking check, rejects negative
       timeouts/foreign handles, and uses a monotonic deadline (no
       busy-wait).
   * - Runtime error model
     - Checked division/modulo by zero and array/string indexing report
       ``runtime error: <kind> at <file>:<line>`` and stack traces on both
       engines.
   * - Entry point
     - The top-level file scope is the entry point; a top-level
       ``func main()`` is an ordinary function unless file-scope code calls
       it (``examples/01-fundamentals/01_hello_world.kark`` calls it).

Full language guidance: :doc:`/language/index`.

Stable CLI
==========

.. list-table:: Stable CLI commands
   :widths: 26 74
   :header-rows: 1

   * - Command
     - Contract
   * - ``kark`` (public command; S1 temporary adapter)
     - Canonical public command for ``--version``, ``check``, ``run``,
       ``build`` and ``test``. In v1.3.0 GA S1 it is the same binary as
       ``karkain``; native toolchain ownership is NOT claimed here.
       ``karkain`` and ``kcc`` remain compatibility aliases.
       Gate: ``TestPhaseV130GA_S1_``.
   * - ``check``
     - Validate syntax + semantics; exit 3 on failure. v1.3.0 GA S2-A:
       validation is orchestrated by native ``src/compiler/kark_cli.kark``
       (``kcc kark-check``); a temporary Go launcher maps the ``[ok]`` verdict
       to the exit code. Gate: ``TestPhaseV130GA_S2_Check_``.
   * - ``build``
     - Compile to a native executable (``-o``, optional ``--target``);
       exit 3 on compile failure. ``--profile dev|release|size`` selects the
       C23 optimization flag (default ``dev``); unknown values are a usage
       error. Gate: ``TestPhaseV1235_``.
       v1.3.0 GA S2-C: a native ``.kark`` build driver is available through
       ``kcc kark-build`` for C-free targets and is directly gated by
       ``TestPhaseV130GA_S2C_``. The public default still uses the temporary Go
       adapter. v1.3.0 GA S3b moves the extra-source/link-flag decision into
       the ``.kark`` driver (``TestPhaseV130GA_S3B_``); C23 linking itself
       remains Go-owned (S3).
   * - ``run``
     - Compile and run in one step. v1.3.0 GA S2-B: orchestrated by native
       ``src/compiler/kark_cli.kark`` via ``kcc kark-run``; arguments after
       ``--`` are available on the native driver gate. **Partially native**:
       the public default remains the temporary Go adapter for the other
       C23 responsibilities. The historical stdout defect (CI run
       ``47744069300``) was in the CLI adapter, not the native driver:
       v1.3.0 GA S3c measured byte-exact parity across all 9 stdlib examples.
       v1.3.0 GA S3b added
       a native extra-source/link-flag model, but the public adapter still
       owns the C23 link. Gate: ``TestPhaseV130GA_S2B_`` (direct
       native driver only). With no explicit ``--target``, the kcc
       engine asks kcc's non-emitting ``native-check`` probe and uses the
       host's native target when the program is supported; otherwise the
       historical C23 path is kept. An explicit target is never changed.
       v1.3.0 GA S3c pins native-driver stdout byte fidelity across the full
       frozen stdlib corpus against the Go engine (``TestPhaseV130GA_S3C_``).
       Gate: ``TestPhaseV1235B_``.
   * - direct ``kcc run <file.kark>``
     - With no explicit ``--target``, the self-hosted compiler lowers the
       program natively when its own driver accepts it, and falls back to
       C23/gcc otherwise. The support verdict comes from the same
       assemble/parse/typecheck/lower pipeline that emits the image, so no
       source is assembled twice and no diagnostic is printed twice. An
       explicit ``--target`` is never rewritten. Gate: ``TestPhaseV1238_``.
   * - ``test``
     - Discover ``*_test.kark`` files, run ``test_*`` functions,
       ``--filter`` substring, exit 4 on failure. v1.3.0 GA S2-D: a native
       ``.kark`` test driver is available through ``kcc kark-test`` and is
       directly gated by ``TestPhaseV130GA_S2D_``. The public default still
       uses the temporary Go adapter (S3).
   * - ``fmt`` / ``lint`` / ``explain`` / ``clean`` / ``target`` / ``config``
     - Formatter (idempotent, ``--check``), full-analysis lint (exit 7),
       numeric error-code help, artifact cleanup, target listing, effective
       configuration.
   * - ``prof``
     - Profile a program (text/json/folded; Go engine).
   * - ``workspace``
     - Multi-member workspace management using dependency order
       (``list``/``build``/``test``/``run``/``graph``/``init``/``add``).
   * - ``pkg`` (local subset)
     - ``init``/``add``/``remove``/``update``/``fetch``/``list``/``tree``
       and cache subcommands; local and workspace sources only — no public
       registry.
   * - ``lsp`` / ``ide``
     - LSP over stdio; machine-readable IDE contract.

Exit-code contract: 0 success, 1 program failure, 2 CLI usage error, 3
compile/type/semantic, 4 test failure, 5 package/dependency, 6
infrastructure (e.g. no usable C compiler), 7 lint findings.

Full CLI reference: :doc:`/tools/cli`.

Stable stdlib modules
=====================

.. list-table:: Stable stdlib (Phase 132 API Freeze)
   :widths: 26 74
   :header-rows: 1

   * - Module
     - Surface
   * - ``std.string``
     - String operations on UTF-8 strings (27 functions).
   * - ``std.collections``
     - Collection helpers (list/map utilities, 24 functions).
   * - ``std.io``
     - Input/output helpers (file read/write, line reading, 11 functions).
   * - ``std.encoding``
     - Hex and Base64 encode/decode (RFC 4648 verified, 7 functions).
   * - ``std.crypto``
     - ``sha256_hex`` / ``sha512_hex`` (NIST FIPS 180 test vectors, 2 functions).
   * - ``std.testing``
     - ``assert`` / ``assert_eq`` / ``assert_ne`` for ``*_test.kark`` (9 functions).
   * - ``std.numerics``
     - Numerical/ML foundation (vector/matrix/tensor ops, 40 functions).
   * - ``std.net``
     - TCP networking plus UDP datagrams (Address/Endpoint/Connection/Listener,
       udp_send_to/udp_send_from/udp_bind_on/udp_recv_from/udp_error; 15 functions).
   * - ``std.kama``
     - KAMA runtime: reference-counted boxes and region arenas
       (11 functions), C23 on both engines; C-free native refuses
       by name. The KAMA planners are analysis-only.
   * - ``std.netaddr``
     - C-free address validation: ``netaddr_valid_port`` (int; all four
       paths) plus ``netaddr_is_digit`` / ``netaddr_is_ipv4`` /
       ``netaddr_valid_host`` (string; C23 on kcc, Go native lowers them).
       All validators return 1/0.
   * - ``std.http``
     - HTTP/1.1 client/server building blocks (Request/Response, 20 functions)
       plus ``https_get`` / ``https_post`` / ``https_last_error`` (C23 TLS,
       v1.2.17; 23 functions total) plus ``http_echo_worker`` /
       ``http_serve_echo`` (v1.2.18; 25 functions total) plus ``ws_connect`` /
       ``ws_send`` / ``ws_recv`` / ``ws_accept_key`` / ``ws_error`` (v1.2.21; 30 total).
   * - ``std.os``
     - OS metrics and process enumeration (7 functions, v1.2.19; C23 path only).
   * - ``std.db``
     - Backend-neutral SQL-text engine (20 functions) plus v1.2.22 SQLite driver:
       ``db_sqlite_open`` / ``db_sqlite_exec`` / ``db_sqlite_query`` /
       ``db_sqlite_close`` / ``db_sqlite_error`` (25 total, C23 path only).
   * - ``std.path``
     - Cross-platform path manipulation (9 functions, increment 155).
   * - ``std.env``
     - Environment variable access (9 functions, increment 155).
   * - ``std.time``
     - Time and date utilities (11 functions, increment 155).
   * - ``std.random``
     - Random number generation (7 functions, increment 155).
   * - ``std.json``
     - JSON field extraction plus v1.2.20 DOM (11 functions): parse, type, path query,
       escaped serialization and deterministic errors; both engines, C23 path only.
   * - ``std.filesystem``
     - File and directory operations (14 functions, increment 155).
   * - ``std.log``
     - Structured logging (6 functions, increment 155).
   * - ``std.config``
     - Configuration management (5 functions, increment 155).
   * - ``std.process``
     - Process management and execution (10 functions, increment 155).
   * - ``std.core``
     - Core helpers: identity, clamp, min/max, sign, range, sum, product (20 functions, increment 156).
   * - ``std.math``
     - Math utilities: abs, sqrt, pow, min/max, clamp, gcd, lcm, factorial (15 functions, increment 156).
   * - ``std.generics``
     - Persistent ``Stack[T]`` / ``Queue[T]`` over plain arrays (12
       functions; new in Phase 146, both engines since Phase 146C).
       v1.3.0 item 9 adds ``Deque[T]`` (front/back push/pop, front/back
       reads, len/is_empty) and ``Set[T]`` (contains/add/remove/len/
       values), both persistent and both-engine gated.

Full stdlib reference: :doc:`/stdlib/index`.

Stable module-resolution control
================================

``KARKAIN_STDLIB`` selects the standard-library root explicitly. When it is
unset, both engines locate ``stdlib/`` by walking up from an absolute form of
the entry source path, so a relative path such as ``.\05_frequency_count.kark``
resolves the same modules as an absolute path. An installed layout may also
place ``stdlib/`` beside the ``karkain`` executable; the installers do this.
The canonical ``std.string`` module is the marker, so a demonstration
``examples/stdlib`` directory cannot shadow the real library. Gate:
``TestPhaseP0_ModuleResolutionReliability``.

Stable kcc cache controls
=========================

The persistent kcc artifact cache (v1.2.37) accepts two host-level controls:
``KARKAIN_KCC_CACHE=0`` disables cache reads and writes, and
``KARKAIN_KCC_CACHE_DIR`` selects a different cache root. Neither changes the
language surface or emitted program behaviour. Cache entries record ``kcc``
provenance, an artifact SHA-256 and a structural container-magic check.
Since TASK 2E, NATIVE final-artifact cache decisions, identity, metadata and
restoration are owned by ``src/compiler/kark_cli.kark:karkPublicBuild``; the
Go CLI only supplies argv and maps ``[kark-exit] N``. The C23 final-artifact
cache and the standalone ``kccCache*`` helpers remain as the temporary adapter /
compatibility API. Gates: ``TestPhaseV130E_``, ``TestPhaseV1237_``,
``TestPhaseV130D_``. See ``docs/audit/V1.2.37-KCC-CACHE-BASELINE.md`` and
``docs/audit/V1.3.0-TASK2E-NATIVE-INCREMENTAL-OWNERSHIP.md``.

``sha256_bytes(array)`` and ``sha256_file(path)`` are both-engine builtins
returning the lowercase SHA-256 hex digest of exact byte arrays and of a
binary file streamed in constant memory. They are the identity primitives
used by the native cache to hash compiler binaries containing NUL bytes,
matching Go's ``sha256.Sum256`` over the same bytes. Gate:
``TestPhaseV130E_``.

Stable file builtins
====================

``writeBytes(path, array)`` writes one raw byte per array element and returns
``1`` on success, ``0`` otherwise. Unlike ``writeToFile`` (which uses
``fputs``), it does not stop at a NUL byte, so it can write a native image.
It is registered on both engines; gate: ``TestPhaseA1_``. See
``docs/audit/A1-NATIVE-BUILD-RUN-BASELINE.md``.

Stable separate-compilation commands
====================================

``kcc build <file.kark> --target native-* --kobj [--output <path>]`` emits a
relocatable KOBJ v1 object instead of a container image. A KOBJ is ONE
translation unit: sibling ``.kark`` files are not assembled into it, and a
``main`` function is not required. Undefined calls become external symbols;
the linker is the authority for whether they resolve.

``kark build --incremental --target native-*`` (kcc engine) compiles each
project unit to a content-addressed KOBJ in the incremental cache directory
and links the objects with kcc. An unchanged unit is replayed, a changed unit
is rebuilt, and a corrupt cache entry is invalidated. Since TASK 2E the unit
enumeration, source/compiler/flags identity, KOBJ cache metadata, failure
recovery and in-process linking are all owned by
``kcc kark-incremental`` in ``src/compiler/kark_cli.kark``; the Go CLI only
passes argv and maps ``[kark-exit] N``. No gcc, C23 or Go backend produces the
object or the image. The Go engine keeps its historical "not supported with
--incremental" refusal for native targets. Gates: ``TestPhaseV130E_``,
``TestPhaseV1241Inc_``. See
``docs/audit/V1.3.0-TASK2E-NATIVE-INCREMENTAL-OWNERSHIP.md``.

``kcc link <obj1.kobj> [obj2.kobj ...] [-o <path>] [--target native-*]`` links
those objects into a native executable. Symbols are resolved across all
objects, PCREL32 and ADDR64 relocations are applied, and rodata/arena patch
lists are handed to the normal PE or ELF container writer. No gcc, C23 or Go
backend is involved. Windows and Linux executables are produced; Mach-O
linking is refused explicitly (a PIE needs rebase opcodes). Refusals exit
non-zero. Gate: ``TestPhaseV1243_``. See
``docs/audit/V1.2.42-MULTIMODULE-KOBJ-LINK.md``.

Stable OS/process control (C23 path)
====================================

``std.env``, ``std.filesystem`` and ``std.process`` expose portable OS control
on the C23 path on both engines through internal ``osctl_*`` builtins:
environment get/set/unset/args, filesystem existence/type/size/mtime/mkdir/
remove, process spawn/kill/wait, and (v1.2.34 follow-up) signal
ignore/default/raise for SIGINT 2 and SIGTERM 15. The public stdlib names are
unchanged; native refuses them with ``error[K145]`` and WASM with
``error[K108]``. Gates: ``TestPhaseV1234_``, ``TestPhaseV1234S_`` and
``TestOSCtlKarkFresh``. See ``docs/audit/V1.2.34-TAKEOVER-BASELINE.md`` and
``docs/audit/V1.2.34-SIGNALS-BASELINE.md``.

Dynamic library loading is **not** a stable API on any target: there is no
``dlopen``/``dlsym`` builtin, native images have no loader, and the ``pkg/jit``
registry is a simulation only. ``import "C"`` syntax is accepted, but a typed
C call is not proven to link. Decision and gate:
``docs/audit/V1.2.34-DYNLIB-BOUNDARY.md``, ``TestPhaseV1234D_``.

kcc-owned package manager slice
===============================

``kark pkg deps`` routes to the self-hosted engine when
``KARKAIN_ENGINE=kcc``; ``src/compiler/main.kark`` parses ``karkain.toml`` and
prints a deterministic ``NAME VERSION SOURCE`` listing or ``No dependencies``.
The Go engine prints the same lines. ``--tree``, ``--outdated`` and all other
package commands remain Go-owned. Gate ``TestPhaseV130P_``; audit
``docs/audit/V1.3.0-KCC-PM-DEPS.md``.

Stable diagnostic expectations
==============================

* ``error[K...]`` numeric codes on the front end; ``kark explain <code>``
  documents each code (K001–K008, K100, K101–K116, K145, K160, including K114 escape
  rejection, K115 generic-arity/misuse, and K116 engine-capability refusal).
* ``K003`` is the numeric form of the borrow-check class. Since v1.2.44 slice 2
  the self-hosted checker emits it for ``use of moved value: '<name>'`` and
  ``cannot move '<name>' — already moved``; the Go front end reports the same
  phrases through its borrow checker. Both reject with exit 3. Gate:
  ``TestPhaseV1244B_``.
* ``K160`` carries ``linear type variable '<name>' of type '<T>'`` on both
  engines since v1.2.44 slice 3; a single ``move(x)`` consumes a linear binding
  exactly once and is accepted by both. Gate: ``TestPhaseV1244C_``.
* ``K116`` was the engine-capability refusal used when a native target was
  requested under an engine that did not own it. It remains a registered
  diagnostic code for tooling compatibility, but **no current target refuses
  with K116**: kcc owns all three C-free x86-64 targets
  (``native-x86_64-linux`` / ``-windows`` / ``-macos``) through the same
  KIR-driven native driver, and the Go engine is the reference oracle. The
  earlier statement that kcc owns only C23 is obsolete (Phase 151D, A1 and
  Phase B). See ``docs/audit/A1-NATIVE-BUILD-RUN-BASELINE.md`` and
  ``docs/architecture/V1.3-LANGUAGE-AND-COMPILER-CONTRACT.md``.
* A C-style ``for`` binding read after the loop is a name-resolution error on
  both engines: ``error[K002]`` (Go) / ``error[K102]`` (kcc). ``for-in``,
  ``while``, ``if`` and ``Block`` declarations remain visible afterwards.
  Gate: ``TestPhaseForScope_``; see ``docs/audit/FOR-SCOPE-CORRECTIVE.md``.
* ``kark check --format=json`` emits the ``karkain-diagnostics-v1`` JSON
  contract.
* ``@atomic_*`` (``load``, ``store``, ``fetch_add``, ``fetch_sub``,
  ``exchange``, ``cas``) is a C23-only surface on both engines since v1.2.45
  package 1. The trailing ordering string is optional (default ``seq_cst``).
  Since **v1.2.50** the first argument is an int naming one of **64 bounded
  shared cells** (``idx % 64``) and every operation returns an int ``Value``,
  so atomic programs compile and run. Native targets refuse with
  ``error[K145]`` naming ``atomic``; gates ``TestPhaseV1245A_`` and
  ``TestPhaseV1250_``. Audits:
  ``docs/audit/V1.2.45-ATOMIC-QUALIFICATION.md``,
  ``docs/audit/V1.2.50-ATOMIC-LITMUS.md``.
* Concurrency race model (v1.2.45 package 2): ``join(task)``, channel
  ``send``→``receive``, ``wait_all()`` and actor delivery establish ordering;
  two tasks are unordered merely by being spawned, and unsynchronized shared
  mutable state is an undefined data race. **No race detection** on either
  engine. See :doc:`/language/concurrency` and gate ``TestPhaseV1245B_``.
* Runtime failure model: ``runtime error: <kind> at <file>:<line>`` with a
  ``stack:`` trace, byte-identical on both engines.
* Exit codes above always map to the documented contract, never ad-hoc
  values.

Full diagnostics reference: :doc:`/reference/diagnostics`.

Stable target model
===================

.. list-table:: Target model
   :widths: 30 70
   :header-rows: 1

   * - Item
     - Contract
   * - Legacy aliases
     - ``native`` (host default), ``c23`` (C23 source output),
        ``native-link`` (Phase 84 linker pipeline), ``wasm32-wasi`` (WASM
        module; Go-engine, ``wasmtime``-gated, production candidate with
        WASI exit codes/stderr/``getArgs()``).
   * - Conventional triples
     - ``x86_64-windows``, ``aarch64-windows``, ``x86_64-linux``,
       ``aarch64-linux``, ``riscv64-linux`` (parse + error paths),
       ``x86_64-macos``, ``aarch64-macos``, ``wasm32-wasi`` —
       canonical short triples plus long-form normalization.
   * - Host reporting
     - ``kark target`` prints the host triple, the supported matrix and
       the default.
   * - Cross-compilation
     - ``kark build --target <foreign>`` requires a real cross-linker and
       fails deterministically with a ``ToolchainError`` otherwise; never a
       silent host fallback. ``run --target <foreign>`` is refused with a
       build-only hint.

Full target reference: :doc:`/targets/index`.

Snapshot maintenance
====================

* The snapshot moves only with the 
  :doc:`/status/compatibility` policy: stable-core changes are documented,
  justified and migration-noted.
* After a release-candidate is declared, the snapshot is re-verified and
  published as the RC reference point.
* Every claim here is backed by the gate in ``pkg/cli/phase118_rc_test.go``
  and the regression baselines in :doc:`/status/rc-checklist`.

.. seealso::

   :doc:`/status/scope` — how each item in the snapshot is classified.
   :doc:`/status/compatibility` — the guarantees attached to the snapshot.
   :doc:`/status/beta` — the Beta 1 capability assessment.
   :doc:`/status/rc-checklist` — the readiness checklist that consumes this
   snapshot.

Stdlib API verdicts (v1.2.45 package 3)
=======================================

The machine-readable ledger is
``docs/inventory/stdlib-api-verdicts.json``; gate ``TestPhaseV1245C_`` checks
that every VERIFIED/PARTIAL row names a gate file that exists and contains the
named test. Statuses are **VERIFIED**, **PARTIAL**, **UNVERIFIED** or
**SOURCE ONLY**; an UNVERIFIED or SOURCE ONLY row must carry a reason and must
not claim a gate.

.. list-table:: Stdlib verdict ledger
   :widths: 18 14 68
   :header-rows: 1

   * - Module
     - Status
     - Evidence or reason
   * - ``std.env``
     - VERIFIED
     - ``TestPhaseV1234_OsctlBothEngines``
   * - ``std.process``
     - VERIFIED
     - ``TestPhaseV1234S_SignalControlBothEngines``
   * - ``std.config``
     - VERIFIED
     - ``TestPhaseP0_ModuleResolutionReliability``
   * - ``std.core``
     - VERIFIED
     - ``TestPhaseV1245C_CoreAndMathWitnesses`` (``identity(7)`` -> ``7``)
   * - ``std.math``
     - VERIFIED
     - ``TestPhaseV1245C_CoreAndMathWitnesses`` (``math_gcd(12,18)`` -> ``6``)
   * - ``std.filesystem``
     - VERIFIED
     - ``TestPhaseV1252C_FilesystemImportsAlone`` (v1.2.52c: the module
       imports ``std.env`` itself; the former alone-import failure is closed)
   * - ``std.time``
     - VERIFIED (pure surface)
     - ``TestPhaseV1249_OSStdlibBothEngines`` gates ``time_duration`` /
       ``time_pad2`` on both engines; shell-backed clock functions remain
       host-dependent boundaries
   * - ``std.random``
     - VERIFIED (pure surface)
     - ``TestPhaseV1249_SeededDeterminism`` gates ``random_seeded(seed,n)``
       on both engines; ``random_seed`` (no persistent state) and
       ``random_shuffle`` (identity) remain named defects
   * - ``std.log``
     - VERIFIED (pure surface)
     - ``TestPhaseV1249_OSStdlibBothEngines`` gates ``log_format`` and the
       four level writers; ``log_with_time`` remains host-dependent
   * - ``std.system``
     - VERIFIED (pure surface)
     - ``TestPhaseV1249_OSStdlibBothEngines`` gates ``get_args()`` on both
       engines; shell/host-dependent APIs remain named boundaries
   * - ``std.gpu``
     - SOURCE ONLY
     - not importable on either engine; no runtime backing
   * - ``std.async``
     - SOURCE ONLY
     - not importable on either engine; language-level ``async``/``await`` is
       a separate surface


Native stdlib shim (v1.2.45 package 4)
======================================

v1.3.0 condition 2 slice 1 adds ``str_len``, ``str_trim``, ``str_concat``,
``str_empty`` and ``str_is_empty`` from ``std.string`` to the native shim;
every other ``std.string`` wrapper refuses by name. Gate ``TestPhaseV130S_``; audit
``docs/audit/V1.3.0-NATIVE-STDLIB-STRING.md``.

Four thin stdlib wrappers are available on the C-free native target:
``hex_decode``, ``base64_encode``, ``base64_decode`` (``std.encoding``) and
``sha256`` (``std.crypto``). They lower to the native codec helpers already
gated in v1.2.5a-c / v1.2.6; the wrapper bodies are skipped. ``hex_encode``,
``sha512`` and ``utf8_valid`` refuse by name because no native helper exists.

This is a bounded subset, not full native ``stdlib_v2`` support. Gate
``TestPhaseV1245D_``; audit ``docs/audit/V1.2.45-NATIVE-STDLIB-SHIM.md``.

Native KAMA boundary
--------------------

The C-free native backend executes both direct ``rc_*`` / ``arena_*``
operations and the parameterised ``std.kama`` wrappers from ``.kark`` policy
(``TestPhaseNativeKAMA_`` and ``TestPhaseKAMARuntime_NativeBoundary``). A
runtime size is validated before allocation; a bad value traps and an invalid
literal is refused at compile time with ``error[K145]``. Null RC handles
return ``0`` on every path. No native cycle collector or tracing GC exists.
