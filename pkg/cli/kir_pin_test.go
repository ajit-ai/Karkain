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
//   - 24833 — CI run 47749054825 (develop, 2026-12-07): +? from CI-stabilisation.
//     `whole-tree kir text = 24833 lines`, `text=24833 verify=24833`.
//   - 24839 — CI run 47765177639 (PR #148, v1.3.0 GA S2-C): +6 from the
//     native build driver. `text=24839 verify=24839`.
//   - 24850 — CI run 47769349833 (PR #149, v1.3.0 GA S2-D): +11 from the
//     native test driver. `text=24850 verify=24850`.
//   - 24857 — CI run 47772694327 (PR #149, POSIX empty-directory fix): +7.
//     `whole-tree kir text = 24857 lines`, `[ok] kir text: 24857 lines`,
//     `[ok] kir verify: 24857 lines ok`. Test job's only failure was the
//     stale pin; the S2-D gate itself passed on Linux.
//
// No value here is ever predicted locally: whole-tree verification crashes on
// the ~4 GB dev host in the documented class, so CI is the only measurement.
const wholeTreeKIRPin = 24857
