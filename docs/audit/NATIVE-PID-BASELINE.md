# Native process ID (Chunk B)

## Change

`src/compiler/native_value.kark`: the existing `os_pid` builtin (already registered in `sema.kark` / `checker.kark` for the C23 OS-metrics runtime) is now accepted by the native scanner and lowered through `natABISysGetPid` — the same `getpid` path already used by `os_current_pid`. Windows/macOS are refused by name before an image is written.

New fixture `examples/native_pid/main.kark`; CI gate added; execution is CI-only on this windows/amd64 host.

## Evidence

Fresh kcc: Linux reports `[ok] native supported` and emits a 348-byte ELF; Windows gives a named `error[K145]` refusal.

## Not claimed

No byte-identity, no KIR pin prediction (CI must measure), no change to the C23 implementation.
