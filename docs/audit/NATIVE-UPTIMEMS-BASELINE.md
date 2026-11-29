# Native uptime in milliseconds (Chunk B)

## Change

`src/compiler/native_value.kark`: the existing `os_uptime_ms` builtin now lowers natively from `sysinfo.uptime` (seconds) multiplied by 1000. Windows/macOS are refused by name before an image is written. This reuses the sysinfo path added for the metrics chunk; no new builtin registration was needed.

New fixture `examples/native_uptimems/main.kark` and CI gate; execution is CI-only on this windows/amd64 host.

## Evidence

Fresh kcc: Linux reports `[ok] native supported` and emits a 224-byte ELF; Windows gives a named `error[K145]` refusal.

CI measured `whole-tree kir text = 21498` against 21490; both assertion sites were re-pinned to **21498 from that measurement only**, with the chains extended. No value was predicted locally.

## Not claimed

No byte-identity, no KIR pin prediction (CI must measure), no change to the C23 implementation.
