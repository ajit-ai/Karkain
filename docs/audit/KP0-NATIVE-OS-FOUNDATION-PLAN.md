# KP-0 Native OS Capability Foundation - Engineering Plan

**Status:** planning record, 2026-12-13. **Nothing is implemented.** It changes
no lowering, no test, no KIR pin and no `VERSION` (`1.2.0`). It is not a claim
that KPack exists.

**Authority:** owner directive 2026-12-12/13 (KP-0 engineering plan). KP-0 is
the first slice of `docs/audit/KPACK-GA-BASELINE.md`.

**Base:** `origin/develop` `64931639d4af1e1f657ac3cd7bb98d1b5bb462f2`
(2026-12-12, "Merge pull request #199 from ajit-ai/docs/kpack-ga-baseline").

**Method:** read-only source inspection of the base commit (no compiler was
executed for this record). Every claim below cites `file:line`. Where a
behaviour is recorded by a gate rather than re-measured here, the gate is
named. Where the C23 contract and the native contract differ, both are shown.

---

## 1. Verified current state

### 1.1 Dispatch and ownership

- One native whole-program driver serves all three OSes:
  `natNativeProgramOS` (`src/compiler/native_value.kark:9124`); OS ids
  0 Linux / 1 Windows / 2 macOS (`native_value.kark:503-508`); target routing
  in `src/compiler/main.kark:1149-1174`.
- Both the C23 engine and the native driver live in `src/compiler` and are
  kcc-owned; the Go binary is the reference implementation.
- The native path is the default only when kcc's own support probe accepts the
  program; otherwise the CLI silently uses C23 (`TestPhaseV1235B_`).

### 1.2 Native OS capabilities that already exist - do not reimplement

| Builtin | Lowering | Platforms | Gate |
|---|---|---|---|
| `os_file_write(path, text)` | `native_value.kark:7342-7349` -> `native_fs.kark:15-43` | Linux/macOS; Windows refused `9190-9193` | **none** |
| `os_pid()` | `7334-7339` | Linux only (`9183-9189`) | shell `ci.yml:784` |
| `os_current_pid()` | `7334-7339` | Linux/macOS; Windows refused `9194-9197` | shell `ci.yml:784` |
| `os_cpu_count()` | `7304-7311` | Linux only | `TestPhaseP0_OsCpuCountNativeImage`; `ci.yml:817` |
| `os_uptime_seconds()` | `7304-7311` | Linux only | shell `ci.yml:863` |
| `os_monotonic_ms()` | `7294-7296` | Linux only (`9205-9208`) | shell `ci.yml:893` |
| `os_random_int()` | `7247-7249` | Linux only (`9166-9168`) | shell `ci.yml:753` |
| `os_signal_ignore/default/raise`, `os_process_kill` | `7250-7255`, `7315-7332` | Linux (raise/kill also macOS); Windows refused `9198-9202` | shell `ci.yml:844`; `TestPhaseV1242_` |
| `atomic_fetch_add(arr, i, d)` | `7259-7293` | all three | shell `ci.yml:834` |
| `net_connect/write/read/close` | `7577-7589`, `8661-8772` | Linux/macOS; Windows refused `9140-9145` | `TestPhaseV1252_`; `ci.yml:1202` |
| `os_memory_total_mb/available_mb/uptime_ms` | arm exists `7304-7311` | **withdrawn on every target** `9173-9182` | `TestPhaseP0_WithdrawnMetricsStillRefused` |

### 1.3 Native refusals - the KP-0 work list

Generic builtin refusal: `native_value.kark:5009-5013`
(`call to builtin X is not lowered by the native driver in this slice`),
constructed by `natNativeRefuse` `4255-4258`, subset text `4240-4249`.

