.. _memory-model:

Memory Model
============

Value representation
--------------------

Every Karkain value is a tagged union (``Value``) with one of the
following type tags:

``TYPE_INT``
  64-bit signed integer, stored unboxed.

``TYPE_FLOAT64``
  64-bit IEEE 754 double, stored unboxed.

``TYPE_BOOL``
  ``true`` / ``false``.

``TYPE_STRING``
  Length-prefixed UTF-8 byte array (heap-allocated, managed by the
  runtime).

``TYPE_ARRAY``
  Dynamic array of ``Value`` pointers (heap-allocated, managed by the
  runtime).

``TYPE_STRUCT``
  Map-based container — field names are string keys.

``TYPE_OPTION``
  Tagged wrapper: ``some(value)`` or ``none``.

``TYPE_RESULT``
  Tagged wrapper: ``ok(value)`` or ``err(message)``.

Equality is value-level — ``values_equal`` compares by type tag and
contents, not by pointer identity.

Ownership
---------

Karkain uses **lexical-scope ownership** (Borrow Checker, Phase 51):

* Variables own the values they bind.
* Ownership transfers on re-binding or scope exit.
* Dead-name analysis prevents use after scope end.

There is no runtime reference counting or garbage collector — heap
containers (strings, arrays, maps) are managed by the C runtime's
arena allocator (Phase 101/102).

Heap-managed containers
-----------------------

Strings, arrays, and maps are **heap-allocated**:

* ``make_string`` / ``make_array`` / ``make_map`` create heap cells.
* ``karkain_memory.c`` provides the arena allocator
  (``karkain_arena_alloc`` / ``karkain_arena_reset``).
* ``karkain_mem.c`` provides a coalescing free-list allocator on top of
  the arena (``karkain_mem_alloc`` / ``karkain_mem_free``).

Concurrency (Phase 107)
-----------------------

The concurrency runtime adds:

* **Work-stealing task scheduler** — fixed pool of workers, bounded grab
  queue, per-worker wake condvar.
* **Bounded/unblocking channels** — ``channel()``, ``chanSend()``,
  ``chanClose()``, ``receive()``.
* **Actors** — serialised mailbox dispatch with state cell.

All concurrency primitives are implemented in C
(``runtime/concurrency/c/``) and embedded into generated assemblies.

Stack frames
------------

Each function call pushes a frame onto the C call stack.  The maximum
depth is ``KARKAIN_MAX_FRAMES`` (128).  ``karkain_frame_enter`` /
``karkain_frame_leave`` bookend every function body and power the stack
trace on runtime errors.


Explicit move (v1.2.44)
=======================

``move(x)`` is a compile-time ownership annotation: it marks a binding as
consumed and is lowered to the operand expression itself, so it has no runtime
cost in generated C. Both engines accept it in initializers, print arguments,
larger expressions and call arguments:

.. code-block:: kark

   let x = 1
   let y = move(x)      // y == 1
   print(move(x))       // 1
   let z = move(x) + 2  // 3

.. note::

   Both engines reject use-after-move and double-move since v1.2.44 slice 2.
   The Go front end reports borrow-check diagnostics; ``kcc`` reports
   ``error[K003]`` with the same phrases. Gate: ``TestPhaseV1244B_``.

Explicit allocation and free (v1.2.44 slice 5)
==============================================

Memory is runtime-managed. ``alloc(T, n)`` builds a managed array of ``n`` zero
slots, and ``free(p)`` is a **no-op cast** in the generated C on both engines:

.. code-block:: karkain

   let p = alloc(int, 2)
   p[0] = 42
   print(p[0])   // 42
   free(p)
   print(42)     // 42

The historical ``alloc T[n]`` spelling in earlier pages was a documentation
error, not a compiler defect: it never parsed. ``alloc(int, n)`` is the real
grammar and is pinned by ``TestPhaseKAMARuntime_AllocationRegression``.

This is deliberate (Phase 121): introducing real deallocation would create
use-after-free and double-free hazards in a language whose containers are
managed by the runtime arena and free list. A second ``free`` is therefore
safe, and a value remains usable after ``free``. Both engines emit
``(void)(p)`` and neither calls the C ``free()`` on the managed value; gate
``TestPhaseV1244E_``.

.. note::

   Indexing the raw ``alloc`` result is a separate, pre-existing defect that
   fails identically on both engines. It is outside this contract.

Native memory foundation (v1.2.x)
---------------------------------

Karkain now has four distinct memory layers; they must not be conflated:

* **Compile-time ownership enforcement**  -  the checker rejects invalid
  borrow/escape/ownership programs before code generation.
* **Analysis-only planners**  -  ``escape``, ``destroy``, ``alloc-plan``,
  ``rc-plan``, ``arena-plan`` and ``strategy`` emit decisions and metadata,
  never executable memory management.
* **C23 executable runtime**  -  ``std.kama`` calls real ``karkain_rc_*`` and
  ``karkain_region_*`` code on both engines.
* **C-free native executable runtime**  -  the self-hosted driver emits RC boxes
  and region arenas into the writable image segment mapped by the OS loader.
  The bump allocator and all policy live in ``.kark``
  (``src/compiler/native_value.kark``); no generated C, C runtime or Go
  runtime is required. The ``std.kama`` wrappers also execute there: their
  runtime size is validated before allocation (positive, divisible by 8, at
  most 4080 bytes) and a bad literal is refused at compile time with
  ``error[K145]``. A null RC handle returns ``0`` on every path.

Region teardown resets and invalidates allocations; it does **not** return
bytes to the operating system, because the backing store is a static image
region. No tracing garbage collector exists.
