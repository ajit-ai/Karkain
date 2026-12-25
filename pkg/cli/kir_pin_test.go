package cli

// wholeTreeKIRPin is the SINGLE assertion value for the whole-tree KIR
// invariant. Both pin sites used to carry a literal, which allowed them to
// drift apart; they now reference this constant.
//
// Measured, never predicted. Each value comes from an authoritative CI job
// that ran `karkain kir --verify` on the whole source tree:
//
//   - 24837 — CI run 47726966782 (pre-correction develop). Stale once S2-B
//     corrections merged.
//   - 24833 — CI run 47749054825 (develop, 2026-12-07).
//   - 24839 — CI run 47765177639 (PR #148, S2-C): +6, native build driver.
//   - 24850 — CI run 47769349833 (PR #149, S2-D): +11, native test driver.
//   - 24857 — CI run 47772694327 (PR #149, POSIX empty-dir fix): +7.
//   - 24904 — CI run 47801496597 (PR #151, S3b link model): +47.
//   - 25052 — CI run 47996131838 (PR #155, S3d-2A): +148, the ASCII
//     uppercase helper, shim/arena/call wiring and named boundary in
//     src/compiler/native_value.kark. Reported as
//     `whole-tree kir text = 25052 lines`, `[ok] kir text: 25052 lines`,
//     `[ok] kir verify: 25052 lines ok`.
//   - 25256 — CI run 48221296685 (PR #171, native KAMA foundation): +204,
//     the KAMA builtin scanner/dispatch/lowering and decl/print arms in
//     src/compiler/native_value.kark. Reported by the Phase 122 job as
//     `whole-tree kir text = 25256 lines`, `[ok] kir text: 25256 lines`,
//     `[ok] kir verify: 25256 lines ok`.
//   - 25360 — CI run for PR #172 (native std.kama wrappers): +104, runtime
//     size validation/alignment, int-user-call decl/print dispatch and null
//     RC guards in src/compiler/native_value.kark. Reported as
//     `[ok] kir text: 25360 lines`, `[ok] kir verify: 25360 lines ok`.
//   - 25642 — CI run 48280358895 (PR #173, native stdlib_v2 collections):
//     +282, collection lowering, bool literals and reachability filtering in
//     src/compiler/native_value.kark. Reported as
//     `[ok] kir text: 25642 lines`, `[ok] kir verify: 25642 lines ok`.
//
//   - 25644 — CI run 48288799100 (PR #173 KOBJ fix): +2, the wantKOBJ guard
//     in src/compiler/native_value.kark. Reported as
//     `[ok] kir text: 25644 lines`, `[ok] kir verify: 25644 lines ok`.
//
//   - 25659 — CI run 48483857724 (PR #176, nested string transforms): +15,
//     the nested CALL arm and context threading in native_value.kark.
//     Reported as `[ok] kir text: 25659 lines`, `[ok] kir verify: 25659 lines ok`.
//
//   - 25759 — CI run 48491759097 (PR #177, native string arrays): +100,
//     the StringArray kind, segment table, len/print wiring in
//     src/compiler/native_value.kark. Reported as
//     `[ok] kir text: 25759 lines`, `[ok] kir verify: 25759 lines ok`.
//
//   - 25938 — CI run 48551473946 (PR #184, v1.2.48 runtime split): +179,
//     runtime-input str_split, nested codec dispatch, bool-word printing,
//     codecTemp context threading and the base64_decode classification arm in
//     src/compiler/native_value.kark and native_emit.kark. Reported by the
//     failed pin assertion as `[ok] kir text: 25938 lines` and
//     `[ok] kir verify: 25938 lines ok`.
//
//   - 25960 — CI run 48585199985 (PR #186, v1.2.50 atomic litmus): +22,
//     the atomic cell accessor and the Value-returning emission in
//     src/compiler/codegen.kark. Reported by the failed pin assertion as
//     `[ok] kir text: 25960 lines` and `[ok] kir verify: 25960 lines ok`.
//
//   - 26193 — CI run 48704467360 (PR #188, v1.2.52 native sockets): +233,
//     the Linux/macOS socket lowering, address parsing and the net scan arms
//     in src/compiler/native_value.kark. Reported by the failed pin assertion
//     as `[ok] kir text: 26193 lines` and `[ok] kir verify: 26193 lines ok`.
//
//   - 26292 — CI run 48750703888 (PR #192, net_read on POSIX): +99, the
//     net_read scan arm, plan kind, string classification, arena accounting
//     and emitter in src/compiler/native_value.kark. Reported by the failed
//     pin assertion as `[ok] kir text: 26292 lines` and
//     `[ok] kir verify: 26292 lines ok`.
//
//   - 26376 — CI run 48968031757 (PR #197, v1.2.60 explain): +84, the .kark
//     explain registry and `--list` in src/compiler/explain.kark and
//     src/compiler/main.kark. Reported by the failed pin assertion as
//     `[ok] kir text: 26376 lines` and `[ok] kir verify: 26376 lines ok`.
//
//   - 26564 - CI run 48985698012 (PR #198, NAT-DIV-RUNTIME): +188, the
//     checked runtime-divisor `/` and `%` lowering, reporter and detectors in
//     src/compiler/native_value.kark, plus the three division diagnostic
//     slots and `natJo` in src/compiler/native_emit.kark. Reported by the
//     failed pin assertion as `[ok] kir text: 26564 lines` and
//     `[ok] kir verify: 26564 lines ok` (measured in BOTH the Test job and the
//     Phase 122 job).
//
//   - 26712 - CI run 49119643299 (PR #201, KP-0 native file write): +148, the
//     conditional PE import layout, the NUL-safe path copy and the Windows
//     write lowering in src/compiler/{native_value,native_fs,native_pe,
//     native_emit,main}.kark. Reported by the failed pin assertion as
//     `[ok] kir text: 26712 lines` and `[ok] kir verify: 26712 lines ok`
//     (measured in BOTH the Test job and the Phase 122 job).
//
//   - 26828 - CI run 51114552533 (PR #214, portable std.time / std.random):
//     +116, the six osctl_time_* / osctl_rand_* builtins registered in
//     src/compiler/{checker,sema,osctl_runtime}.kark and the regenerated
//     generated-C runtime lines. Reported by the failed pin assertions as
//     `[ok] kir text: 26828 lines` and `[ok] kir verify: 26828 lines ok`
//     (measured in BOTH the Test job and the Phase 122 job).
//
//   - 26955 - CI run 51121634919 (PR #214, portable std.system follow-up):
//     +127, the seven osctl_{fs_is_file,platform,cwd,temp_dir,fs_rename,
//     fs_copy,exit} builtins registered in src/compiler/{checker,sema,
//     osctl_runtime}.kark plus regenerated runtime lines. Reported by the
//     failed pin assertions as `[ok] kir text: 26955 lines` and
//     `[ok] kir verify: 26955 lines ok` (measured in BOTH the Test job and the
//     Phase 122 job).
//
//   - 27000 - CI run 51241587594 (PR #216, portable proc_exit / proc_which):
//     +45, the osctl_which builtin registered in src/compiler/{checker,sema,
//     osctl_runtime}.kark plus regenerated runtime lines. Reported by the
//     failed pin assertions as `[ok] kir text: 27000 lines` and
//     `[ok] kir verify: 27000 lines ok` (measured in BOTH the Test job and the
//     Phase 122 job).
//
//   - 27018 - CI run 51537628017 (PR #224, TASK 1 native kark check
//     ownership): +18, the native @target validator in checker.kark,
//     setFuncTarget slot fix in ast.kark, parse-error recovery in parser.kark
//     and stage summaries in kark_cli.kark. Reported by the failed pin
//     assertions as `[ok] kir text: 27018 lines` and
//     `[ok] kir verify: 27018 lines ok` (measured in BOTH the Test job and the
//     Phase 122 job).
//
//   - 27039 - CI run 51562338503 (PR #224, TASK 1 CI parser-liveness fix):
//     +21, psPeekLiteral, quoted-import recovery and the parseMapLit cursor
//     progress guard in parser.kark, which removed the 120 s hang on source-
//     only stdlib modules. Reported by TestPhase151A5_KIRPinHolds as
//     `whole-tree KIR pin: text=27039 verify=27039`.
//
//   - 27178 - CI run 51580913760 (PR #226, TASK 2A CI native bridge): +139,
//     natBridgeSource, natPrepare and native const-reassignment refusal in
//     kark_cli.kark, which removed the Go applyKCCBridge from kark-run.
//     Reported by TestPhase151A5_KIRPinHolds as
//     `whole-tree KIR pin: text=27178 verify=27178`.
//
//   - 27265 - CI run 51598078345 (PR #227, 4752743, TASK 2B1 + TASK 2C):
//     +87, karkPublicBuild / natPublicDefaultOut and karkTestDir /
//     natTestModuleScope in kark_cli.kark. Reported by BOTH
//     TestPhase122_PipelineOwnership/KIRContinuity and
//     TestPhase151A5_KIRPinHolds as `whole-tree KIR pin: text=27265
//     verify=27265`.
//
//   - 27270 - CI run 51707392028 (PR #228, 2ff6d5b, native SQLite vendor
//     source resolution in kark_cli.kark): +5, findStdlibRoot-based
//     natSQLiteExtraSource probe. Reported by TestPhase151A5_KIRPinHolds as
//     `whole-tree KIR pin: text=27270 verify=27270`.
//
//   - 27276 - CI run 51714164848 (PR #228, 3aced85, source-path-rooted
//     natSQLiteExtraSource / natLinkCommand): +6, four signature changes and
//     the findStdlibRoot(dirName(sourcePath)) probe. Reported by BOTH
//     TestPhase151A5_KIRPinHolds and
//     TestPhase122_PipelineOwnership/KIRContinuity as
//     `whole-tree KIR pin: text=27276 verify=27276`.
//
//   - 27321 - CI run 51763446069 (PR #230, ca6cb5a, TASK 2D explicit native
//     target ownership): +45, karkNativeRunFile / natPublicDefaultOutFor /
//     natTargetOSName in kark_cli.kark and kark-run / natEmitAndRun changes
//     in main.kark. Reported by BOTH TestPhase151A5_KIRPinHolds and
//     TestPhase122_PipelineOwnership/KIRContinuity as
//     `whole-tree KIR pin: text=27321 verify=27321`.
//
//   - 27725 - CI run 51806274540 (PR #231, 74c050f, TASK 2E native incremental
//     and artifact-cache ownership): +404, sha256_bytes / sha256_file builtin
//     wiring in checker/sema/codegen, karkIncremental and native cache helpers
//     in kark_cli.kark, and kark-incremental dispatch in main.kark. Reported by
//     BOTH TestPhase151A5_KIRPinHolds and
//     TestPhase122_PipelineOwnership/KIRContinuity as
//     `whole-tree KIR pin: text=27725 verify=27725`.
//
//   - 27727 - CI run 51810009048 (PR #231, f6922c8, POSIX recursive mkdir
//     corrective): +2, nat2EMkdirAll last-separator loop in kark_cli.kark.
//     Reported by BOTH TestPhase151A5_KIRPinHolds and
//     TestPhase122_PipelineOwnership/KIRContinuity as
//     `whole-tree KIR pin: text=27727 verify=27727`.
//
// The owner approved these re-pins from measured CI evidence. No value is
// predicted locally: whole-tree verification hangs/crashes on this ~4 GB host.
const wholeTreeKIRPin = 27727
