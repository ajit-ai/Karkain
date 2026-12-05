# KAMA — Karkain Adaptive Memory Architecture

**Canonical directory:** `kama/` (this directory).
**Version:** v1.2.46 workstream amendment; final qualification at v1.3.0 GA.
**Owner authorization:** implementation prompt recorded in `docs/audit/V1.2.46-KAMA-SLICE1-BASELINE.md` and `docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` §4.4 / §8.

KAMA is a compiler-enforced memory architecture for Karkain. It uses the
language's existing ownership, borrowing, move, linear-type and lifetime
checks, and adds native `.kark` allocation, destruction, reference-counting,
weak-reference, arena and region behavior one gated slice at a time.

## Non-negotiable boundaries

- All KAMA work stays in `ajit-ai/Karkain`, under `kama/`.
- The implementation language is native Karkain (`.kark`), not Rust.
- C and Go implementations may be retained temporarily as reference oracles,
  but are not the permanent KAMA runtime.
- No C source is embedded in `.kark` as the final implementation.
- No new language syntax, compiler API or runtime function is invented.
- No tracing GC is introduced without a separate approved decision.
- Existing v1.2.45 work is not modified; v1.2.46 tooling scope is preserved.
- Any `.kark` change moves the whole-tree KIR pin; CI measures it, never a
  local prediction.

## Documents

- `KAMA_SPEC.md` — what the architecture guarantees.
- `MEMORY_MODEL.md` — the current repository decision and the KAMA target.
- `KAMA_ROADMAP.md` — the ten-slice implementation order.
- `KAMA_STATUS.md` — measured slice status.
- `KAMA_FILE_MAP.md` — current locations, ownership and migration actions.

Slice 1 is the only slice authorized in this run.
