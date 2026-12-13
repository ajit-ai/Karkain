============
Host Targets
============

Karkain detects the platform it runs on and reports it as a canonical
short target triple.

``karkain target``
==================

The ``Host:`` line of ``karkain target`` is the exact host triple from
``pkg/target``:

.. code-block:: console

    $ karkain target
    Host: x86_64-windows
    Supported targets:
      native         (host default; x86_64-windows)
      c23            (C23 source output; x86_64-windows)
      native-link    (Phase 84 object/linker pipeline)
      wasm32-wasi    (WebAssembly WASI module)
      x86_64-windows 64-bit little-endian; objects PE/COFF / executables PE/COFF; ...
      aarch64-windows 64-bit little-endian; objects PE/COFF / executables PE/COFF; ...
      x86_64-linux    64-bit little-endian; objects ELF / executables ELF; ...
      aarch64-linux   64-bit little-endian; objects ELF / executables ELF; ...
      riscv64-linux   64-bit little-endian; objects ELF / executables ELF; ...
      x86_64-macos    64-bit little-endian; objects Mach-O / executables Mach-O; ...
      aarch64-macos   64-bit little-endian; objects Mach-O / executables Mach-O; ...
      wasm32-wasi     32-bit little-endian; objects WASM / executables WASM; ...
    Default: native

The host triple names architecture, OS and environment/ABI
(``arch-os-env``). On the Windows x86_64 host that is ``x86_64-windows``
(the GNU/MinGW-w64 toolchain flavor is implied).

The ``pkg/target`` model
========================

Host detection lives in the Karkain-owned ``pkg/target`` package,
alongside the whole target model:

- **Architecture** — ``x86_64``, ``aarch64``, ``riscv64``, ``wasm32`` (plus
  ``unknown``)
- **OS** — ``windows``, ``linux``, ``macos``, ``wasi``
- **Environment/ABI** — ``gnu``, ``msvc``, ``musl`` (recognized but not
  buildable)
- **Canonical short triples** — ``x86_64-windows``, ``aarch64-windows``,
  ``x86_64-linux``, ``aarch64-linux``, ``riscv64-linux``,
  ``x86_64-macos``, ``aarch64-macos``, ``wasm32-wasi``
  (see :doc:`target-triples`)
- **Long-form normalization** — ``x86_64-pc-windows-msvc``,
  ``x86_64-unknown-linux-gnu`` and friends parse and normalize to the
  canonical short form; the vendor component is dropped
- **``Features``** — the target data-layout model: pointer width (32/64
  bits), endianness, object/executable formats (ELF, PE/COFF, WASM), ABI
  name, runtime variant and the external-C-toolchain requirement
- **``SameMachine``** — compares architecture + OS (machine kind), not
  triples: ``x86_64-pc-windows-msvc`` and ``x86_64-windows`` are the
  same machine even with different ABIs, while ``x86_64-linux`` can
  never run on a Windows host
- **``IsHost``** — whether a target equals the running toolchain's
  platform

Why host detection matters
==========================

Host detection is used for exactly two things:

1. Deriving the implicit ``native`` target (the default when
   ``--target`` is omitted).
2. Deciding whether a cross-run is possible — cross-run restrictions
   compare machines via ``SameMachine``, never triples.

  Host detection is **never** a substitute for an explicit target: the
  same-machine C-driver selection compiles ``native`` with the historical
  host probe (byte-identical flags), and a foreign target is always
  compiled by cross-compiler discovery (:doc:`cross-compilation`). There is
  no silent host fallback for a foreign triple.

C-free native targets (``native-x86_64-*``)
===========================================

In addition to the triples above, three **C-free machine-code targets**
exist. They emit a linked executable directly, with no C compiler on
``PATH`` — no ``gcc``, ``clang`` or ``cl``. They are built from any host
for any of the three containers; ``run`` requires the host OS to match
the target OS and is refused elsewhere with the Phase-111 build-only
hint (exit 6).

.. list-table::
   :header-rows: 1
   :widths: 26 20 54

   * - Target
     - Container
     - Engine ownership
   * - ``native-x86_64-windows``
     - PE32+ (``.exe``)
     - **Self-hosted (kcc)** and Go. Since Phase 151D kcc emits this
       target itself, through the same whole-program driver that
       ``karkain native-ast`` uses. Every kcc build prints its provenance
       line, and the CLI refuses to write bytes that lack it.
   * - ``native-x86_64-linux``
     - ELF64 (``.elf``)
     - **Self-hosted (kcc)** and Go. Phase A1 wired the same whole-program
       driver to the Linux container, so the ELF is emitted by kcc through
       the same scan/plan/lower sequence as the other two targets.
   * - ``native-x86_64-macos``
     - Mach-O PIE (``.macho``)
     - **Self-hosted (kcc)** and Go. Phase B wired the same driver to the
       Mach-O container. The image is a real position-independent
       executable (``MH_PIE``) with a writable ``__DATA`` arena and a
       decodable rebase stream.

