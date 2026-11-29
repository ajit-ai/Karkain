# Native system metrics (Chunk B)

## Files

| File | Change |
|---|---|
| `src/compiler/native_abi.kark` | `__NR_sysinfo` 99 and x86-64 struct offsets: uptime 0, totalram 32, freeram 40, mem_unit 104, size 112. |
| `src/compiler/native_sys.kark` | **new** — `natEmitSysinfo`: one syscall, then three field selectors; RAM fields multiplied by `mem_unit` and divided by `1048576`. |
| `src/compiler/native_value.kark` | pre-scan refuses the three builtins on Windows/macOS; scanner arity 0; dispatch by selector. |
| `src/compiler/sema.kark`, `checker.kark` | builtins registered. |
| `examples/native_metrics/main.kark` | executed fixture. |
| `.github/workflows/ci.yml` | Linux executes and checks three positive integers; other runners check the named refusal. |

## Diagnosis correction

The clock_gettime zeros in PR #81 were caused by **swapped syscall arguments** (clock id must be RDI, buffer pointer RSI), not by pointer-based syscalls being broken. `sysinfo` takes only the buffer pointer in RDI, so the pointer form is valid here. The correction is recorded rather than silently inherited.

## Evidence (2026-11-29, windows/amd64)

Fresh kcc from the edited `.kark`: Linux `native-check` accepts; `build` emits a 472-byte ELF; Windows refuses with `error[K145]`. Execution is CI-only on this host.

CI measured `whole-tree kir text = 21340` against 21269; both assertion sites were re-pinned to **21340 from that measurement only**, with the chains extended. No value was predicted locally.

## Not claimed

No byte-identity, no claim that the values match the Go `os_*` builtins exactly — only that they are positive integers from the kernel's own struct.
