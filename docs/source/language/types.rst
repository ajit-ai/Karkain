.. _types:

Types
=====

Karkain is statically typed.  The compiler performs type inference, so
**type annotations are optional** on variables, parameters, and return
values.

Primitive types
---------------

``int``
  64-bit signed integer.

``float64``
  64-bit IEEE 754 double.

``bool``
  ``true`` or ``false``.

``string``
  UTF-8 byte string (length-prefixed).

Container types
---------------

``array``
  Homogeneous, dynamically-sized list: ``[1, 2, 3]``.

``map``
  Homogeneous key→value table: ``{"a": 1, "b": 2}``.

Composite types
---------------

``struct``
  Named record with typed fields — see :ref:`structs`.

``enum``
  Tagged union with variants — see :ref:`enums`.

Language-provided carriers
--------------------------

These are part of the language itself, not standard-library modules. They are
written **bare**, without type arguments:

``Option``
  ``Some(v)`` or ``None`` — presence/absence (no null). See :ref:`errors`.

``Result``
  ``Ok(v)`` or ``Err(e)`` — fallible operations (no exceptions). See
  :ref:`errors`.

``int[]`` / ``string[]``
  Element-typed arrays, used for parameter and return annotations (for example
  ``func range(start: int, end: int) -> int[]``). An unannotated ``let`` infers
  the element type from the literal.

Type annotations
----------------

Annotations are accepted but not required:

.. code-block:: kark

   let x: int = 42
   let y: int = 42     // explicit type required in official programs

   func double(n: int): int {
       return n * 2
   }


Structured type values (v1.2.43 D4)
===================================

Both engines now record a **structured type value** for an annotation rather
than relying on its spelling alone. The Go front end uses ``sema.Type``
(kind, name, element type); the self-hosted ``kcc`` checker uses an equivalent
``[kind, name, elem]`` value built in ``src/compiler/atypes.kark``. The
``primitiveTag`` helper used by the checker is derived from that value, so the
canonical spelling ``float64`` and its aliases (``float``, ``f64``, ``f32``)
are recognised identically by both engines.

This closed a measured cross-engine gap: before D4, ``float64 x = "hi"`` was
rejected by the Go front end but **accepted** by ``kcc`` (its tag table omitted
``float64``). It is now refused on both with ``error[K112]`` naming the
declared type and the initializer kind.

.. code-block:: kark

   float64 x = 1.5      // accepted: matching float initializer
   float64 bad = "hi"   // error[K112] on both engines

Array spellings (``int[]``) are also represented structurally; the checker
stays conservative for container and named types, so it does not reject a
program whose static type cannot be proven. Inference remains best-effort
metadata — it does not change emitted code. Full type inference, generics and
constraints are separate later work.