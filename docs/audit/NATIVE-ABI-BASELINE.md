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

## Native file write (POSIX)

New files / changes in this branch beyond the ABI baseline:

| File | Change |
|---|---|
| `src/compiler/native_fs.kark` | **new** — `natEmitFileWrite`: `openat(AT_FDCWD, path, O_WRONLY\|O_CREAT\|O_TRUNC, 0644)` → `write` → `close`, using only ABI constants. |
| `src/compiler/native_value.kark` | whole-program pre-scan `natAstStmtsHasCall` refuses `os_file_write` on Windows before any image is written; scanner validates two string locals; `natEmitIntCall` dispatches to the new emitter. |
| `src/compiler/sema.kark`, `src/compiler/checker.kark` | `os_file_write` registered as a 2-argument builtin. |

The pre-scan fixes the global-shadowing problem: `ast[1]` is the list of top-level FUNCTION declarations, so the walker must descend through `NODE_FUNC_DECL` into each body. Without that arm the first draft emitted a POSIX image on Windows.

Verified on fresh kcc built from the edited `.kark`: Windows `native-check` refuses with `error[K145]` naming the missing `CreateFileA` export; Linux `native-check` reports `[ok] native supported`; a Linux ELF image is produced (240 bytes, `7F 45 4C 46` header).

## Process identity

| File | Change |
|---|---|
| `src/compiler/native_abi.kark` | `natABISysGetPid` — Linux `__NR_getpid` 39, Darwin `33554432 + 20`. |
| `src/compiler/native_value.kark` | pre-scan refuses `os_current_pid` on Windows before an image is written; scanner accepts the zero-argument builtin; lowering is one syscall. |
| `src/compiler/sema.kark`, `src/compiler/checker.kark` | registered as a 0-argument builtin. |

Verified on a fresh kcc: Windows `native-check` refuses with `error[K145]` naming the missing `GetCurrentProcessId` export; Linux accepts and emits a 348-byte ELF.

## Process control

| File | Change |
|---|---|
| `src/compiler/native_abi.kark` | `natABISysKill` — Linux 62, Darwin `33554432 + 37`. |
| `src/compiler/native_value.kark` | pre-scan refuses process control on Windows; scanner enforces arity 2 / 1; lowering calls `kill(pid, sig)`, with `os_signal_raise` supplying `getpid()` as pid. |
| `src/compiler/sema.kark`, `src/compiler/checker.kark` | `os_process_kill` (2 args), `os_signal_raise` (1 arg) registered. |

Verified with signal 0 (non-terminating): fresh kcc refuses both on Windows with `error[K145]`; Linux accepts and emits a 425-byte ELF.

## Not claimed

- Execution evidence: this host is windows/amd64 with no WSL, so the Linux ELFs were emitted and structurally checked but **not executed**. The Linux CI leg must execute them.
- Windows file I/O: refused by name until `CreateFileA` / `CloseHandle` are added to the PEB export walk.
- No byte-identity claim; no KIR pin predicted locally. CI run for PR #80 measured `text=21243 verify=21243` against the stale 21031; both assertion sites were re-pinned from that measurement only, with the chains extended.
