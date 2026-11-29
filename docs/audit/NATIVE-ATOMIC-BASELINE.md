# Native atomic fetch-and-add (Chunk B)

## Files

| File | Change |
|---|---|
| `src/compiler/native_emit.kark` | `natLockXadd`: `F0 REX.W 0F C1 /r`, with an explicit mod=00 memory form. |
| `src/compiler/native_value.kark` | scanner enforces 3 args and an array-variable target; lowerer stages the delta, computes base + index*8 into RDX and returns the original value in RAX. |
| `src/compiler/sema.kark`, `checker.kark` | `atomic_fetch_add` registered with arity 3. |
| `examples/native_atomic/main.kark`, `.github/workflows/ci.yml` | executed fixture and gate. |

## Why mod=00

The first draft emitted ModRM mod=3 (register form), which silently produced a register-register xadd and faulted the PE at run time (exit `0xC0000025`). The memory form is `mod=00, rm=RDX` → `[rdx]`.

## Evidence (2026-11-29)

Fresh kcc built from the edited `.kark`: `native-check` accepts; the kcc-produced PE executes on this Windows host and prints exactly `0` then `5`, exit 0. `0` is the original value returned by `lock xadd`, `5` is the array element after the add.

CI measured `whole-tree kir text = 21478` against 21439; both assertion sites were re-pinned to **21478 from that measurement only**, with the chains extended. No value was predicted locally.

## Not claimed

No byte-identity, no KIR pin prediction (CI must measure), no concurrency scheduler — this is the atomic primitive only. Out-of-range indices are not bounds-checked in this slice.
