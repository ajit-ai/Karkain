# Atomic bounds check (corrective, Chunk B)

## Defect

`atomic_fetch_add(a, i, v)` computed `base + i*8` with no bounds test. An out-of-range index wrote into an adjacent frame slot — silent memory corruption, the worst outcome for a native backend.

## Fix

`src/compiler/native_value.kark`: check `0 <= i < len` before scaling. Negative indices and `i >= len` jump to a fresh label ending in `Int3`.

The first draft inverted the comparison (`natJb` traps when `i < len`) and trapped on a valid index 0; corrected to `natJae`, which traps when `i >= len`. Both cases were executed on a kcc-produced PE.

## Evidence

- Valid fixture `examples/native_atomic/main.kark`: PE prints `0` then `5`, exit 0.
- Out-of-range fixture `examples/native_atomic_oob/main.kark`: PE terminates with `0x80000003` (STATUS_BREAKPOINT).

CI measured `whole-tree kir text = 21517` against 21498; both assertion sites were re-pinned to **21517 from that measurement only**, with the chains extended. No value was predicted locally.

## Not claimed

No source-located runtime diagnostic — the trap is loud but unnamed. No byte-identity, no KIR pin prediction.
