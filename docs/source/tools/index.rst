=====
Tools
=====

Karkain ships a real CLI covering build, run, test, fmt, lint, debug,
prof, target, pkg, lsp, workspace, clean, explain and bench.

.. toctree::
   :maxdepth: 2

   cli
   build
   run
   test
   debug
   profile
   fmt
   target
   lsp
   packages

Quick start
===========

.. code-block:: console

    $ kark run hello.kark          # compile and run
    $ kark build hello.kark        # compile to native executable
    $ kark test                    # discover and run *_test.kark files
    $ kark fmt .                   # format all .kark files in place
    $ kark prof hello.kark         # profile a program
    $ kark target                  # list supported targets

The toolchain has two compiler engines. The default is ``kcc`` (the
self-hosted compiler); the Go front end is available via
``--engine go`` or ``KARKAIN_ENGINE=go``.

.. seealso::

   :doc:`/getting-started/installation` — install the toolchain.
   :doc:`/getting-started/build` — build workflow details.
   :doc:`/getting-started/run` — run workflow details.
