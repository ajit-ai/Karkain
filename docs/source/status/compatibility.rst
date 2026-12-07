====================
Compatibility Policy
====================

Karkain 1.2.0 defines what external developers may rely on between
releases. This policy is governed by the formal SemVer policy
(:doc:`/development/semver-policy`) and the version-wise development plan
(``docs/audit/KARKAIN-VERSION-PLAN.md``).

.. contents:: Sections
   :local:
   :depth: 1

Guarantee levels
================

.. list-table:: Guarantee levels
   :widths: 22 78
   :header-rows: 1

   * - Level
     - Policy
   * - Stable Core
     - Reliable. Changes are deliberate, documented in
       :doc:`/release-notes`, and accompanied by a regression test. A
       change to the published stable surface requires a documented
       justification and a migration note.
   * - Experimental
     - May change between releases without notice. Read the specific
       :doc:`/status/experimental` or :doc:`/status/scope` entry to know
       exactly why a surface is experimental.
   * - Planned / Not Yet Implemented
     - No compatibility guarantee. Nothing in a plan is part of the API
       until a gate test exercises it through the real pipeline.
   * - Release Candidate
     - Between the Beta 1 line and a release candidate, only
       release-blocking corrections (bugs, security, compatibility breaks,
       deterministic-correctness fixes) are made.

Karkain 1.2.0 versioning
=========================

The ``v1.2.0`` ``Stable Build`` label applies from the v1.2.0 release
(Sovereignty I). The ``v1.1.0`` label applied from Phase 142; before that,
1.0.0 (``v1.0.0``, Phase 119), Beta 1 (``v0.117.x``) and Developer Preview
(``v0.115.x``) carried the earlier lines. 1.0.x continues as the LTS line.
The versioning convention is:

* ``Karkain Compiler v1.2.0 (... Stable Build)`` — the current Stable line.
* ``VERSION`` at the repository root: ``1.2.0``.
* Patch releases within the 1.0 line stay ``1.0.x`` (LTS).

Versioning
==========

* The minor version (``0.x``) signals the public-surface stability level.
* Within a Beta line, patch levels are used for corrections.
* Engine behavior: the Go front end and the self-hosted ``kcc`` engine share
  the same version identity and produce byte-identical output on the gated
  corpus. A divergence in a ``Implemented`` feature is a defect, reported
  through the issue tracker.

What is covered
===============

* The Beta API snapshot: :doc:`/reference/stable-api`.
* The stable diagnostic/exit-code contract
  (:doc:`/reference/diagnostics`).
* The target model (:doc:`/targets/target-triples`).
* Both engines (Go front end and ``kcc``).

What is not covered
===================

* Anything labeled :experimental:`Experimental` or :planned:`Planned`.
* The exact text of diagnostics, which may be reworded as long as the
  error-code contract is preserved.
* Toolchain internals (IR formats, C emission details, cache layout).

Public command migration (v1.3.0 GA S1)
=======================================

``kark`` is the canonical public command for ``--version``, ``check``, ``run``,
``build`` and ``test``. In S1 it is a temporary adapter built from the same
source as ``karkain``; this establishes command identity only and does **not**
claim native toolchain ownership. Migration of compiler orchestration into
native ``.kark`` and removal of permanent Go/GCC dependencies are later slices.

No compatibility surface is removed: ``karkain``, ``kcc``, ``--engine
go|kcc``, ``KARKAIN_ENGINE`` and ``KARKAIN_KCC`` (a compiler **binary path**)
continue to work unchanged. An unsupported engine is refused by name, never
silently handed to another engine.

Check orchestration (v1.3.0 GA S2-A)
====================================

``kark check`` is validated by the native Karkain orchestration layer in
``src/compiler/kark_cli.kark``, reached through ``kcc kark-check``. A temporary
Go launcher still selects the compiler binary and maps ``[ok]`` to exit 0/3;
it does not reimplement validation, and a native failure is never silently
replaced by a Go-side check. Command arguments, diagnostics and exit codes are
preserved. Removal of that launcher is S3, not this slice.

