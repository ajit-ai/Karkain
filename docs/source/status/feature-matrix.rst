Generics v1 — Feature Matrix
============================

Authoritative per-feature ledger for the Phase 146 generics track
(146A Go engine, 146B stdlib, 146C kcc parity, 146D close-out). Statuses
mirror :doc:`scope`; every row names the gate that proves it. No row may
claim more than its gate demonstrates.

.. list-table:: Generics v1 matrix
   :widths: 28 12 12 48
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Generic functions (explicit ``f[int]``)
     - Stable
     - Go + kcc
     - ``TestPhase146_GenericFuncGoldenGo``,
       ``TestPhase146C_GenericFuncGoldenKCC``,
       ``TestPhase146D_Closeout/FuncStructGoldensBoth``
   * - Generic structs (``Point[int]{...}``)
     - Stable
     - Go + kcc
     - ``TestPhase146_GenericStructGoldenGo``,
       ``TestPhase146C_GenericStructGoldenKCC``
   * - Nested generics (fixpoint instantiation)
     - Stable
     - Go + kcc
     - ``TestPhase146C_NestedGenericKCC``
   * - K115 misuse diagnostics (bare/arity)
     - Stable
     - Go + kcc
     - ``TestPhase146_ArityMismatchRejected``,
       ``TestPhase146_BareGenericRejected``,
       ``TestPhase146C_BareGenericRejectedKCC``,
       ``TestPhase146C_ArityMismatchRejectedKCC``;
       ``kark explain K115``
   * - Index-then-call demotion (Phase 133 preserved)
     - Stable
     - Go + kcc
     - ``TestPhase146_IndexCallDemotion``,
       ``TestPhase146C_IndexCallDemotionKCC``,
       ``TestPhase146D_Closeout/DemotionIdempotence``
   * - ``std.generics`` (``Stack[T]``/``Queue[T]``/``Deque[T]``/``Set[T]``)
     - Stable
     - Go + kcc
     - ``TestPhase146B_GoldensGoEngine``,
       ``TestPhase146B_KccParity``,
       ``TestPhase146C_StdlibGenericsKCC``,
       ``TestPhase146D_Closeout/StdlibParity``,
       ``TestPhaseV130_GenericCollections_BothEngines``
   * - Unknown-generic rejection (never silent)
     - Stable
     - kcc
     - ``TestPhase146C_UnknownGenericCallRejectedKCC``
   * - Compiler self-check through generics
     - Stable
     - kcc
     - ``TestPhase146C_CheckCleanKCC``,
       ``TestPhase146D_Closeout/SelfCheck``
   * - ``explain K115``
     - Stable
     - CLI
     - ``TestPhase146_ExplainK115``
   * - WASM generics lowering
     - Planned
     - —
     - ``TestPhase146_WasmBoundaryStays`` (K108 rejection pinned)
   * - Inference, generic methods, const generics, checked constraints,
       traits dispatch, associated types
     - Planned
     - —
     - 146 non-goals (see ``docs/audit/PHASE-146-BASELINE.md`` §6);
       no gate exists by design

Close-out consolidation: ``TestPhase146D_Closeout`` asserts every Stable
row above in a single invocation.

Concurrency task control (P0.2)
===============================

Task cancellation and timed joins, verified through the real pipeline on
both engines by ``pkg/cli/phase_p02_task_cancel_test.go``. Every row names
the subtest that proves it; nothing here claims preemption, and
``spawn``/``join``/``channel``/``actor`` signatures are unchanged.

.. list-table:: Task control matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``cancel(task)`` - first request returns ``true``; a queued task never
       runs and joins as ``-4``
     - Stable
     - Go + kcc
     - ``TestPhaseP02_D_QueuedCancellation``
   * - ``cancel(task)`` - a running task is cooperative, not preempted; the
       running body's result stands
     - Stable
     - Go + kcc
     - ``TestPhaseP02_E_RunningCancellationCooperative``
   * - ``cancel(task)`` - repeated/completed/non-task handles return
       ``false`` and are safe
     - Stable
     - Go + kcc
     - ``TestPhaseP02_A_NormalCompletion``,
       ``TestPhaseP02_F_RepeatedCancel``
   * - ``join_timeout(task, ms)`` - ``true`` on completion, ``false`` on
       timeout; never cancels; the task stays joinable
     - Stable
     - Go + kcc
     - ``TestPhaseP02_B_TimeoutDoesNotCancel``
   * - ``join_timeout(task, 0)`` - non-blocking completion check
     - Stable
     - Go + kcc
     - ``TestPhaseP02_C_ZeroTimeoutCompleted``
   * - Invalid handles and negative timeouts rejected safely
     - Stable
     - Go + kcc
     - ``TestPhaseP02_G_InvalidHandlesAndArgs``
   * - Existing concurrency semantics preserved (spawn/join grid ``285``;
       channel producer/consumer ``5, 0, 8``)
     - Stable
     - Go + kcc
     - ``TestPhaseP02_H_ExistingConcurrencyGoldens``
   * - Actor regression (valid handler ``6``; invalid handler rejected)
     - Stable
     - Go + kcc
     - ``TestPhaseP02_I_ActorRegression``
   * - Preemptive interruption of a running task
     - Not supported
     - -
     - Not a goal of P0.2: no scheduler redesign and no signal-based
       interruption. Cancelling a running task sets a request the program
       may observe; it never forces a stop.

Native ``sha256_hex`` (v1.2.6)
==============================

The direct runtime builtin ``sha256_hex`` is lowered by the self-hosted
native driver. The contract is the digest value: 64 lowercase hex characters,
with the C runtime's ``strlen`` truncation at the first NUL. Byte-identity
with the Go native helper is not claimed; the gate compares executed stdout.

