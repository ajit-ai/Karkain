# Native OS-memory builtins (Chunk B)

## Change

`src/compiler/native_value.kark`: the existing `os_total_mem_mb` and `os_available_mem_mb` builtins (registered for the C23 OS-metrics runtime) are now accepted by the native scanner and lowered via the existing `natEmitSysinfo` selectors 1 and 2. Windows/macOS are refused by name before an image is written.

New fixture `examples/native_memaliases/main.kark` and CI gate; execution is CI-only on this windows/amd64 host.

## Evidence

Fresh kcc: Linux reports `[ok] native supported` and emits a 227-byte ELF; Windows gives a named `error[K145]` refusal.

## Not claimed

No byte-identity, no KIR pin prediction (CI must measure), no change to the C23 implementations.