| Group | Names refused | Notes |
|---|---|---|
| Args | `getArgs`, `osctl_env_args` | no initial-stack/PEB command-line ABI exists |
| Env | `osctl_env_get/set/unset` | Windows needs W APIs in the IAT |
| File read | `readFile`, `openFile`, `createFile`, `readLine`, `readLineEOF`, `readBytes`, `closeFile` | `read/openat/close` numbers exist (`native_abi.kark:45-58`); no emitter |
| Dir listing | `listFiles` | `getdents64` 217 defined but unused (`native_abi.kark:60`); no Darwin equivalent |
| File write | `writeFile`, `writeToFile`, `writeBytes`, `removeFile`, `fileExists` | `os_file_write` is the only write path |
| Metadata | `osctl_fs_exists/is_dir/stat_size/stat_mtime/mkdir/remove` | no `stat/unlink/mkdir` constants |
| Process | `osctl_proc_spawn/kill/wait`, `system` | no fork/exec/wait constants; Windows needs `CreateProcessA` |
| Metrics | `os_process_list`, `os_last_error` | |

**K117 trap [source-derived]:** a `let`-bound OS call whose arguments are all
string-kinded takes `natNativeScanDecl`'s shortcut (`4680-4696`) and reaches the
string-call emitter, which fails with `error[K117]: native encoder: undefined
label 'fn_<name>'` (`native_emit.kark:952`, call site
`native_value.kark:11801-11861`) instead of the named K145. KP-0 must remove
these from the shortcut or lower them, and a gate must assert the refusal names
the construct.

### 1.4 Windows PE import surface

- The IAT publishes exactly three kernel32 exports: `ExitProcess` (index 0),
  `GetStdHandle` (1), `WriteFile` (2) - indices `native_value.kark:725-727`,
  bootstrap calls `1792`, `1798`, `1800`, names `native_pe.kark:110`.
- PEB walk `native_value.kark:1755-1802`; export walk `1685-1742` (PE32+
  export directory at NT+136, `1689-1691`).
- **No** `LoadLibraryA`, `GetProcAddress`, `CreateProcessA`, `CreateFileA`,
  `ReadFile`, `FindFirstFileA`, `GetEnvironmentVariableA`, `GetCommandLineA`
  exists anywhere.
- Adding an import requires resizing the fixed `.idata` layout
  (`native_pe.kark:83-110`, DLL name `:143-149`, IAT directory `:410-411`) and
  a new `natWinResolve` call. A second DLL needs a second import descriptor
  and a second module-name walk (`native_pe.kark:103-105`,
  `native_value.kark:1771-1782`).

### 1.5 ABI constants (`src/compiler/native_abi.kark`)

Present: Darwin base `:30`, write/exit/read `:33-48`, openat `:50-53`, close
`:55-58`, getdents64 217 `:60` (unused), getpid `:63-66`, kill `:69-72`, time
`:78`, sysinfo `:84-91`, getrandom `:94`, rt_sigaction `:99-101`.

Absent: Darwin directory listing, `fork/clone/execve/wait4`, `stat/fstat`,
`unlink`, `mkdir`, `rename`, `mmap`, `getcwd`, `clock_gettime`, `nanosleep`, and
any Windows syscall ABI (Windows uses kernel32 imports, not syscalls).

### 1.6 C23 reference contract (the semantic oracle to match)

| Builtin | Measured behaviour | Quirk to preserve or decide |
|---|---|---|
| `readFile` (`pkg/codegen/codegen.go:1740-1754`) | `""` on failure | no error detail |
| `readBytes` (`1756-1770`) | array of byte ints | no error detail |
| `writeFile` (`1772-1780`) | `1/0`; `fputs` | **a NUL truncates** |
| `writeBytes` (`1608-1620`) | `1/0`; raw bytes; `chmod 0755` | mode change is part of the contract |
| `openFile` (`1536-1542`) | probes `fopen`, returns the **path**, not a handle | misleading name |
| `readLine`/`readLineEOF`/`closeFile` (`1544-1577`, `2461-2490`) | one shared 256-slot `FILE*` table (`1533-1534`); `closeFile` ignores its argument | global handle state |
| `listFiles` (`2494-2506`) | `opendir/readdir`, **skips every dot-entry**, unsorted | ordering is filesystem order |
| `getArgs` (`3149-3172`) | **includes argv[0]** | differs from `osctl_env_args` (`karkain_osctl.c:94,109-112`), which excludes it |
| `system` (`1521-1525`) | shell exit status | shell interpretation |
| `osctl_proc_spawn` (`karkain_osctl.c:259-292`) | Windows `CreateProcessW`; POSIX `fork` + `execlp("sh","-c")` | **POSIX path is shell-based** |
| `osctl_env_get` (`karkain_osctl.c:14-39`) | `GetEnvironmentVariableW` / `getenv` | wide-char on Windows |
| `osctl_fs_mkdir` (`211-232`) | single level; existing dir is success | not recursive |

