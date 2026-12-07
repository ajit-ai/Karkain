package cli

// wholeTreeKIRPin is the SINGLE assertion value for the whole-tree KIR
// invariant. Both pin sites used to carry a literal, which allowed them to
// drift apart; they now reference this constant.
//
// Measured, never predicted. The chain (each value taken from an authoritative
// CI job that ran `karkain kir --verify` on the whole source tree):
//
//   - 24837 — CI run 47726966782 (pre-correction develop). Stale once S2-B
//     corrections merged.
//   - 24833 — CI run 47749054825 (develop, 2026-12-07): reported
//     `whole-tree kir text = 24833 lines` with `[ok] kir text: 24833 lines`
//     and `[ok] kir verify: 24833 lines ok`.
//   - 24839 — CI run 47765177639 (PR #148, v1.3.0 GA S2-C, 2026-12-07):
//     `whole-tree kir text = 24839 lines`, `[ok] kir text: 24839 lines`,
//     `[ok] kir verify: 24839 lines ok`. The +6 is the S2-C driver added to
//     src/compiler/kark_cli.kark and src/compiler/main.kark.
//
// No value here is ever predicted locally: whole-tree verification crashes on
// the ~4 GB dev host in the documented class, so CI is the only measurement.
const wholeTreeKIRPin = 24839
