# Karkain Version Plan — 1.1.0 → 2.0.0

**Status**: authoritative forward view (planning + release ledger).

**Owner numbering decision (2026-11-21):** all active forward work is named
**v1.2.x**, where `x = 1, 2, 3, … n`. No later version line is adopted. Rows
below carrying other labels are historical audit records only and are not the
active forward plan.

**Baseline after PR #5 merge:** `main` @ `702ca27`, `VERSION` = `1.2.0`,
NAT-FORIN and Phase 1.3 corrections merged. The active continuation is
v1.2.x, beginning with v1.2.1 `std.path`/`std.json` gates and v1.2.2
control-document refresh.

**Reconciliation (2026-11-23):** `VERSION` is now `1.2.0` and v1.2.0 is
released and tagged. The "no v1.3.0 increment until v1.2.0 is tagged"
precondition (§4) is now satisfied; `docs/release/v1.3.0-CHECKLIST.md` remains
**PREPARED, not open** (owner froze scope 2026-10-29) and `VERSION` in this
document is **not** v1.3.0. The NAT-CALL closure is partial per §4.1's
carried-over conditions 2–3; the remaining "no-C `stdlib_v2`" and "native
calls build+execute" halves are v1.3.0 work, not completed. Evidence:
`NAT-CALL-BASELINE.md`, `v1.3.0-CHECKLIST.md`, control-system changelog 2026-11-23.
**KAMA amendment (2026-12-06, owner-authorized):** the v1.2.46 line also
carries the Karkain Adaptive Memory Architecture workstream. It is implemented
entirely in native `.kark` under `kama/`, one gated slice at a time, with Go/C
retained only as temporary reference oracles. Final qualification is v1.3.0 GA;
**no v1.4.x language-development series is created**. Control record:
`docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` §4.4 / §8; slice-1 baseline:
`docs/audit/V1.2.46-KAMA-SLICE1-BASELINE.md`.

**Companion documents** (this file does not replace them):

| Document | Role |
|---|---|
| `AGENTS.md` | completion record + branch/cadence rules |
| `docs/audit/KARKAIN-ARCHITECTURE-ROADMAP.md` | how the compiler is layered today, and which layer changes hands in which release |
| `docs/audit/GENERAL-AVAILABILITY-ROADMAP.md` | GA-1/2/3 milestones (phases 128–142) |
| `docs/audit/KARKAIN-INDEPENDENCE-ROADMAP.md` | I / S / L / P / D track definitions + per-module stdlib backlog |
| `docs/source/development/semver-policy.rst` | what a patch / minor / major may contain |
| `docs/source/status/scope.rst`, `docs/source/reference/stable-api.rst` | the public status + API ledger |
| `docs/audit/KARKAIN_MATURITY_SCORECARD.md` | Language Quality Scorecard (30 dimensions in four categories) + engineering Gates A-F + benchmark/conformance policy, re-derived 2026-10-15 at `develop` = `cc44c95` |
| `docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` | the single authoritative implementation queue: status vocabulary, current next slice, staleness and deferral rules |
| `docs/audit/UNIFIED-TYPE-DECLARATION-DESIGN.md` | design milestone: unified type/variable declaration proposal (awaiting sign-off) |
| `ROADMAP.md` | historical phase log (Phases 1–49) |

---

## 0. Numbering model (read this before the matrix)

Two different numbering schemes share one document. They are **not**
interchangeable, and 150's letters are **not** release versions:

* **Historical phases / increments 1–149** — completed work. Phases 1–49 are
  the `ROADMAP.md` log; 50–149 are the `AGENTS.md` record. These are closed
  history and are not re-planned.
* **Current increments 150+** — the forward planning units, one deliverable,
  one gate file, one audit note, one merge per increment.
* **150A / 150B1 / 150B2 / 150B3a / 150B3b / 150B3c / 150C / 150D are slices
  of increment 150** — eight slices of **one** increment, which ships as
  **one** release (v1.2.0). They are never four or eight separate releases.

```text
Increment 150
├── 150A   Native Value model
├── 150B1  Heap arena + string concatenation
├── 150B2  String slice + comparison
├── 150B3a push()
├── 150B3b Records / structs
├── 150B3c Maps
├── 150C   Register allocation
└── 150D   Mach-O + native OS targets + native-split cache
```

**Release membership is a capability decision, not a function of the number.**
An increment belongs to a release because the roadmap documents the capability
that release needs; renumbering never changes membership, and no increment
number on its own implies a release.


---

## 1. Cadence: version-planned, increment-executed

Work is **planned by version** and **executed by increment**. An increment *is*
what previous phases were: one deliverable, one gate, one record, one merge.

**Per increment (every time)**

1. Implement the slice (A/B/C/D as needed) + its gate file.
2. `go build ./...`; `go vet` on touched packages; run the new gate in
   isolation plus the regressions it can break (the ~4 GB host rule: heavy
   gates are never combined in one command).
