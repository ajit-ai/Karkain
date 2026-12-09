Native networking qualification (v1.2.x)
=========================================

Status: :implemented:`Implemented` — address validation.

The C-free native target has **no socket syscalls** (see
:doc:`/targets/host-targets`), so ``std.net`` sockets remain refused by name
with ``error[K145]`` on both engines. That decision is frozen in
``TestPhaseV1245E_`` and is not weakened here.

What *is* implementable in pure Karkain today is address validation:

.. list-table:: ``std.netaddr`` capability boundary
   :widths: 34 20 20 26
   :header-rows: 1

   * - Operation
     - C23 (Go + kcc)
     - Native (Go backend)
     - Native (kcc driver)
   * - ``netaddr_valid_port(int)``
     - executes
     - executes
     - int-only standalone path executes; the full module is refused
       because it also contains string-taking validators
   * - ``netaddr_is_digit`` / ``netaddr_is_ipv4`` / ``netaddr_valid_host``
     - executes
     - executes
     - refused by name (``error[K145]``), no image written

All validators return ``1`` (valid) or ``0`` (invalid). The example
``examples/netaddr/01_validate.kark`` prints the same exact bytes on both C23
engines; ``TestPhaseNATNetAddr_`` pins the four-path boundary, the frozen
socket refusal, and PATH-shim evidence that the native path invokes no
``gcc``, ``go``, ``clang`` or ``cl`` while a C23 positive control does.

.. note::

   This does **not** close the v1.3.0 GA networking condition: a real
   ``std.net`` program still cannot build or run on the C-free native target.
   It closes only the address-parsing/validation part of that condition with
   executable evidence.
