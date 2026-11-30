# Go-to-Karkain migration register

Generated from working tree at `d409c8f` (uncommitted). No files were deleted or moved.

Class A = migrate to .kark; B = migrate through native Karkain capability; C = temporary Go host infrastructure.

Counts: A (migrate to .kark) = 293, B (through native capability) = 204, C (temporary Go host) = 83. Total = 580.

| Class | File | Reason | Replacement requirement | Status |
|---|---|---|---|---|
| C | cmd/karkain/main.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| B | pkg/backend/backend.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/backend_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/cpu/cpu_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/cpu/runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/cpu/runtime_c.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/cpu/simd_c.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/dispatch.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/gpu/wgsl_backend.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/gpu/wgsl_backend_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/parity/parity.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/parity/parity_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/backend/planner.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/args_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/bootstrap.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/bootstrap_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/memcheck.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/memcheck_linux.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/memcheck_other.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/memcheck_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/memcheck_windows.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/phase131_repro_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/phase143_seed_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/phase154_selfbootstrap_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/sigterm_unix.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/bootstrap/sigterm_windows.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| C | pkg/cli/algorithm_corpus_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/bench.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/bench_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/bootstrap_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/bugfix_e2e_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/cfree_target.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/check.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/checker.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/clean.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/clean_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/codegen_profile_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/commands.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/commands_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/compile_corpus.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/compile_corpus_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/config_target.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/conformance_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/coverage.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/dbg.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/debug.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/exitcodes.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/exitcodes_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/explain.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/formatter.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/incremental.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/kark_extension_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/kcc_cache.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/kcc_engine.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/kcc_native.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/kcc_run_parity_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/kcc_trait_bridge.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/kir.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/lh1_propagation_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/lh2_match_binding_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/lint.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/lint_explain_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/lsp_stdio_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/module_build.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/module_e2e_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/module_resolve_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/multierror.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| A | pkg/cli/native_build_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| C | pkg/cli/native_encode.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/p1_map_key_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/package_cli_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| A | pkg/cli/phase_a1_native_own_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_for_scope_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_foundation_compiler_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_kcc_run_winsock_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_p0_sysinfo_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_p02_task_cancel_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_push_main_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v121_stdlib_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1210_native_net_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1213_atomic_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1217_tls_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1218_http_server_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1219_osmetrics_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1220_json_dom_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1221_udp_ws_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1222_sqlite_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1223_memsafety_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1224b_rc_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1225b_arena_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1226_typesystem_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1226c_constfold_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1226d_generics_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1226e_traits_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1226f_trait_kcc_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v123_string_index_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1230_platform_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1231_async_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1233_security_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1234_osctl_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1234d_dynlib_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1234s_signals_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1235_profiles_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1235b_native_default_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1235c_passes_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1237_kcc_cache_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1238_native_default_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v1239_kirbackend_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | PARTIAL: 7/8 migrated to native-tests/kir_backend_test.kark; array-in-callee blocked |
| A | pkg/cli/phase_v124_trim_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v125a_hex_decode_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v125b_base64_encode_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v125c_base64_decode_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v126_sha256_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v127_arena_scope_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v127_coverage_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v127_dap_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v127_streq_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v127_strslice_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v128_gui_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v129_native_stdlib_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_v129_registry_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase_w08_native_test_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | NEW: native .kark test harness adapter (C, retained during transition) |
| A | pkg/cli/phase100_runtime_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase101_stacktrace_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase102_foundation_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase103_module_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase104_dwarf_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase105_incremental_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase105_multierror_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase106_simd_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase107_concurrency_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase108_cli_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase109_stdlib_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase110_profiling_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase111_cross_compile_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase112_const_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase112_debug_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase112_testing_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase114_examples_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase115_developer_preview_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase116_examples_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase117_beta_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase117_stdlib_edge_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase118_rc_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase119_stable_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase120_ga_envelope_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase120_kir_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase121_compiler_independence_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase122_pipeline_ownership_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase123_cli_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase124_compute_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase130_closures_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase131_stdlib_api_freeze_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase132_stdlib_freeze_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase133_closures_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase134_incremental_v2_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase135_local_registry_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase135_registry_fixes_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase137_concurrency_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase138_gpu_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase139_cross_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase140_debug_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase141_prof_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase142_release_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase144_pm_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase146_generics_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase146b_generics_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase146c_generics_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase146d_closeout_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase148_native_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase150_native_targets_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151_kcc_native_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151_parity_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151_truth_equality_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a_value_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a2_int_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a3_loop_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a4_start_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a5_win_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a7_print_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a8_float_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a8b_printfloat_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a8c_floatstmt_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a8d_call_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a8e_floatcall_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a8f_stringcall_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9_rodata_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9b_pe_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9c_driver_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9d_array_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9e_len_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9f_string_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9g_concat_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9h_records_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151a9i_forin_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151b_encoder_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151c_container_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151c2_macho_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151d_elfnative_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151d_macho_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151d_parity_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151d5_arrbounds_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151d5_mapbytes_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151d8_diaglen_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151e_call_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151g_if_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151h_qualification_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151i_loop_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151j_array_index_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151k_frame_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151l_strstage_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151m_rodata_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151n_regalloc_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase151p0_bitwise_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase152_noc_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase70_e2e_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase82_cli_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase83_diag_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase86_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase88_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase89_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase90_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase95_parity_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase96_parity_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase97_parity_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase98_npu_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| A | pkg/cli/phase99_selfhosted_test.go | Language-visible gate driven through Go harness | Migrate assertions to .kark tests; keep Go harness only as temporary adapter | TO MIGRATE (harness temporarily C) |
| C | pkg/cli/pm_test_runner_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/probes_corpus_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/prof.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/sbom.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/target_config_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/testing.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/testing_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/toolchain_info.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/vscode_debug_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/vscode_extension_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/wasm.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/wit.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/workspace.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/workspace_cli_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/cli/workspace_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| B | pkg/codegen/arena_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/arena_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/codegen.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/conc_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/conc_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/coverage_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/cross_target.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/debug.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/debug_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/diagnostics.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/diagnostics_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/dwarf.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/dwarf_parse.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/dwarf_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/emit_ir.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/generic_kernel.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/generic_kernel_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/gpu.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/gpu_host.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/gpu_target.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/gpu_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/json_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/json_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/linker.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/linker_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/lower.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/module_split.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/native.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/native_builder.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/native_builder_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/native_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/npu_compiler.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/object.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/object_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/openpulse.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/openpulse_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/osctl_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/osctl_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/osmetrics_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/osmetrics_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase100_runtime_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase101_stacktrace_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase107_concurrency_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase110_profiling_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase112_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase121_correctness_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase130_closures_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase141_opt_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase19_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase70_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/phase98_npu_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/prof_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/qasm.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/qec.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/qec_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/qir.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/qml_lowering.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_autodiff_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_dist.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_dist_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_opt.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_opt_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_sim.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_sim_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/quantum_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/rc_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/rc_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/relocation.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/relocation_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/simd_emit.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/simd_emit_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/spirv.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/spirv_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/split_tu.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/sqlite_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/sqlite_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/symbols.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/symbols_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/tensor_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/tensor_wgsl.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/tls_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/tls_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/udpws_kark_fresh_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/udpws_runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/wgsl.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/codegen/wgsl_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/compiler/incremental.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/compiler/incremental_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| C | pkg/dap/server.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/dap/server_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| A | pkg/diagnostics/codes.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/diagnostics/diagnostic.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/diagnostics/diagnostic_model_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/diagnostics/diagnostics_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/diagnostics/format.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/diagnostics/reporter.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/diagnostics/sourcemap.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| B | pkg/ir/bytecode.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/bytecode_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/hir/build.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/hir/format.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/hir/hir.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/hir/hir_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/dom.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/liveness.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/opt.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_cse.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_dce.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_fold.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_licm.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_mem2reg.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_simplify_cfg.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_simplify_cfg_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_sroa.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/passes_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/pipeline.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/ssa.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/ssa_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/typed.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/typed_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/ir/ssa/verify.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/jit/engine.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/jit/engine_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/jit/ffi.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| A | pkg/lexer/fuzz_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lexer/lexer.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lexer/lexer_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lexer/phase112_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/completion_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/definition.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/definition_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/diagnostic_range_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/diagnostic_severity_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/handler.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/lsp_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/protocol.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/scope.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/scope_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/semantic.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/semantic_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/lsp/server.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| C | pkg/math/builder.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/math/eval.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/math/ir.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/math/ir_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/math/optimize.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/math/printer.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/math/types.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/math/validate.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| A | pkg/module/module.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/module/module_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| B | pkg/native/elf.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/emit.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/emit_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/evidence_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/macho.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/native.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/pe.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase_v1215_macho_exec_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase150b3b_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase150b3c_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase150c_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase150d_macho_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase151c3_pe_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase152a_safety_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase152b0_runtime_error_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase152b1_codec_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/phase152b2_sha256_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/program.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/program_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/regalloc.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/sha256.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/native/sha256_harness_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/amd/vitisai.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/amd/vitisai_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/apple/coreml.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/apple/coreml_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/arm/ethos.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/arm/ethos_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/fusion.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/intel/openvino.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/intel/openvino_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/memory.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/mlir_dialect.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/mlir_lowering.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/npu_backend.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/npu_capabilities.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/npu_device.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/npu_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/opt_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/qualcomm/qnn.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/qualcomm/qnn_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/npu/quantize.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| A | pkg/parser/arena.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/arena_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/ast.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/captures.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/captures_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/escape.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/escape_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/fuzz_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/macro.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/malformed_input_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/parser.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/parser_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/phase_v1231_async_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/phase112_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/phase70_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/parser/quantum_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/audit.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/auth.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/cache.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/cache_lock_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/depsrc.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/depsrc_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/flow.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/git.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/git_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/graph_verify_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/integrity.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/local_registry.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/local_registry_fixes_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/local_registry_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/lock.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/lock_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/manager.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/manager_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/manifest_hardening_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/registry.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/registry_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/regserver/regserver.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/resolver.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/resolver_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/semver.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/semver_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/source.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/workspace.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/pm/workspace_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/actor_system.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/actor_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/coroutine.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/coroutine_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/gpu/device.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/gpu/memory.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/gpu/memory_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/phase_v1224_rc_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/phase_v1225_arena_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/phase101_freestanding_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/phase102_core_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/runtime/phase107_concurrency_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/actor.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/actor_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/autodiff.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/autodiff_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/borrow_checker.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/borrow_checker_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/bounds_check.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/coroutine.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/coroutine_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/ffi.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/ffi_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/fuzz_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/generics.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/generics_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/kernel_analyzer.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/kernel_analyzer_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/lifetime_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/macro.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/macro_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/monomorph.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/monomorph_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/npu_check.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/phase109_builtins_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/phase112_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/phase13_bounds_scope_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/phase98_npu_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_autodiff.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_autodiff_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_dist_planner.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_dist_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_ec.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_ec_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_noise.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_noise_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_opt.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_opt_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_sim_bridge.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/quantum_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/resolve.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/resolve_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/structcheck.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/structcheck_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/traits.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/traits_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/typecheck.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/typefirst_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/typevalue.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/typevalue_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/unused.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/sema/unused_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/source/source.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| A | pkg/source/source_test.go | Language-visible or runtime-visible behaviour | .kark implementation + native .kark test | TO MIGRATE |
| B | pkg/target/capability.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/compute.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/compute_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/features.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/gpu.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/kir.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/lowering.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/npu.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/phase_v1230_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/quantum.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/registry.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/targets.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/triple.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/target/triple_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| C | pkg/tensor/grad_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/tensor/gradient.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/tensor/ir.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/tensor/ir_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/tensor/lower.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/tensor/ops.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/tensor/types.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/testing/compile.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/testing/failure.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/testing/model.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/testing/model_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| B | pkg/wasm/backend.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/wasm/backend_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/wasm/component.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/wasm/component_test.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/wasm/emit.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/wasm/module.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/wasm/runtime.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| B | pkg/wasm/struct.go | Compiler backend / KIR / object / bootstrap capability | Extend kcc + native emitter/linker/bootstrap | TO MIGRATE THROUGH NATIVE CAPABILITY |
| C | pkg/wit/wit.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |
| C | pkg/wit/wit_test.go | Go host/CLI/differential harness | Replace when native CLI/harness exists | RETAIN (C) |