.. list-table:: Native sha256 matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``sha256_hex(string)`` on ``native-x86_64-windows``
     - Stable
     - kcc native
     - ``TestPhaseV126_ExecutedPEWithExactBytes``
   * - C-backend and Go-native behavioral parity
     - Stable
     - kcc native + Go native + C
     - ``TestPhaseV126_MatchesCBackend``,
       ``TestPhaseV126_MatchesGoNativeBackend``
   * - FIPS-derived K/IV constants present in the emitted image
     - Stable
     - kcc native
     - ``TestPhaseV126_KAndIVConstantsAreInTheImage``
   * - Arity/type/return/nested-codec refusals
     - Stable
     - kcc native
     - ``TestPhaseV126_RefusalsAreByName``
   * - ``import std.crypto`` through the native target
     - Not supported
     - -
     - The qualified native subset has no stdlib runtime; the direct builtin
       is supported, the module wrapper is not yet claimed.

Native ``==``/``!=`` over strings (v1.2.7, NAT-STREQ)
======================================================

String equality in a condition is lowered by the self-hosted native driver.
It compares content (length first, then bytes), not pointers. The string staging
area is reserved program-wide, including inside ``if``/``while``/``for`` bodies,
so a loop's index slot is not clobbered by an equality in its body.

.. list-table:: Native string equality matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``==`` / ``!=`` over strings in a condition
     - Stable
     - kcc native
     - ``TestPhaseV127Streq_ExecutedPEWithExactBytes``
   * - String equality inside a loop body
     - Stable
     - kcc native
     - ``TestPhaseV127Streq_ExecutedPEWithExactBytes``
   * - ``<``, ``<=``, ``>``, ``>=`` over strings
     - Not supported
     - -
     - Refused by name (``string ordering ('<') is not supported``)

Native ``s[a:b]`` string slicing (v1.2.7, NAT-STRSLICE)
========================================================

The view form: the result is ``(s.ptr + a, b - a)`` with no allocation, and
bounds are ``0 <= a <= b <= len`` with a loud ``Int3`` on violation. Present
bounds are integer expressions, not only literals. An absent bound is an EMPTY
node and the emitter substitutes 0 / len(s).

.. list-table:: Native string slice matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``s[a:b]`` (both bounds present)
     - Stable
     - kcc native
     - ``TestPhaseV127Strslice_ExecutedPEWithExactBytes``
   * - ``s[a:]``, ``s[:b]``, ``s[:]``
     - Stable
     - kcc native
     - ``TestPhaseV127Strslice_ExecutedPEWithExactBytes``
   * - Bounds as integer expressions
     - Stable
     - kcc native
     - ``TestPhaseV127Strslice_ExecutedPEWithExactBytes``
   * - Out-of-bounds or negative index
     - Stable
     - kcc native
     - ``TestPhaseV127Strslice_RefusalsAreByName``
   * - Slice of an integer
     - Not supported
     - -
     - Refused by name (``a string slice target must be a string``)
   * - Chained slicing
     - Not supported
     - -
     - Refused by name (``chained string slicing is not lowered``)

Native checked ``/`` and ``%`` (NAT-DIV-RUNTIME)
================================================

Integer division and remainder are lowered by the self-hosted native driver for
both a literal divisor and a RUNTIME divisor. A runtime divisor is guarded: a
zero divisor is a source-located runtime error (``integer division by zero`` /
``integer modulo by zero``), never a hardware fault or a silent value. The
minimum integer divided by ``-1`` is reported as ``integer division overflow``;
the corresponding remainder is 0. The C23 route is undefined behaviour for the
minimum-integer quotient and traps on x86, so the native route is the defined
one -- the single deliberate deviation, documented rather than hidden.

.. list-table:: Native division matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``/`` and ``%`` with a literal divisor
     - Stable
     - kcc native
     - ``TestPhaseNATDivRuntime_LiteralDivisorRegression``
   * - ``/`` and ``%`` with a runtime divisor
     - Stable
     - kcc native
     - ``TestPhaseNATDivRuntime_ProgramsExecuteWithExactBytes``,
       ``TestPhaseNATDivRuntime_MatchesTheCBackend``
   * - Zero divisor
     - Stable (runtime error)
     - kcc native
     - ``TestPhaseNATDivRuntime_ZeroDivisorIsARuntimeError``
   * - Minimum integer ``/ -1`` (reported) and ``% -1`` (0)
     - Stable
     - kcc native
     - ``TestPhaseNATDivRuntime_MinimumIntegerIsHandled``
   * - Every native container validated
     - Stable
     - kcc native (ELF/PE/Mach-O); execution is host-only
     - ``TestPhaseNATDivRuntime_EveryNativeTargetEmitsAValidImage``

Native file write (KP-0)
========================

``writeFile(path, data)`` and the kcc-only ``os_file_write(path, data)`` are
lowered by the self-hosted native driver on all three native targets. On
POSIX the write is ``openat`` -> ``write`` -> ``close``; on Windows it is
``CreateFileA`` -> ``WriteFile`` -> ``CloseHandle`` through the PE kernel32
bootstrap, which now publishes five imports instead of three. Karkain strings
carry a length and no terminator, so the path is copied into a NUL-terminated
scratch buffer first -- a measured defect fix, not a refinement.

.. list-table:: Native file-write matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``writeFile(path, data)`` reports ``1`` and writes the exact bytes
     - Stable
     - kcc native (host execution)
     - ``TestPhaseKP0_FileWriteExecutesAndTheFileIsExact``
   * - ``os_file_write`` keeps its historical always-``0`` contract
     - Stable
     - kcc native
     - ``TestPhaseKP0_FileWriteExecutesAndTheFileIsExact``
   * - C-backend differential
     - Stable
     - kcc native + C
     - ``TestPhaseKP0_FileWriteMatchesTheCBackend``
   * - Missing parent directory reports ``0`` and writes nothing
     - Stable
     - kcc native
     - ``TestPhaseKP0_FileWriteFailureIsReported``
   * - ELF / PE / Mach-O images validated
     - Stable
     - kcc native
     - ``TestPhaseKP0_EveryNativeTargetEmitsAValidImage``
   * - Reading files, directory listing, args, env, process creation
     - Not supported yet
     - -
     - Remaining KP-0 groups; still refused by name

Persistent kcc artifact cache (v1.2.37)
=======================================

The kcc C23 link path and kcc native emission path share a persistent,
content-addressed cache. It is keyed by source, compiler identity and flags;
it records ``kcc`` provenance and validates native hits with the oracle parser.
No speedup is claimed.