All three targets are kcc-owned: ``kccNativeOwnedTargets`` has no member
left to refuse, and nothing refuses with ``error[K116]`` any more.

Separate compilation (v1.2.42)
------------------------------

``kcc build <file.kark> --target native-* --kobj`` emits a relocatable KOBJ
object for ONE translation unit; sibling files are not assembled into it and
``main`` is not required. ``kcc link <obj1.kobj> [obj2.kobj ...] -o <output>``
links those objects: cross-object symbols resolve through one global table,
relocations are applied, and the PE or ELF container is written by kcc with
no gcc, C23 or Go backend. Mach-O linking is explicitly refused because the
flat linker does not yet derive PIE rebase opcodes. Link refusals exit
non-zero and write no image.

``karkain build --incremental --target native-*`` (kcc engine) compiles each
project unit into a content-addressed KOBJ in the incremental cache directory
and links the objects with kcc. Changed units are rebuilt, unchanged units are
replayed, and a corrupt cache entry is invalidated. ``--engine go`` keeps its
historical refusal for native targets; the split is per module, not per
function.

Networking capability (v1.2.10 decision, extended by v1.2.52)
-------------------------------------------------------------

Owner decision 2026-12-11 (v1.2.52): all three native platforms are in scope.
As delivered, ``net_connect`` (a numeric IPv4 literal host), ``net_write`` and
``net_close`` lower to raw POSIX syscalls on ``native-x86_64-linux`` and
``native-x86_64-macos``; ``TestPhaseV1252_`` executes the Linux leg against a
local listener. Everything else in ``std.net`` (``net_listen``,
``net_accept``, ``net_read``, DNS hostnames, ``udp_*``) is still **refused BY
NAME** with ``error[K145]``, and ``native-x86_64-windows`` still refuses all
native sockets until its ``ws2_32`` export walk lands. The C23 path keeps the
full ``std.net`` surface and builds and runs the same program on every host.

The macOS socket image is structurally validated only: this repository has no
macOS runner and no Intel-Mac host, so its syscall numbers are unverified at
runtime. The full decision and its evidence are in
``docs/audit/V1.2.52-NET-DECISION.md``.