### 1.7 Test and CI reality

- `os_file_write` has **no gate at all** (repo-wide grep).
- Both CI test jobs run on `ubuntu-latest` (`ci.yml:171`, `617`), so the
  Windows/macOS refusal branches of the native shell gates never run in CI.
  The `native-windows` job runs only `pkg/native` (`ci.yml:2430-2497`), and
  `native-macos` is `workflow_dispatch`-only (`2498-2519`).
- The C23 OS gates (`TestPhaseV1234_`, `TestPhaseV1219_`) are in Full
  Regression only, so they do not run on pull requests (`ci.yml:170`, `614`).
- Existing native OS acceptance gates: `TestPhaseP0_OsCpuCountNativeImage`,
  `TestPhaseV1252_LinuxExecutes`, `TestPhaseV1242_NativeSignalImageAndExecution`,
  `TestPhaseNativeKAMA_NativeExecutionExactBytes`.

### 1.8 Documentation that is stale on exactly this surface

`docs/source/stdlib/{env,filesystem,process,os}.rst`, `stable-api.rst` counts,
`targets/host-targets.rst` (claims all `os_*` are C23-only and that native has
only `write`/`exit`), and `docs/inventory/native-feature-matrix.json` (dated
2026-11-23, contradicts the source on KIR and `net_read`). Correcting them is
part of KP-0's documentation gate, but **only rows the implementation
qualifies** may change.

---

## 2. Source-file ownership map

| Area | File | Owner | KP-0 change? |
|---|---|---|---|
| OS contract / ABI constants | `src/compiler/native_abi.kark` | kcc | **yes** - add only the constants KP-0 needs, one place |
| Args/env lowering | `src/compiler/native_value.kark` (+ `native_pe.kark` imports) | kcc | yes |
| Filesystem emitters | `src/compiler/native_fs.kark` | kcc | yes - currently one function |
| Process emitters | `src/compiler/native_value.kark` / new `native_proc.kark` | kcc | yes |
| Encoder primitives | `src/compiler/native_emit.kark` | kcc | only if a primitive is missing (audit: none needed for existing syscalls) |
| PE imports | `src/compiler/native_pe.kark` + `native_value.kark` bootstrap | kcc | yes (Windows) |
| CLI routing / flags | `src/compiler/main.kark`, `pkg/cli/*` | kcc + Go bridge | minor |
| C23 oracle | `pkg/codegen/codegen.go`, `runtime/osctl/c`, `runtime/osmetrics/c` | Go/C reference | oracle only; no production dependency |
| Stdlib wrappers | `stdlib/{filesystem,process,env,os,io}/*.kark` | Karkain | only if a wrapper is needed for a test |
| Gates | `pkg/cli/phase_kp0_*_test.go` (new), `ci.yml` | Karkain | yes |

No platform-specific constant may exist outside `native_abi.kark`; no OS
lowering may be duplicated between `native_fs.kark` and `native_value.kark`.

---

## 3. API contract proposal

Principles: keep existing public names and their C23 semantics; the native
implementation matches the oracle unless §10 records an owner decision;
every new name is additive and documented; a native refusal must name the
construct, never produce K117 or a wrong value.

### 3.1 Process arguments and environment (Group A)