3. Update the audit note / `AGENTS.md` record with the version tag
   (`Increment NNN (vX.Y.Z)`).
4. `git commit` on `develop` → merge `main` → push. The push runs the full CI
   matrix (`.github/workflows/ci.yml`, `on: push`) and republishes GitHub
   Pages (`.github/workflows/docs.yml`, push to `main`).

**Per version close (one go)**

1. `docs/release/vX.Y.Z-CHECKLIST.md` written **when the version opens**
   (freezes scope).
2. Full QA battery: units, Phase-114 corpus (both engines), conformance,
   probes, every gate file, Sphinx `-W` + linkcheck, `verify-examples`,
   `install`/`verify-install`, `rc-journey`.
3. Version identity: `VERSION`, Go banners (×2), kcc banners (×3), generated
   headers, LSP, and every version-pinning test.
4. Docs flip: `roadmap.rst`, `compatibility.rst`, `scope.rst`,
   `stable-api.rst`, `installation.rst`, release notes.
5. Final `develop` → `main` merge + push.
6. **Tag `vX.Y.Z`** (owner-only) → CI `release` job publishes the 13 archives
   + `checksums.txt` → GitHub Release → Pages → post-publish verification
   against the *shipped* binary. Previous line gets/keeps its LTS branch.

**No long-lived version branch, ever.** `main` stays shippable at all times;
that property is why the 1.0/1.1 lines shipped at all.

## 2. Rules

1. One increment = one gate file = one audit note = one merge/push.
2. A version closes only when its exit-criteria table is 100 % green **and**
   the ceremony ran. "Green except X" is not closed; X moves to the next
   version or to an explicit carry-over list.
3. **Scope freeze**: after the version opens, new ideas go to the next
   version. No silent additions.
4. SemVer class is decided at open: additive-only ⇒ MINOR; anything that
   removes/renames stable syntax, changes a stable signature or the shape of
   stable diagnostics ⇒ the next MAJOR (`2.0.0` is already earmarked for the
   C-layout struct change).
5. `scope.rst` / `stable-api.rst` / NFR ledger rows update **in the same
   commit** as the increment that moves them (the L-6 standing rule).

## 3. Version ↔ increment master matrix (authoritative)

| Release | Theme | Increments | State |
|---|---|---|---|
| Pre-1.0 | Language/compiler foundation | 1–90 | Complete |
| v1.0.0 | Stable/self-hosted foundation | 91–128 | Complete |
| v1.1.0 | Toolchain/native foundation | 128–149 | Complete |
| **v1.2.0** | **Sovereignty I — Off C, Off Go** | **150, 151P0, 151, 152, 154** (165 free-floating) | **In progress** — 152 conditions 2–3 and 154 conditions 5–6 **carried to v1.3.0**; effective gate is conditions 1, 4, 7, 8 |
| v1.3.0 | Language + library completeness | 155, 156, 158–161 | Planned |
| v1.4.0 | Tooling/debugging/observability | 153, 157, 163, 164, 175, 176 | **Historical / non-authoritative** — v1.3.0 is the final language-development release |
| v1.5.0 | Platforms + packaging | 166–172 | **Historical / non-authoritative** — v1.3.0 is the final language-development release |
| v1.6.0 | Performance/memory/registry | 162, 174, 179* | **Historical / non-authoritative** — v1.3.0 is the final language-development release |
| v2.0.0 | **Historical / non-authoritative** — breaking layout + hardware | 177, 178, 180 | **Carried / retired** — v1.3.0 is the final release; breaking changes are deferred or folded into v1.3.0 GA if owner-approved |
| post-2.0 | Advanced/future | 181-184 | Future (async/await pulled into v1.2.x per owner decision) |

**\* 179** is conditional on an operated registry service. If no service is
operated it stays **Planned and unclaimed** — it is never asserted as shipped.

Notes on this matrix:

* **Increment 150 is one release.** Its eight slices (150A–150D) ship together
  as v1.2.0; see §0.
* **128 is the 1.0.0/1.1.0 boundary.** Phase 128 is the 1.0.0 cut-and-distribution
  preparation and is counted in the 1.1.0 range because it is the first work of
  that line; v1.0.0 therefore spans 91–128 inclusive at its tail.
* **"Planned" ≠ "baselined".** v1.3.0 and later carry a theme and exit criteria
  only. Their per-increment deliverables and gates are **not yet written**; a
  number is assigned when an increment is scheduled, and renumbering is allowed
  until its baseline note exists. **v1.2.0 is the only open release with
  baselined per-increment scope.**
* **Owner-only items are not increments.** Cutting a release tag, container
  registry visibility and code-signing identities cannot be done from the repo;
  they are tracked in §4.1 and §8, not as planned work.
* **v1.2.0's scope freeze lives in `docs/release/v1.2.0-CHECKLIST.md`**, written
  at version open. 1.1.0 shipped release notes but no checklist; 1.2.0 has one,
  and it is the document that decides what is *in* this release.

