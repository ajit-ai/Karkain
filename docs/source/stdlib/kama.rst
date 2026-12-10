``std.kama`` — adaptive memory runtime
=======================================

Status: :implemented:`Implemented` — reference counting and region arenas.

``std.kama`` is a pure ``.kark`` surface over the KAMA runtime builtins that
v1.2.24 and v1.2.25 implemented on the C23 path. Unlike the six KAMA planning
commands (``escape``, ``destroy``, ``alloc-plan``, ``rc-plan``, ``arena-plan``,
``strategy``), every function below performs a real runtime operation.

Reference-counted boxes
-----------------------

.. list-table::
   :widths: 34 66
   :header-rows: 1

   * - Function
     - Behaviour
   * - ``kama_rc_new(value)``
     - Allocate a box holding an ``int`` payload; initial strong count 1.
   * - ``kama_rc_get(box)``
     - Read the payload.
   * - ``kama_rc_count(box)``
     - Current strong count.
   * - ``kama_rc_retain(box)``
     - Increment the strong count and return the new count.
   * - ``kama_rc_release(box)``
     - Decrement the count; destroy the box at 0. Never reuse it afterwards.

Region arenas
-------------

* ``kama_arena_new(bytes)`` creates a bump-allocated region.
* ``kama_arena_alloc(region, bytes)`` returns aligned memory or ``0`` when the
  region is exhausted; individual frees are not supported.
* ``kama_arena_capacity(region)`` / ``kama_arena_used(region)`` report bytes.
* ``kama_arena_reset(region)`` invalidates all allocations and rewinds the
  cursor in O(1); ``kama_arena_free(region)`` releases the whole region.

Bounds and null handling
------------------------

A null RC handle is safe: ``get``, ``count``, ``retain`` and ``release`` all
return ``0``. An arena allocation that does not fit returns ``0`` and leaves
the used counter unchanged. A wrong-arity call is rejected by both engines.

Engine boundary
---------------

On the C23 path the Go reference engine and the self-hosted ``kcc`` engine
produce identical output (``TestPhaseKAMARuntime_C23BothEngines``). The
self-hosted driver also executes these wrappers on the C-free native target,
with identical bytes and no gcc/go/clang/cl involvement
(``TestPhaseKAMARuntime_NativeBoundary``). The Go native backend refuses them
by name with ``error[K145]`` and writes no image; that is a capability
decision, not a silent fallback. Invalid literal sizes are refused at compile
time, while runtime-sized values are validated before allocation.

.. note::

   There is **no tracing garbage collector**. Region reset frees a whole
   region at once; RC destruction is explicit through ``kama_rc_release``.
   The KAMA planners remain analysis-only and do not affect emission.