| API | Existing contract | Native implementation | Windows | Linux | macOS | Errors / ownership | Security | Tests |
|---|---|---|---|---|---|---|---|---|
| `getArgs()` | array incl. argv[0] (`codegen.go:3149-3172`) | capture argv at entry; build array of arena strings | `GetCommandLineA` + documented split, or PEB `CommandLine` | initial stack | initial stack | empty array if none; arena strings | split must never re-interpret quotes into extra args | T1 |
| `osctl_env_args()` | array **excluding** argv[0] (`karkain_osctl.c:109-112`) | same capture, drop index 0 | as above | as above | as above | same | same | T1 |
| `osctl_env_get(name)` | string, `""` when unset | read env block captured at entry (POSIX) / `GetEnvironmentVariableA` (Win) | A API | envp scan | envp scan | `""` on missing; documented empty-vs-unset ambiguity | no value injection | T2 |
| `osctl_env_set(name,value)` | `0/-1` | `setenv`-equivalent by rebuilding envp? or `SetEnvironmentVariableA` | A API | write to env array owned at startup | same | `-1` on failure | reject `=` in name | T2 |
| `osctl_env_unset(name)` | `0` | as above | A API | same | same | | | T2 |

Encoding decision: Windows v1 uses the **A** variants (byte strings), matching
the native string model; the C23 runtime uses **W** (`GetEnvironmentVariableW`),
so non-ASCII environment values may differ. That difference is named, gated for
ASCII, and recorded as an owner decision (§10, KD-04). POSIX env values are
bytes and match exactly.

### 3.2 Filesystem (Groups B and C)

| API | Existing contract | Native implementation | Windows | Linux | macOS | Errors | Security | Tests |
|---|---|---|---|---|---|---|---|---|
| `readFile(path)` | complete content, `""` on failure | openat/read loop into arena; size from fstat | `CreateFileA`+`ReadFile` | `openat`+`read` | same | `""`; `osctl_last_error` extension (§3.4) | no path normalisation beyond the OS; reject NUL in path | T3 |
| `readBytes(path)` | complete content as int array | same read, element per byte | same | same | same | empty array | | T3 |
| `openFile(path)` | probe, returns path or `""` | open+close probe | `CreateFileA` probe | `openat` probe | same | | | T3 |
| `readLine(f)` / `readLineEOF(f)` | next line from the shared table | handle table in the arena; bounded line read | `ReadFile` | `read` | `read` | `""` at EOF | line length bounded by the arena | T3 |
| `closeFile(f)` | closes first handle | close the recorded handle | `CloseHandle` | `close` | `close` | | | T3 |
| `listFiles(path)` | entries, dotfiles skipped, unsorted | `getdents64` / `getdirentries` / `FindFirstFileA`; skip dot entries | `FindFirstFileA` | `getdents64` | `getdirentries64` | empty array on failure | reject traversal in KPack consumers, not here | T4 |
| `osctl_fs_exists/is_dir/stat_size/stat_mtime` | `1/0/-1` | `stat`/`fstatat`; Windows `GetFileAttributesA`/`GetFileAttributesExA` | yes | yes | yes | `-1` | | T7 |
| `osctl_fs_mkdir/remove` | single level, file-or-dir | `mkdir`/`unlink`/`rmdir` | `CreateDirectoryA`/`RemoveDirectoryA`/`DeleteFileA` | yes | yes | `0/-1` | | T10 |
| `writeFile`/`writeToFile`/`writeBytes` | `1/0`, NUL truncation for fputs | write loop; keep NUL semantics for `writeFile` | `CreateFileA`/`WriteFile` | `openat`/`write` | same | `1/0` | | T5 |
| `createFile` | create/truncate, returns path | as above | | | | | | T5 |
| `removeFile` | `1/0` | `unlink` | `DeleteFileA` | yes | yes | | | T7 |
| `os_file_write` (kcc-only) | `0` always, no error check | fold into the same writer; Windows joins | yes | yes | yes | | | T5 |
| **new** `osctl_fs_rename(from,to)` | - | atomic same-volume rename | `MoveFileExA(MOVEFILE_REPLACE_EXISTING)` for replace | `rename` | `rename` | `0/-1` | KPack's atomic replace depends on it | T6 |

