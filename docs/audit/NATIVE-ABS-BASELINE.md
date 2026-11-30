# Native abs (Chunk C)

## Change

`src/compiler/native_value.kark`: the existing `abs` builtin is now accepted by the native scanner and lowered with `test`/`jns`/`neg`. `INT64_MIN` negates to itself, matching the C backend's wraparound; no special case was invented.

New fixture `examples/native_abs/main.kark`; CI gate added.

## Evidence

Executed on a kcc-produced PE on this Windows host: `abs(-7) → 7`, `abs(7) → 7`, `abs(0) → 0`, exit 0.

CI measured `whole-tree kir text = 21531` against 21517; both assertion sites were re-pinned to **21531 from that measurement only**, with the chains extended. The frozen refusal row that used `abs` as its "unlowered builtin" was replaced with `sqrt` (measured to still refuse), not deleted.

## Not claimed

No byte-identity, no KIR pin prediction (CI must measure), no float `abs` — this is the integer builtin only.
