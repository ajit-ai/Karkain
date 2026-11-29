# Native CPU count (Chunk B)

## Files

| File | Change |
|---|---|
| `src/compiler/native_abi.kark` | `natABISysinfoProcs()` = 80 (unsigned short in struct sysinfo). |
| `src/compiler/native_sys.kark` | selector 3 loads the qword and masks with 0xFFFF. |
| `src/compiler/native_value.kark` | existing `os_cpu_count` builtin is now accepted by the native scanner, dispatched to sysinfo selector 3, and refused by name on Windows/macOS. |
| `examples/native_cpu/main.kark`, `.github/workflows/ci.yml` | executed fixture and gate. |

No new builtin registration: `os_cpu_count` already exists in `sema.kark` / `checker.kark` as an OS-metrics builtin. An initial attempt to register it again produced duplicates in both tables and was reverted before building; the native driver simply takes over an existing name.

## Evidence

Fresh kcc: Linux `native-check` accepts and emits a 224-byte ELF; Windows refuses with `error[K145]`. CI executes the ELF on `ubuntu-latest` and asserts a positive integer.

CI measured `whole-tree kir text = 21486` against 21478; both assertion sites were re-pinned to **21486 from that measurement only**, with the chains extended. No value was predicted locally.

## Not claimed

No byte-identity, no KIR pin prediction (CI must measure), no change to the C23 implementation of `os_cpu_count`.