Atomic replacement contract: install to a temporary path in the **same
directory** as the destination, verify, then `osctl_fs_rename` over the
destination. The owner must approve the new name (§10, KD-03).

### 3.3 Process management (Group D)

| API | Existing contract | Native implementation | Windows | Linux | macOS | Errors | Security | Tests |
|---|---|---|---|---|---|---|---|---|
| `osctl_proc_spawn(cmd)` | string command; POSIX shell, Windows command line | **refused by name on native** (`K145`, "use osctl_proc_spawn_args") | - | - | - | | never silently shell | T10 |
| **new** `osctl_proc_spawn_args(exe, argv)` | - | shell-free: resolve exe, pass argv vector | `CreateProcessA` (lpApplicationName) | `fork`+`execve` | `fork`+`execve` | `-1` on failure; empty argv allowed? | no shell; argv elements passed verbatim | T8 |
| `osctl_proc_wait(pid)` | exit code, `128+sig` on POSIX if signalled | `wait4` / `WaitForSingleObject`+`GetExitCodeProcess` | yes | yes | yes | `-1` on invalid pid | child reaped | T9 |
| `osctl_proc_kill(pid)` | `0/-1` | existing Linux/macOS path; Windows `TerminateProcess` | yes | yes | yes | | | T9 |
| `system(cmd)` | shell | refused on native | - | - | - | | | T10 |

KPack uses only `osctl_proc_spawn_args` + `osctl_proc_wait`; it never requires
a shell.

### 3.4 Additive names proposed

1. `osctl_fs_rename(from, to)` - atomic replace (§3.2).
2. `osctl_proc_spawn_args(exe, argv)` - shell-free spawn (§3.3).
3. `osctl_last_error()` - one error string for osctl/fs/proc operations. If the
   owner prefers no new name, the alternative is to reuse `os_last_error()`
   and extend its scope; that changes an existing contract, so it is an owner
   decision (§10, KD-05).

---

## 4. Per-platform implementation design

### 4.1 Common architecture

- One contract, three backends. Platform code lives in the emitters
  (`native_value.kark`, `native_fs.kark`, `native_proc.kark`) and selects by
  `natStTargetOS(s)` (`native_emit.kark:613`); **all numbers** live in
  `native_abi.kark`.
- POSIX targets use the raw `syscall` instruction (`native_emit.kark:1267`);
  Windows uses kernel32 through the IAT - there is **no syscall instruction**
  on the Windows lowering (§1.4).
- Startup capture: the entry stub stores the initial stack pointer (POSIX) or
  PEB (Windows) in a reserved frame/arena slot before `karkain_main`; args/env
  builtins read it. This is additive to `natStartEntryOS`/`natWinEntry`
  (`native_value.kark:1572-1583`, `1823-1831`) and must not move existing
  frame displacements for programs that do not use these builtins (gate the
  capture on program use, the established `usesX` pattern).
- Every OS op returns through the existing expression register contract
  (`RAX`, and `RDX` for the length of a string pair).

### 4.2 Linux

- Args/env: initial stack at `_start`: `argc` at `[rsp]`, `argv` at `rsp+8`,
  `envp` after `argv+8*(argc+1)`. Capture the stack pointer once.
- Files: `openat(AT_FDCWD, path, flags, mode)` (257), `read` (0), `close` (3),
  `fstat` (5), `getdents64` (217), `unlink` (87), `mkdir` (83), `rename` (82),
  `wait4` (61), `fork` (57), `execve` (59), `kill` (62). All numbers added to
  `native_abi.kark`.
- Process: `fork`; in the child `execve(exe, argv, environ)`; parent `wait4`.

### 4.3 macOS

- Args/env: same initial-stack shape at `_start`; Darwin adds the `apple`
  vector after `envp`, so args/env are read before it and the layout is
  documented.
- Files: `open` (5) rather than `openat` (OpenBSD `openat` exists as 463 on
  newer Darwin; prefer the verified `open` 5), `read` (3), `close` (6),
  `fstat` (189), `getdirentries64` (344), `unlink` (10), `mkdir` (136),
  `rename` (128), `fork` (2), `execve` (59), `wait4` (7).