.. list-table:: kcc cache matrix
   :widths: 34 14 20 32
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - C23 linked executable reuse
     - Stable
     - kcc C23
     - ``TestPhaseV1237_BuildCacheReusesByteIdenticalArtifact``
   * - Native image reuse
     - Stable
     - kcc native
     - ``TestPhaseV1237_NativeCacheReusesValidatedImage``
   * - Source/compiler/flag invalidation
     - Stable
     - kcc
     - ``TestPhaseV1237_CacheIdentityAndInvalidation``

C23 TLS/HTTPS (v1.2.17)
=======================

Transport TLS is available on the C23 path on both front ends. Native and
WASM targets have no socket syscalls (v1.2.10 decision) and refuse these
names; no native or byte-identity claim is made.

.. list-table:: TLS matrix
   :widths: 34 14 20 32
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``https_request`` builtin
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1217_LoopbackTLSBothEngines``
   * - ``https_get`` / ``https_post``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1217_LoopbackTLSBothEngines``
   * - ``verify=1`` chain + hostname check
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1217_VerifyRejectsSelfSigned``
   * - ``verify=0`` loopback self-signed
     - Stable (test only)
     - Go + kcc C23
     - ``TestPhaseV1217_LoopbackTLSBothEngines``
   * - ``tls_last_error`` / ``https_last_error``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1217_VerifyRejectsSelfSigned``
   * - Native / WASM TLS
     - Not supported
     - -
     - v1.2.10 socket boundary (no socket syscalls)
   * - Runtime source mapping
     - Stable
     - Go + kcc C23
     - ``TestTLSKarkFresh``

Concurrent HTTP server (v1.2.18)
=================================

The C23 path serves each connection in a spawned named worker. Native and
WASM have no sockets/concurrency surface here and remain excluded.

.. list-table:: Concurrent HTTP server matrix
   :widths: 38 14 20 28
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``http_serve_echo(host, port)``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1218_ConcurrentLoopback``
   * - Per-connection ``spawn(http_echo_worker, conn)``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1218_ConcurrentLoopback``
   * - Silent first client cannot block a second
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1218_ConcurrentLoopback``
   * - Concurrency runtime gated by import
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1218_RuntimeWiring``
   * - Native / WASM server
     - Not supported
     - -
     - v1.2.10 socket boundary, K108 concurrency boundary

OS metrics / process enumeration (v1.2.19)
=============================================

Real OS values are available on the C23 path on both engines. Native and WASM
have no process/metric syscalls and remain excluded.

.. list-table:: OS metrics matrix
   :widths: 40 14 18 28
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``os_current_pid`` / ``os_cpu_total``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1219_MetricsBothEngines``
   * - ``os_memory_total_mb`` / ``os_memory_available_mb``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1219_MetricsBothEngines``
   * - ``os_uptime`` (monotonic)
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1219_MetricsBothEngines``
   * - ``os_processes`` (sorted, capped, contains self)
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1219_MetricsBothEngines``
   * - Metric-free generated C
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1219_RuntimeWiring``
   * - Native / WASM
     - Not supported
     - -
     - ``TestPhaseV1219_NativeRefused``, K108 boundary

JSON full DOM (v1.2.20)
===============================

The C23 path parses JSON into a real Value tree on both engines. Native and
WASM have no JSON builtins and remain excluded.

.. list-table:: JSON DOM matrix
   :widths: 40 14 18 28
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``json_dom_parse`` (nested objects/arrays)
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1220_DOMBothEngines``
   * - ``json_dom_type``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1220_DOMBothEngines``
   * - ``json_dom_get`` dotted/indexed path
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1220_DOMBothEngines``
   * - ``json_dom_serialize`` escaping
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1220_EscapesRoundTrip``
   * - ``json_dom_error`` deterministic diagnostics
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1220_DeterministicErrors``
   * - JSON-free generated C
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1220_RuntimeWiring``
   * - Native / WASM
     - Not supported
     - -
     - ``TestPhaseV1220_NativeRefused``, K108 boundary

UDP and WebSocket (v1.2.21)
====================================

Real UDP datagrams and RFC 6455 text frames are available on the C23 path on
both engines. Native and WASM have no sockets and remain excluded.

.. list-table:: UDP/WebSocket matrix
   :widths: 40 14 18 28
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``udp_send`` / ``udp_bind`` / ``udp_recv``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1221_UDPLoopback``
   * - ``udp_send_on`` bound-socket send
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1221_UDPLoopback``
   * - ``ws_connect`` handshake
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1221_WebSocketLoopback``
   * - ``ws_send`` / ``ws_recv`` text frames
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1221_WebSocketLoopback``
   * - Runtime gating
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1221_RuntimeWiring``
   * - Native / WASM
     - Not supported
     - -
     - ``TestPhaseV1221_NativeRefused``, K108 boundary

Real SQLite driver (v1.2.22)
======================================

A real SQLite 3.46.1 driver is available on the C23 path on both engines.
Native and WASM have no FFI/SQLite linkage and remain excluded.

.. list-table:: SQLite driver matrix
   :widths: 40 14 18 28
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``db_sqlite_open`` / ``db_sqlite_exec``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1222_InMemoryBothEngines``
   * - ``db_sqlite_query`` array rows
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1222_InMemoryBothEngines``
   * - Temp-file reopen
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1222_FileReopen``
   * - Deterministic ``sqlite:`` errors
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1222_DeterministicErrors``
   * - Runtime gating
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1222_RuntimeWiring``
   * - Native / WASM
     - Not supported
     - -
     - ``TestPhaseV1222_NativeRefused``, K108 boundary

C-style for scope (unnamed corrective, v1.2.x)
================================================

