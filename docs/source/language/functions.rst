.. _functions:

Functions
=========

Syntax
------

Functions are declared with ``func``:

.. code-block:: kark

   func double(n: int): int {
       return n * 2
   }

   func greet(name: string): string {
       return "hello " + name
   }

Parameters
----------

* Type annotations on parameters are optional.
* Return-type annotation is optional (inferred from the ``return`` value).

.. code-block:: kark

   func add(a, b) {
       return a + b
   }

Recursion
---------

Functions may call themselves directly:

.. code-block:: kark

   func fib(n: int): int {
       if n <= 1 {
           return n
       }
       return fib(n - 1) + fib(n - 2)
   }

   print(fib(10))        // 55

Forward declarations
--------------------

Functions may be called before their declaration — the resolver resolves
names across the entire file:

.. code-block:: kark

   greet()              // works even though greet is declared below

   func greet() {
       print("hello")
   }

Closures
--------

Closures and ``fn`` literal expressions are supported and gated on both
engines: captures (including capture mutation), nested closures and
first-class function values are lowered and byte-identical on Go and kcc
(Phases 130 and 133; see ``SPEC.md`` §3.7 and ``examples/closures/``).
Returning a closure that captures function-local state is rejected at check
time because the captures would dangle.
