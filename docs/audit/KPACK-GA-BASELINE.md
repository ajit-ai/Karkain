# KPack v1.3.0 GA Baseline

**Status:** architecture and implementation baseline, 2026-12-12. It is a
BASELINE, not an implementation: nothing in it claims KPack exists. `VERSION`
stays `1.2.0`; no tag or release is created.

**Authority:** owner directive, 2026-12-12 ("KPack - v1.3.0 GA Architecture and
Implementation Baseline"). It amends v1.3.0 scope: KPack and the `kark`
toolchain split are mandatory v1.3.0 GA deliverables.

**Base:** `origin/develop` `44ce2ee0f413e32af1dd8fa01e0ab4d6cebd809b`
(2026-12-12, "Merge pull request #198 from ajit-ai/impl/nat-div-runtime").
`origin/main` is `831bf84` and does not yet contain `44ce2ee` (promotion of
that develop push was pending at measurement).

**Companion authorities:** `docs/release/v1.3.0-CHECKLIST.md` (closure
conditions and scope), `docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md`
(implementation queue), `docs/audit/KARKAIN-INDEPENDENCE-ROADMAP.md` (I-phases),
`docs/audit/KARKAIN-ARCHITECTURE-ROADMAP.md` (ownership today and target),
`docs/source/tools/packages.rst` (the PM user surface).

---

## 1. Product boundary

| Product | Responsibility | Must NOT do |
|---|---|---|
| **`kark`** (today's `karkain`/`kcc` executable) | lex/parse/check, C23 and native code generation, linking, run, test, fmt, lint, LSP, debug, profile | resolve, fetch or install packages; require KPack |
| **`kpack`** | resolve, fetch, verify, cache, install, update, remove, search, publish packages | compile Karkain source; require `kark` at runtime |
| **Registry** | serve package metadata and artifacts over a documented protocol | be conflated with the package manager |

`kpack` is a **standalone executable**, never a `kark` subcommand. `kark` and
`kpack` are independently installable and usable; neither launches the other
for its core operation.

**Naming fact:** the repository's current executable is `karkain`; there is no
`kark` binary and no recorded rename plan (`RENAME-KCC` is a separate owner
decision in the proposed queue). This baseline uses `kark` as the architecture's
name for the toolchain and records the binary name as an owner decision (§9).

## 2. Measured starting point (Phase 1 audit)

### 2.1 PM capability and ownership matrix

Measured on `44ce2ee`. `pkg/pm` is 19 Go source files (about 5,000 lines
including tests); the CLI surface is `cmd/karkain/main.go:186-1174`.

| Capability | Go (`pkg/pm`, `cmd/karkain`) | kcc (`.kark`) | C23 | Native | Evidence / gate |
|---|---|---|---|---|---|
| Manifest parse/write (`karkain.toml`) | yes (`manager.go:65,140`) | dependency subset only (`main.kark:2099-2131`) | - | - | `TestManifest_*`, `TestPhase144_*` |
| Lockfile read/write (`karkain.lock`) | yes (`lock.go:39,122`) | reads name/version/rev (`main.kark:2435-2467`) | - | - | `TestLock_*`, `TestPhaseV1251B_ListWithoutLock` |
| Semver + constraints | yes (`semver.go`) | no | - | - | `TestParseVersion...TestSatisfiesZeroVersions` |
| Resolver (graph, deterministic sort) | yes (`resolver.go`, `flow.go:39`) | no | - | - | `TestResolver_*` |
| Source fetch (local/git/registry) | yes (`manager.go:375`, `git.go`, `registry.go:194`) | no | - | - | `TestFetchModule_Git_ProducesCache`, `TestPhaseV129_Remote*` |
| Cache + checksum | yes (`source.go:90`, `integrity.go`) | no | - | - | `TestCacheDirName_*`, `TestCachedValid_*` |
| Local registry publish/fetch | yes (`local_registry.go`) | no | - | - | `TestPhase135_LocalRegistryE2E`, `TestLocalRegistry*` |
| Remote registry client | yes (`registry.go`, HTTP) | no | - | - | `TestRegistry*`, in-process `regserver` |
| `pkg deps [--tree|--outdated]` | routes | **owns** (`main.kark:2386`) | yes | no | `TestPhaseV130P_`, `TestPhaseV1251_` |
| `pkg list` | routes | **owns** (`main.kark:2324`) | yes | no | `TestPhaseV1251B_` |
| `tree` | routes | **owns** (`main.kark:2281`) | yes | no | `TestPhaseV1251C_` |
| Dependency assembly for check/build/run | bridge | **owns** (`assembleProject` `main.kark:2692`, PM section `:2031-2743`) | yes | yes (subset) | `TestPhase122_`, `TestPhase144_` |
| Mutation commands (`init/new/add/remove/update/fetch/upgrade`) | Go-only | no | - | - | `TestCLI_NewListTreeFetch_E2E` (not CI-selected) |
| `search` / `info` / remote `publish` | Go-only (network) | no | - | - | `TestPhaseV129_Remote*` |
| `login` | Go stub (no network; `auth.go:70-86`) | no | - | - | no gate |
| `audit`, `verify --signatures` | explicit refusal, exit 5 | no | - | - | `TestAuditHonesty_NotImplementedIsExplicit` |

Ownership is proven by absence tests: with no `KARKAIN_KCC`, the kcc-owned
commands must fail and print nothing (`TestPhaseV1251_KccOwnsTheFlags`,
`_V1251B_KccOwnsList`, `_V1251C_KccOwnsTree`).

### 2.2 Existing code that can be reused

- **Semantics and formats** as the oracle: `pkg/pm/{semver,resolver,lock,flow,
  integrity,source,workspace}.go`, `karkain.toml` / `karkain.lock`.
- **Safety machinery**: atomic temp→rename installs (`flow.go:185-197`,
  `manager.go:402-467`), tar traversal/symlink rejection
  (`registry.go:250-310`), git subdir traversal rejection (`git.go:195-209`),
  name validation (`local_registry.go:61-91`), local tree digests
  (`local_registry.go:411-441`).
- **kcc-side PM code**: manifest subset, lock lookup, dependency assembly,
  `pkg deps/list/tree` (`src/compiler/main.kark:2031-2743`).
- **Registry client and test server**: `registry.go` + `pkg/pm/regserver`
  (explicitly a TEST server, not a deployment).
- **CLI dispatch and exit codes**: `main.go:218-1174`, exit 5 package failure,
  exit 2 usage.

### 2.3 Missing KPack capabilities

1. No `kpack` executable, package, command, doc or test anywhere in the tree
   (case-insensitive search: zero repository matches).
2. No `.kark` implementation of the mutable PM surface: resolver, fetch,
   cache writer, installer, updater, remover, publisher, auth.
3. No real authentication (`login` fabricates a local token).
4. No signatures (`verify --signatures` refuses); no vulnerability database
   (`audit` refuses).
5. No global toolchain install model, no `kpack install karkain`.
6. No offline-mode contract, no install/remove state tracking, no rollback.
7. Constraint bug: `||` alternatives are split and then AND-ed, so
   `1.0.0 || 2.0.0` can never match (`semver.go:284-322`).
8. Two different package-name rules (manifest vs registry).
9. The manifest parser is a line-oriented TOML subset, not TOML.
10. **Native OS surface**: a C-free `.kark` process cannot read its arguments,
    environment, files or directories, or spawn a process, on any target
    today. The native driver refuses `getArgs`, `readFile`, `openFile`,
    `listFiles`, `system`, `osctl_env_*` and `osctl_proc_*` by name
    (`native_value.kark:5009-5013`); only `os_file_write` is lowered, and only
    on Linux/macOS (`native_fs.kark:15-43`; refused on Windows at
    `native_value.kark:9190-9193`). **This is a hard prerequisite for a
    native `.kark` KPack.**

### 2.4 Bootstrap facts

- `kark`'s own bootstrap is three stages: stage 1 is the **Go front end**;
  stages 2-3 are self-hosted; **gcc links every stage**. The Go pin is retired
  only for stages 2-3 (Phase 143), and the end-to-end proof (condition 9 /
  increment 154) is capacity-blocked.
- The native backend emits ELF/PE/Mach-O with no C compiler for user
  programs, and all three targets are kcc-owned. It is the path by which a
  `.kark` KPack can be a standalone native binary.
- The compiler tree must stay import-free; KPack as a separate program has no
  such restriction.

## 3. Architecture

### 3.1 Implementation language and bootstrap model

- **Both `kark` and `kpack` are `.kark` programs** compiled by the
  self-hosted engine. KPack v1 is built for `native-x86_64-windows`,
  `-linux` and `-macos`.
- **KPack is distributed as a prebuilt native binary per platform** (the
  seed). A user installs it from the release archives or a platform package;
  it needs no compiler, no Go and no C toolchain to run.
- **KPack never invokes `kark` to install the toolchain.** Toolchain packages
  contain prebuilt `kark`/`kcc`/stdlib/runtime artifacts, unpacked by KPack.
  Source packages that need compilation are marked as such in their manifest
  and require an installed `kark` - a declared capability, not a hidden call.
- **Prerequisite**: the native OS surface (args, env, file read, directory
  listing, process spawn, Windows file write) must be lowered before a native
  KPack can exist. That is slice `KP-0`, owned by the native backend, not by
  KPack.

### 3.2 Manifest and lockfile formats

- **v1 preserves the existing formats**: `karkain.toml` (`[dependencies]`,
  `[dev-dependencies]`, `name`, `version`, `author`, `description`,
  `license`, `repository`, `targets`) and `karkain.lock`
  (`[[package]]` name/version/source/url/rev/checksum/integrity +
  `[metadata]`).
- KPack adds only ADDITIVE, versioned fields (e.g. `[kpack]` capability
  declarations, artifact digests/signatures). Unknown fields stay ignored, as
  today.
- A real TOML parser replaces the line-oriented subset; it must remain
  byte-compatible with files the current parser accepts, proven by a corpus.
- Package identity gets ONE rule: the stricter manifest rule
  (`manager.go:729-743`) becomes normative; the registry validator
  (`local_registry.go:61-91`) is reconciled against it.

### 3.3 Resolver and package identity

- Reuse the existing resolution semantics (semver, caret/tilde/range/
  wildcard, deterministic sort). `||` alternatives must be fixed to OR
  semantics before KPack adopts them.
- The `.kark` resolver is the KPack implementation; the Go resolver stays the
  differential oracle until parity, then is demoted (never deleted without a
  separate owner decision).
- Resolution is deterministic: same manifest + same index + same options =>
  same lockfile. The lockfile is the reproducibility record.

### 3.4 Registry protocol (client) vs registry service

The protocol is part of KPack; the SERVICE is not. Two backends implement the
same model: a local directory registry (Phase 135, existing) and HTTP.

Protocol v1 (documented, versioned, no service required to define it):

| Operation | Shape | Auth |
|---|---|---|
| index | `GET /index/<name>` -> versions + latest | none |
| metadata | `GET /packages/<name>/<version>` -> manifest + digest | none |
| download | `GET /packages/<name>/<version>/artifact` -> tar.gz, `X-Karkain-Sha256` | none |
| search | `GET /search?q=<query>` | none |
| publish | `POST /publish` (artifact + metadata) | bearer token |
| auth | token issue/refresh (out of scope until a service exists) | - |

Operating a registry service remains a separate owner decision (the v1.3.0
checklist's §4 row defers "registry service (179)" to 1.6.0 unless one is
operated). KPack v1 ships the CLIENT and the local-directory backend.

### 3.5 Artifact format, cache, offline and integrity

- Artifact: deterministic tar.gz (normalised order, modes, timestamps),
  content-addressed by SHA-256; a detached Ed25519 signature file is the
  planned v2 addition (not implemented; `verify --signatures` stays an honest
  refusal until then).
- Cache: one content-addressed store with a `.checksum` per package (the
  existing `integrity.go` model). Project-local `.karkain/cache` stays a
  compatibility path; a global user cache is an additive location (owner
  decision §9).
- Offline mode: `kpack install --offline` resolves exclusively from the
  verified cache and never opens a network connection.
- Integrity: every artifact is digested before extraction; extraction
  rejects absolute paths, `..` escapes, symlinks and hardlinks (the existing
  rules carried over); a mismatch aborts with no partial install.

### 3.6 Install, update and removal safety

- Staging: download -> digest (and signature when available) -> extract to a
  temp tree -> validate -> atomic rename into a versioned prefix -> update
  state. No partial tree is ever visible.
- State file records exactly what KPack installed, per prefix and per file.
  Removal deletes only recorded entries, never user files.
- Update = resolve the new set, install new versions, switch the active
  pointer, then prune unreferenced old versions; failure leaves the old set
  active.
- One process holds an exclusive lock on the state/cache during mutation.

### 3.7 Authentication and publishing boundaries

Local-directory publishing exists and needs no auth. HTTP publishing needs a
token from a real service; the current `login` is a local stub and must not be
presented as authentication. KPack v1 defines the client-side token file
contract (`~/.karkain/auth.json`, 0600 - or the KPack equivalent, §9) and
refuses remote operations without a token.

### 3.8 Platform distribution

- Existing release output: 13 archives + `checksums.txt` per tag, including
  windows/linux/macos x86_64.
- KPack v1 consumes those archives. Platform packages (MSI/DEB/RPM) remain
  optional later work.
- Every claimed platform must execute KPack tests; a platform with structural
  validation only is not claimed.

### 3.9 `kpack install karkain` without an existing `kark`

1. The user has `kpack` (prebuilt seed).
2. `kpack install karkain` reads the registry/toolchain index, selects the
   artifact for the host platform, verifies its digest, extracts it to a
   versioned prefix, and updates the active pointer and `PATH` instructions.
3. Nothing compiles: the toolchain package contains `kark`/`kcc`, stdlib and
   runtime binaries.
4. A source package that needs compilation declares `requires = ["kark"]`;
   KPack checks for it and fails with a named diagnostic if absent.

### 3.10 Independent installability

| Combination | Required behaviour |
|---|---|
| `kark` only | compile/check/build/run/test work; no package commands |
| `kpack` only | install/update/remove/search/publish work; no compilation |
| both | KPack may invoke `kark` only for explicitly source-marked packages |

### 3.11 Dependency diagram

```
                     +-------------------+
                     |  registry service |   (separate decision; not shipped)
                     +---------+---------+
                               | protocol v1 (HTTP) / local dir
                     +---------v---------+
   karkain.toml ---->|       kpack       |<---- karkain.lock
   registry index    |  resolver         |
                     |  fetch/verify     |
                     |  cache (offline)  |
                     |  install/update   |
                     |  remove/search    |
                     |  publish          |
                     +---------+---------+
                               | installs artifacts (never compiles)
                     +---------v---------+
                     |  kark toolchain   |  prebuilt package (kark, kcc, stdlib, runtime)
                     +---------+---------+
                               | uses (source-marked packages only)
                     +---------v---------+
                     |       kark        |  native backend -> ELF/PE/Mach-O
                     +-------------------+
```

## 4. Ordered implementation slices

Numbering is a WORKING LABEL (the `v1.2.x` line is append-only and the owner
assigns numbers). Each slice needs a gate file plus a `ci.yml` step.

| Slice | Deliverable | Depends on | Acceptance gate |
|---|---|---|---|
| **KP-0** | Native OS surface: `getArgs`, `readFile`, `openFile`, `listFiles`, env, `system`/process spawn, `os_file_write` on Windows | native backend | executed native program that reads args/env/a file, lists a directory and spawns a process; refusal rows shrink by name |
| **KP-1** | `kpack` executable skeleton in `.kark`: `--version`, help, exit codes; standalone build for all three targets | KP-0 | gates 1, 2, 3, 11 |
| **KP-2** | Manifest + lockfile parsing in `.kark`, byte-compatible with the Go parser; real TOML; one identity rule | KP-1 | differential vs Go over a corpus |
| **KP-3** | Resolver in `.kark` (semver, constraints with `||` fixed, deterministic graph) | KP-2 | differential vs `pkg/pm`; determinism |
| **KP-4** | Cache + integrity + offline (`--offline`) | KP-3 | gates 6, 7, 8 |
| **KP-5** | Install/update/remove with state tracking, staging, rollback | KP-4 | gates 5, 9 |
| **KP-6** | Registry client protocol (local dir + HTTP): search/info/download/publish; token contract | KP-4 | gate 10 |
| **KP-7** | `kpack install karkain` toolchain package + clean-machine tests | KP-5 | gates 4, 12 |
| **KP-8** | KPack self-distribution and reproducible native bootstrap | KP-7 | gates 11, 12 |
| **KP-9** | Migrate the remaining PM commands off Go; demote the Go PM to oracle | KP-2..KP-8 | ownership proof (missing kark must fail) |
| **KP-10** | Docs, GA checklist close, `kpack` in release archives | KP-8 | full QA + owner ceremony |

## 5. Acceptance gates (Phase 3 contracts)

1. `kpack --version` and help run standalone (KP-1).
2. KPack executes with `kark` absent from `PATH` (KP-1).
3. `kark` executes with `kpack` absent (KP-1).
4. `kpack install karkain` from a clean environment installs a working `kark` (KP-7).
5. A normal package with transitive dependencies installs (KP-5).
6. Resolution is deterministic and the lockfile reproduces it (KP-3).
7. Offline install from a verified cache, with no network syscall (KP-4).
8. Integrity failure and a malicious archive (path traversal, symlink) are rejected with no partial install (KP-4).
9. Update and removal leave a clean, consistent state (KP-5).
10. Registry search/publish/download protocol round-trip (KP-6).
11. Native KPack bootstrap is reproducible (KP-8).
12. Clean-machine test: no Go, no gcc/clang/MSVC in `PATH` (KP-7, KP-8).

Each gate drives the real executable; a documentation assertion is never a substitute.

## 6. Mandatory Go/C production dependency

**Today: YES.** The measured production chain still has mandatory dependencies:
the compiler's stage-1 bootstrap is the Go front end, gcc links every bootstrap
stage, the default C23 path needs a C compiler, and a native `.kark` KPack
cannot even read its arguments or files on Windows because the native OS
surface is not lowered.

**In the proposed architecture: NO for the end-user production path.** The
KPack and `kark` binaries are prebuilt native artifacts; installing, compiling,
linking and running a package on a claimed platform would need neither Go nor C.
The dependencies that remain are in the PROJECT's own seed-production chain
(condition 9 / increment 154, and the C bootstrap link), which is an owner
decision and an open v1.3.0 condition - not something this baseline can declare
closed.

## 7. Owner decisions required

| ID | Decision | Why it cannot be decided here |
|---|---|---|
| KD-01 | Binary naming: keep `karkain`/`kcc` or rename to `kark` (and the `RENAME-KCC` row) | Public surface; owner-only |
| KD-02 | Operate a registry service, or ship the client + local registry only | Hosting cost and trust; the checklist already defers 179 |
| KD-03 | Signing keys and trust model for artifacts | Secrets and policy |
| KD-04 | Cache path: keep `.karkain` compatibility or move to `~/.kpack` | User-visible compatibility |
| KD-04b | Package identifier: `karkain.toml`/`karkain.lock` names stay, or become `kpack.*` | User-visible compatibility |
| KD-05 | Third-party package boundary: which packages may be installed from untrusted sources | Security model |
| KD-06 | Whether source packages (requiring `kark`) are allowed in the official registry | Product scope |

## 8. Limitations of this baseline

- It is documentation only: no KPack code exists, and no gate was written or
  executed for it.
- The PM capability matrix reflects the tree at `44ce2ee`; it is a snapshot.
- Native execution evidence is per platform; the three native containers are
  emitted by kcc, but KPack does not exist to test.
- The dependency-resolution semantics inherit the existing quirks (the `||`
  bug, two name rules, the TOML subset) until KP-2/KP-3 fix them.
