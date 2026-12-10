# Network address validation (`std.netaddr`)

Pure-Karkain address validation, with no sockets and no external network.

- `01_validate.kark` — port and IPv4/host validation, exact output on both
  C23 engines (`1/0/1/0/1/1/0/0/0/1/0/0`).

The integer `netaddr_valid_port` validator also lowers on the C-free native
target on **both** engines. The string validators run on C23 on both engines
and on the Go native backend; the self-hosted native driver refuses them by
name with `error[K145]` and writes no image. `std.net` sockets remain
deliberately C23-only by the frozen v1.2.10 platform decision.

Gate: `TestPhaseNATNetAddr_`. See `docs/source/status/natnet.rst`.