Address validation is the one networking-adjacent capability that *is*
C-free today: ``std.netaddr`` provides ``netaddr_valid_port`` (an
``int``-only validator that lowers on both engines' native paths) and
string-based IPv4/host validators that run on C23 on both engines and on the
Go native backend. The self-hosted native driver refuses the string-taking
validators by name with ``error[K145]`` and writes no image; the boundary is
gated by ``TestPhaseNATNetAddr_`` and documented in :doc:`/status/natnet`.

Transport TLS (v1.2.17) remains C23-only: ``https_request``, ``https_get``
and ``https_post`` use WinHTTP/Schannel on Windows and OpenSSL on POSIX, and
the native target carries neither an HTTPS client nor a TLS handshake even
where it can now open a plain socket (v1.2.52). Native programs that use these
names are refused by name.

OS metrics and process enumeration (v1.2.19) follow the same rule:
``os_current_pid``, ``os_cpu_total``, ``os_memory_total_mb``,
``os_memory_available_mb``, ``os_uptime`` and ``os_processes`` are C23-only.
The native runtime has no OS process/metric syscalls and refuses the ``os_*``
builtins by name (``TestPhaseV1219_NativeRefused``).

UDP datagrams and WebSocket text frames (v1.2.21) follow the same rule:
``std.net.udp_*`` and ``std.http.ws_*`` are C23-only. They refuse by name on
the native target and are K108-rejected on WASM; the loopback gate proves real
datagrams and RFC 6455 frames on both front ends.

The real SQLite driver (v1.2.22) is also C23-only: ``std.db.db_sqlite_*``
compiles the vendored SQLite amalgamation into the generated program. The
native runtime has no FFI/SQLite linkage and refuses the surface by name;
WASM remains K108-gated.

Atomics (``@atomic_*``)
-----------------------

The C-free native target has **no atomic primitives** — no ``lock``
prefix, no ``cmpxchg``, no memory fences. Consequently ``@atomic_load``,
``@atomic_store``, ``@atomic_fetch_add``, ``@atomic_fetch_sub``,
``@atomic_exchange`` and ``@atomic_cas`` are **deliberately unavailable**
on ``native-x86_64-*`` and are refused BY NAME with ``error[K145]``. The
C23 path keeps the full ``@atomic_*`` surface via C11 ``<stdatomic.h>``.

GUI capability (v1.2.28 platform decision)
------------------------------------------

The C-free native target has **no windowing backend** (its OS surface is a
small raw-syscall set on POSIX and a PEB-resolved kernel32 import set on
Windows), so ``gui_available()`` is refused BY NAME with
``error[K145]`` and writes no image. The C23 path keeps the ``std.gui``
capability surface on both engines: ``gui_available()`` returns ``false``
because no GUI runtime is linked yet. This is a capability probe, not a
working GUI; the real ImGui/GTK FFI binding is a later slice. WASM stays out
of scope under the K108 boundary.

Dynamic-library boundary (v1.2.34 follow-up)
--------------------------------------------

**No target supports dynamic library loading from a Karkain program.** The
C-free native images have no dynamic loader, and ``dlopen``/``dlsym`` are not
language builtins on either engine. The in-process ``pkg/jit`` FFI registry is
a **simulation**: it opens no OS handle (``Handle == 0``) and real symbol
resolution and native calls always fail; only manually registered symbols
resolve. ``import "C"`` blocks are still accepted as syntax, but a typed C
call is **not proven to link** (a measured, separate defect recorded in
``docs/audit/V1.2.34-DYNLIB-BOUNDARY.md`` §5). Gates:
``TestPhaseV1234D_`` and the ``not_supported`` row in
``docs/inventory/native-feature-matrix.json``.

The self-hosted driver lowers ``for x in arr`` for an **array variable**,
including nested loops, ``break``/``continue`` and an index inside the loop
body. The iterator must be a variable with a frame-resident header: a literal
``for x in [1, 2]`` is refused by both engines. Executed PE goldens and a
byte-for-byte Linux ELF differential against the Go oracle live in
``pkg/cli/phase151a9i_forin_test.go``; the machine-readable ledger is
``docs/inventory/native-feature-matrix.json``. A ``push()`` program built
through the native CLI target is still refused by the PE patch guard -- a
pre-existing defect pinned by the same gate, not a for-in limitation.

Engine selection vs. target ownership
-------------------------------------

Ownership of a native target and the default engine are two separate
facts, and both are worth stating precisely:

- The **default engine** is the self-hosted engine (kcc) unless
  ``--engine go`` or ``KARKAIN_ENGINE=go`` says otherwise.
- A native target requested under kcc is answered by kcc. Where kcc owns
  the target it emits it; where it does not, it refuses with ``K116``
  and names the target. It never hands the request silently to the Go
  backend — the earlier behaviour, measured in
  ``docs/audit/PHASE-151-BASELINE.md`` §1.1, produced a Go image with no
  signal that the engine had changed.
- The Go engine remains a supported, documented path for all three
  targets. It is the **reference** implementation the native differential
  compares against, not a required fallback.
- With no explicit ``--target``, both ``karkain run`` (v1.2.35) and direct
  ``kcc run`` (v1.2.38) select the host's native target when kcc's own
  driver can lower the program; a refusal keeps the C23/gcc path. An
  explicit ``--target`` is never rewritten. The native emitters are
  x86_64-only, so this implicit default is for x86_64 hosts.

Verified status of this claim
-----------------------------

``native-x86_64-windows`` is marked self-hosted because kcc-built
images have been **executed** and produced correct output
(``pkg/cli/phase151_kcc_native_test.go``). The Linux ELF is emitted by
kcc through the same driver and is compared byte for byte against the Go
oracle; its **execution** evidence comes from the Linux CI leg, because
this development host is windows/amd64 with no WSL and no Docker.

The macOS row is marked self-hosted on **execution** evidence as of
v1.2.15: a ``macos-13`` CI leg runs ``TestNativeMachOExec``, which
executes the Mach-O image and checks exact stdout bytes. Where no runner
exists (Apple Silicon, or a host without Rosetta), the structural pins
in ``TestNativeMachO`` remain the evidence.

.. seealso::

   :doc:`/tools/target` — the ``karkain target`` command.
   :doc:`target-triples` — accepted triple forms and normalization.
   :doc:`cross-compilation` — what builds where, and the honest matrix.

Native KAMA memory (v1.2.x)
---------------------------

The C-free native target can execute a bounded memory lifecycle written in
pure Karkain: reference-counted boxes and region arenas over the image's
writable segment. The allocator policy is emitted by the self-hosted driver
from ``.kark``; no C compiler, generated C, C runtime or Go runtime is needed.
The ``std.kama`` wrappers execute there too; a runtime size is validated
before allocation (positive, divisible by 8, at most 4080 bytes) while an
invalid literal is refused by name with ``error[K145]``. The Go native backend
does not lower these builtins and refuses them by name. Region teardown
invalidates allocations but does not return bytes to the OS.
