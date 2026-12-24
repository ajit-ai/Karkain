# Corrective change — `kccRepoRoot` resolution from an unrelated CWD

**Date:** 2026-12-24
**Owning layer:** `pkg/cli/kcc_engine.go:kccRepoRoot`
**Baseline:** frozen v1.3.0 / PR #221 (kcc owns `kark new`)

## Measured defect

`develop` CI run `51504965821` failed all four `TestPhase135_*` tests with
`cannot locate src/compiler to build the self-hosted engine (set KARKAIN_KCC)`
(exit 6) at `karkain new`. PR #221 moved `kark new` to the self-hosted engine,
which calls `kccBinaryPath`, whose `kccRepoRoot()` walked upward from
`os.Getwd()` only. Phase 135 consumer tests scaffold a project in a fresh
`t.TempDir()` outside the repo with a test-built CLI in another temp dir, so
neither CWD nor `os.Executable()` had a `src/compiler/main.kark` ancestor.

## Fix

`kccRepoRoot()` now walks from three starts in order: CWD, the directory of
`os.Executable()`, and `filepath.Dir(file)` from `runtime.Caller(0)` — the
compile-time source directory baked into the binary. For any CLI built from a
source checkout this locates the self-hosted compiler even from an arbitrary
CWD; installed release binaries whose build tree no longer exists still return
`""` honestly, and `KARKAIN_KCC` remains the explicit override. No Go fallback
was introduced: `kark new` still runs `kcc pkg-new`.

## Gate and evidence

New `pkg/cli/phase_kcc_repo_root_test.go`
(`TestPhaseKCCRepoRoot_FromUnrelatedCWD`) builds the real CLI, runs `new demo`
from an unrelated temp CWD with `KARKAIN_KCC` cleared, and asserts the native
scaffold (`demo/karkain.toml`, `demo/src/main.kark`) exists. CI step *Run kcc
source-tree resolution from unrelated CWD gate* wired alongside the Phase 135
step.

Measured locally: `TestPhase135_*` 4/4 PASS, `TestPhaseV130_PkgNew*` 3/3 PASS,
`TestPhaseKCCRepoRoot_FromUnrelatedCWD` PASS 8.52 s, `go build ./...` and
`go vet ./pkg/cli` clean. No compiler source changed, so no KIR pin move.