### 3.1 Exit criteria per release (beyond "all gates green")

| Version | Exit criteria |
|---|---|
| **1.1.0** | only the owner ceremony: tag `v1.1.0` on current `main`, CI archives + checksums, `verify-install`/`rc-journey` against the shipped binary, docs marker flip |
| **1.2.0** | hello with `gcc`/`clang`/`cl` **absent from `PATH`**; native images byte-identical Go↔kcc where the gate requires parity; Go described as *reference only* in `installation.rst`; full QA battery. **Amended 2026-10-10 (owner-authorized):** the `stdlib_v2` and `std.net` no-C requirements are **carried over to v1.3.0 as UNMET** — see `docs/release/v1.2.0-CHECKLIST.md` §2.1 and §4 for the measured blockers and the v1.3.0 work items. **Amended 2026-10-29 (owner-authorized):** `stage2 == stage3` and the no-Go self-bootstrap closure are **also carried over to v1.3.0 as UNMET** (§2.3) — increment 154 is implemented (`62a6323`) but the proof is capacity/runner-blocked. Effective gate: conditions **1, 4, 7, 8** |
| **1.3.0** | OS stdlib modules ship (both engines); **native function-call lowering plus a genuine `import std.*` program that builds and executes through the C-free native path** (carried over from v1.2.0 Condition 2, *partially* delivered: NAT-CALL merged+gated — `TestPhaseNATCall_` green on origin/main, but `import std.crypto` through the native target is **Not supported** per feature-matrix and NAT-STDLIB is unmerged — see `docs/release/v1.3.0-CHECKLIST.md`); **a native networking capability with an explicit platform-support decision, and a real `std.net` program that builds and runs without a C compiler on each platform claimed as supported** (carried over from v1.2.0 Condition 3, *not started*); PM/scaffolding owned by kcc; generics v2 + `const` folding; linear types enforced; atomic surface with litmus goldens; **zero** Go-engine-only core rows |
| **1.4.0** | DWARF consumed (breakpoints/step); `prof`/SIMD/DWARF parity on kcc; KIR consumed by the backend; every known wrong-code class fixed or a loud `K1xx` |
| **1.5.0** | `--target freestanding` links with no libc; WASM GC/components + `wit`; MSI/DEB/RPM/DMG artifacts install in clean environments; riscv64 real; Android triple |
| **1.6.0** | full self-build ≤ 2.5 GB; one measured SSA→emit pass with a published bench delta; CLI startup budget; public registry **only if operated** |
| **2.0.0** | C-layout structs + `packed`/alignment with goldens re-pinned as the reviewed diff; `volatile`/MMIO/`asm()` with K108-style rejects; deprecation removals + migration guide |
| post-2.0 | each of Apple distribution, TLS/AEAD and JIT needs a real runner, a costed dependency decision, or a measured win before it is claimed (async/await pulled into v1.2.x per owner decision) |

## 4. Increment queue — 1.2.0 "Sovereignty I" (open)

Order is dependency-forced: `150 → 151 → 152 → 154`, with `165` free-floating
(CI-only lane, no compiler risk).

```text
150 ──▶ 151 ──▶ 152 ──▶ 154

165   free-floating: packaging/CI, NOT a compiler dependency
```

**Named gate inside increment 151 (added 2026-09-28).** After increment 151
completes, a **Language Hardening Checkpoint** precedes any further
sovereignty work. It is a **verification gate, not an increment**: no number is
assigned, no phase is redefined, and it does not alter the `1.2.0` closure
conditions in §4.1. Definition and verification areas (LH-A to LH-G):
`LANGUAGE-HARDENING-CHECKPOINT.md`. Developer Experience / Debugging is a
**separate future track**: `DEVELOPER-EXPERIENCE-DEBUGGING-TRACK.md` (DX-A to
DX-D).

Per the numbering model in §0, a number is assigned only when an increment is
scheduled and baselined, so neither of these carries one yet. Per-slice
completion status for 151A-1/151B/151C/151C2/151C3 is recorded in `AGENTS.md`
and summarised in §8; this plan does not restate it.

**Authorized implementation slices under the checkpoint (added 2026-09-28,
after the checkpoint audit).** The audit
(`LANGUAGE-HARDENING-CHECKPOINT-FINAL-AUDIT.md`) confirmed two current
kcc/backend parity defects. Those two, and only those two, are authorized for
implementation:

| Slice | Deliverable | Status |
|---|---|---|
| **LH-1** | kcc `?` propagation parity — the postfix `?` was parsed and then lowered to nothing, so any program using it produced malformed C | **COMPLETE** |
| **LH-2** | kcc `match` binding parity — match-arm bindings are rejected on the self-hosted engine with `error[K102]`, so idiomatic `Result` consumption is unavailable there | **AUTHORIZED / NOT STARTED** |

LH-1 evidence:

