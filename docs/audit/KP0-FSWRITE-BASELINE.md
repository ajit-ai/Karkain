# KP-0 File Write Baseline (Group C, first implementation slice)

**Status:** implementation record, 2026-12-13. Increment number unassigned.
`VERSION` stays `1.2.0`; no tag or release.

**Authority:** owner directive "KP-0 Implementation - Native OS Capability
Foundation (First Implementation Slice)" and the merged plan
`docs/audit/KP0-NATIVE-OS-FOUNDATION-PLAN.md` (PR #200).

**Base:** `origin/develop` at the commit recorded in the PR.

---

## 1. Slice

Group C (filesystem write) only: `writeFile(path, data)` is lowered on all
three native targets, and `os_file_write` gains its Windows lowering. Nothing
else in KP-0 is implemented; every other OS builtin keeps its by-name refusal.

## 2. KD decisions

| KD | Effect on this slice |
|---|---|
| KD-01 `listFiles` ordering | Not touched (no listing in this slice). |
| KD-02 argv[0] | Not touched (no args). |
| KD-03 new names | Not touched (no new builtin name). |
| KD-04 Windows env encoding | Not touched (no env). |
| KD-05 error slot | Not touched: `writeFile` uses the existing 1/0 return. |
| KD-06 file-read arena | Not touched (no file read). |
| KD-07 shell spawn | Not touched (no process creation). |
| KD-08 Windows imports | **Followed its recommendation**: known imports only (`CreateFileA`, `CloseHandle`), no `LoadLibraryA`/`GetProcAddress`. Formally unapproved; recorded in the PR. |

## 3. Implementation

| File | Change |
|---|---|
| `src/compiler/native_pe.kark` | Import set becomes conditional: `natPENumImports(extra)` = 3 or 5, `natPEIATOff(extra)`, `natPEHNOff(extra)`, `natPEDllNameOff(extra)`, `natPEIdata(idataRVA, extra)`; `natPELink` takes `extra`. With `extra = 0` every byte is the pre-slice layout. |
| `src/compiler/native_emit.kark` | Emitter state grows additively to 25 slots (slot 24 = the file-write flag); `natStExtraImports`/`natSetExtraImports`. |
| `src/compiler/native_value.kark` | `natWinBootstrap` resolves `CreateFileA`/`CloseHandle` (IAT 3/4) only when the flag is set; the flag is computed program-wide in `natNativeProgramOS` with the existing deep `natAstStmtsHasCall` walk; the real PE link passes it to `natPELink`; the frozen corpora pass 0. The `writeFile` scan arm accepts two string locals; `natEmitIntCall` lowers `writeFile` and routes `os_file_write` on Windows; the all-string decl shortcut no longer swallows these two calls into the string-call emitter (the K117 trap). |
| `src/compiler/native_fs.kark` | New `natCopyPathZ` (NUL-terminated path copy), `natEmitFileWriteWin` (CreateFileA -> WriteFile -> CloseHandle), `natEmitFileWriteStatus` (POSIX openat/write/close with a real 1/0 result, or the Windows path). `natEmitFileWrite` keeps `os_file_write`'s always-0 contract over the status implementation. |

## 4. Defects found and fixed during the slice

1. **Native strings are not NUL-terminated** (`natRodataSection` concatenates
   bytes with no terminator), so `openat`/`CreateFileA` read past the path.
   Measured symptom: the program printed success and created a file named
   `pppppppp`. Fixed by `natCopyPathZ` (bounded to 240 bytes, then a NUL).
   This was latent in the pre-existing POSIX `os_file_write` too, which had no
   gate at all.
2. **`natStoreMem8` emits no REX prefix**, so storing from `R8` silently wrote
   `AL`. Fixed by staging the copied byte in `RAX`.
3. **The independence positive control was asserted wrongly** in the first gate
   draft: the shimmed legacy build is *expected* to fail (the gcc shim fails
   the link on purpose). The contract is that its log is non-empty, which is
   what the gate now asserts.

## 5. Evidence (measured 2026-12-13)

| Check | Command | Result |
|---|---|---|
| KP-0 gate | `go test ./pkg/cli -run 'TestPhaseKP0_' -count=1` | **PASS** - `ok karkain/pkg/cli 30.688s` (7 tests) |
| PE container differential with `extra = 0` | `TestPhase151C3_` | **PASS** (in `ok 10.614s`) |
| Oracle PE zero drift | `TestPhase151A5_RegressionOraclePEUnchanged` | **PASS** (same run) |
| Native feature-matrix consistency | `TestPhaseNATQual_` | **PASS** (same run) |
| Native arithmetic | `karkain run examples/native_arith/main.kark --engine kcc --target native-x86_64-windows` | exact `3 2 -2 1 0 1` |
| Go reference suite | `go test ./pkg/native -count=1` | **PASS** - `ok 44.242s` |
| `gofmt` / `go vet ./pkg/cli/` | - | clean |
| KIR pin | CI measurement only | **PENDING** - not predicted locally |

Measured behaviour (host PE execution):

- `writeFile` returns `1` and the file contains the exact bytes for text,
  empty and overwritten content; `os_file_write` keeps returning `0`.
- A missing parent directory returns `0` and creates nothing.
- Two builds of one source are byte-identical; two sources differing only in
  the written data are not.
- The native build's gcc/go shim log is empty while the legacy C23 control's
  is not.
- ELF and Mach-O images are validated by the oracle parsers but not executed
  here.

## 6. Limitations

- `writeFile` reports only the OPEN failure (0). A `WriteFile` failure after a
  successful open still returns 1; `os_file_write` keeps its always-0 result.
- C23 `writeFile` is `fputs`, which stops at the first NUL; native writes the
  full `(ptr, len)` bytes. Not gated; no NUL is used by the corpus.
- Paths longer than 240 bytes report failure instead of being written.
- Execution evidence is per host: Windows PE here, Linux ELF in CI, Mach-O
  structural only.
- No file read, listing, metadata, args, env or process creation yet.