A C-style ``for`` ends a checker scope on both engines. kcc remains stricter
than Go inside a loop body (Go's ``checkStmt`` has no ForStmt case); that
difference is deliberate and is not claimed as parity.

.. list-table:: C-style for scope matrix
   :widths: 42 14 16 28
   :header-rows: 1

   * - Behaviour
     - Status
     - Engines
     - Gate
   * - Init binding invisible after the loop
     - Stable
     - Go + kcc
     - ``TestPhaseForScope_LeakedBindingsRejectedByBothEngines/a_letinitleak``,
       ``TestPhaseForScope_LeakedBindingsRejectedByBothEngines/f_forvar``
   * - Body ``let`` / bare assignment invisible after the loop
     - Stable
     - Go + kcc
     - ``TestPhaseForScope_LeakedBindingsRejectedByBothEngines/i_bodyleak``,
       ``TestPhaseForScope_LeakedBindingsRejectedByBothEngines/k_assignleak``
   * - Forward reference inside the body still accepted
     - Stable
     - Go + kcc
     - ``TestPhaseForScope_AcceptedProgramsKeepTheirMeaning/j_forward_check``
   * - ``for-in`` / ``while`` / ``Block`` scope unchanged
     - Stable
     - Go + kcc
     - ``TestPhaseForScope_AcceptedProgramsKeepTheirMeaning/p_forin_after_check``,
       ``TestPhaseForScope_AcceptedProgramsKeepTheirMeaning/q_while_after_check``
   * - Valid loop value semantics unchanged
     - Stable
     - Go + kcc
     - ``TestPhaseForScope_AcceptedProgramsKeepTheirMeaning/n_valid_all`` and
       four further exact-byte goldens

A1 — kcc owns native build/run (unnamed v1.2.x slice)
======================================================

The self-hosted compiler writes and executes a C-free native image directly.
The Go CLI hex path is retained for backward compatibility; A1 adds a direct
path rather than removing the old one.

.. list-table:: A1 native ownership matrix
   :widths: 42 14 16 28
   :header-rows: 1

   * - Capability
     - Status
     - Engines
     - Gate
   * - ``writeBytes(path, array)`` (raw bytes, NUL-safe)
     - Stable
     - Go + kcc
     - ``TestPhaseA1_KccBuildWritesNativeImageDirectly``
   * - ``kcc build --target native-* --output <path>`` writes the image
     - Stable
     - kcc
     - ``TestPhaseA1_KccBuildWritesNativeImageDirectly``
   * - ``kcc run --target native-*`` executes the emitted image
     - Stable
     - kcc (host OS must match)
     - ``TestPhaseA1_KccRunNativeImageDirectly``
   * - No gcc/go invoked in either native path
     - Stable
     - kcc
     - PATH-shim log assertion plus a non-empty legacy positive control in
       both ``TestPhaseA1_`` tests

v1.2.42 — multi-module KOBJ link
================================

Separate compilation of native programs: each ``.kark`` file compiles to a
relocatable KOBJ object, and N objects link into one native executable. No gcc,
C23 or Go backend is involved in the link.

.. list-table:: Multi-module KOBJ link matrix
   :widths: 42 14 16 28
   :header-rows: 1

   * - Capability
     - Status
     - Engines
     - Gate
   * - ``kcc build --kobj`` emits a one-file relocatable object
     - Stable
     - kcc
     - ``TestPhaseV1242_KOBJBuildProducesValidObject``
   * - A module with no ``main`` compiles and exports functions
     - Stable
     - kcc
     - ``TestPhaseV1243_ExportedSymbolsPresent``
   * - Cross-module calls resolve through one global symbol table
     - Stable
     - kcc
     - ``TestPhaseV1243_TwoModuleCrossCall``,
       ``TestPhaseV1243_ThreeModuleChain``
   * - Duplicate/undefined symbols and bad relocations are refused
     - Stable
     - kcc
     - ``TestPhaseV1243_DuplicateSymbolRejected``,
       ``TestPhaseV1243_UndefinedSymbolRejected``,
       ``TestPhaseV1243_InvalidRelocationRejected``
   * - Linked executable runs with exact stdout bytes
     - Stable
     - kcc (host OS must match)
     - ``TestPhaseV1243_SingleObjectLinkAndRun`` and the multi-module cases
   * - No gcc/go invoked by the KOBJ build+link path
     - Stable
     - kcc
     - PATH-shim log assertion in ``TestPhaseV1243_NoGCCGoDuringLink``
   * - Mach-O link (PIE rebase opcodes)
     - Planned
     - kcc
     - Explicit named refusal; no image is written
   * - ``kark build --incremental --target native-*`` (per-unit KOBJ cache)
     - Stable
     - kcc
     - ``TestPhaseV1241Inc_ChangedUnitRebuildAndReuse``,
       ``TestPhaseV1241Inc_NoGCCGoDuringNativeIncrementalBuild``

v1.2.35 slice 1 — build profiles (unnamed follow-up)
=====================================================

``--profile`` selects the C23 optimization flag on both engines. The default
``dev`` profile preserves the historical ``-O0`` behavior. Native-as-default
and SSA pass selection are explicitly deferred to their own slices.

.. list-table:: Build profile matrix
   :widths: 42 14 16 28
   :header-rows: 1

   * - Capability
     - Status
     - Engines
     - Gate
   * - ``--profile dev`` -> ``-O0`` (default)
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1235_ProfileFlagsReachCompiler/dev``
   * - ``--profile release`` -> ``-O2``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1235_ProfileFlagsReachCompiler/release``
   * - ``--profile size`` -> ``-Os``
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1235_ProfileFlagsReachCompiler/size``
   * - Unknown profile rejected, no executable written
     - Stable
     - CLI
     - ``TestPhaseV1235_UnknownProfileRejected``
   * - Native path as default for supported programs
     - Stable
     - kcc (host OS must match)
     - ``TestPhaseV1235B_NativeDefaultForSupportedProgram``,
       ``TestPhaseV1235B_C23DefaultForUnsupportedProgram``,
       ``TestPhaseV1235B_ExplicitTargetsAreUnchanged``
   * - SSA pass selection
     - Deferred
     - -
     - ``docs/audit/V1.2.35-NATIVE-DEFAULT-BASELINE.md`` §6

v1.2.34 — portable OS/process control (takeover)
=================================================

``std.env`` / ``std.filesystem`` / ``std.process`` wrappers are backed by
internal ``osctl_*`` builtins on the C23 path on both engines. Native and WASM
refuse them by name.

.. list-table:: OS/process control matrix
   :widths: 42 14 16 28
   :header-rows: 1

   * - Capability
     - Status
     - Engines
     - Gate
   * - Environment get/set/unset/args
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1234_OsctlBothEngines``
   * - Filesystem metadata (exists/is_dir/stat/mkdir/remove)
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1234_OsctlBothEngines``
   * - Process spawn/kill/wait
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1234_OsctlBothEngines``
   * - Runtime source freshness (generated kcc mirror)
     - Stable
     - kcc
     - ``TestOSCtlKarkFresh``
   * - Native / WASM
     - Not supported
     - -
     - ``TestPhaseV1234_NativeRefusedByBothEngines``, K145/K108 boundary
   * - Signal ignore/default/raise (SIGINT 2, SIGTERM 15)
     - Stable
     - Go + kcc C23
     - ``TestPhaseV1234S_SignalControlBothEngines``,
       ``TestPhaseV1234S_UnsupportedSignalIsNotSilentlyAccepted``
   * - Native / WASM signal boundary
     - Not supported
     - -
     - ``TestPhaseV1234S_NativeRefusedByBothEngines``, K145/K108
   * - Dynamic library loading (``dlopen``/``dlsym``)
     - Not supported (all targets)
     - -
     - ``TestPhaseV1234D_NoLanguageDynlibBuiltin``,
       ``TestPhaseV1234D_NativeDynlibRefused``,
       ``TestPhaseV1234D_JITDynamicLoadingIsStubbed``.
       ``import "C"`` blocks still parse; a typed C call is not proven to
       link (separate finding). Audit: ``V1.2.34-DYNLIB-BOUNDARY.md``

v1.2.38 - native default for direct kcc run
===========================================

Direct ``kcc run <file.kark>`` now selects the native backend when kcc's own
whole-program driver can lower the program, and keeps the historical C23/gcc
path when it cannot. An explicit ``--target`` is never rewritten. The support
verdict is not a second scan: the driver lowers once and its image is used on
success, so no source is assembled twice and no diagnostic is printed twice.

.. list-table:: Direct kcc run default matrix
   :widths: 42 14 16 28
   :header-rows: 1

   * - Capability
     - Status
     - Engines
     - Gate
   * - Native default with no ``--target``
     - Stable
     - kcc (host OS must match)
     - ``TestPhaseV1238_NativeDefaultForSupportedProgram``
   * - C23 fallback for a refused program
     - Stable
     - kcc
     - ``TestPhaseV1238_C23FallbackForUnsupportedProgram``
   * - Explicit ``--target`` unchanged
     - Stable
     - kcc
     - ``TestPhaseV1238_ExplicitTargetsAreUnchanged``
   * - Failed assembly diagnostic printed once
     - Stable
     - kcc
     - ``TestPhaseV1238_AssemblyFailureIsNotDuplicated``
   * - No gcc/go on the native path (legacy path is the positive control)
     - Stable
     - kcc
     - PATH-shim log assertions in all four ``TestPhaseV1238_`` tests

Compile-time const evaluation (v1.2.43 B1)
==========================================

Integer ``const`` expressions fold at compile time on both engines. A const
identifier emits ``make_int(N)`` directly at its use site; top-level folded
consts become C constant initializers. Division/modulo stay with the checked
helpers so a zero divisor still reports a runtime diagnostic.

.. list-table:: Compile-time const matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Integer const expression folding (literals, refs, ``+``/``-``/``*``, unary ``-``)
     - Stable
     - Go, kcc
     - ``TestPhaseV1243Const_FoldedValuesMatchBothEngines``
   * - Const identifier substituted with ``make_int(N)``
     - Stable
     - kcc (C23)
     - ``TestPhaseV1243Const_KCCEmitsFoldedConstants``
   * - Division/modulo by a zero const remains checked
     - Stable
     - Go
     - ``TestPhaseV1243Const_DivisionStillChecked``


let mut / var alias contract (v1.2.43 B2)
=========================================

The four binding forms are accepted by both engines with identical observable
behaviour. `var` is a deprecated alias for `let mut`; plain `let` stays mutable
this release (D-3). Deprecation warnings and plain-`let` immutability
enforcement are deliberately deferred, and D-5/D-6 bound the surface to
binding-level mutability with no mutable public exports.

.. list-table:: Mutable binding matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``let mut`` binding with reassignment
     - Stable
     - Go, kcc
     - ``TestPhaseV1243B2_AcceptedFormsBothEngines``
   * - ``var`` as deprecated alias for ``let mut``
     - Stable
     - Go, kcc
     - ``TestPhaseV1243B2_VarIsAnAliasForLetMut``
   * - Plain ``let`` remains mutable (D-3)
     - Stable
     - Go, kcc
     - ``TestPhaseV1243B2_AcceptedFormsBothEngines``
   * - ``const`` reassignment refused
     - Stable
     - Go, kcc
     - ``TestPhaseV1243B2_ConstContrast``
   * - Deprecation warning for ``var`` / plain ``let``
     - Deferred
     - -
     - Documented boundary in ``docs/source/language/mutability.rst``


Structured type values (v1.2.43 D4)
===================================

Both engines record structured type values instead of relying on annotation
spellings alone. The self-hosted ``kcc`` checker derives ``primitiveTag`` from
the value, so the canonical ``float64`` spelling and its aliases are handled
identically; a measured cross-engine gap (``float64 x = "hi"`` accepted only by
kcc) is closed.

.. list-table:: Structured type matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Annotation verdict parity over canonical + alias spellings
     - Stable
     - Go, kcc
     - ``TestPhaseV1243D4_BothEngineVerdictParity``
   * - Canonical ``float64`` mismatch names both types in ``error[K112]``
     - Stable
     - kcc
     - ``TestPhaseV1243D4_KCCNamesCanonicalType``
   * - Self-hosted compiler still checks its own sources
     - Stable
     - kcc
     - ``TestPhaseV1243D4_CompilerSourceStillChecks``
   * - Full inference, generics, constraints, user-visible ``Type`` values
     - Deferred
     - -
     - Separate increments; not claimed here


Explicit move(x) (v1.2.44 slice 1)
==================================

`move(x)` is a compile-time ownership annotation lowered to its operand. Both
engines produce the same result for valid uses; kcc previously emitted invalid
C and failed at link time. Since v1.2.44 slice 2 the kcc type checker also
rejects use-after-move and double-move, so negative-case parity is claimed on
both engines.

.. list-table:: Move matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - `move(x)` in binding, print, expression and call positions
     - Stable
     - Go, kcc
     - ``TestPhaseV1244_ValidShapesBothEngines``
   * - kcc generated C is well-formed for `move(x)`
     - Stable
     - kcc
     - ``TestPhaseV1244_KCCGeneratedCIsWellFormed``
   * - Use-after-move / double-move rejected
     - Stable
     - Go, kcc
     - ``TestPhaseV1244B_NegativesRejectedOnBothEngines``

Use-after-move / double-move (v1.2.44 slice 2)
==============================================

The kcc parser now preserves the ``Move`` AST node instead of erasing it, the
type checker rejects a second move of the same local and any read of a moved
local (``error[K003]``), and C23 codegen lowers the node transparently to its
operand. Exact diagnostic phrases match Go's borrow checker.

.. list-table:: Move-negative matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``use of moved value: 'x'`` after ``move(x)``
     - Stable
     - Go, kcc
     - ``TestPhaseV1244B_NegativesRejectedOnBothEngines/use_after_move``
   * - ``cannot move 'x' — already moved`` on a second move
     - Stable
     - Go, kcc
     - ``TestPhaseV1244B_NegativesRejectedOnBothEngines/double_move``
   * - Valid moves still compile and print the same value
     - Stable
     - Go, kcc
     - ``TestPhaseV1244B_PositiveControlIsNotVacuous``

Linear type enforcement (v1.2.44 slice 3)
=========================================

A ``linear type`` binding must be consumed exactly once. Both engines now emit
the same K160 wording (including ``of type 'T'``), and a single ``move(x)``
consumption is accepted on both. A moved value that is read afterwards is
rejected with K003 and K160 on both engines.

.. list-table:: Linear enforcement matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Never-used / used-twice K160 with type name
     - Stable
     - Go, kcc
     - ``TestPhaseV1244C_K160PhrasesMatchOnBothEngines``
   * - ``move(x)`` consumes exactly once
     - Stable
     - Go, kcc
     - ``TestPhaseV1244C_MoveConsumesExactlyOnce``
   * - Moved value read afterwards (K003 + K160)
     - Stable
     - Go, kcc
     - ``TestPhaseV1244C_MoveThenReadBothEngines``

A linear type used as a **function parameter type** is still rejected by
kcc with ``error[K102]`` while Go accepts it. This separate signature gap
predates slice 3 and is recorded in
``docs/audit/V1.2.44-MEMORY-SAFETY-BASELINE.md``.

Aliasing rules (v1.2.44 slice 4)
================================

``&x`` and ``&mut x`` are borrow annotations with no runtime representation.
Both engines accept multiple shared borrows and reject an exclusive borrow
over a live borrow, a second exclusive borrow, a read while exclusively
borrowed, and a borrow of a moved local, with identical K003 phrases.

.. list-table:: Aliasing matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Multiple shared borrows accepted
     - Stable
     - Go, kcc
     - ``TestPhaseV1244D_AliasingBothEngines/shared_borrows_allowed``
   * - Exclusive-over-shared / two exclusive rejected
     - Stable
     - Go, kcc
     - ``TestPhaseV1244D_AliasingBothEngines/mut_after_shared``
   * - Read while exclusively borrowed rejected
     - Stable
     - Go, kcc
     - ``TestPhaseV1244D_AliasingBothEngines/read_while_exclusive``
   * - Borrow of a moved local rejected
     - Stable
     - Go, kcc
     - ``TestPhaseV1244D_AliasingBothEngines/borrow_after_move``

Deallocation contract (v1.2.44 slice 5)
=======================================

Memory is runtime-managed. ``free(p)`` lowers to a no-op cast on both engines;
a second ``free`` is safe and the value remains usable. Real C ``free()`` is
deliberately not emitted, since it would create use-after-free and double-free
hazards. This is a documented contract, not an unimplemented feature.

.. list-table:: Deallocation matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``free`` then continue; double ``free``
     - Stable (managed no-op)
     - Go, kcc
     - ``TestPhaseV1244E_ManagedFreeBothEngines``
   * - Generated C has the cast and no real ``free(p)``
     - Stable
     - Go, kcc
     - ``TestPhaseV1244E_FreeLowersToNoOpCast``

Exhaustive match (v1.2.44 slice 6)
==================================

A ``match`` over an ``Option`` or ``Result`` must cover both variants. Both
engines now reject a missing ``Some``/``None`` or ``Ok``/``Err`` with the same
diagnostic, while an exhaustive match still builds.

.. list-table:: Exhaustive match matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Missing ``None`` / ``Err`` / ``Some`` rejected
     - Stable
     - Go, kcc
     - ``TestPhaseV1244F_NonExhaustiveRejectedBothEngines``
   * - Exhaustive match still builds
     - Stable
     - Go, kcc
     - ``TestPhaseV1244F_ExhaustiveStillBuilds``
   * - Frozen v1.2.23 gate widened to both engines
     - Stable
     - Go, kcc
     - ``TestPhaseV1223_OptionMatchNonExhaustive``

Atomic surface (v1.2.45 package 1)
==================================

``@atomic_load``, ``@atomic_store``, ``@atomic_fetch_add``,
``@atomic_fetch_sub``, ``@atomic_exchange`` and ``@atomic_cas`` emit C11
stdatomic calls on both C23 engines with identical operation and memory-order
spelling. Native targets refuse by name with ``error[K145]`` (the v1.2.13
platform decision is preserved). Since v1.2.50 the operations index a bounded
shared cell array (64 slots, the first argument's int value) and return a
``Value``, so atomic programs compile and EXECUTE; the litmus rows below pin
exact values on both engines.

.. list-table:: Atomic matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Six operations x five memory orders emitted identically
     - Stable (C23)
     - Go, kcc
     - ``TestPhaseV1245A_C23EmissionMatchesGo``
   * - ``<stdatomic.h>`` and CAS helper in both preambles
     - Stable (C23)
     - Go, kcc
     - ``TestPhaseV1245A_C23EmissionMatchesGo``
   * - Native refusal names ``atomic`` and writes no image
     - Stable
     - Go, kcc
     - ``TestPhaseV1245A_NativeRefusalBothEngines``
   * - Executed RMW litmus sequence (load/store/add/sub/exchange/cas values)
     - Stable (C23)
     - Go, kcc
     - ``TestPhaseV1250_RMWSequenceExecutesBothEngines``
   * - Cross-thread visibility with spawn/join happens-before
     - Stable (C23)
     - Go, kcc
     - ``TestPhaseV1250_CrossThreadVisibility``

Race model (v1.2.45 package 2)
==============================

The documented happens-before edges are ``join(task)``, channel ``send`` to
``receive``, ``wait_all()`` and serialized actor delivery. Tasks are otherwise
unordered and unsynchronized shared mutable state is an undefined data race.
Neither engine provides race detection; native targets refuse concurrency and
atomics by name.

.. list-table:: Race model matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``join`` / channel / ``wait_all`` determinism, repeated runs
     - Stable
     - Go, kcc
     - ``TestPhaseV1245B_HappensBeforeDeterminism``
   * - Native concurrency refusal names ``spawn``
     - Stable
     - Go, kcc
     - ``TestPhaseV1245B_NativeConcurrencyRefusedBothEngines``
   * - Race-model section exists in the language docs
     - Stable
     - both
     - ``TestPhaseV1245B_RaceModelIsDocumented``

Stdlib API audit (v1.2.45 package 3)
====================================

Module verdicts are recorded in ``docs/inventory/stdlib-api-verdicts.json`` and
mirrored in ``stable-api.rst``. A VERIFIED or PARTIAL row must name a gate file
and test; an UNVERIFIED or SOURCE ONLY row must state a reason and claim no
gate. The audit deliberately keeps the known gaps visible rather than calling
source presence completion.

.. list-table:: Stdlib audit matrix
   :widths: 26 14 60
   :header-rows: 1

   * - Module
     - Status
     - Gate / reason
   * - ``std.env`` / ``std.process`` / ``std.config``
     - VERIFIED
     - ``TestPhaseV1234_`` / ``TestPhaseV1234S_`` / ``TestPhaseP0_`` / ``TestPhaseV130_PortableProcessBothEngines`` / ``TestPhaseV130_ProcExitExitsProcessBothEngines`` / ``TestPhaseV130_LogAndConfigBothEngines`` (``proc_run``/``proc_run_bg`` remain shell-dispatch helpers by design)
   * - ``std.core`` / ``std.math``
     - VERIFIED
     - ``TestPhaseV1245C_CoreAndMathWitnesses``
   * - ``std.filesystem``
     - VERIFIED
     - importable alone (``std.path`` transitive); shell-free C23 ``osctl_fs_*`` / ``osctl_cwd`` / ``osctl_temp_dir``; ``TestPhaseV130_PortableFilesystemBothEngines`` (Go + kcc C23)
   * - ``std.time`` / ``std.random``
     - VERIFIED
     - portable C23 ``osctl_time_*`` / ``osctl_rand_*`` builtins; ``TestPhaseV130_PortableTimeBothEngines`` and ``TestPhaseV130_PortableRandomBothEngines`` (Go + kcc C23)
   * - ``std.system``
     - VERIFIED
     - portable C23 ``osctl_*`` backing (no shell); ``TestPhaseV130_PortableSystemBothEngines`` (Go + kcc C23)
   * - ``std.log``
     - VERIFIED
     - full surface (incl. ``log_with_time`` via portable ``std.time``); ``TestPhaseV130_LogAndConfigBothEngines`` (Go + kcc C23)
   * - ``std.gpu`` / ``std.async``
     - SOURCE ONLY
     - not importable on either engine; no runtime backing


Native stdlib shim (v1.2.45 package 4)
======================================

The native driver lowers four stdlib wrappers through existing native codec
helpers: ``hex_decode``, ``base64_encode``, ``base64_decode`` and ``sha256``.
Exact stdout is gated on both the host native target and the C23 path, with
gcc/go PATH shims proving the native path invokes neither tool. Unsupported
wrappers refuse by name. Full native ``stdlib_v2`` parity is NOT claimed.

.. list-table:: Native stdlib shim matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``hex_decode`` / ``base64_encode`` / ``sha256`` native execution
     - Stable (bounded)
     - kcc native, C23
     - ``TestPhaseV1245D_NativeStdlibShimExecutes``
   * - No gcc/go in the native path, positive control non-empty
     - Stable
     - kcc native
     - ``TestPhaseV1245D_NativeStdlibShimExecutes``
   * - ``hex_encode`` / ``sha512`` / ``utf8_valid`` named refusals
     - Stable
     - kcc native
     - ``TestPhaseV1245D_UnsupportedWrappersRefusedByName``


kcc-owned `pkg deps` (v1.3.0 condition 4)
=========================================

``kark pkg deps`` is owned by ``src/compiler/main.kark`` under the kcc
engine and produces the same deterministic sorted listing on both engines.
``--tree``, ``--outdated`` and other PM commands remain Go-owned.

.. list-table:: PM ownership matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - Direct dependency listing
     - Stable (bounded)
     - Go, kcc
     - ``TestPhaseV130P_PkgDepsBothEngines``

Native stdlib string wrappers (v1.3.0 condition 2)
==================================================

`str_len`, `str_trim`, `str_concat`, `str_empty` and `str_is_empty` from
`std.string` execute on the C-free native target by lowering to native `len`,
`trim`, `+` and `len(s) == 0`. Every other
`std.string` wrapper refuses by name with `error[K145]`, and the C23 path keeps
the full module. This is a bounded slice, not full native `stdlib_v2`.

.. list-table:: Native stdlib string matrix
   :widths: 30 12 12 46
   :header-rows: 1

   * - Feature
     - Status
     - Engines
     - Gate
   * - ``str_len`` / ``str_trim`` / ``str_concat`` / ``str_empty`` / ``str_is_empty`` native execution
     - Stable (bounded)
     - kcc native, C23
     - ``TestPhaseV130S_NativeStringWrappers``
   * - Unsupported ``std.string`` wrappers refused by name
     - Stable
     - kcc native
     - ``TestPhaseV130S_UnsupportedWrappersRefusedByName``


Native networking qualification (v1.2.x)
------------------------------------------

``std.netaddr`` adds address validation in pure Karkain. Sockets stay on
the C23 path by the frozen v1.2.10 platform decision.

.. list-table:: NAT-NET matrix
   :widths: 40 14 18 28
   :header-rows: 1

   * - Feature
     - Status
     - Paths
     - Gate
   * - ``netaddr_valid_port`` (int)
     - Stable (bounded)
     - C23 both engines; Go native; kcc native int path
     - ``TestPhaseNATNetAddr_PortValidatorCFreeBothEngines``,
       ``TestPhaseNATNetAddr_PortValidatorStandaloneCFree``
   * - string IPv4/host validators
     - Implemented
     - C23 both engines; Go native
     - ``TestPhaseNATNetAddr_C23BothEngines``
   * - native kcc refusal of string validators
     - Stable
     - kcc native
     - ``TestPhaseNATNetAddr_PortValidatorCFreeBothEngines``
   * - ``std.net`` sockets on native
     - Not supported (decision)
     - C23 only
     - ``TestPhaseV1245E_``, ``TestPhaseNATNetAddr_SocketsStillRefused``


KAMA runtime (v1.2.x)
----------------------

The planning commands stay analysis-only; the rows below are executable.

.. list-table:: KAMA runtime matrix
   :widths: 42 14 18 26
   :header-rows: 1

   * - Feature
     - Status
     - Paths
     - Gate
   * - RC boxes (new/get/count/retain/release)
     - Stable (bounded)
     - C23 both engines
     - ``TestPhaseKAMARuntime_C23BothEngines``
   * - Region arenas (new/alloc/capacity/used/reset/free)
     - Stable (bounded)
     - C23 both engines
     - ``TestPhaseKAMARuntime_C23BothEngines``
   * - RC/arena on C-free native
     - Not supported (decision)
     - refusal on both engines
     - ``TestPhaseKAMARuntime_NativeRefusedBothEngines``
   * - ``alloc(int, n)`` regression
     - Stable
     - C23 both engines
     - ``TestPhaseKAMARuntime_AllocationRegression``

Native KAMA memory foundation (v1.2.x)
--------------------------------------

.. list-table:: Native KAMA matrix
   :widths: 42 14 18 26
   :header-rows: 1

   * - Feature
     - Status
     - Paths
     - Gate
   * - RC boxes and transitions
     - Stable (bounded)
     - kcc C-free native
     - ``TestPhaseNativeKAMA_NativeExecutionExactBytes``
   * - Region create/alloc/reset/teardown
     - Stable (bounded)
     - kcc C-free native
     - ``TestPhaseNativeKAMA_NativeExecutionExactBytes``
   * - Invalid size/arity refusal
     - Stable
     - kcc C-free native
     - ``TestPhaseNativeKAMA_InvalidOperationsRefused``
   * - C23 reference parity
     - Stable
     - Go + kcc C23
     - ``TestPhaseNativeKAMA_C23ReferenceParity``
   * - ``std.kama`` wrappers on C-free native
     - Stable (bounded)
     - kcc native
     - ``TestPhaseKAMARuntime_NativeBoundary``
   * - Null RC handle on native
     - Stable
     - kcc native
     - ``TestPhaseKAMARuntime_NativeBoundary``
   * - ``array_max`` / ``array_sum`` / ``array_contains`` on native
     - Stable (bounded)
     - kcc native
     - ``TestPhaseV12StdlibV2_NativeCollections``
   * - Nested ``str_trim`` / ``str_to_upper`` on native
     - Stable (bounded)
     - kcc native
     - ``TestPhaseV12NestedXform_NativeExecution``
   * - ``str_split`` with literal input on native
     - Stable (bounded)
     - kcc native
     - ``TestPhaseV12StringArray_NativeExecution``
   * - ``str_split`` over a codec-produced string local on native
     - Stable (bounded: one-byte literal delimiter)
     - kcc native
     - ``TestPhaseV1248_RuntimeInputBoundaries``
   * - Nested ``base64_decode(base64_encode(...))`` / ``hex_decode`` on native
     - Stable (bounded)
     - kcc native
     - ``TestPhaseV1248_FullNoCStdlibV2``
   * - Bool ``array_contains`` printing on native
     - Stable (C23 word parity)
     - kcc native
     - ``TestPhaseV1248_FullNoCStdlibV2``
   * - Full ``stdlib_v2`` build-and-run with no C/Go toolchain in PATH
     - Stable (bounded)
     - kcc native
     - ``TestPhaseV1248_FullNoCStdlibV2``
   * - ``std.time`` duration formatting + portable wall-clock/date APIs
     - Stable (bounded; C23 ``osctl_time_*``, no shell dependency)
     - Go + kcc C23
     - ``TestPhaseV1249_OSStdlibBothEngines``, ``TestPhaseV130_PortableTimeBothEngines``
   * - ``std.random`` seeded values + portable PRNG
     - Stable (bounded; non-cryptographic ``osctl_rand_*``, no persistent seed state)
     - Go + kcc C23
     - ``TestPhaseV1249_SeededDeterminism``, ``TestPhaseV130_PortableRandomBothEngines``
   * - ``std.log`` / ``std.system`` deterministic surfaces
     - Stable (bounded; ``std.system`` now shell-free)
     - Go + kcc C23
     - ``TestPhaseV1249_OSStdlibBothEngines``, ``TestPhaseV130_PortableSystemBothEngines``
   * - Native incremental build decisions, object cache and in-process KOBJ link
     - Stable (bounded: Windows PE / Linux ELF; macOS link refused by name)
     - kcc native
     - ``TestPhaseV130E_``, ``TestPhaseV1241Inc_``
   * - Native final-artifact cache (`KARKAIN_KCC_CACHE`, `KARKAIN_KCC_CACHE_DIR`)
     - Stable (bounded: kcc-owned native entries; C23 cache on temporary Go adapter)
     - kcc native
     - ``TestPhaseV130E_``, ``TestPhaseV1237_``
