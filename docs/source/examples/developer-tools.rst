Developer Tools
===============

:implemented:`Implemented` — this category documents tools *for* Karkain
(the CLI, engines, formatter, LSP, profiler) and carries example programs in
``examples/15-developer-tools/`` that exercise them.

Corpus

.. list-table:: examples/15-developer-tools/
   :widths: 32 68
   :header-rows: 1

   * - File
     - Demonstrates
   * - ``01_hello_toolchain.kark``
     - The write → build → run loop for any environment
   * - ``02_assertions_test.kark``
     - ``kark test`` discovery of ``*_test.kark`` files +
       language-level ``assert / assert_eq / assert_ne``

The toolchain loop
------------------

.. code-block:: console

   $ kark check examples/15-developer-tools/01_hello_toolchain.kark
   $ kark build examples/15-developer-tools/01_hello_toolchain.kark -o bin/hello.exe
   $ kark run   examples/15-developer-tools/01_hello_toolchain.kark

Run the test file through the real test runner:

.. code-block:: console

   $ kark test examples/15-developer-tools/02_assertions_test.kark

Expected summary:

.. code-block:: text

   3 passed; 0 failed; 0 skipped; 3 total

What the CLI covers today

* ``kark check`` — syntax + semantics, exit 3 on error, ``--format=json``
* ``kark build`` — native executable (PE32+ on Windows, ELF elsewhere)
* ``kark run`` — build + run in an isolated working directory
* ``kark test`` — ``*_test.kark`` discovery, ``--filter``, exit 4 on failure
* ``kark debug`` — trace (frame enter / line) on stderr
* ``kark prof`` — call counts, inclusive/exclusive timing, flame-graph data
* ``kark target`` — host triple + supported target matrix
* ``kark fmt`` / ``kark lint`` / ``kark explain`` / ``kark lsp``

Each command is documented in :doc:`/tools/index`.

.. seealso::

   :doc:`/tools/index` — the full command reference.
   :doc:`/getting-started/test` — the testing workflow.