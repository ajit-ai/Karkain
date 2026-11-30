# Withdrawal: sysinfo RAM/uptime-ms native lowering

## Defect (measured)

`os_total_mem_mb`, `os_available_mem_mb` and `os_uptime_ms` were lowered through `natSysinfoToMB`. Locally, with a freshly built kcc, `karkain build --target native-x86_64-linux` reported:

```
the self-hosted engine emitted a structurally invalid image:
entry 0x400149 outside image
```

The emitted ELF is 227 bytes with one `PT_LOAD`; `.text` is 107 bytes of zeros with only `2D 0A` at the end, while `_start` resolves to offset 209. The image can never execute. The hardened CI gate surfaced this on the main push (`uptime is not an integer: <the message>`).

`os_uptime_seconds` and `os_cpu_count` use the same syscall but NOT `natSysinfoToMB`; they still emit valid ELFs (356 bytes, entry 0x153) and remain supported.

## Correction

`src/compiler/native_value.kark` now refuses the three withdrawn builtins by name on **all** targets, before any image is written, with a message naming this note. Their C23 implementations are unchanged.

CI gates for those fixtures now assert the named refusal; the general metrics fixture exercises only `os_uptime_seconds` and `os_cpu_count`.

CI measured `whole-tree kir text = 21521` against 21531; both assertion sites were re-pinned to **21521 from that measurement only**, with the chains extended. The count dropped because code was removed.

## Not claimed

No root cause inside `natSysinfoToMB` is asserted — the arithmetic and rotine look plausible, and the defect class (zero-filled `.text`, stale label offset) matches the documented uninitialized-memory class. Withdrawing is the safe correction; re-enabling needs a diagnosed fix.
