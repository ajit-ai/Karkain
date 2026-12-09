``std.netaddr`` — address validation
====================================

Pure ``.kark`` helpers for validating TCP/UDP ports, IPv4 literals and host
names without sockets or external network access.

.. list-table::
   :widths: 40 60
   :header-rows: 1

   * - Function
     - Behaviour
   * - ``netaddr_valid_port(port)``
     - ``1`` iff ``1 <= port <= 65535``; lowers on the C-free native target
       on both engines.
   * - ``netaddr_is_ipv4(text)``
     - ``1`` for four dotted octets of at most three digits, each ``<= 255``.
   * - ``netaddr_valid_host(text)``
     - ``1`` for a non-empty dotted ASCII host with no empty label.

All validators return ``1``/``0``. The string-taking validators run on C23
on both engines and on the Go native backend; the self-hosted native driver
refuses them by name with ``error[K145]`` and writes no image. Sockets remain
C23-only by the frozen v1.2.10 decision. See :doc:`/status/natnet` and
``examples/netaddr/01_validate.kark``; gate ``TestPhaseNATNetAddr_``.
