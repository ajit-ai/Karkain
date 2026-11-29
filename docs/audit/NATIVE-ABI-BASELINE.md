# Native ABI contract — foundation of Chunk B

**Status:** implemented and executed, not yet pushed (branch `feature/native-syscall`, stacked on PR #78).

## Files

| File | Change |
|---|---|
| `src/compiler/native_abi.kark` | **new** — pure constants: value unit 8 bytes, frame alignment 16, staging depth 64, Darwin prefix `33554432`, Linux/Darwin write, exit, read, openat, close and getdents syscall numbers. No emission and no mutable state. |
| `src/compiler/native_value.kark` | `natSysWrite` / `natSysExit` now delegate to `natABISysWrite` / `natABISysExit`. Values unchanged. |

## Why

`native_value`, `native_emit` and the coming `native_fs` / `native_process` / `native_net` modules all need the same syscall numbers and layout rules. `PHASE-151B` records the failure mode: hand-converted hex constants (`0x0F` written as 21) emitted non-x86 bytes. Darwin values stay as `33554432 + n`, never as hand-converted decimals.

## Evidence

- Rebuilt kcc from the edited `.kark` tree.
- `examples/native_arith/main.kark` executed on the native PE target: exact stdout `3/2/-2/1/0/1`, exit 0. No behavior change from the refactor.

## Not claimed

No new capability yet — this is the shared contract, not a feature. No KIR pin is predicted; CI must measure the new whole-tree count when this branch gets its PR. Windows `CreateFileA` is not in the PEB bootstrap, so file I/O on Windows remains a separate decision.
