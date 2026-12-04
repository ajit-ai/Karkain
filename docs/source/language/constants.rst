.. _constants:

Constants
=========

.. versionadded:: Phase 112
.. versionchanged:: v1.2.43 compile-time evaluation of integer const expressions

The ``const`` keyword declares a **compile-time constant**.

Behaviour
---------

* **Function-scoped or top-level** — ``const`` is valid inside a function body
  and at top level (the latter uses type-first syntax, ``const int NAME = ...``).
* **No reassignment** — attempting to assign to a ``const`` name is a
  compile-time error (diagnostic ``K113``).
* **Type annotation is optional in a function body** — the compiler infers the
  type from the initializer expression. Top level requires a type.
* **Compile-time evaluation (v1.2.43)** — an integer const expression made of
  integer literals, earlier const references, unary ``-`` and ``+``/``-``/``*``
  is folded at compile time on both engines: both emitters substitute the
  identifier with ``make_int(N)`` directly, and top-level folded consts become
  C constant initializers. Division and modulo are deliberately **not** folded:
  they remain checked at runtime so a zero divisor still reports a diagnostic
  with its source line.

.. code-block:: kark

   const int A = 6 * 7          // 42, folded at compile time
   const int B = A + 1          // 43, A resolved from the const environment
   func main() {
       print(A)                 // emits make_int(42)
       print(B)                 // emits make_int(43)
       print(2 + 3 * 4)         // emits make_int(14)
   }

.. code-block:: kark

   func greet(): string {
       const msg = "hello"
       msg = "bye"        // error [K113]: cannot reassign constant
   }
