package cli

// wholeTreeKIRPin is the SINGLE assertion value for the whole-tree KIR
// invariant. Both pin sites used to carry a literal, which allowed them to
// drift apart; they now reference this constant.
//
// Measured, never predicted: authoritative CI run 47749054825 (develop,
// 2026-12-07) reported `whole-tree kir text = 24833 lines` with
// `[ok] kir text: 24833 lines` and `[ok] kir verify: 24833 lines ok`.
// The previous literal 24837 came from run 47726966782 and was stale for the
// merged source; the correction is evidence-based, not a guess.
const wholeTreeKIRPin = 24833