- Implementation: `5dcdd80` (`feat: fix kcc question propagation`).
- Focused local gate: 11/11 PASS (`TestLH1_`).
- CI: `CI/CD` run **36502124716**, job **Test**, step *Run LH-1 kcc propagation parity gate* — **success**. The step is non-vacuous: it reports `ok karkain/pkg/cli` **without** the `[no tests to run]` marker, and a deliberately non-matching pattern is confirmed to print that marker.
- Root cause was two defects, not one. The lowering lived in the `UnaryExpr` branch, not a `NODE_PROPAGATE` case, because kcc's parser lowers postfix `?` to a `UnaryExpr` whose operator is `?` — so `NODE_PROPAGATE` (57) is dead on this path. Separately, kcc had no *expression*-level `Ok`/`Err`/`Some`/`None` (the four tokens were consumed only in `parseMatchExpr`'s arm-pattern position), so no `Result`/`Option` value could be constructed and `?` had nothing to propagate. Both were required; see the slice's own gate.
- The whole-tree KIR pin moved 10530 → 10611, and `kir verify` passes on the new count.

These are **implementation slices under the existing checkpoint, not new
numbered phases**: no number is assigned, no phase is invented, Phase 152 is
unaffected, and the `1.2.0` closure conditions in §4.1 are unchanged. Every
other audit finding remains a finding and is **not** authorized. Implementation
proceeds **one slice at a time**; LH-2 is not to be implemented together with
LH-1 unless explicitly requested. **LH-2 is not started.**