- **Darwin numbers are written as arithmetic on `natABIDarwinBase()` and are
  never trusted from memory**: each is verified on the macOS runner before the
  corresponding test is marked qualified (the project's own constant-bug
  record).

### 4.4 Windows

- Add kernel32 imports only as each group needs them, in the documented order:
  - Group A: `GetCommandLineA` (or read the PEB `ProcessParameters`), env A
    APIs.
  - Group B/C: `CreateFileA`, `ReadFile`, `WriteFile` (present), `CloseHandle`,
    `GetFileAttributesA`, `GetFileAttributesExA`, `FindFirstFileA`,
    `FindNextFileA`, `FindClose`, `CreateDirectoryA`, `RemoveDirectoryA`,
    `DeleteFileA`, `MoveFileExA`.
  - Group D: `CreateProcessA`, `WaitForSingleObject`, `GetExitCodeProcess`,
    `TerminateProcess`, `CloseHandle`.
- Each addition follows §1.4's five-step mechanism and resizes the fixed
  `.idata` layout. The PE gate that executes kcc-produced Windows images must
  cover each new import.
- No `LoadLibraryA`/`GetProcAddress` is required if the imports are known at
  link time; adding them is a separate owner decision (it makes future imports
  cheap but changes the bootstrap contract).

### 4.5 Convergence rules

- The same builtin name returns the same value shape on all three OSes, or it
  is refused by name on the unsupported one (never a wrong value).
- Error sentinels match C23 (`""`, `0/1`, `-1`).
- A platform that has not executed the test is reported structural-only.

---

## 5. Security model

KP-0 is a capability foundation, **not a sandbox**. It does not restrict what a
native program can do with the OS.

| Concern | Rule |
|---|---|
| Path traversal | KPack (the consumer) canonicalises and rejects `..` escapes; the OS layer passes paths verbatim to the kernel and never concatenates untrusted components itself. Tests include `..`, absolute and empty paths. |
| Symlinks | No symlink is followed by KPack's extraction; the OS layer documents whether `rename`/`stat` follow links (`fstatat` with `AT_SYMLINK_NOFOLLOW` where it matters). |
| Permissions | Every failure returns the sentinel and sets the error string; no silent success. |
| Partial reads/writes | Read/write loops until complete or error; short writes are retried; a final short read is not a success. |
| Invalid handles/arguments | Documented sentinels; no unchecked fd used in a syscall (the current `native_fs.kark` writes with a possibly negative fd - corrected by KP-0). |
| Buffer/string bounds | All lengths are 64-bit; no fixed 256-byte buffers in new code; the path length is capped and diagnosed. |
| Process argument injection | The shell-free spawn passes argv elements verbatim; no shell; `osctl_proc_spawn(cmd)` stays refused natively. |
| Child lifecycle | Every spawn is paired with a wait or documented detach; zombies are reaped. |
| Atomic replacement | Temp in the destination directory -> rename -> no partial destination. |
| Archive extraction | Out of KP-0's OS layer; KPack's extractor reuses the measured traversal/symlink rejection of `pkg/pm` (`registry.go:250-310`). |

Future isolation (not KP-0): job objects/seccomp/pledge, filesystem restrictions,
signed artifacts, sandboxed extraction. Recorded so "not a sandbox" is explicit.

---

## 6. Four internal qualification groups

| Group | Capability | Builtins | Dedicated CI step |
|---|---|---|---|
| **A - Process environment** | args + env | `getArgs`, `osctl_env_args`, `osctl_env_get/set/unset` | "Run KP-0 process-environment native gate" |
| **B - Filesystem read** | open/read/close/list/metadata | `openFile`, `readFile`, `readBytes`, `readLine`, `readLineEOF`, `closeFile`, `listFiles`, `osctl_fs_exists/is_dir/stat_size/stat_mtime` | "Run KP-0 native filesystem-read gate" |
| **C - Filesystem write** | write/create/remove/atomic replace | `writeFile`, `writeToFile`, `writeBytes`, `createFile`, `removeFile`, `os_file_write`, `osctl_fs_mkdir/remove/rename` | "Run KP-0 native filesystem-write gate" |
| **D - Process management** | spawn/wait/kill | `osctl_proc_spawn_args`, `osctl_proc_wait`, `osctl_proc_kill` | "Run KP-0 native process gate" |