A pre-existing parser limitation remains: a dangling binary operator such as
``let x = }`` does not terminate in the self-hosted parser. The S2-A gate uses
a semantic-error negative and bounds direct driver calls with a timeout; the
defect is recorded in the baseline note rather than hidden.

Run orchestration (v1.3.0 GA S2-B)
==================================

``kark run`` has a native Karkain orchestration surface in
``src/compiler/kark_cli.kark`` (``kcc kark-run``), exercised directly by its
gate. **The public default remains the temporary Go adapter**: making the
native driver the default regressed the stdlib corpus in CI run
``47744069300`` (SQLite extra-source linking, per-host TLS flags, byte-exact
stdout). Those are demonstrated language/runtime boundaries, not defects to
conceal with a Go fallback — the native driver is kept and gated directly,
while the public path stays as it was before S2-B until S3 can remove the
dependency properly.

Boundary: the C-free native backend has no process-execution builtin, so S2-B
orchestrates the C23 run path natively. This is not a claim of full
toolchain independence.

Build orchestration (v1.3.0 GA S2-C)
====================================

``kark build`` has a native Karkain orchestration surface in
``src/compiler/kark_cli.kark`` (``kcc kark-build``), exercised directly by
``TestPhaseV130GA_S2C_``. It selects C-free targets only, honours
``--target``/``--output``, and delegates image creation to the compiler
's existing `buildNativeFile`. **The public default still uses the
temporary Go adapter**: C23 generation/linking, SQLite extra-source and
artifact caching remain Go-owned (S3). Unsupported targets are refused by
name with ``error[K145]``; there is no silent Go fallback.

Test orchestration (v1.3.0 GA S2-D)
===================================

``kark test`` has a native Karkain orchestration surface in
``src/compiler/kark_cli.kark`` (``kcc kark-test``), exercised directly by
``TestPhaseV130GA_S2D_``. It drives the self-hosted ``runTests`` runner,
preserves the Go-parity PASS/FAIL summary and filter semantics, and emits a
``[kark-exit]`` protocol (4 on failure, 0 on success). A missing ``.kark``
file is refused by name with ``error[K145]``. **The public default still
uses the temporary Go adapter**; C23 compilation through ``gcc`` inside
``compileRunDriver`` and the launcher exit mapping remain (S3).

Native extra-source and link model (v1.3.0 GA S3b)
==================================================

The platform, TLS and extra-source decisions for the C23 link paths now
live in ``src/compiler/kark_cli.kark`` (``natLinkCommand``), not in Go.
The C-free native build path invokes neither Go nor gcc, verified with
failing shims and a positive control (``TestPhaseV130GA_S3B_``). Missing
extras are refused by name with ``error[K145]``. **The public adapter
still performs C23 staging and linking**; that removal is S3/S3a.

Stdout byte fidelity (v1.3.0 GA S3c)
====================================

The native ``.kark`` run driver is byte-identical to the Go engine across
all nine frozen stdlib examples (``TestPhaseV130GA_S3C_``). The historical
missing-blank-line regression was in the CLI adapter, not the driver, and
S2-B reverted that default. The only remaining driver addition is the
temporary ``[kark-exit]`` protocol line, which the gate asserts explicitly.

Feedback on a breaking change
=============================

If you believe a documented stable behavior changed, open a bug report with
the exact before/after behavior. Compatibility regressions are treated as
release blockers during the Beta/RC preparation period (see
:doc:`/development/feature-freeze`).

.. seealso::

   :doc:`/status/scope` — the authoritative status matrix.
   :doc:`/development/feature-freeze` — the temporary freeze policy.
   :doc:`/reference/stable-api` — the Beta API snapshot.
   :doc:`/reference/compatibility` — Go front end vs. ``kcc`` engine parity.