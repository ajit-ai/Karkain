.. _mutability:

Mutability and binding forms
============================

.. versionadded:: v1.2.43 B2

Karkain has four binding forms. All are accepted by **both** engines (the Go
front end and the self-hosted ``kcc`` engine) with identical observable
behaviour:

.. code-block:: kark

   let mut counter = 0     // explicitly mutable (D-1)
   var counter = 0         // deprecated alias for `let mut` (D-2)
   let counter = 0         // plain `let` — still mutable this release (D-3)
   const LIMIT = 10        // compile-time constant, never mutable

``let mut``
-----------

``let mut NAME = expr`` declares a binding that may be reassigned. The ``mut``
is recorded on the declaration by the Go parser; the self-hosted engine
accepts the same syntax. Reassignment is a plain ``NAME = expr`` statement.

``var`` is a deprecated alias
-----------------------------

``var`` remains accepted and means exactly ``let mut`` (D-2). It is
**deprecated**: new code should use ``let mut``. A compiler *warning* for
``var`` is deliberately not emitted in this release — see "Deferred boundaries"
below. Existing programs using ``var`` keep compiling and keep their meaning.

Plain ``let``
-------------

Under decision D-3, plain ``let`` stays mutable in this release and carries a
deprecation *flag*: the immutability flip is a major-version boundary, not a
change to make inside v1.2.x. A program that reassigns a plain ``let`` binding
still builds and runs identically on both engines.

``const`` is the only immutable form
------------------------------------

``const`` bindings cannot be reassigned; doing so is a compile-time error on
both engines (``error[K002]`` on the Go front end, ``error[K113]`` on ``kcc``).
Integer ``const`` expressions are folded at compile time (v1.2.43 B1); see
:doc:`constants`.

Deferred boundaries
-------------------

The owner's D-1..D-6 decisions are recorded in
``docs/audit/UNIFIED-TYPE-DECLARATION-DESIGN.md`` §7. The following are
**not** implemented here and must not be assumed available:

* **D-5** — mutability is binding-level only. There is no per-field or
  per-parameter ``mut``; do not write one expecting it to change semantics.
* **D-6** — ``public`` bindings are immutable. ``public let mut`` and
  ``public var`` exports are not permitted; mutable public exports are
  outside the current surface.
* **Deprecation warnings** — ``var`` and plain ``let`` are documented as
  deprecated, but no compiler diagnostic is emitted for them in this
  release. Adding one needs a parity-preserving diagnostic surface on both
  engines; kcc's ``NODE_VAR_DECL`` is also produced by every type-first
  declaration, so a node-type warning would fire on the whole corpus.
* **Immutability enforcement** for plain ``let`` is deferred to a later
  version boundary (D-3).

Verification
------------

``pkg/cli/phase_v1243b2_letmut_test.go`` (``TestPhaseV1243B2_``) asserts exact
stdout for all four forms on both engines, the ``var`` ↔ ``let mut`` alias
equivalence, the ``const`` contrast, and this documentation record. Its CI
step is *Run v1.2.43 B2 let-mut/var gate*.