Each group is a separate test file (`pkg/cli/phase_kp0_a_env_test.go`, `_b_fsread_test.go`,
`_c_fswrite_test.go`, `_d_proc_test.go`) with its own CI step, so one red group
cannot hide behind another.

---

## 7. Executable test matrix

Every row executes a **native binary** on the host that can run it, and
compares exact bytes with the C23 oracle for defined semantics. A structural
validation alone is marked `S` and **is not execution evidence**.

| # | Test | Platform evidence needed | Layers |
|---|---|---|---|
| T1 | Read command-line arguments (`getArgs` incl. argv[0], `osctl_env_args` excluding it) | W E, L E, M E | exact array contents; empty-arg case |
| T2 | Read/modify environment (get/set/unset, empty value, unset) | W E, L E, M E | sentinel values; child process observes the change |
| T3 | Read a file and verify exact bytes (text, empty, binary with NUL via readBytes) | W E, L E, M E | byte equality; missing file sentinel |
| T4 | List a directory deterministically | W E, L E, M E | entry set; dotfile rule; ordering per §10 KD-01 |
| T5 | Create and write a file (writeFile, writeBytes with NUL, createFile) | W E, L E, M E | exact bytes on disk
| T6 | Replace a file atomically (`osctl_fs_rename`) | W E, L E, M E | old content until rename; new content after; temp removed |
| T7 | Missing file and permission error | W E, L E, M E | sentinel + error string; no crash; no partial file |
| T8 | Spawn a child without shell interpretation (`argv` containing spaces, quotes, `;`, `&`) | W E, L E, M E | child receives the exact argv elements |
| T9 | Wait for the child and retrieve its exit code (0, 3, 42) | W E, L E, M E | exact exit codes; no zombie |
| T10 | Reject invalid arguments and unsafe paths (empty path, NUL, `..`, bad fd, negative pid) | W E, L E, M E | named refusal/sentinel, no wrong value |

Plus per group: determinism (two builds byte-identical), non-vacuity (a changed
source changes the image), and a **PATH-shim independence proof** with the
legacy C23 path as the positive control (the NAT-QUAL method).

**Execution reality:** Windows PE executes on the dev host. Linux ELF executes
on the Linux CI runner. macOS Mach-O execution currently requires a manual
`workflow_dispatch` run of the `native-macos` job (v1.2.22 CI hygiene) - the
plan therefore requires a dispatched run as macOS execution evidence and
records Mach-O as NOT execution-qualified until it happens. Structural
validation is never substituted.

---

## 8. CI/CD changes required

1. Four new steps (one per group) in the Full Regression job, and one aggregate
   step in the pull-request job so KP-0 runs on PRs (the C23 OS gates today do
   not - §1.7).
2. Extend the `native-windows` job (or add `native-os-windows`) to run the four
   KP-0 groups on `windows-latest`, since `pkg/native` alone would not execute
   the `pkg/cli` gates.
3. Use the existing `native-macos` dispatch job for the four groups on
   `macos-13`; document that it is manual and record the run id.
4. Documentation job: Sphinx `-W` must pass with the updated
   `stdlib/{env,filesystem,process,os}.rst`, `targets/host-targets.rst`,
   `stable-api.rst` and the new audit record.
5. Feature matrix and `native-feature-matrix.json`: update only rows the
   implementation qualifies, each naming its gate.
6. KIR pin: measure in CI after the compiler source changes and re-pin only
   from that measurement (never predict).
7. `AGENTS.md` completion record and control-document status updates only
   after the implementation lands.

---

## 9. Dependency and sequencing diagram

