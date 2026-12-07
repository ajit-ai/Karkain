package cli

// Phase 122 — Compiler Pipeline Ownership gate.
//
// Phase 122 moves project source assembly into the self-hosted compiler:
// src/compiler/main.kark gains assembleProject plus its helpers (marker-gated
// standard-library discovery, sibling join, module-import stripping) and every
// driver entry (check/build/run/kir/verifykir) compiles through it, so kcc
// composes its OWN input on the real CLI path for flat projects (no manifest,
// imports are std.* / sibling modules). The Go CLI stages flat projects into a
// sandbox (root + siblings + the stdlib tree at lib/) and keeps the legacy
// module-aware assembly for manifests/workspaces.
//
// Success criterion (baseline report): the default kcc path assembles
// std.*-importing projects (stdlib_v2) and sibling-importing projects
// (module_system) without any Go-side source concatenation, with byte-identical
// output, while the whole-tree KIR invariant (6645 lines) and the Phase 121
// self-verification hook survive unchanged.
//
// Regression covered: standard-library discovery is MARKER-GATED (a candidate
// stdlib/ root must carry the canonical std.string module). Without the gate,
// the walk-up from examples/stdlib_v2 picks the demo tree examples/stdlib
// (collections demo with its own func main) instead of the real repository
// stdlib. The StdlibShadowMarker subtest proves a shadowed fake stdlib is
// never adopted.

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// normNL normalizes Windows \r\n line endings to \n so assertions work on both
// hosts regardless of which C runtime produced the output.
func normNL(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

// stdlibV2Golden is the exact stdout of examples/stdlib_v2/main.kark on both
// engines (verified byte-identical Go and kcc).
const stdlibV2Golden = "hello KARKAIN\n2\nalpha\nbeta\n9\n26\ntrue\nroundtrip\n" +
	"00e0cba20c10cac449eb885a9926a4b646f0ac163ed7fbc5704d9d8a057ef44d\n" +
	"0\n1\n2\n3\n4\n5\n6\n7\n8\n9\n"

func TestPhase122_PipelineOwnership(t *testing.T) {
	bin := buildPreviewBinary(t)
	root := repoRoot(t)

	t.Run("CompilerSelfCheck", func(t *testing.T) {
		// The strongest assembly proof: the CLI stages src/compiler as a flat
		// project (10 .kark siblings) and the DEFAULT kcc engine assembles and
		// checks itself end-to-end through the checkFile KIR hook.
		out, err := runBin(t, bin, root, "check", filepath.Join(root, "src", "compiler", "main.kark"))
		if err != nil {
			t.Fatalf("default kcc check of the compiler assembly failed: %v\n%s", err, out)
		}
		if !strings.Contains(out, "[ok]") {
			t.Errorf("compiler self-check must [ok]:\n%s", out)
		}
	})

	t.Run("KIRContinuity", func(t *testing.T) {
		// Phase 121's whole-tree KIR invariant must survive the pipeline
		// change: the assembled compiler tree (sibling join) still emits and
		// verifies exactly 9574 KIR lines. NOTE: the count grew from the
		// Phase 122 baseline 6399 to 6645 (Phase 123's enum-ADT commit
		// extended the compiler sources), then to 6910 (Phase 125A's
		// socket runtime + net builtins extended codegen/sema/checker),
		// then to 7416 (Phase 133's first-class fn surface extended
		// ast/parser/checker/sema/codegen/kir, including the escape
		// checker and wrapper prototypes), and now to 8986 (Phase 137's
		// concurrency parity added +1706 source lines: parser spawn/receive
		// forms, Spawn/Receive AST nodes, checker/sema builtin tables, KIR
		// rendering, the codegen prescan + wrapper/glue emission, and the
		// generated conc_runtime.kark embed), and now to 9574 (Phase 146's
		// generics v1: 146A Go-parser TypeArgs + 146C kcc mono pass,
		// keyword type-arg gate, index-then-brace fix, template skips;
		// verified deterministic 9574/9574 text/verify on both runs),
		// and now to 9642 (increment 151P0's bitwise operators: five new
		// lexer token kinds and their scan arms, the kcc kPrec table, the
		// infix operator mapping, and the binary_op C helper block in both
		// pkg/codegen and the self-hosted codegen emitter; kir verify
		// passes on the new count), and now to 10530 (increment 151C3's PE32+ container writer: the new src/compiler/native_pe.kark module plus its driver arm in main.kark), which itself followed 10264 (increment 151C2's Mach-O PIE container writer: native_macho.kark), which itself followed 10031 (increment 151C's ELF64 container writer: native_elf.kark), which itself followed 9889 (increment 151B's native
		// machine-code encoder: the new src/compiler/native_emit.kark module
		// plus its driver arm in main.kark; kir verify passes on the new
		// count);
		// and now to 10611 (LH-1, kcc `?` propagation parity: the
		// UnaryExpr question-mark lowering in codegen.kark, the expression-level
		// Ok/Err/Some/None cases in parsePrimary, and the Result/Option
		// constructors and accessors in ast.kark; kir verify passes on the new
		// count);
		// and now to 10626 (LH-2, kcc `match` arm binding parity: the
		// arm-local binding scope helper ckCheckArmBody in checker.kark, used
		// by both Match branches; kir verify passes on the new count);
		// and now to 10838 (151A Step 1, the native value/frame foundation:
		// the new src/compiler/native_value.kark module, the frame and
		// slot-access primitives plus selector-table entries added to
		// native_emit.kark, and the three subcommand arms in main.kark;
		// kir verify passes on the new count);
		// and now to 11040 (151A Step 2, integer statement/expression
		// lowering in kcc: the int lowering and comparison corpora plus
		// natIntIf and the selector-table entries in native_emit.kark, the
		// natIntBody/natIntCond helpers in native_value.kark, and the
		// native-value-int / native-value-cmp / native-value-refuse arms
		// in main.kark; kir verify passes on the new count);
		// and now to 11069 (151A Step 2b, int reassignment in kcc: the two
		// new natIntBody shapes for a reassigned local read bare and read as
		// a binary operand, the two additional ?-propagation refusals, and
		// the corpus/refusal-count arms in main.kark; kir verify passes on
		// the new count);
		// and now to 11373 (151A Step 3, control-flow lowering in kcc: the
		// ten loop reference programs, the natLoopCondLocal/natLoopFinishCmp/
		// natLoopAssignAddLit helpers, natLoopLabels (reported as its own
		// surface because a rel32 carries only a displacement), and the
		// native-value-loop / native-value-loop-labels arms in main.kark;
		// kir verify passes on the new count);
		// and now to 11377 (LH-2 bare match-arm body checking: ckCheckArmBody
		// now dispatches on the arm-body node shape rather than accepting only
		// Block, so the ExprStmt and Print bodies codegen already supports are
		// semantically checked too. +4, not the +2 code lines the diff shows:
		// KIR renders `else if` as a nested If inside the else field, which
		// costs more than one line. Measured, not predicted. kir verify passes
		// on the new count);
		// and now to 11412 (the `_start` entry stub and the Linux exit tail
		// in kcc: natSyscall plus its two selector-table entries in
		// native_emit.kark, natRegRDI/natStartStub/natStartCorpus in
		// native_value.kark, and the native-value-start arm in main.kark.
		// Measured with `karkain kir --verify src/compiler/kir.kark`
		// (11412 text / 11412 verify), not predicted; kir verify passes on
		// the new count).
		// the pin is refreshed to the validated current value.
		// and now to 11756 (increment 151A Step 5/6: the Windows entry
		// (`and rsp, -16`), the loader-independent PEB bootstrap and its
		// three export resolves, the Win64 exit tail and the native-value-win
		// dispatch, plus the fourteen emitter primitives and the Step-6 PE
		// composition helpers). Measured with `karkain kir --verify
		// src/compiler/kir.kark` (11756 text / 11756 verify), NOT predicted --
		// `kir verify` passes on the new count, so the growth is the new code
		// rendering, not a structural break. The +344 delta is consistent with
		// the functions and statements added; comments do not emit KIR.
		// and now to 11859 (increment 151A Step 7: int `print` in kcc --
		// natCqo/natDivReg/natStoreMem8/natPushReg/natPopReg/natJns plus their
		// six natMask selector entries in native_emit.kark, and natSysWrite/
		// natRodataRef/natWriteStdout/natPrintNewline/natPrintIntHelper/
		// natPrintIntCorpus plus the native-value-print dispatch in main.kark).
		// Measured with `karkain kir --verify src/compiler/kir.kark`
		// (11859 text / 11859 verify), NOT predicted.
		//
		// The +103 is Step 7's delta ALONE, and it was measured rather than
		// inferred: with the three Step-7 files reverted to their HEAD content
		// in a scratch copy of the tree, the same command reports 11412 --
		// which is exactly HEAD's own pin, so the baseline is real rather than
		// assumed -- and 11859 - 11412 = 447, of which 11756 - 11412 = 344 is
		// Steps 5/6, leaving 103 for Step 7. `kir verify` passes on the new
		// count, so the growth is the new code rendering, not a break.
		//
		// Recorded because this was nearly misread as a regression: an earlier
		// run of the Step 5 gate failed here with `karkain kir --verify`
		// exiting 3 and empty output, and direct `kcc verifykir` exited
		// 0xC0000005 on check/kir/verifykir alike. That was the documented
		// ~4 GB host low-RAM class, NOT the new code: with free RAM above
		// ~1.7 GB the identical command passes at 11859, and the all-HEAD
		// scratch tree passed at 473 MB free. The crash did not reproduce on
		// the working tree once memory was available, and no code was changed
		// in response to it.
		// and now to 11950 (increment 151A Step 8a: the SSE2 scalar-double
		// primitives in kcc -- natAddsdXmmXmm, natSubsdXmmXmm, natMulsdXmmXmm,
		// natDivsdXmmXmm, natUcomisdXmmXmm, natCvtsi2sdXmmGp,
		// natCvttsd2siGpXmm, natXorpdXmmXmm and natFloatCorpus in
		// native_emit.kark, plus ten natMask selectors 53-62 and the
		// native-value-float arm in main.kark). Measured with `karkain kir
		// --verify src/compiler/kir.kark` (11950 text / 11950 verify), NOT
		// predicted: 11950 - 11859 = 91, and `kir verify` passes on the new
		// count, so the growth is the new code rendering and not a break.
		// and now to 12163 (increment 151A Step 8b: print_float in kcc --
		// natMovRegImm64, natAndRegReg, natShrRegImm, natLeaRegStack,
		// natMovzxRegMem8, natStoreMem8Off, natMovXmmRegGp and natMovGpRegXmm
		// plus six natMask selectors 63-68 in native_emit.kark, and the
		// natPrintFloatHelper itself in native_value.kark). Measured with
		// `karkain kir --verify src/compiler/kir.kark` (12163 text / 12163
		// verify), NOT predicted: 12163 - 11950 = 213, and `kir verify` passes
		// on the new count.
		// and now to 12302 (increment 151A Step 8c: float statement lowering in
		// kcc -- natJp, natJbe and natJb plus six natMask selectors 69-71 in
		// native_emit.kark, and natFloatLit/natFloatLet/natFloatLocal/
		// natFloatBinary/natFloatDiv/natFloatNeg/natFloatCond/natFloatStmtCorpus
		// in native_value.kark). Measured with `karkain kir --verify
		// src/compiler/kir.kark` (12302 text / 12302 verify), NOT predicted:
		// 12302 - 12163 = 139.
		// and now to 12419 (increment 151A Steps 8d and 8e: the call ABI and
		// floats through it -- natArgTemp, natCallArgsN, natCallArgsExtras,
		// natPrologueArgsN, natPrologueExtras, natArgReg and the seven-arm
		// natCallCorpus in 8d (+87), then natFloatArgCall, natFloatParamHome,
		// natFloatReturn and the four-arm natFloatCallCorpus in 8e (+30)).
		// Measured with `karkain kir --verify src/compiler/kir.kark` (12419 text
		// / 12419 verify), NOT predicted: 12389 + 30 = 12419.
		//
		// Neither step moved a frame displacement. Step 8d was expected to --
		// an earlier reading claimed the per-arg spill was a missing frame
		// region requiring a re-pin of every frame number, which was WRONG: the
		// oracle computes argTemp(i) = frame - argSpillBytes + i*16, addressing
		// downward from the frame size, and Step 1 had already reserved it.
		// kirVerifyWithRetry retries ONLY kcc's documented intermittent
		// 0xC0000005 (empty output, exit 3) -- see PHASE-151A-BASELINE.md 9a-1
		// for the evidence that it predates this tree, is not a low-RAM or stack
		// effect, and flips on byte-identical sources. The pin comparison below is
		// unchanged and still exact.
		out, err := kirVerifyWithRetry(t, bin)
		if err != nil {
			t.Fatalf("kir --verify on compiler source failed: %v\n%s", err, out)
		}
		// Re-measured for increment 151A Step 9a, never predicted: 12570, i.e.
		// 12488 + 82. The +82 is the Step 9a rodata-resolution surface in
		// native_value.kark (natRodataRefOff / natRodataSection / natStrEq /
		// natAppendStr / natResolveRodata / natRodataSiteCount / the corpus)
		// plus the two new emitter-state accessors; the surrounding comment
		// block above is not rendered by KIR, which is why 176 added source
		// lines move the pin by 82 rather than by 176.
		//
		// RE-PINNED FOR INCREMENT A1: 13637 -> 13674 (+37). A1 added
		// natNativeProgramOS (the OS-parameterised whole-program driver),
		// natNativeLinkLinux (the non-PIE ELF resolve-then-link arm) and
		// natResolveArena (the arena's absolute addresses, mirroring
		// natResolveRodata for emitter slots 13/14) to native_value.kark, plus
		// the two-target dispatch in main.kark. Measured twice on this host with
		// `karkain kir --verify src/compiler/kir.kark`, both runs agreeing, and
		// never predicted: the whole point of a measured pin is that it cannot
		// be moved to whatever a change happened to produce.
		//
		// This pin is shared with TestPhase151A5_KIRPinHolds, which carries the
		// fuller accounting.
		//
		// RE-PINNED FOR NAT-IDX: 14792 -> 14834 (+42). NAT-IDX made the array
		// index an EXPRESSION evaluated through the shared integer expression
		// walker -- exactly as the Go oracle evaluates it -- instead of a
		// literal-only special case; it bundled the runtime-error reporter's
		// context into that walker as one argument; and it made the reporter's
		// PREDICATE a real walk over branches, loops, conditions and nested
		// expressions, because a predicate that cannot see an index produces a
		// linker crash rather than a diagnostic.
		//
		// RE-PINNED FOR NAT-FRAME: 14834 -> 14841 (+7). The driver's frame now
		// matches the oracle's exactly; the delta was an unreserved map-stage
		// slot and an `inc r8` that decoded as `inc rax`, not a rounding rule.
		//
		// RE-PINNED FOR NAT-STR-STAGE: 14841 -> 14938 (+97). The string staging
		// area is now reserved program-wide over the oracle's five operations,
		// which added the program-wide flag, the five-operation predicate and
		// its detectors to the driver.
		//
		// RE-PINNED FOR NAT-RODATA: 14938 -> 14946 (+8). The reporter's
		// read-only data is now interned in the oracle's order and its offsets
		// are read back out of the interning table.
		//
		// RE-PINNED FOR TYPE-FIRST MIGRATION: 15243 -> 15780 (+537). The
		// type-first declaration migration added AST lines across src/compiler;
		// the pin was re-measured on CI (`karkain kir --verify src/compiler/kir.kark`,
		// text=15780 verify=15780) and never predicted.
		// KIR renders the AST rather than the file, so added declarations move
		// the pin. Verified by this gate's own invocation.
		//
		// RE-PINNED FOR TYPE-KEYWORD REMOVAL: 15780 -> 15766 (-14). The seven
		// type names byte/short/long/float/double/char/Value stopped being
		// lexer keywords in src/compiler/lexer.kark, so seven `if (ident ==
		// "...")` statements left lookupKeyword's AST; KIR renders each as two
		// lines. Measured on this host with `karkain kir --verify
		// src/compiler/kir.kark` (text=15766 verify=15766, 611 s), never
		// predicted.
		//
		// RE-PINNED FOR THE KCC PARSER CORRECTIONS: 15766 -> 15780 (+14).
		// parseFunc gained the `name <keyword type>` arm and parseBlock gained
		// the `fn <ident> = fn(...)` arm, so fourteen more AST lines render.
		// The net is zero against the migration pin by coincidence (the
		// keyword removal above was -14), which is why the chain is written
		// out rather than compressed: 15780 -> 15766 -> 15780. Measured on
		// this host with `karkain kir --verify src/compiler/kir.kark`
		// (text=15780 verify=15780, 966 s), never predicted.
		//
		// RE-PINNED FOR THE NATIVE FOR-IN SLICE: 15780 -> 16017 (+237).
		// RE-PINNED FOR V1.2.3 NATIVE STRING INDEX: 16017 -> 16197 (+180),
		// then 16197 -> 16204 (+7) after independent-review fixes threaded the
		// real function table through concat index validation and completed the
		// diagnostic detector's loop/expr positions.
		// RE-PINNED FOR V1.2.4B TRIM CORRECTIVE: 16204 -> 16393 (+189). Measured
		// on CI (run 45006927128, kcc whole-tree self-check job) with
		// `karkain kir --verify src/compiler/kir.kark` (text=16393 verify=16393),
		// never predicted. RE-PINNED FOR V1.2.5A HEX DECODE: 16393 -> 16620 (+227),
		// measured on CI run 45011411432 (kcc whole-tree self-check job)
		// (text=16620 verify=16620), never predicted.
		// RE-PINNED FOR V1.2.5B BASE64 ENCODE: 16620 -> 17095 (+221),
		// measured on CI run 45019824294 (kcc whole-tree self-check job)
		// (text=17095 verify=17095), never predicted. The delta is the four
		// repaired control-flow blocks, the CallExpr descent in the literal
		// collector, and the trim binding's KindString clause.
		// RE-PINNED FOR P0.2 TASK CANCELLATION AND TIMED JOINS: 17095 -> 17215
		// (+120), measured on CI run 45128095773 (kcc whole-tree self-check
		// job) (text=17215 verify=17215), never predicted. The delta is the
		// regenerated conc_runtime.kark (cancel/join_timeout glue) plus the kcc
		// actor-handler argument check.
		// RE-PINNED FOR PHASE 150 CHECKER INDEX: 17215 -> 17242 (+27),
		// measured on CI run 45151383617 (kcc whole-tree self-check job)
		// (text=17242 verify=17242), never predicted. The delta is the
		// Phase 150 map-index additions to checker.kark.
		// RE-PINNED FOR v1.2.7: 17242 -> 17924 (+682), measured on CI run
		// (kcc whole-tree self-check job) (text=17924 verify=17924), never
		// predicted. The delta is the v1.2.7 native driver additions
		// (string equality, slicing, arena-scope) plus the regenerated
		// helper glue.
		// RE-PINNED FOR v1.2.17 C23 TLS/HTTPS: 17924 -> 18187 (+263),
		// measured on CI run 45656354614 (kcc whole-tree self-check job)
		// (text=18187 verify=18187), never predicted. Delta is the new
		// https_request/tls_last_error builtins in checker/sema/codegen plus
		// the generated tls_runtime.kark embedded for kcc.
		// RE-PINNED FOR v1.2.19 OS METRICS: 18187 -> 18517 (+330), measured
		// on CI run 45736831726 (kcc whole-tree self-check job)
		// (text=18517 verify=18517), never predicted. Delta is the new os_*
		// builtins in checker/sema/codegen plus generated osmetrics_runtime.kark.
		// RE-PINNED FOR v1.2.20 JSON FULL DOM: 18517 -> 18972 (+455),
		// measured on CI run 45747053835 (kcc whole-tree self-check job)
		// (text=18972 verify=18972), never predicted. Delta is the new
		// json_* builtins in checker/sema/codegen plus generated
		// json_runtime.kark.
		// RE-PINNED FOR v1.2.21 UDP/WEBSOCKET: 18972 -> 19515 (+543),
		// measured on CI run 45758961870 (Phase 122 job) (text=19515
		// verify=19515), never predicted. Delta is the udp_*/ws_* builtins
		// plus generated udpws_runtime.kark.
		// RE-PINNED FOR v1.2.22 SQLITE DRIVER: 19515 -> 19769 (+254),
		// measured on CI run 45769925067 (Phase 122 job) (text=19769
		// verify=19769), never predicted. Delta is the sqlite_* builtins
		// plus generated sqlite_runtime.kark.
		// RE-PINNED FOR v1.2.23 MEMORY SAFETY: 19769 -> 19887 (+118),
		// measured on CI (Phase 122 job) (text=19887 verify=19887), never
		// predicted. Delta is the linear-type checker additions in
		// src/compiler/checker.kark.
		// RE-PINNED FOR v1.2.24 SLICE 2 (RC builtins): 19887 -> 20077 (+190),
		// measured on CI run 45811616911 (Phase 122 job) (text=20077
		// verify=20077), never predicted. Delta is the rc_* builtins in
		// checker/sema/codegen.kark plus generated rc_runtime.kark.
		// RE-PINNED FOR v1.2.25 SLICE 2 (arena builtins): 20077 -> 20255 (+178),
		// measured on CI (Phase 122 job) (text=20255 verify=20255), never
		// predicted. Delta is the arena_* builtins in checker/sema/codegen.kark
		// plus generated arena_runtime.kark.
		// RE-PINNED FOR v1.2.24 SLICE 3 (weak refs): 20255 -> 20341 (+86),
		// measured on CI (Phase 122 job) (text=20341 verify=20341), never
		// predicted. Delta is the rc_weak_* builtins in checker/sema/codegen.kark.
		// RE-PINNED FOR v1.2.26 SLICE 1 (mutability in AST): 20341 -> 20343 (+2),
		// measured on CI run 45832880439 (Phase 122 job) (text=20343
		// verify=20343), never predicted. Delta is the `mut` marker handling in
		// src/compiler/parser.kark.
		// RE-PINNED FOR v1.2.26 S7/S8/S6: 20343 -> 20463 (+120), measured on
		// CI run 45862435137 (Phase 122 job) (text=20463 verify=20463), never
		// predicted. Delta is the S8 constant-folding evaluator in codegen.kark
		// and the S6 inference helpers plus the generic-parameter annotation
		// arm in checker.kark/parser.kark. The earlier comment chain is kept
		// verbatim as the historical record.
		// RE-PINNED FOR v1.2.28 GUI platform decision: 20463 -> 20474 (+11),
		// measured on CI run 45929729570 (Phase 122 job) (text=20474
		// verify=20474), never predicted. Delta is the gui_available builtin
		// registration in checker/sema.kark plus its codegen arm.
		// RE-PINNED FOR the kcc for-scope corrective: 20474 -> 20475 (+1),
		// measured on the PR #63 CI check (Phase 122 job, 2026-11-27)
		// (text=20475 verify=20475), never predicted. Delta is the pass-2 For
		// scope-restore branch in checker.kark; its comments do not render.
		// RE-PINNED FOR A1: 20475 -> 20494 (+19), measured on the PR #65 CI
		// check (Phase 122 job, 2026-11-27) (text=20494 verify=20494), never
		// predicted. Delta is the writeBytes builtin wiring in the checker,
		// sema and codegen sources. Historical chain kept above.
		// RE-PINNED FOR v1.2.34 takeover: 20494 -> 20933 (+439), measured on
		// the PR #68 CI check (Phase 122 job, 2026-11-27) (text=20933
		// verify=20933), never predicted. Delta is the 13 osctl builtins in
		// checker/sema/codegen plus the generated osctl_runtime.kark.
		// RE-PINNED FOR the v1.2.34 CI corrective: 20933 -> 20938 (+5),
		// measured on the PR #68 CI check (Phase 122 job, 2026-11-27)
		// (text=20938 verify=20938), never predicted. The delta is exactly
		// the five emitLine calls that guard chmod in kcc's preamble.
		// RE-PINNED FOR the v1.2.34 signal follow-up: 20938 -> 20989 (+51),
		// measured on the PR #73 CI check (Phase 122 job, 2026-11-28)
		// (text=20989 verify=20989), never predicted. Delta is the signal
		// builtin wiring in checker/sema/codegen plus the regenerated
		// osctl_runtime.kark. Historical chain kept above.
		// RE-PINNED FOR the native arithmetic chunk: 20989 -> 21028 (+39),
		// measured on the PR #78 CI check (Phase 122 job, 2026-11-29)
		// (text=21028 verify=21028), never predicted. Delta is the new
		// native_emit.kark / native_value.kark statements; KIR renders the AST,
		// so comments contribute nothing. Historical chain kept above.
		// RE-PINNED after the dynamic-divisor diagnostic fix: 21028 -> 21031
		// (+3), measured on the PR #78 CI check (Phase 122 job, 2026-11-29)
		// (text=21031 verify=21031), never predicted. Delta is three scanner
		// statements. Historical chain kept above.
		// RE-PINNED for the native filesystem/process chunk: 21031 -> 21243
		// (+212), measured on the PR #80 CI check (Phase 122 job, 2026-11-29)
		// (text=21243 verify=21243), never predicted. The delta is the new
		// native_abi.kark / native_fs.kark statements and the driver wiring;
		// KIR renders the AST, not comments. Historical chain kept above.
		// RE-PINNED for the native monotonic-clock chunk: 21243 -> 21281 (+38),
		// measured on the PR #81 CI check (Phase 122 job, 2026-11-29)
		// (text=21281 verify=21281), never predicted. Delta is the new
		// native_time.kark statement set and the driver wiring. Historical
		// chain kept above.
		// RE-PINNED after replacing clock_gettime with time(2): 21281 -> 21269
		// (-12), measured on the PR #81 CI check (Phase 122 job, 2026-11-29)
		// (text=21269 verify=21269), never predicted. The count DROPPED because
		// the pointer/struct path was removed. Historical chain kept above.
		// RE-PINNED for the native sysinfo-metrics chunk: 21269 -> 21340 (+71),
		// measured on the PR #82 CI check (Phase 122 job, 2026-11-29)
		// (text=21340 verify=21340), never predicted. Historical chain kept.
		// RE-PINNED for the native math/random/signal batch: 21340 -> 21439
		// (+99), measured on the PR #84 CI check (Phase 122 job, 2026-11-29)
		// (text=21439 verify=21439), never predicted. Historical chain kept.
		// RE-PINNED for the native atomic chunk: 21439 -> 21478 (+39),
		// measured on the PR #85 CI check (Phase 122 job, 2026-11-29)
		// (text=21478 verify=21478), never predicted. Historical chain kept.
		// RE-PINNED for the native CPU-count chunk: 21478 -> 21486 (+8),
		// measured on the PR #86 CI check (Phase 122 job, 2026-11-29)
		// (text=21486 verify=21486), never predicted. Historical chain kept.
		// RE-PINNED for the native OS-memory chunk: 21486 -> 21490 (+4),
		// measured on the PR #88 CI check (Phase 122 job, 2026-11-29)
		// (text=21490 verify=21490), never predicted. Historical chain kept.
		// RE-PINNED for the native uptime-ms chunk: 21490 -> 21498 (+8),
		// measured on the PR #89 CI check (Phase 122 job, 2026-11-29)
		// (text=21498 verify=21498), never predicted. Historical chain kept.
		// RE-PINNED for the atomic bounds-check corrective: 21498 -> 21517
		// (+19), measured on the PR #90 CI check (Phase 122 job, 2026-11-29)
		// (text=21517 verify=21517), never predicted. Historical chain kept.
		// RE-PINNED for the native abs chunk: 21517 -> 21531 (+14),
		// measured on the PR #92 CI check (Phase 122 job, 2026-11-30)
		// (text=21531 verify=21531), never predicted. Historical chain kept.
		// RE-PINNED after withdrawing the invalid sysinfo RAM/uptime-ms lowering:
		// 21531 -> 21521 (-10), measured on the PR #93 CI check (Phase 122 job,
		// 2026-11-30) (text=21521 verify=21521), never predicted. The count DROPPED
		// because the lowering was removed. Historical chain kept.
		// RE-PINNED after the KIR backend input, W08 native test runner and
		// program-wide rodata/reporter/arena planning: 21521 -> 21952 (+431),
		// measured on the PR #93 CI check (Phase 122 job, 2026-12-01)
		// (text=21952 verify=21952), never predicted. Historical chain kept.
		// RE-PINNED after adding the KOBJ v1 object writer in .kark:
		// 21952 -> 22005 (+53), measured on the PR #94 CI check (Phase 122 job,
		// 2026-12-01) (text=22005 verify=22005), never predicted. Historical chain kept.
		// RE-PINNED after adding the KOBJ v1 static linker in .kark:
		// 22005 -> 22178 (+173), measured on the PR #97 CI check (Phase 122 job,
		// 2026-12-01) (text=22178 verify=22178), never predicted. Historical chain kept.
		// RE-PINNED after generalising the KOBJ linker to N objects:
		// 22178 -> 22194 (+16), measured on the PR #98 CI check (Phase 122 job,
		// 2026-12-01) (text=22194 verify=22194), never predicted. Historical chain kept.
		// RE-PINNED after the v1.2.x KIR backend WIP landed: 22194 -> 22709
		// (+515), measured on the PR #101 CI check (Phase 122 job,
		// 2026-12-03) (text=22709 verify=22709), never predicted locally.
		// RE-PINNED after the else/else-if decoder fix (0a019eb) and the fn_g
		// undefined-label corrective (f6e553e) merged onto main: 22709 -> 22746
		// (+37), measured on the PR #103 CI check (Phase 122 job) (text=22746
		// verify=22746), never predicted locally.
		// RE-PINNED after the v1.2.43 B1 const-folding change (ac2072f) merged
		// onto develop: 22746 -> 22800 (+54), measured on the develop CI push
		// (run 47274104516, Phase 122 job) (text=22800 verify=22800), never
		// predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.43 D4 structured type-value change (7287791)
		// merged onto develop: 22800 -> 22852 (+52), measured on the develop CI
		// push (run 47306686674, Phase 122 job) (text=22852 verify=22852),
		// never predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.44 slice-1 move(x) change (68ae0a2) merged
		// onto develop: 22852 -> 22860 (+8), measured on the develop CI push
		// (run 47317007801, Phase 122 job) (text=22860 verify=22860), never
		// predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.44 slice-2 move-negative checker change
		// (df7ac38) merged onto develop: 22860 -> 22899 (+39), measured on the
		// develop CI push (run 47346414009, Phase 122 job) (text=22899
		// verify=22899), never predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.44 slice-3 linear K160 parity change
		// (62b4d85) merged onto develop: 22899 -> 22918 (+19), measured on the
		// develop CI push (run 47358887574, Phase 122 job) (text=22918
		// verify=22918), never predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.44 slice-4 aliasing change (d149302)
		// merged onto develop: 22918 -> 22996 (+78), measured on the develop
		// CI push (run 47370571383, Phase 122 job) (text=22996 verify=22996),
		// never predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.44 slice-6 exhaustive-match change
		// (6c6096f) merged onto develop: 22996 -> 23070 (+74), measured on the
		// develop CI push (run 47470906092, Phase 122 job) (text=23070
		// verify=23070), never predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.45 atomic-surface change (a796a52) landed
		// on develop: 23070 -> 23189 (+119), measured on the develop CI push
		// (run 47484599323, Phase 122 job) (text=23189 verify=23189), never
		// predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.45 native stdlib shim (ded7204) landed on
		// develop: 23189 -> 23285 (+96), measured on the develop CI push
		// (run 47498903465, Phase 122 job) (text=23285 verify=23285), never
		// predicted locally. Historical chain kept.
		// RE-PINNED after the v1.2.45 native networking gate (f59c074) landed
		// on develop: 23285 -> 23342 (+57), measured on the develop CI push
		// (run 47519332680, Phase 122 job) (text=23342 verify=23342), never
		// predicted locally. Historical chain kept.
		// RE-PINNED after the v1.3.0 native std.string shim (fc8a759) landed
		// on develop: 23342 -> 23473 (+131), measured on the develop CI push
		// (run 47529144225, Phase 122 job) (text=23473 verify=23473), never
		// predicted locally. Historical chain kept.
		// RE-PINNED after the five-wrapper std.string slice (58071ee) landed
		// on develop: 23473 -> 23503 (+30), measured on the develop CI push
		// (run 47533912200, Phase 122 job) (text=23503 verify=23503), never
		// predicted locally. Historical chain kept.
				// RE-PINNED after the KAMA Slice 2 lifetime change: 23503 -> 23582 (+79),
		// measured on the PR #130 CI check (Phase 122 job, run 47593911461)
		// (text=23582 verify=23582), never predicted locally. Historical chain kept.
				// RE-PINNED after the Slice 2 checker simplification: 23582 -> 23578 (-4),
		// measured on PR #130 CI run 47610805581 (text=23578 verify=23578),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after the shadow-aware scope-end fix: 23578 -> 23586 (+8),
		// measured on PR #130 CI run 47612401099 (text=23586 verify=23586),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after KAMA Slice 3 escape.kark: 23586 -> 23859 (+273),
		// measured on PR #132 CI run 47622279455 (text=23859 verify=23859),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after KAMA Slice 4 destroy.kark: 23859 -> 24152 (+293),
		// measured on PR #134 CI run 47635465854 (text=24152 verify=24152),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after KAMA Slice 5 allocator.kark: 24152 -> 24256 (+104),
		// measured on PR #135 CI run 47639224242 (text=24256 verify=24256),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after KAMA Slice 6 rc_plan.kark: 24256 -> 24445 (+189),
		// measured on PR #136 CI run 47642792384 (text=24445 verify=24445),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after KAMA Slice 7 arena_plan.kark: 24445 -> 24651 (+206),
		// measured on PR #137 CI run 47646601491 (text=24651 verify=24651),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after KAMA Slice 8 strategy.kark: 24651 -> 24799 (+148),
		// measured on PR #138 CI run 47652043913 (text=24799 verify=24799),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after v1.3.0 GA S2-A kark_cli.kark: 24799 -> 24827 (+28),
		// measured on merged develop CI run 47677308775 (text=24827 verify=24827),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after v1.3.0 GA S2-B run orchestration: 24827 -> 24837 (+10),
		// measured on merged develop CI run 47726966782 (text=24837 verify=24837),
		// never predicted locally. Historical chain kept.
				// RE-PINNED after S2-B corrections: 24837 -> 24833 (-4),
		// measured on dispatch CI run 47744069300 (text=24833 verify=24833),
		// never predicted locally. Historical chain kept.
		if got := phase121Count(t, out, "[ok] kir text: "); got != 24833 {
			t.Errorf("whole-tree kir text = %d lines, want 24833:\n%s", got, out)
		}
		if tc, vc := phase121Count(t, out, "[ok] kir text: "), phase121Count(t, out, "[ok] kir verify: "); tc != vc {
			t.Errorf("kir.kark count mismatch: %d vs %d\n%s", tc, vc, out)
		}
	})

	t.Run("ModuleSystem", func(t *testing.T) {
		// Bare sibling import through the flat path: kcc's own assembler joins
		// math.kark before main.kark and the qualified calls resolve.
		mainFile := filepath.Join(root, "examples", "module_system", "main.kark")

		out, err := runBin(t, bin, root, "check", mainFile)
		if err != nil {
			t.Fatalf("check module_system failed: %v\n%s", err, out)
		}
		if !strings.Contains(out, "[ok]") {
			t.Errorf("module_system check must [ok]:\n%s", out)
		}

		out, err = runBin(t, bin, root, "run", mainFile)
		if err != nil {
			t.Fatalf("run module_system failed: %v\n%s", err, out)
		}
		if !strings.Contains(normNL(out), "42\n9") {
			t.Errorf("module_system run output wrong:\n%s", out)
		}

		// The KIR proves the sibling join: math.kark's functions assemble
		// BEFORE main.kark's main, exactly one main exists, and the output is
		// byte-deterministic.
		kir1, err := runBin(t, bin, root, "kir", mainFile)
		if err != nil {
			t.Fatalf("kir module_system failed: %v\n%s", err, kir1)
		}
		if !strings.Contains(kir1, "func twice (params: n)") || !strings.Contains(kir1, "func square (params: n)") {
			t.Errorf("kir module_system missing sibling functions:\n%s", kir1)
		}
		if strings.Count(kir1, "\nfunc main (params: )") != 1 {
			t.Errorf("kir module_system must contain exactly one main:\n%s", kir1)
		}
		if strings.Index(kir1, "func twice ") > strings.Index(kir1, "func main (params: )") {
			t.Errorf("sibling funcs must assemble before the root main:\n%s", kir1)
		}
		kir2, err := runBin(t, bin, root, "kir", mainFile)
		if err != nil {
			t.Fatalf("second kir module_system failed: %v\n%s", err, kir2)
		}
		if kir1 != kir2 {
			t.Errorf("module_system KIR is not byte-deterministic:\n--- 1 ---\n%s\n--- 2 ---\n%s", kir1, kir2)
		}
	})

	t.Run("StdlibV2", func(t *testing.T) {
		// Four std.* imports (string, collections, encoding, crypto) resolved
		// entirely by the self-hosted assembler on the default engine path,
		// byte-identical to the Phase 109 Go-engine golden.
		mainFile := filepath.Join(root, "examples", "stdlib_v2", "main.kark")

		out, err := runBin(t, bin, root, "check", mainFile)
		if err != nil {
			t.Fatalf("check stdlib_v2 failed: %v\n%s", err, out)
		}
		if !strings.Contains(out, "[ok]") {
			t.Errorf("stdlib_v2 check must [ok]:\n%s", out)
		}

		out, err = runBin(t, bin, root, "run", mainFile)
		if err != nil {
			t.Fatalf("run stdlib_v2 failed: %v\n%s", err, out)
		}
		if !strings.Contains(normNL(out), normNL(stdlibV2Golden)) {
			t.Errorf("stdlib_v2 run output diverged from golden:\n%s", out)
		}

		// The KIR must contain the real collections module (array_sum) and a
		// single main — not the shadowed demo tree (see StdlibShadowMarker).
		kir, err := runBin(t, bin, root, "kir", mainFile)
		if err != nil {
			t.Fatalf("kir stdlib_v2 failed: %v\n%s", err, kir)
		}
		if !strings.Contains(kir, "func array_sum (params: arr)") {
			t.Errorf("kir stdlib_v2 missing collections module:\n%s", kir)
		}
		if strings.Count(kir, "\nfunc main (params: )") != 1 {
			t.Errorf("kir stdlib_v2 must contain exactly one main:\n%s", kir)
		}
	})

	t.Run("StdlibShadowMarker", func(t *testing.T) {
		// Regression for the findStdlibRoot marker gate: a directory named
		// `stdlib` containing only a fake collections module (with its own func
		// main) must NOT be adopted as the standard library — even when it sits
		// between the project and the real repository stdlib during the walk-up.
		// The real stdlib carries the canonical std.string marker.
		base := filepath.Join(root, ".phase122-shadow")
		os.RemoveAll(base)
		defer os.RemoveAll(base)
		proj := filepath.Join(base, "proj")
		if err := os.MkdirAll(proj, 0o755); err != nil {
			t.Fatal(err)
		}
		mainFile := filepath.Join(proj, "main.kark")
		if err := os.WriteFile(mainFile, []byte("import std.collections\nfunc main() {\n    print(array_max([3, 7, 2]))\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// A fake module in the shadow dir: array_max would return 999 and a
		// duplicate func main appears if the shadow were adopted.
		fakeDir := filepath.Join(proj, "stdlib", "collections")
		if err := os.MkdirAll(fakeDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(fakeDir, "collections.kark"),
			[]byte("func array_max(arr) {\n    return 999\n}\nfunc main() {\n    print(\"SHADOW-BAD\")\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		// Direct kcc: the compiler's OWN walk-up must skip proj/stdlib (no
		// string module) and land on the repository stdlib. This is the exact
		// failure mode previously observed for examples/stdlib_v2.
		kcc, err := kccBinaryPath(io.Discard)
		if err != nil {
			t.Fatalf("kccBinaryPath: %v", err)
		}
		if out, code := runKCCDir(kcc, root, "check", mainFile); code != 0 || !strings.Contains(out, "[ok]") {
			t.Errorf("kcc-direct check with shadowed stdlib rejected real module: code=%d\n%s", code, out)
		}
		if out, code := runKCCDir(kcc, root, "run", mainFile); code != 0 || !strings.Contains(out, "7") || strings.Contains(out, "SHADOW-BAD") || strings.Contains(out, "999") {
			t.Errorf("kcc-direct run adopted the shadowed fake module:\n%s", out)
		}
		// CLI path (sandbox staging) agrees.
		if out, err := runBin(t, bin, root, "run", mainFile); err != nil || !strings.Contains(normNL(out), "7\n") {
			t.Errorf("CLI run with shadowed stdlib wrong: %v\n%s", err, out)
		}
	})

	t.Run("MissingModuleRejected", func(t *testing.T) {
		// A std.* import that resolves nowhere must be rejected on the default
		// engine path with a module-not-found message (no [ok] verdict).
		base := filepath.Join(root, ".phase122-neg")
		os.RemoveAll(base)
		defer os.RemoveAll(base)
		if err := os.MkdirAll(base, 0o755); err != nil {
			t.Fatal(err)
		}
		mainFile := filepath.Join(base, "main.kark")
		if err := os.WriteFile(mainFile, []byte("import std.nope\nfunc main() {\n    print(1)\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := runBin(t, bin, root, "check", mainFile)
		if err == nil {
			t.Fatalf("check with unresolvable import must fail, got success:\n%s", out)
		}
		if !strings.Contains(out, "nope") || !strings.Contains(out, "not found") {
			t.Errorf("missing-module rejection should name the module:\n%s", out)
		}
		if strings.Contains(out, "[ok]") {
			t.Errorf("[ok] must never appear for an unresolvable import:\n%s", out)
		}
	})

	t.Run("WiringPresence", func(t *testing.T) {
		// Guards the assembly wiring itself so a regression becomes a hard,
		// visible failure instead of silently returning to Go-side assembly.
		mainSrc := mustRead(t, filepath.Join(root, "src", "compiler", "main.kark"))
		for _, want := range []string{
			"func assembleProject(path)",
			"func findStdlibRoot(rootDir)",
			"func moduleImportNames(source)",
			"func siblingContent(dir, target)",
			"func stripModuleImports(text)",
			"error[K122]",
		} {
			if !strings.Contains(mainSrc, want) {
				t.Errorf("src/compiler/main.kark missing %q", want)
			}
		}
		engSrc := mustRead(t, filepath.Join(root, "pkg", "cli", "kcc_engine.go"))
		for _, want := range []string{
			"func kccStageInput(",
			"func flatAssemblyEligible(",
			"func findKarkainStdlib(",
			"func kccMirrorFlat(",
		} {
			if !strings.Contains(engSrc, want) {
				t.Errorf("pkg/cli/kcc_engine.go missing %q", want)
			}
		}
		kirSrc := mustRead(t, filepath.Join(root, "pkg", "cli", "kir.go"))
		if !strings.Contains(kirSrc, "kccStageInput(") {
			t.Error("pkg/cli/kir.go KIR commands must stage through kccStageInput")
		}
	})
}