| Increment | Track | Deliverable | Gate / Definition of Done | Boundaries (not this increment) |
|---|---|---|---|---|
| **150** | I (C-front) | Native **Value model** (boxed `Value`: arrays, `for-in`, floats, maps, structs, string ops) + register allocation + Mach-O PIE/rebase + native-split incremental cache + **`--target native-x86_64-windows` / `native-x86_64-macos`** CLI targets (listing, `--help`, per-OS build/run matrix, run only on matching hosts else exit 6) | `pkg/native` executed goldens on windows/amd64 (PE) and linux/amd64 (ELF), structural Mach-O everywhere; new `pkg/cli/phase150_native_targets_test.go` (magic per OS, run refusals, listing, incremental refusal); ELF byte-identity differential vs the 147/148/149 corpus | arm64 native; PE delay-load/TLS/SEH/resources/signing; Mach-O **execution** (no Intel-mac runner); kcc native parity (151) |
| **151P0** | I | **Bitwise operators** (P0 soundness fix, ordered before 151B). `&` `|` `^` `<<` `>>` were unimplemented and failed *silently* on the reference engine — a soundness hole in shipped 1.1.0. Found while writing the 151B encoder, which cannot be built without them | correct values on **both** engines, not just cross-engine agreement (a byte-identity gate passes on identically-wrong code); C precedence table; defined edge behaviour; logical operators unaffected; mutation-verified | fixed in v1.2.0 |
| **151** | I | **kcc native parity** — the self-hosted engine selects and emits the same native targets | One corpus file per native feature byte-identical Go↔kcc; 148/150 gates re-run with the kcc engine un-pinned | new native features (that is 150's contract) |
| **152** | I | **Native stdlib + no-C closure** (completes I-5): `hello`, `stdlib_v2` and one `std.net` program link and run with no C compiler on `PATH` | Link-without-compiler gate; `--target c23` still available and unchanged; deterministic rejects for net/db/http on a runtime without OS sockets | removing the C path (it stays, as an option) |
| **154** | I | **I-6 self-bootstrap** — `kcc` builds `kcc`; retire the `KARKAIN_ENGINE=go` stage-1 pin; Go tree archived as `reference/` differential oracle | `stage2 == stage3` (SHA) with the Go toolchain absent from the build host; full QA battery green in that state | deleting the Go tree (kept as oracle) |
| **165** | P | **P-0 Docker image**: slim base + gcc + wasmtime, multi-arch `ghcr.io` push on tag, cosign | `docker run ghcr.io/ajit-ai/karkain:<tag> karkain --version` + hello `run` inside the image on amd64 and arm64 | MSI/DEB/RPM/DMG (1.5.0) |

**Baselined increments have a baseline note.** 150: `PHASE-150-BASELINE.md`.
151: `PHASE-151-BASELINE.md` (written 2026-09-27; the measured silent-Go-fallback
finding in its §1.1 is why the 148/150 gates must re-run with the kcc engine
un-pinned — they cannot currently tell parity from fallback).

**Corrected 2026-10-15.** The sentence this replaces read "152, 154 and 165 are
not yet baselined". That was stale: **152 and 154 are baselined**
(`PHASE-152-BASELINE.md`, `PHASE-154-BASELINE.md`) and **165 is not**. Status
was derived from the baseline files' presence in the tree, not from this prose:

| Increment | Baseline note | Delivery state |
|-----------|---------------|----------------|
| 152 | `PHASE-152-BASELINE.md` | **partial** — 152-A, 152-B0, 152-B1, 152-B2 shipped; closure conditions 2 and 3 carried to v1.3.0 as UNMET |
| 154 | `PHASE-154-BASELINE.md` | **implemented, unverified** — `62a6323` delivered the pin retirement, `compilerChildEnv`/`CompilerChildEnv`, the gate, the CI step and `reference/`. The proof is carried to v1.3.0: this host is under the K127 threshold and a hosted runner kills the stage-2 transpile with exit 143. `TestPhase154_PinMechanism` keeps the pin contract gated in the required `Test` job |
| 165 | none | **not baselined, not started** |

A baseline note is evidence of *planning*. It is not evidence of delivery, which
is why 152 is `partial` and 154 is `implemented, unverified` rather than
`complete` — each row states the evidence it actually has.

### 4.0 Version policy: released, active, future

One coherent statement, so that no document can imply an unreleased version has
shipped.

| State | Version | Evidence |
|-------|---------|----------|
| **Released** | **1.1.0** | `VERSION` = `1.1.0`; tag `v1.1.0` exists; the version plan lists increments 128-149 as complete |
| **Active development** | **1.2.0 "Sovereignty I"** | open, in progress; increments 150, 151P0, 151, 152, 154 in scope, 165 free-floating. 154's end-to-end proof is carried to v1.3.0 (§4.1) |
| **Future** | 1.3.0, 1.4.0, 1.5.0, 1.6.0, 2.0.0 | themes and exit criteria only; **not baselined** |

**`VERSION` stays `1.1.0` until v1.2.0 is cut.** Editing a roadmap document does
not change the release version: `VERSION` moves in the tag-cut commit, and the
version-identity tests (88/90/115/118/119/120/142) pin it at that moment. Any
document that appears to promote 1.3.0+ to shipped is defective.

### 4.0.1 Design milestones (not features)

A design document is not an implementation increment and carries no delivery
claim. Recorded here so it is visible without being mistaken for planned work
already under way:

| Item | State | Note |
|------|-------|------|
| Unified type and variable declaration design | **design milestone, awaiting owner sign-off** | `UNIFIED-TYPE-DECLARATION-DESIGN.md`; decisions D-1..D-6 are open, and the `let` immutability flip is breaking, so it is deferred to a major boundary |
| Whole-program name resolution | **partially implemented** | Option B shipped in `pkg/sema/resolve.go`; the full module system (Option A) remains unapproved |

The current implementation queue, including which single slice is recommended
next, is `KARKAIN-IMPLEMENTATION-CONTROL.md`.

### 4.1 v1.2.0 — Sovereignty I: closure conditions

**Theme: Off C, Off Go.** Dependency order is fixed:

```text
150 ──▶ 151 ──▶ 152 ──▶ 154
```

**165 is free-floating CI/packaging work and is not a compiler dependency** — it
can land at any point in the sequence without unblocking or blocking 150–154.

The release closes **only** when every one of these holds. Conditions **2** and
**3** are recorded verbatim for integrity but are **carried over to v1.3.0 as
UNMET** under the owner-authorized amendment of 2026-10-10, and conditions **5**
and **6** are carried the same way under the owner-authorized amendment of
**2026-10-29**; the effective v1.2.0 gate is therefore conditions **1, 4, 7 and
8**, and `docs/release/v1.2.0-CHECKLIST.md` §2.1 and §2.3 are the authoritative
statements.

1. hello builds and runs with `gcc`, `clang` and `cl` all **absent from `PATH`**
2. `stdlib_v2` works in that same no-C environment — **CARRIED OVER → v1.3.0 (unmet)**
3. one `std.net` program builds and runs under the defined no-C constraint — **CARRIED OVER → v1.3.0 (unmet)**
4. native images are **byte-identical** between the Go compiler and `kcc`
   wherever the gate requires parity
5. `stage2 == stage3` — the self-hosted build is bit-reproducible — **CARRIED OVER → v1.3.0 (unmet)**
6. **no Go toolchain is required** for that self-bootstrap closure — **CARRIED OVER → v1.3.0 (unmet)**
7. `installation.rst` identifies Go as **reference-only**
8. the full version QA battery passes (units, Phase-114 corpus on both engines,
   conformance, probes, every gate file, Sphinx `-W` + linkcheck,
   `verify-examples`, `install`/`verify-install`, `rc-journey`)

These conditions are **not weakened** to close the release. A version is not
closed as "green except X": an unmet condition moves to the next version or to
an explicit, written carry-over list. `AGENTS.md` carries the frozen-increment
rule that governs how these are evidenced.

The **four** carried-over conditions are unmet for measured reasons, not for
want of evidence. Conditions 2 and 3: the native driver lowers **no function
call at all** (`src/compiler/native_value.kark` refuses any call, and every
`std.*` capability is a call), and `pkg/native` has no socket emitter —
`TestPhase152A_SocketCapabilityBoundaryRejected` proves `net_*` is rejected on
the native target. Conditions 5 and 6: increment 154 is **implemented**
(`62a6323`) but its proof needs a host with ≥1.5 GiB free physical (this one
measures 427–673 MB against the Phase 127 `error[K127]` threshold) **or** a CI
runner that survives the minutes-long stage-2 transpile (exit 143 SIGTERM; see
REL-002 / B2). All four are missing capability or missing capacity, never
skipped ordering, and the v1.3.0 work items are recorded in
`docs/release/v1.2.0-CHECKLIST.md` §4 and `docs/release/v1.3.0-CHECKLIST.md` §1.

**What 1.2.0 does not claim.** It does not make building the *compiler* C-free:
after 154 the toolchain is Go-free but bootstrap still links through a C
compiler, because `kcc` emits C23. Removing that last borrow needs `kcc` to
compile and link itself natively, which has no increment, baseline or gate yet
(`KARKAIN-ARCHITECTURE-ROADMAP.md` §6). It is not counted against 1.2.0 and it
is not silently dropped.

**Owner items for 1.2.0** (cannot be done from the repo): the `v1.1.0` tag cut
that closes the previous line, container-registry visibility for `ghcr.io`,
and (later, for P-1/P-3) code-signing identities.

## 5. Non-functional requirement catalogue

Every increment names the NFRs it moves. "Measured" means a value exists in an
audit report; "target" is what would close it.

| ID | Requirement | Measured now | Target | Owner increment |
|---|---|---|---|---|
| NFR-1 | Engine determinism (byte-identical Go↔kcc) | 61 corpus goldens + 64 conformance tests byte-identical | zero divergence on every Stable row, incl. native | 151 |
| NFR-2 | Reproducible builds | stage-1 byte-reproducible (SHA `0c01de43f796b153`) across CWDs; tamper divergence detected | same for native images and every packaged artifact | 152, 165, 166–168 |
| NFR-3 | Memory footprint (4 GB host) | kcc check 544.5 MB · `go build` 229.9 MB · gcc big-TU 484 MB · guard threshold 1536 MiB | full self-build ≤ 2.5 GB; `error[K127]` instead of any SEGFAULT | 162 |
| NFR-4 | Compile latency | incremental no-op **79 ms** vs clean 2790 ms | no-op ≤ 100 ms sustained; native-split parity | 150 |
| NFR-5 | Runtime performance | AVX2/SIMD kernels exist; the SSA optimiser drives emit for the gated corpus (141) but not the full path | one measured SSA→emit pass with a published bench delta | 174 |
| NFR-6 | CLI startup | not measured | measured budget recorded and enforced | 162 |
| NFR-7 | Static safety | borrow checker, escape rejection (K114), checked div/mod/index, runtime stack traces | linear types enforced; match-arm bodies checked; every wrong-code class fixed or loudly rejected | 160, 176 |
| NFR-8 | Diagnostics quality | `K0xx`/`K1xx`/`K145` codes, real spans + excerpts, `karkain-diagnostics-v1` JSON, typo hints | every new surface ships its codes in the same commit | every increment |
| NFR-9 | Error semantics | exit codes 0/1/2/3/4/6/7; `runtime error: <kind> at <file>:<line>` + stack | identical semantics on the native path | 150 |
| NFR-10 | Portability | 10 triples + `wasm32-wasi` + `native-x86_64-linux`; deterministic exit 6 without a cross-linker | native win/macOS; riscv64 real; freestanding; Android | 150, 170, 171, 172 |
| NFR-11 | Security | digest-verified registry fetch; no implicit network; SECURITY.md | constant-time compare + HMAC + streaming digests (TLS and AES-GCM/RSA stay Planned — they fight the no-C-dependency rule) | 158, 182 |
| NFR-12 | Concurrency correctness | work-stealing scheduler, bounded channels, actors, >1 M msg/s runtime test, kcc parity (137) | in-language `atomic_*` + memory ordering with litmus goldens | 161 |
| NFR-13 | ABI stability | native calling convention documented (148); C path is C23 | freeze; `2.0.0` deliberately resets struct layout (the one breaking change) | 177 |
| NFR-14 | Observability | DWARF-4 emitted + parsed; `prof` text/json/folded; `karkain dbg` gdb backtraces | DWARF **consumed** (breakpoints/step); `prof` allocation-site accuracy | 153, 175 |
| NFR-15 | Toolchain independence | stages 2–3 run Go-free (143 gate); a C compiler is still required | no Go anywhere; no C compiler on the default path | 152, 154 |
| NFR-16 | Unicode / i18n | string case is ASCII-only (documented debt) | unicode-aware, or explicitly documented **and** gated | 158 |
| NFR-17 | Freestanding footprint | `runtime/freestanding` + `runtime/core` compile with `-ffreestanding -nostdlib` | a real `--target freestanding` used by codegen (MCU path) | 170 |
| NFR-18 | Edge/binary size | hello WASM = 2488 bytes, deterministic | GC/components without a size regression | 171 |

## 6. Library backlog (method-level)

**Measured today**: 16 `.kark` stdlib files / **414 functions** — **11 modules /
207 functions importable** (`string` 28, `collections` 24, `io` 11, `encoding`
7, `crypto` 2, `testing` 9, `numerics` 40, `net` 10, `http` 21, `db` 43,
`generics` 12) and **5 modules / 207 functions source-present but not
importable** (`core` 23, `math` 100, `system` 16, `gpu` 31, `actor` 37 — the
Phase-109 boundary).

Convention: **EXTEND** = add methods to a frozen module; **PROMOTE** = unfreeze
with both-engine gates; **NEW** = a new module; **MERGE** = fold overlaps so
each operation has exactly one home.

| Module | Add | Class | Increment |
|---|---|---|---|
| `std.string` | `str_pad_left/right`, `str_split_lines`, `str_replace_all`, `str_to_float`, `str_is_numeric`, `str_format` (`{}`); unicode-aware case verdict (NFR-16) | EXTEND | 158 |
| `std.collections` | `array_sort/sorted`, `map_remove`, `map_get_default`, `array_zip/enumerate`, `set_*`; then `array_map/filter/reduce` (first-class `fn` already shipped in 133) | EXTEND | 158 |
| `std.io` ⊃ `std.system` | **MERGE verdict**: one home for `file_exists`/`list_dir`/`remove_file`; add `stat_size/mtime`, `mkdir_all`, stdin/stdout/stderr handles, buffered read/write; locks later | MERGE + EXTEND | 156/158 |
| `std.encoding` | `url_encode/decode`, `base32`; JSON **moves out** to the new `std.json` | EXTEND | 158 |
| `std.crypto` | `hmac_sha256`, constant-time `secure_eq`, streaming `sha256_update/final`, `random_bytes` (NFR-11) | EXTEND | 158 |
| `std.testing` | `assert_approx_eq`, `skip(reason)`, grouped `suite`, `bench_*` timing helper | EXTEND | 163 |
| `std.numerics` | broadcasting, `mat_det/inv/solve`, `fft`, tensor `save/load`, autodiff `grad` | EXTEND | 159+ |
| `std.net` | `udp_send/recv`, `set_timeout`, `dns_lookup`; non-blocking + `select` (with NFR-12) | EXTEND | 158/161 |
| `std.http` | `query_parse/build`, `header_get/set`, cookies, `follow_redirects`, timeouts; keep-alive + chunked later | EXTEND | 158 |
| `std.db` | `JOIN`, `ORDER BY/LIMIT/OFFSET`, aggregates (`count/sum/avg/min/max`), `db_bind`, `csv_import/export`, migration helper — one clause per increment, external drivers never | EXTEND | one per increment from 156 |
| `std.generics` | extend after generics v2 (`Deque[T]`, `Set[T]` on the same pattern) | EXTEND | 159 |
| **`std.path`** (new) | `path_join`, `path_base`, `path_dir`, `path_ext`, `path_exists`, `path_abs`, `path_clean` | NEW | 155 |
| **`std.env`** (new) | `env_get`, `env_set`, `env_has`, `env_all`, args accessors | NEW | 155 |
| **`std.time`** (new) | `time_now`, `time_sleep`, `time_monotonic`, duration arithmetic/format | NEW | 155 |
| **`std.random`** (new) | seeded `rand_int(lo,hi)`, `rand_bytes(n)`, `rand_seed(n)` — deterministic goldens | NEW | 155 |
| **`std.json`** (new) | flat `json_encode`/`json_decode` + typed getters | NEW | 155 |
| later **NEW** | `std.log`, `std.cli`, `std.fs` (`walk`/`glob`), `std.compress` (gzip), `std.regex`, `std.sync` (atomics surface) — one per increment after 1.4.0 | NEW | 1.5.0+ |
| promote/cut verdicts | `std.math` (needs NaN/Inf/div-zero edge gates), `std.actor` (needs `timeout_recv`; `select` with NFR-12), `std.core` (**merge** into math/collections), `std.system` (**merge** into io), `std.gpu` (promote only with the WGSL surface) | PROMOTE/MERGE | 156 |

**Honesty note**: the I-1 OS modules (`path`/`env`/`time`/`random`/`json`) were
planned for the "133 slot" but **never shipped** — there is no source file for
any of them. They gate native/PM work, so they open 1.3.0 as increment 155.

## 7. Verified state snapshot (increment 150, slices 150A–150C complete)

| Fact | Value |
|---|---|
| `VERSION` / banner | `1.1.0` / `Karkain Compiler v1.1.0 (windows/amd64, Stable Build)` |
| Branch state | `main` @ `da5082c`, tree clean; `develop` and `1.0.x` present and pushed |
| Tags on origin | `karkain-17`, `v0.14.0`, `v0.19.0`, `v1.0.0` — **no `v1.1.0`** |
| Gates | 24 CI gate steps (Phases 114–148 + `pkg/native` + unit suites), plus the `native-windows` job and the informational `native-evidence` job |
| Corpus | 61 pinned goldens across 15 categories (210 `.kark` files under `examples/`) |
| Conformance | 12 files / **64** `func test_*` tests |
| Tests in tree | 211 `*_test.go`, of which 81 are `phase*_test.go` (59 in `pkg/cli`) |
| Audit reports | 85 `PHASE-*.md` records |
| KIR pin | whole-tree KIR = **9574** lines (Phase 146c) |
| Native backend | C-free image writers for ELF/PE/Mach-O; **executed** on PE (this host) and ELF (Linux CI) |
| Native value model | increment 150 slices **150A–150C complete**; **150D not started** |
| Toolchain | Go 1.27.0 windows/amd64; gcc on PATH; wasmtime available for the WASM leg |

## 8. Status ledger (updated per increment)

| Version | Increments | State | Blocker |
|---|---|---|---|
| 1.1.0 | 128–149 | **in-tree complete**, gates green | owner tag/archive ceremony |
| 1.2.0 | 150, 151P0, 151, 152, 154, 165 | **open, in progress** — increment 150 **complete** (150A–150D); **151P0 complete**; **151 complete** (`kccOwnsNativeTargets` flipped and all three C-free targets kcc-owned: Windows PE executes, Linux ELF is CI-executed, Mach-O is structural for want of a macOS runner); 152 partially delivered (152-A, 152-B0, 152-B1, 152-B2); 154 **implemented, unverified** (`62a6323`); 165 not started. **Closure conditions 2 and 3 carried over to v1.3.0 as UNMET** (owner-authorized 2026-10-10) **and 5 and 6 likewise** (owner-authorized 2026-10-29) — effective gate: conditions 1, 4, 7, 8 | B2 / REL-002 (seed-closure burn not runner-proven) for the carried 154 proof; conditions 4 and 8 open |
| 1.3.0 | 155, 156, 158, 159, 160, 161 | **PREPARED, not open** — `docs/release/v1.3.0-CHECKLIST.md` records the theme, ten closure conditions, the ordered queue and the numbering rationale, but **no increment is authorized until v1.2.0 is tagged**. **Accepts four carry-over work items from v1.2.0**: native function-call lowering + a no-C `stdlib_v2` build-and-run gate (Condition 2), native networking with a platform-support decision (Condition 3), and increment 154's `stage2 == stage3` / no-Go proof (Conditions 5–6) | needs the 1.2.0 native/lib baseline |
| 1.4.0 | 153, 157, 163, 164, 175, 176 | **planned, not baselined** | needs the 1.3.0 library rows |
| 1.5.0 | 166, 167, 168, 169, 170, 171, 172 | **planned, not baselined** | macOS signing and BSD VM are owner/community items |
| 1.6.0 | 162, 174, 179* | **planned, not baselined** | 179 needs an operated registry service |
| 2.0.0 | 177, 178, 180 | **planned, not baselined** | 177 is the intentional breaking change |

## 9. Numbering and anti-scope

* Increments 128–149 are historical facts. **150–153 are already decided** by
  the audit trail (`PHASE-147-BASELINE.md` §4 plus the 148/149 reports);
  **154+ are proposals** — a number is assigned only when an increment is
  scheduled, and renumbering is allowed only before its baseline note is
  written.
* **Owner numbering decision (2026-12-10, v1.2.47):** the ten remaining
  **v1.3.0 GA prerequisite** increments are `v1.2.47`–`v1.2.56`: v1.2.47
  status reconciliation, v1.2.48 runtime split, v1.2.49 OS gates, v1.2.50
  atomic litmus, v1.2.51 PM ownership, v1.2.52 net decision, v1.2.53
  self-bootstrap proof, v1.2.54 QA battery, v1.2.55 release prep, v1.2.56 GA
  closeout. They carry v1.2.x numbers because active implementation stays on
  that line; all ten are GA work, and no post-v1.2.56 language increment is
  authorized. This does not
  change `VERSION` (still `1.2.0`) and does not open v1.3.0. The queue and the
  GA-condition mapping are in `docs/audit/V1.2.X-REMAINING-WORK-PLAN.md` §3;
  status is in `KARKAIN-IMPLEMENTATION-CONTROL.md` §4.4. 181–184 stay reserved.
* Ride-along, unnumbered housekeeping (the L-0/L-6 rule): doc and bucket drift
  fixes, `AGENTS.md` records, the `std.generics` documentation gap, the
  `std.db` documented-vs-real function-count mismatch, and the promote-or-cut
  verdicts for the source-present-but-not-importable modules. These attach to
  the increment that touches the same area.
* **Never claimed** (stays `Planned` in `docs/source/status/planned.rst` with
  "no code exists" until a gate can run on real hardware or an operated
  service): public package registry, TLS, AES-GCM/ChaCha/RSA, JIT (async/await pulled into v1.2.x per owner decision)
  tier, quantum authoring surface, GPU/NPU hardware validation, HPC/space
  profiles, Android/iOS distribution, and any device scale without a runner or
  an acknowledged emulator.