```
KP-0 (this plan)
  |
  +-- A0  startup capture (args/env pointer) --+-- A1 getArgs/osctl_env_args
  |                                           +-- A2 env get/set/unset
  |
  +-- B0  error slot + path validation ----+-- B1 readFile/readBytes
                                          +-- B2 openFile/readLine/closeFile
                                          +-- B3 listFiles/getdents
                                          +-- B4 fs metadata
  |
  +-- C0  write path (shared with B0) -----+-- C1 writeFile/writeToFile/writeBytes
                                          +-- C2 createFile/removeFile/mkdir
                                          +-- C3 osctl_fs_rename (atomic replace)
  |
  +-- D0  Windows imports for D ----------+-- D1 spawn_args
                                          +-- D2 wait/kill

All groups depend on: native_abi constants -> PE import expansion (Windows) ->
emitters -> gates -> docs -> KIR re-pin.
```

Order: **B0+C0 (error/path/write core) -> B1-B4 -> C1-C3 -> A0-A2 -> D0-D2**.
Windows imports are added per group, never all at once.

---

## 10. Risks and unresolved owner decisions

| ID | Decision / risk | Recommendation |
|---|---|---|
| KD-01 | `listFiles` ordering: C23 is readdir order (non-deterministic); T4 requires deterministic listing | Change C23 and native to sorted byte order in one gated corrective (a documented behaviour change), or keep order unspecified and the test weak. Recommend sorted on both. |
| KD-02 | `getArgs` includes argv[0] but `osctl_env_args` does not | Keep both (compatibility) and document; do not silently unify. |
| KD-03 | New names `osctl_fs_rename` and `osctl_proc_spawn_args` | Approve; KPack needs both. |
| KD-04 | Windows env encoding: A (bytes, native) vs W (wide, C23) | A for v1 with an ASCII gate; W+UTF-8 conversion later. |
| KD-05 | Error reporting: new `osctl_last_error()` vs extending `os_last_error()` | New name is additive; extending the old one changes a contract. Recommend `osctl_last_error()`. |
| KD-06 | Arena policy for whole-file reads (unknown size) | Fixed I/O arena budget with a loud exhaustion diagnostic, overridable; needs an owner number. |
| KD-07 | `osctl_proc_spawn(cmd)` on native | Keep refused by name; KPack uses the argv form. |
| KD-08 | Windows import set: known imports vs adding `LoadLibraryA`/`GetProcAddress` | Known imports only for KP-0. |
| R1 | Darwin syscall numbers cannot be executed on the dev host | Verify each on the macOS runner before qualification. |
| R2 | Windows A/W encoding split | ASCII-gated in KP-0. |
| R3 | PE `.idata` fixed layout resizing is a real defect class (measured before) | One import addition per commit, PE execution after each. |
| R4 | macOS execution is dispatch-only | Owner decides whether to restore a scheduled macOS job. |
| R5 | File-handle table lives in the arena | Bound it (16 handles) and diagnose exhaustion. |

---

## 11. Implementation-ready acceptance criteria

KP-0 is DONE only when all of the following are measured:

1. All ten T1-T10 tests execute native binaries on Windows and Linux, with
   exact-byte goldens measured from real runs (never hand-computed), and the
   C23 differential agrees wherever semantics are defined.
2. macOS: the tests execute on the `macos-13` dispatch job, OR the plan
   records Mach-O as NOT execution-qualified. Structural validation is not
   accepted as execution.
3. Each of the four groups has a dedicated CI step in `ci.yml`, and the
   aggregate KP-0 step runs on pull requests.
4. The PATH-shim proof shows an empty gcc/go log for the native path with a
   non-empty legacy positive control.
5. Every supported row in `native-feature-matrix.json` names a gate file that
   exists and a pattern that file contains (`TestPhaseNATQual_` style).
6. `karkain check --engine kcc src/compiler/main.kark` passes on a capable
   host or CI, and the KIR pin is re-pinned from a CI measurement.
7. Sphinx `-W` passes with the updated RST pages and the new audit record.
8. No existing gate is weakened: the current refusals for still-unimplemented
   names remain, each naming its construct.
9. `VERSION` is unchanged and no tag/release is created by KP-0.
