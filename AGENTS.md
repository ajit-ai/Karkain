# Karkain Development Conventions

> **Authoritative Git & CI/CD Governance (effective immediately):**
> `docs/audit/KARKAIN-GIT-CICD-GOVERNANCE.md`. Owner-controlled promotion PR
> from `develop` to `main` only; no automatic promotion, no agent-initiated
> merge, no version bump, tag or release without explicit owner approval.
> Dated automatic-promotion records in this file and in `docs/audit/` are
> historical and superseded.

## Implementation Control System (authoritative entry point)

**`docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` is the single authoritative
implementation queue.** Read it before choosing what to work on: it carries the
status vocabulary (proposed / approved / in-progress / blocked / verified /
deferred / completed), the current next-slice recommendation and its reasoning,
the rule that a gate is a test file *plus* a `ci.yml` step, the staleness checks
for contradictory status records, and the three-place process for recording a
deferral.

Companion authorities: `docs/audit/KARKAIN-VERSION-PLAN.md` (version scope),
`docs/release/<version>-CHECKLIST.md` (closure conditions), this file
(completion record), `docs/audit/KARKAIN_MATURITY_SCORECARD.md` (30-dimension
quality assessment and the benchmark/conformance policy).

Three documents are **historical snapshots** and must not be read as current
status: `docs/audit/NEXT_PHASE_RECOMMENDATION.md`,
`docs/audit/KARKAIN_IMPLEMENTATION_MATRIX.md` and `ROADMAP.md`.

## Branch Workflow (MANDATORY RULE)

Applies to every feature, bug fix, compiler change, runtime change, test
change, and documentation change.

### OpenCode responsibilities (feature PRs)
1. Always start from the latest `develop`; create or reuse a dedicated feature
   branch. Never implement work directly on `main` or `develop`.
2. Implement the change, run targeted tests, and validate it locally.
3. Commit approved changes to the feature branch and push it to origin.
4. Open a Pull Request from the feature branch into **`develop`** — without
   asking for separate permission. Automatic CI must run on that PR.
5. Report the PR URL, branch, commit SHA, changed files, test results, and CI
   status to the repository owner.
6. Never merge a feature PR. Never bypass branch protection or required CI.

### Authoritative Git & CI/CD governance (effective immediately)
See `docs/audit/KARKAIN-GIT-CICD-GOVERNANCE.md` for the full policy. The rules
below supersede every dated automatic-promotion record in this file and in
`docs/audit/`.

- `main` is the stable, release-ready branch; `develop` is the integration
  branch. No direct commits to either; all work uses isolated `feature/*`,
  `fix/*`, `hotfix/*` or `release/*` branches and Pull Requests.
- **CI validates code; it does not authorize merges.** Only the repository
  owner explicitly authorizes promotion from `develop` to `main`.
- **No automatic merge or promotion is permitted.** No workflow, GitHub
  Action, bot, token or OpenCode agent may independently merge `develop` into
  `main`. `.github/workflows/promotion.yml` is retired.
- Owner-controlled promotion procedure: complete feature PRs into `develop` →
  full `develop` push CI succeeds → verify exact `develop` SHA and CI run →
  prepare a **promotion PR from `develop` to `main`** → review complete diff →
  obtain explicit owner approval → owner merges the promotion PR → verify
  resulting `main` SHA and CI status. **CI success is necessary but never
  sufficient authorization to promote.**
- OpenCode must never merge a PR, close a PR without verifying it is
  superseded/abandoned or explicitly authorized, bypass branch protection or
  required CI, or use destructive commands (`git reset --hard`, `git clean`,
  force-push, unrequested stash/overwrite).
- Release is a separate owner-authorized operation; no version bump, tag,
  GitHub Release, GA declaration or versioning-policy change without explicit
  owner approval. A successful cross-platform build does not establish native
  runtime support; report Windows, Linux and macOS execution evidence
  separately, and never count a skipped platform test as passed.

### Version and release protection
OpenCode must not independently change `VERSION`, create or move tags, publish
GitHub releases, declare a GA release, or change the versioning policy. All
release actions require explicit owner approval.

Opening a PR is NOT merging it. Do not ask for permission to create a feature
branch, commit, push, or open a feature PR into `develop` — those are OpenCode
duties under this policy. Never weaken a test or CI gate to make a PR pass.
## Documentation Update (MANDATORY RULE)

Every implementation change MUST include documentation updates in the same
commit/PR. Documentation is not a follow-up task — it is part of the
definition of done.

Required documentation updates per change:
1. **RST documentation** (`docs/source/`): Update the relevant `.rst` pages
   (stdlib module pages, language reference, getting-started, etc.) to reflect
   new or changed functionality.
2. **HTML documentation**: The Sphinx build (`docs/source/`) must be kept
   consistent. Run `sphinx-build -b html docs/source docs/build -W` locally
   or verify via CI Pages job.
3. **SPEC.md**: Update the language specification for any language-level change.
4. **stable-api.rst**: Update the stable API ledger for any public surface change.
5. **feature-matrix.rst**: Update the feature matrix for any capability change.
6. **AGENTS.md completion record**: Record the increment with its gate, commit,
   and evidence.

A PR that adds functionality without updating the corresponding documentation
will be rejected. Documentation is not optional.

### Release cadence (version-wise, since the 1.2.0 line)

Work is planned by **version** (`docs/audit/KARKAIN-VERSION-PLAN.md`) but
executed by **increment** — an increment *is* a phase. The two levels are:

1. **Per increment (every time):** code + gate + audit note + this file's
   record → commit to a **feature branch** → push → PR to `develop` →
   owner merges into `develop`. Promotion to `main` is automatic after the
   post-merge `CI/CD` push run on that exact develop commit succeeds; no
   separate promotion PR is created in the normal flow.
   The two `ci.yml` push events (`develop`, then `main`) trigger the full
   CI matrix and the GitHub Pages deploy (`docs.yml`, push to `main`).
   No long-lived version branch, ever — `main` stays shippable at all times.
2. **Per version close (one go):** the whole ceremony —
   `docs/release/vX.Y.Z-CHECKLIST.md` → full QA battery (units, corpus
   both engines, conformance, probes, every gate file, Sphinx `-W` +
   linkcheck, `verify-examples`, install/verify-install, rc-journey) →
   version identity (`VERSION`, Go + kcc banners, generated headers, LSP,
   every version-pinning test) → docs flip (`roadmap.rst`,
   `compatibility.rst`, `scope.rst`, `stable-api.rst`, `installation.rst`,
   release notes) → final `develop` → `main` merge + push → **tag
   `vX.Y.Z`** (owner-only; the tag is what triggers the CI `release` job
   that publishes the 13 archives + `checksums.txt`) → GitHub Release →
   Pages → post-publish verification against the *shipped* binary.

Version scope is frozen when its checklist is written: new ideas go to the
next version or an explicit carry-over list, never silently into an open
one. **A version is not closed as "green except X."**

## Governance (MANDATORY RULE)

**A completed increment is frozen.** A later defect does not automatically
reopen the completed increment, and a completed slice is not re-planned because
new work would prefer its slot.

A corrective change against a completed increment must, in the same commit:

1. **identify the owning layer** (which module, which file, which path);
2. **document why it is required** — the demonstrated failure, not a
   preference, with the evidence that demonstrates it;
3. **preserve downstream behavior** — a correction that changes emitted bytes,
   frame layout or a public surface says so explicitly and re-pins what it
   moved;
4. **run the affected regression gates** — the increment's own gate plus the
   neighbours it can break, isolated per the ~4 GB host rule;
5. **be recorded as a corrective change against the frozen baseline** — in the
   increment's audit note, not as a new phase, and not by editing the original
   phase's completion claim.

Corrective changes never silently improve scope. If a fix reveals genuinely new
work, that work becomes its own increment with its own baseline and gate.

**Evidence discipline.** A completion claim is only as strong as the check that
produced it. A gate that can pass without comparing anything — for example one
that skips when output is empty — is not evidence, and the "executed" wording it
supports must be corrected rather than quietly inherited. The
`docs/audit/PHASE-150-BASELINE.md` §12 entry is the worked example.

**Commit-content discipline.** A commit message is a *claim about* a commit, never
evidence of one. Before committing, `git diff --cached --stat` must be read and
confirmed to list **every** intended file, and the count must be reconciled against
the set of files the change actually touches. `git add <explicit paths>` is the
usual cause: it stages what was named, not what changed, so any file omitted from
the command line is silently left behind while the message describes it.

This is not hypothetical. Increment 151A Step 7 shipped as `3bce5e4` with a message
enumerating eleven files and a diff containing **two** — only the gate files. Every
Step-7 production source stayed uncommitted, so CI checked out a tree whose gates
described work the compiler did not contain. Every downstream symptom read like a
compiler defect and none was one:

* `native-value-print` and `native-value-win` were reported as *input filenames*,
  because the committed `native_encode.go` had no such commands, so the arguments
  correctly fell through to input-file validation;
* `TestPhase151A7_NoGoFallback` failed because the committed `native_encode.go` had
  no `kccSubcommand` delegation for it to find;
* the whole-tree KIR emitted **11412** — HEAD's exact baseline — because the three
  Step-7 `.kark` files were at their pre-Step-7 content.

The rule this earns: **when a CI failure's symptom is "the code does not contain the
thing the test expects", suspect the commit before the compiler.** Distinguishing
the two is one command — `git show --stat HEAD` and
`git show HEAD:<file> | grep <symbol>` — and it is far cheaper than debugging a
compiler that was never broken. The corrective commit is `3771ebc`; history was not
rewritten, because an honest two-commit record is more useful than a tidy one.

## Language Hardening Checkpoint (MANDATORY RULE)

**After 151C3, Language Hardening Checkpoint verification must be completed
before implementing newly identified language-correctness work. Gap-analysis
findings are not implementation authorization. Coding agents must work only on
explicitly authorized roadmap phases/slices.**

Concretely, for agents:

* `docs/audit/KARKAIN_GAP_ANALYSIS.md` is an **inventory of hypotheses**. Its
  entries are NOT authorization to change code. Do not implement a gap-analysis
  finding because it is worded imperatively.
* `docs/audit/LANGUAGE-HARDENING-CHECKPOINT.md` is a **verification gate**
  (LH-A to LH-G), positioned after 151C3 and before further sovereignty work.
  It authorizes **verification only** — reproduce, measure, classify.
* **The checkpoint is documentation/verification first. Individual fixes require
  a subsequent explicitly authorized implementation slice**, each with its own
  baseline note per the numbering model in `KARKAIN-VERSION-PLAN.md` §0.
* A verification finding resolving to "fixed", "intentional limitation",
  "historical/stale", or "unable to reproduce" is a **successful** outcome. Do
  not manufacture a fix for a finding that does not reproduce.
* Do not invent phase numbers from either document, and do not reassign 152.
* `docs/audit/DEVELOPER-EXPERIENCE-DEBUGGING-TRACK.md` (DX-A to DX-D) is a
  **separate future track**. No DAP server exists in the repository; do not
  document one as implemented, and do not begin debugging implementation from
  that document.

The gap analysis identifies potential problems. The roadmap authorizes work.
Keeping those responsibilities separate is the purpose of this rule.

**Implementation authority inside the checkpoint (2026-09-28).** The
checkpoint audit (`LANGUAGE-HARDENING-CHECKPOINT-FINAL-AUDIT.md`) confirmed
two current kcc/backend parity defects, and authorized exactly two slices:

* **LH-1** — kcc `?` propagation parity. **COMPLETE** — impl `5dcdd80`; gate
  `pkg/cli/lh1_propagation_test.go` 11/11; CI run 36502124716 job `Test` step
  *Run LH-1 kcc propagation parity gate* success; KIR pin 10530 → 10611.
* **LH-2** — kcc `match` binding parity. **COMPLETE** — impl `38209cc`
  (`ckCheckArmBody` in the kcc checker) plus bare-arm-body checking (`ExprStmt` /
  `Print` bodies, not only `Block`); commit `ca7cf68`; gate
  `pkg/cli/lh2_match_binding_test.go` **8/8 subtests** across 5 fixtures; the
  negative is asserted on the **code and the name** (`error[K102] line 24:
  undefined identifier 'nope'`) rather than on an exit status, because the
  pre-fix checker *accepted* the program and an exit-status assertion would
  have proved nothing; CI step *Run LH-2 kcc match-binding parity gate* wired;
  KIR pin 11373 → 11377 (measured, not predicted).

**This paragraph was stale until 2026-10-07.** It read "AUTHORIZED / NOT
STARTED" for both slices while both had in fact shipped — the repository's own
rule is that newer measured evidence beats stale planning text, and
`docs/release/v1.2.0-CHECKLIST.md` already carried the corrected status. The
checkpoint is therefore **CLOSED**; no further language-hardening slice is
authorized. Reopening either slice requires a demonstrated regression, recorded
as a corrective change against the frozen baseline per the Governance rule.

Rules for agents:

* **The current authorized scope is limited to LH-1 and LH-2. Agents must
  implement only the explicitly requested slice. Other audit findings remain
  non-authorized findings unless separately approved.**
* **LH-2 must not be implemented together with LH-1 unless explicitly
  requested; implementation proceeds one slice at a time.**
* These are slices under the checkpoint, **not new numbered phases**. Do not
  assign them a phase number, do not invent Phase 152/153/154, and do not
  redefine 151A or 152.
* Still **not** authorized: a runtime exception system (`try` / `catch` /
  `throw` / `panic`), enum payload semantics, borrow-checker redesign,
  whole-program type-checking redesign, memory-model redesign, a
  security/capability model, DAP or any debugger implementation, WASM changes,
  package-ecosystem work, Phase 151A, and Phase 152.
* A finding in the audit does not automatically authorize implementation. The
  audit is evidence; this rule is the authorization, and it is narrow on
  purpose.

**Companion rule — a gate is a test file *plus* a CI entry.** Writing a gate and
running it locally is not sufficient evidence. `ci.yml` was last wired at 146D,
which meant four increment gates (151P0, 151B, 151C, 151C2) were written, run
locally, reported as green in increment records, and **never executed by CI**.
Any new gate must add its own `ci.yml` step in the same change, or it is not a
gate.

## Roadmap

**Version-wise plan (authoritative forward view):
`docs/audit/KARKAIN-VERSION-PLAN.md`** — 1.1.0 (in-tree, ceremony pending),
1.2.0 "Sovereignty I" (increments 150, 151, 152, 154, 165), 1.3.0, 1.4.0,
1.5.0, 1.6.0, 2.0.0. Per-version exit criteria, increment queue, NFR targets
and the library backlog live there. This file remains the **completion
record**; `ROADMAP.md` is the historical phase log (Phases 1–49).

Current increment: **post-149** — increment 149 (PE + Mach-O writers, Win64
boundary, PEB bootstrap) complete; next queued increment is 150 (native Value
model + Windows/macOS native CLI targets) under version **1.2.0**.
Increments 138–149 are recorded below (version **1.1.0**, all in-tree; only
the owner tag/archive ceremony is outstanding). Historical chain:
Phases 50–106 complete, 107 (Concurrency
Runtime) complete, 108 (WASM target) complete, 109 (Standard Library v2)
complete, 110 (Profiling & Diagnostics) complete, 111 (Cross-Compilation)
complete, 112 (Language probe hardening/debug trace/testing module) complete,
113 (Developer Preview docs+status model) complete, 114 (Complete Example
Corpus: 50 files / 15 categories + parity gate) complete, 115 (Developer
Preview Readiness: LICENSE/CONTRIBUTING/COC, honest README + docs +
release notes, unified v0.115.0 version identity across Go CLI + kcc +
generated headers, "Did you mean" typo hints + friendly missing-file errors,
fresh-checkout gate `pkg/cli/phase115_developer_preview_test.go`,
CI vet/phase-114/115 steps, Phase 115 audit reports) complete, 116 (Developer
Examples & Real-World Programming Corpus: 15 dash-named categories under
`examples/`, 50 `.kark` files with honest `Status:`/`Engine:` headers,
top-level `examples/README.md` + per-category READMEs, 4 new both-engine
examples — array stack `11_stack`, FIFO queue `12_queue`, 0/1-knapsack DP
`13_knapsack`, token statistics pipeline `05-data/04_token_stats` — pinned
byte-identical in the Phase 114 gate (45→49 goldens), `TestPhase116`
corpus-metadata gate, verify-examples.ps1 dash-directory fix,
`examples/EXAMPLES.md` + Sphinx pages + example-matrix updated, CI
`TestPhase116` step; full Go+kcc gates, unit regressions, vet, strict Sphinx
`-W` HTML+linkcheck green. NOTE: Phase 116 was developed per a local-only
amendment — no commit/push performed; directions to commit when reviewed.)
and 117 (Developer-examples were finalized under Phase 116; **117 — Beta 1
Readiness & Hardening** is complete: the public label became
**🧪 Karkain Beta 1** (v0.117.0); Go↔kcc parity hardened — unparenthesized
`while` accepted identically by both parsers (`pkg/parser/parser.go` +
`src/compiler/parser.kark` mirroring `parseIf`), semantic build/run gating on
BOTH engines (Go `runSemanticPreflight` in `pkg/cli/checker.go` +
`kccCheckPreflight` in `pkg/cli/kcc_engine.go`: undefined identifiers now
reject `build`/`run` with `error[K002]`/`error[K102]` + `ExitCompile(3)`),
recoverable parse errors no longer swallowed by run/build (`parseVarDecl`
name-token guard in `pkg/parser/parser.go` + `parseSourceWithErrors` in
`pkg/cli/commands.go` — `func main() { let = 42 }` exits 3), numeric error
codes documented by `explain` (K001-K008, K100, K101-K113, hyphenless),
stdlib edge-case parity tests (`pkg/cli/phase117_stdlib_edge_test.go`),
Beta gate `pkg/cli/phase117_beta_test.go` (while parity, semantic gating,
exit-code contract, both-engine stdlib parity, kcc test runner, target
matrix, debug+prof diagnostics, beta artifacts), `scripts/
beta-fresh-checkout.ps1`, `docs/source/status/beta.rst`, readiness scorecard
`docs/audit/PHASE-117-BETA-1-READINESS.md`, CI `TestPhase117` step, and the
v0.117.0 unified version identity across the Go CLI (`versionString` both
engines), generated headers, `VERSION` (0.117.0-beta1), docs and release
scripts.)
complete. **118 — Beta 1 External Validation & Release Candidate Readiness**
complete: verdict **RC READY** (evidence in `docs/audit/
PHASE-118-RELEASE-CANDIDATE-READINESS-FINAL-REPORT.md`; the 21-item checklist
`docs/source/status/rc-checklist.rst` — satisfies today, owner-only decision
to actually cut the `v0.117.0-rc1` tag on the existing CI release pipeline);
deliverables: release hygiene (`releases/` stale v0.14.0 artifacts deleted,
`.gitignore` covers `/releases/` `/.build/` `/artifacts/`, SECURITY.md,
`.github/ISSUE_TEMPLATE/*` bug/feature/docs/config), docs pages wired and
Sphinx-clean (`status/{scope,compatibility,migration-beta1,rc-checklist}.rst`,
`reference/stable-api.rst`,
`development/{release,reporting-bugs,feature-freeze}.rst`,
`getting-started/{first-project,workspace}.rst`, toctrees updated),
two-member workspace example `examples/workspace/`, install scripts
(`scripts/install.ps1`, `scripts/install.sh`, `scripts/verify-install.ps1`,
deterministic exit codes 0/1/2/3), external-developer journey simulation
`scripts/verify-rc-journey.ps1` (11 steps), automated gate
`pkg/cli/phase118_rc_test.go` (9 subtests), `engine:` line in `karkain config`
(`EngineFromEnv()`), CI Phase 118 step + required doc-tree pages +
Phase 115 step rename, README example count 46→50 + milestone 118 +
reporting/security links, showcase README refreshed; **unrelated stale-test
fix**: `pkg/lsp/lsp_test.go` `TestLSP_RealTimeSync` fixture `print(1);` → `let = 42`
(`print(1);` parses valid since the parser evolved — failure verified
pre-existing on pristine HEAD). Regressions: all unit suites, CLI Phase
114/115/116/117/118 gates, conformance 59/59, probes 11/11, verify-examples
49/0/5, Sphinx html `-W` + linkcheck `-W` 0 warnings, beta-fresh-checkout,
install/verify-install, rc-journey 11/11, `go build`/`go vet` full tree green.
Documented environmental (NOT defects): bootstrap stage-2 SEGFAULT + one
combined-CLI-gate OOM crash on the ~4GB host — the known kcc-build OOM class
(individual gates pass in isolation); no release tag cut yet (binaries listed
as Planned in `installation.rst` honestly).
Project status:
**Karkain 1.0.0 (Stable)**. NOTE: the Phase 91 historical
"KARKAIN 1.0 — RELEASE READY" record was superseded; the public label
progressed Developer Preview (v0.115.x) → Beta 1 (v0.117.x, phases 117–118)
→ **1.0.0 (Stable)** at Phase 119. The honest label is now 1.0.0, and the
Phase 119 language-QA final report (`docs/audit/
PHASE-119-LANGUAGE-QA-FINAL-REPORT.md`) documents the classification
(Stable Core / Experimental / Planned / Known Limitation), the final root
inventory, and the READY FOR 119A verdict. `VERSION` = `1.0.0`.
Also completed: **119 — Language QA / Public Repository Finalization &
Karkain 1.0.0 Stable Release Preparation** (verdict **READY FOR 119A**;
cleanup of superseded material — committed generated `compiler/*.c`,
stale `scripts/{build,package,release}.*`, legacy `std/` stubs,
`pkg/stdlib/*.go` placeholders, prior-phase `src/*.kark`+`src/main.rs`
prototypes, 24 loose legacy `examples/*.kark` [kept `app.kark`, referenced
by CLI/pm tests], `docs/ROADMAP-PRODUCTION.md`; untracked debris removed
[bin/, temp/, docs/build/, root exes]; collateral updates [root-example
paths in `cmd/karkain/main.go` help, `ci.yml` release-notes.html path,
`pkg/pm/manager.go` `findStdlib` stdlib-only, SPEC lines 33/510, 5 docs
citing `pkg/stdlib` reworded]; unified **v1.0.0 / Stable Build** identity
across `VERSION` (authoritative), Go CLI + kcc banners, generated headers,
`src/compiler`, scripts, issue templates, docs (README/Beta-1 label flips,
release notes rewrite, compatible status/scope/index/installation/
first-project/stable-api pages; historical beta/rc/developer-preview/
migration-beta1 pages kept with current-status pointers); master QA gate
`scripts/qa/run-full-qa.ps1` + `docs/release/KARKAIN-1.0-{CHECKLIST,
QA-PLAN,RELEASE-NOTES}.md`; QA battery measured and green — units (all
non-cli packages), phase-88, phase-114 GoEngine 49/49 + KCCParity 49/49
byte-identical, phases 115/116/117/118 gates, conformance 59/59, probes
11/11, verify-examples 49/0/5, Sphinx html `-W`+linkcheck `-W` 0 warnings,
beta-fresh-checkout, install/verify-install, rc-journey 11/11,
`go build`/`go vet` green; the two documented ~4GB-host environmental
classes re-proven non-regressions — bootstrap stage-2 SEGFAULT reproduced
identically on pristine HEAD worktree 1017068, combined-CLI-gate OOM crash
with every constituent gate passing individually; **NO tag/release cut**
(owner-only, listed as Planned in `installation.rst` honestly).)
Also completed: **120 — GA Envelope + Compiler Independence / KIR v1 text
emitter** (verdict **COMPLETE**; GA/public-material envelope — LICENSE,
AUTHORS, CODE_OF_CONDUCT, `.github/workflows/ci.yml` Phase-120 steps, README
export-permissions/contributing sections, Sphinx conf.py copyright/GA
metadata, developer-preview/installation docs [binaries still listed Planned
honestly], owner attribution, validated by `pkg/cli/phase120_ga_envelope_test.go`;
compiler-owned intermediate representation: **KIR v1 text** — a deterministic,
line-oriented, depth-indented rendering of the parsed AST emitted by
`kirEmit` + 5 accessor helpers in `src/compiler/kir.kark` (the first compiler
component written ENTIRELY in Karkain and owned by the self-hosted kcc;
parser-agnostic S-expression forms, raw string-token echoes; `fileBaseName`
header so output is path-location-independent — byte-identical across temp
sandbox runs), exposed by `kcc kir` (dispatch in `src/compiler/main.kark`) and
the CLI `karkain kir` (`pkg/cli/kir.go` KCCKirCommand — Go side only routes:
syntax preflight, assembly, dispatch; NO Go KIR emitter, no fallback);
space-form `print x` (kcc-parity) now accepted by the Go parser
(`parsePrint` optional parens in `pkg/parser/parser.go`) so the Go preflight no
longer rejects KIR-renderable programs; gates `pkg/cli/phase120_kir_test.go`
(EmitterEndToEnd markers, ByteDeterminism, SpaceFormPrintParity, SelfHosting —
kcc renders kir.kark itself, ExampleCoverage — `examples/self-hosting/kir/
main.kark` prints `15/20/1/15` identically on both engines, ExitCodeContract),
plus `src/compiler/main.kark` `dirName`/`baseName`/`endsWith` user helpers
(later WIP-removed); regressions green: all unit suites, CLI phase 114/115/116/
117/118/119 gates, conformance 59/59, probes 11/11, verify-examples 49/0/5,
Sphinx html `-W` + linkcheck `-W`, `go vet`, `go build`. Known limitation
(document, NOT a defect): kcc-per-file KIR emission assembles the whole
`src/compiler` tree (~6399 KIR lines, ~66–95s on the 4GB host) — pre-existing
Phase-120 emitter cost, gates sized accordingly. Reports:
`docs/audit/PHASE-120-KIR-FINAL-REPORT.md`.)
Also completed: **121 — Compiler Independence Foundation** (verdict
**COMPLETE**; plan-driven — mandatory BASELINE report
`docs/audit/PHASE-121-BASELINE-COMPILER-INDEPENDENCE.md`, ONE target chosen:
**Target E** — KIR becomes an engine-internal invariant rather than a CLI-only
artifact; only existing `.kark` extended, no second compiler architecture.
Implementation: `kirVerify` + 4 helpers (`kirIndentCount`, `kirIsDigits`,
`kirIsStructureLine`, `kirHasLineNo` [last-` line: `-occurrence scan so
expression-embedded match-arm markers can't confuse the suffix check]) in
`src/compiler/kir.kark` verify the KIR v1 structural contract — exact `KIR v1`
header, basename `source:` line, two-space indentation per level, monotone
+1 nesting, and ` line: <decimal>` statement suffixes exempting bare `block`
introducers and `stmt <type>` fallbacks — written in Karkain with only
builtins/user helpers (checked by the Phase 99 self-hosted checker, zero Go);
`checkFile` runs it on the DEFAULT kcc check path after the Phase 99 type
checker — silent on success, `error[K121]` + no `[ok]` + exit 3 on drift;
new `verifykir` kcc command + `verifyFile` (`[ok] kir text: N lines` +
`[ok] kir verify: N lines ok`); CLI `karkain kir --verify <file>` via new
`KCCKirVerifyCommand` in `pkg/cli/kir.go` + `--verify` flag routing/rejection
in `cmd/karkain/main.go`; gate `pkg/cli/phase121_compiler_independence_test.go`
(VerifyCommand + count agreement + determinism, CompilerSelfVerify [kir.kark
self-verify = 6399 lines + default check of full compiler assembly through the
checkFile hook], DefaultCheckInvariant, VerifierPresence, ExitCodeContract);
deleted the orphaned `pkg/cli/phase121_module_resolution_test.go` (guarded the
rejected hard-coded WIP `resolveModulePath`/`replaceDots`/
`loadSourceWithModules`/`extractImports`/`startsWith`). Go dependency
classification final: KEEP (CLI routing, main.go contract), BRIDGE
(`kccAssembleSource`/module resolution stays Go — the documented next
bottleneck), REMOVE-only-for-IR (no Go KIR). Self-hosting Q4 flipped
NO→YES (compiler emits AND verifies its own IR on the default path). Docs:
`kir.rst` (interface + "Structural verification" section + boundaries),
`docs/inventory/compiler-dependencies.json` (`kirVerify`, `structural_rules`,
engine-invariant status). Regressions green: Phase 121 gate 164.3s, Phase 120
85.8s, Phase 99/117/118 204.7s (incl. CompilerSourcesTypeCheck 71.5s), Phase
114 497.2s, conformance+probes 132.5s, phases 115/116, verify-examples
49/0/5, all pkg suites, `pkg/codegen` (incl. carried-over correctness-sweep
gate `phase121_correctness_test.go`), `go vet`, `go build`. NUMBERING
RECONCILIATION: the untracked draft `ROADMAP-PLAN.md` numbered 120=GA envelope,
121=correctness sweep; the driving plan doc names 120=GA+KIR emitter and
121=Compiler Independence Foundation — the correction-sweep (closures/`fn`,
`alloc(T,n)`/`free` hardening) is retained as carried-over hardening under its
own green gate. `ROADMAP.md` remains a stale pre-50 planning doc (encoding-
corrupted); AGENTS.md + audit reports are the authoritative completion record.)
Also completed: **122 — Compiler Pipeline Ownership** (verdict **COMPLETE**;
plan-driven — mandatory BASELINE `docs/audit/
PHASE-122-BASELINE-COMPILER-PIPELINE-OWNERSHIP.md`; the kcc production CLI
path had NO self-hosted input composition — Go `kccAssembleSource`/
`resolveSourcesRun` composed the compiler's input text, so Phase 122 moves
**flat** project assembly (no `karkain.toml`, every import `std.*` or sibling
file/dir) INTO the compiler: `src/compiler/main.kark` gains `assembleProject`
(module `import <name>` declared on a source line with `import std.x` /
`import math` — resolved via `moduleImportNames`, `resolveStdlibModule`,
`resolveUserModule`, `siblingContent` [sorted, excludes the root and any
sibling declaring its own `func main(`], `moduleDirSource` [dir-of-files then
single-file fallback], `stripModuleImports` [preserves blank lines → exact
line numbers; C import blocks untouched], `collectKarkFiles`/`sourceLines`/
`stripLineEnd`/`importNameOf` CRLF-robust, no new builtins) and every driver
entry — check/build/run/kir/verifykir — now compiles through it (lines
116/170/196/224/253). **Defect root-caused and fixed**: stdlib discovery was a
blind walk-up that adopted the leftover demo tree `examples/stdlib/collections`
(Phase-109 demo with its own `func main`) shadowing the real repo `stdlib`
(breaking `examples/stdlib_v2` on flat paths); `findStdlibRoot` is now
MARKER-GATED — a candidate stdlib root must carry the canonical `std.string`
module, and the sandbox `<rootDir>/lib` is checked first. Go BRIDGE (kept
deliberately): `kccStageInput`/`flatAssemblyEligible`/`findKarkainStdlib`/
`kccMirrorFlat` in `pkg/cli/kcc_engine.go` mirror flat projects into a temp
sandbox (root + siblings + `lib/` copy of the real stdlib tree) so kcc
assembles alone; manifest/workspace/PM and transitive non-local assemblies
keep Go `kccAssembleSource` (documented next bottleneck); `kccTargetPreflight`
(NPU) unchanged. Gate `pkg/cli/phase122_pipeline_ownership_test.go` (7
subtests — PASS 191.0s): CompilerSelfCheck (default kcc `check` of the
compiler's own tree via assembleProject, 94.7s), KIRContinuity (`kir --verify`
of `kir.kark` still exactly 6399 lines + 6399 verified), ModuleSystem
(`examples/module_system` 42/9 + sibling-join KIR ordering + byte-determinism),
StdlibV2 (`examples/stdlib_v2` four `std.*` imports byte-identical golden to
the Phase 109 Go-engine run + KIR has the real `collections` module + one main),
StdlibShadowMarker (regression: fake local `stdlib/` with its own `func main`
is never adopted — direct kcc AND CLI print `7`, never `SHADOW-BAD`/`999`),
MissingModuleRejected (`import std.nope` → CLI exit non-zero naming `nope`/
`not found`, never `[ok]`; direct kcc prints `error[K122]`), WiringPresence
(guards the 6 Karkain helpers + `kccStageInput`/`flatAssemblyEligible`/
`findKarkainStdlib`/`kccMirrorFlat` + kir.go staging). Negatives: kcc itself
always exits 0 — CLI maps `[ok]`-less output to `ExitCompile(3)` and pre-empts
unresolvable modules at the Go legacy layer (exit 1). Regressions green:
Phase 122/121/120 gates, Phase 119/118/117/116/115 + `TestPhase120_GaEnvelope`,
Phase 114 corpus (GoEngine+KCCParity goldens), conformance 59/59 + probes
11/11, phases 111/110/105/106/107/103/102(foundation both engines)/100/101/99/
98/97/96/95 + non-phase CLI unit tests (389.6s), all non-CLI pkg suites,
`go vet`, `go build`. Pre-existing failures re-proven at pristine HEAD
(477f448) — documented, NOT regressions, NOT modified: legacy Phase 88–90
`build --target c23`-writes-`.c`-beside-source tests (kcc-default era Phase 97
moved non-compile-only builds to sandbox `*.c23`; pass only under
`KARKAIN_ENGINE=go`) and the bootstrap Stage-2 SEGFAULT (`TestBootstrap_
Stage2SelfHosting`/`BitwiseIdentity`, exit 0xc0000005 — documented ~4GB-host
kcc-OOM class; Stage-1 GO-engine transpile succeeds). Docs: final evidence
report `docs/audit/PHASE-122-COMPILER-PIPELINE-OWNERSHIP-FINAL-EVIDENCE-REPORT.md`,
`docs/inventory/compiler-dependencies.json` (new `assembly` component,
flat-path ownership, Karkain-owned status).)
Also completed: **123 — Language Core Completion / Enum ADT Parity** (verdict
**COMPLETE**; enums and `match` now byte-identical on both engines with checker
validation. Root-cause fixes in `src/compiler/*.kark`: (1) statement-position
`match` is wrapped by `parseBlock`'s else branch into `ExprStmt(Match(...))`,
so `checkStmt`'s Match branch never fired and match arms were never type-checked
— `checkExpr` now has a `Match` case (mirrors the checkStmt branch: validates
`matchValue`, enum-variant arms → `error[K106]`/`error[K113]`, walks arm pattern
values + bodies); (2) the checker dispatched on node type `"Dot"` but
`getNodeType(NODE_DOT)` returns `"Member"` — fixed, so `MissingKind.Purple` in an
expression now raises `error[K102] undefined identifier 'MissingKind'` on kcc
(matching Go's K002; closes the previously-documented member-access gap);
`error[K113] unknown enum variant 'Color.Purple' in match arm` and
`error[K106] use of undefined enum type` now fire in BOTH match arms and
expressions. Parity: payload destructuring `Shape.Circle(r) =>` rejected
identically on both parsers (`expected '=>' in match arm, got '('`); program
goldens byte-identical Go↔kcc (13_enums `1/1/100/200/300/0`, 14_adt_match
`10/20/30/1`); documented intentional strictness (kcc rejects unknown enum
variant/enum at check time K113/K106, Go check defers to C compile — both
reject). Match-arm **bodies** remain unchecked on both engines (parity; e.g.
`_ => 2 + nope` passes check, fails at C compile on both). New permanent
corpus: `examples/01-fundamentals/13_enums.kark` + `14_adt_match.kark` (pinned
in Phase 114 gate, 49→51), `conformance/012_enums_test.kark` (5 tests, passes
both engines), negative fixtures `examples/type_errors/err15_unknown_enum_
variant_match` (K113) / `err16_undefined_enum_match_arm` (K106) / `err17_
undefined_enum_expr` (K102 — both engines resolve dotted base) / `err18_unknown_
enum_variant_expr` (K113); gate `pkg/cli/phase123_cli_test.go` (3 subtests:
EnumMatchChecker positive+negative, MatchArmParseErrorParity — drives the real
binary with CombinedOutput because Go-engine and Phase 105 preflight diagnostics
render to stderr via `renderDiagnostics` at `pkg/cli/check.go:106`, both engines
route parse errors through the Go-side kcc preflight, EnumVariantExpressionKIR).
SPEC.md: Enum row status now ✓, §3.5 Match documents `EnumName.Variant` tag-only
patterns + `=>` requirement + K106/K113, capability summary gains an Enums row,
Known-Gaps enum-payload row now Phase 123 (payload recorded but semantically
dropped; no payload destructuring). Example counts updated 50→52 in README.md,
`examples/EXAMPLES.md` (fundamentals 12→14, total 49+1 test-mode+2 experimental
+4 planned-dirs), `docs/source/examples/index.rst` (52 files), category README
determinism note (both-engine match parity now). `go vet ./pkg/cli/` clean; all
three Phase 123 subtests PASS; Phase 99 gate still green after checker changes
(123.3s); `kcc check src/compiler/main.kark` → `[ok]`. Write tool / PowerShell
`Set-Content -Encoding UTF8` write a UTF-8 BOM (`EF BB BF`) that the Go lexer
rejects — test fixtures must be BOM-stripped. Reports:
`docs/audit/PHASE-123-ENUM-ADT-PARITY-FINAL-REPORT.md`.)

Also completed: **126 — Standard-Library Numerics Module (std.numerics) + both-engine corpus 59/59 byte-identical**.
Module: `stdlib/numerics/numerics.kark` (~520 lines, 40 `numerics_*` funcs, canonical per-dimension print). Example: `examples/09-ai/03_numerics_forward.kark` pinned with 15-line golden; Phase 114 gate 59/59 both engines PASS (Go 255.1s, kcc 433.2s). README/EXAMPLES counts updated 52→59. Generated debris cleaned.

Also completed: **124 — Compute Targets: GPU / NPU / Quantum Model** (verdict **COMPLETE** — previously unrecorded in AGENTS.md; `karkain target` exposes a Phase 124 experimental compute-target catalog alongside the host/target listing: `cpu`, `simd`, `wasm32-wasi`, `gpu-experimental`, `npu-experimental`, `quantum-experimental`, with per-target capability views (Family / Maturity / Memory model / Capabilities / KIR classes / Tensor ops); unknown targets get a deterministic usage error (`generative-ai-9000` example); maturity levels: gpu `experimental` (host-device), npu `experimental` (device-only, synchronous single-invocation inference), quantum `research`; gate `pkg/cli/phase124_compute_test.go` (catalog, detail, CLI E2E) + CI "Run Phase 124 compute-target gate" step; commits `a5f762e` / `0234bb2`, docs page wiring included.)

Also completed: **127 — Bootstrap Memory Guard (low-RAM OOM/SEGFAULT class)** (implemented — verification pending on the ~4GB host; the Go toolchain itself OOMs below ~500 MB free/100% commit charge, see Verification in the report). `pkg/bootstrap` gains a dependency-free memory probe + guard: `CheckBootstrapMemory(stage)` runs at the top of `runCompileStage` for stages 2/3 ONLY (stage 1 = Go front end, always-working, unguarded), probing available RAM via `GlobalMemoryStatusEx` on Windows (stdlib syscall + unsafe, no cgo, no new dependency) and `MemAvailable` from `/proc/meminfo` on Linux; unsupported platforms pass through (guard disabled, no guessing). When available RAM < threshold it returns a clean `error[K127]` naming the stage and the MiB shortfall instead of letting the native self-hosted compiler exhaust the address space (the documented `0xc0000005` SEGFAULT class on ~4GB hosts). Default minimum 1.5 GiB; env override `KARKAIN_BOOTSTRAP_MIN_MEM` (plain bytes or K/M/G/KiB/MiB/GiB power-of-two suffix; `0` disables; invalid values reported, never swallowed). Deterministic unit tests `pkg/bootstrap/memcheck_test.go` (injected 512 MiB probe — host-RAM-independent: parseMemBytes cases + guard on/off + errInsufficientMemory errors.Is + no-probe pass-through). Analysis/housekeeping: 124-A (5-min subprocess timeout) and 124-C (CI `-p 1`) were ALREADY in place; `pkg/parser/parser.go` had been emptied (0 bytes) in the working tree alongside WIP `ClosureExpr` additions to `arena.go`/`ast.go`/`captures.go` — restored from HEAD (the additive AST changes compile against it); the untracked `fix_parser.py` chase after a `make(map[string)bool}` typo did nothing (typo does not exist). Reports: `docs/audit/PHASE-127-BOOTSTRAP-MEMORY-GUARD.md`, `docs/audit/PHASE-127-POST-GA-ROADMAP.md`.)

Also completed: **128 — Release 1.0.0 Cut & Distribution preparation** (verdict
**COMPLETE — PREPARATION; the tag-cut ceremony itself is owner-only**).
Audit findings: tag `v1.0.0` EXISTS on origin but points at `f23c024`
(2026-09-13) which is **behind current main** (`9dfdc76`, Phase 126, 2026-09-18)
— Phases 125A/126/127 are not on the tag; **no GitHub Release exists** (page
shows only legacy "Phase 17 COMPLETED (v0.14.0)"); version identity is already
unified at 1.0.0 across `VERSION`, Go CLI banner, kcc banner and every
generated-C/QIR/QASM header (grep-verified; no stale `0.117.0`/`Beta 1 Build`
outside historical pages/tests). Deliverables: `docs/release/KARKAIN-1.0-RELEASE-NOTES.md`
rewritten to the real 1.0.0 story (59-golden corpus, stdlib now
`std.string/collections/io/encoding/crypto/testing/numerics/net/http/db`, KIR +
compiler-pipeline ownership, enum/match parity, closures honestly
codegen-deferred, GPU/NPU/quantum + registry + container Planned);
`docs/source/release-notes.rst` refreshed (59 pin, shipped stdlib/numerics/net/
db/http, self-hosted+KIR rows, corrected known-gaps — net/db/http no longer
"Planned"); `docs/source/getting-started/installation.rst` release-ready
(13-archive table + `checksums.txt` SHA-256 verify commands for bash and
PowerShell + a `:planned:` release-pending note to flip at cut);
`docs/release/KARKAIN-1.0-CHECKLIST.md` gained section 0 (release state audit)
and a 6-step owner runbook (commit/merge/push → **re-point the unreleased
`v1.0.0` tag** to current main via `git tag -f` + force-push → CI release job →
post-publish verify with `scripts/verify-rc-journey.ps1`/`verify-install.ps1`
against the shipped binary → flip the docs marker → announce);
`docs/source/development/roadmap.rst` extended 119→127 + GA-1/2/3 future with
pointer to `GENERAL-AVAILABILITY-ROADMAP.md` (dropped the now-wrong
"networking/databases/web Planned" list). Gate: existing Phase 118/119 gates +
owner ceremony. Verification note: doc-only changes this phase; full build
deferred to the post-cut QA pass.)

Also completed: **129 — 4GB Bootstrap Battle** (verdict **COMPLETE** —
documentation + hardening shipped; live-host stage-2/3 verification pending,
see report). Deliverables: (1) **progress heartbeat** — `startProgress`
(45 s liveness ticker, self-terminating on context cancellation) wraps every
`runCmd`/`runCmdOutput` in `pkg/bootstrap/bootstrap.go` (stage-1 `go build`,
all three transpile steps, gcc links) with child-derived labels, so the 2–3
minute transpiles (Phase 99 raised the timeout 2→5 min for exactly this) read
as liveness reports instead of a silent "hang"; (2) **CI memory cap** —
`.github/workflows/ci.yml` test job exports `GOMEMLIMIT: 8GiB` job-wide on top
of the existing Phase-107 `-p 1` sequential-package fix; (3) **Windows 11 4GB
memory guidance** in the report — fixed 16 GB pagefile steps (AutomatedManagedPagefile=false
+ `PagingFiles` 'C:\pagefile.sys 16384 16384'), hog list (MsMpEng ~420 MB,
browser/editor sessions), isolation rule (full-tree `go test ./pkg/...`
OOM-mixes on 4GB; every gate passes isolated), status commands
(`TotalVisibleMemorySize`/`FreePhysicalMemory`/`Win32_PageFileUsage`);
(4) **kcc build RSS measurement plan** — PowerShell 1 s poll of
`karkain-compiler1/kcc/cc1/gcc` WorkingSet64, target stage-2/3 total peak RSS
≤ 2.5 GB, levers documented (GOGC, C TU splitting, guard threshold); table
open for the owner to fill. Static checks: `gofmt -e` clean on all
`pkg/bootstrap` files (the `gofmt -l` flags are the repo-wide CRLF artifact,
verified identical for committed files like `args_test.go`). **Live
verification (2026-09-19, memory transiently freed to 0.6 GB):** go vet clean;
memcheck 3/3 PASS; TestArgs_ + TestBootstrap_Stage1Compilation 7/7 PASS
(stage-1 transpile+gcc 18.7 s; heartbeat wiring harmless);
TestBootstrap_Stage2SelfHosting aborts with the **clean `error[K127]`** (642
MiB available < 1536 MiB required) — the historical `0xc0000005` SEGFAULT class
is now an actionable diagnostic on this host; stage-2 success on a ≥1.5 GiB-free
host remains the open item (page-file guidance in the report). Report:
`docs/audit/PHASE-129-4GB-BOOTSTRAP-BATTLE.md`.)
Also completed: **130 — Closures / fn Values: Capture-Mutation Completion**
(verdict **COMPLETE**; GA-2 milestone. Go↔kcc capture MUTATION validated and
byte-identical, corpus seeded, two happy boundaries root-caused and documented.
Corpus: `examples/closures/00_capture_mutation.kark` (a closure whose body
ASSIGNS to a captured `var`: C emits the pointer alias
`#define counter (*_env->karkain_cap_counter)`, the assignment writes THROUGH
the alias `counter = binary_op(counter, "+", make_int(1))`, binding site wires
`_e.karkain_cap_counter = &counter`; enclosing scope sees every increment —
golden `1/2/2/3/3`, **byte-identical on both engines verified live**) and
`examples/closures/01_nested.kark` (typed lambdas `fn(a int) int`, nested inner
captures base through the outer env pointer + outer local plain address,
invoked twice in one expression — golden `32/28`, **kcc leg genuinely ran this
host and passed**, not skipped). Root-caused boundaries (documented, NOT
defects, both from the same root cause — closures desugar to plain functions
with no first-class Value cell): (1) **no first-class function values** —
calls through an expression (`ops[0](5)`) are rejected at parse with K001
`unexpected token ')'` (pinned by `TestPhase130_FirstClassBoundary`), no
`func(T) R` type syntax; (2) **a closure variable cannot be free-captured by
another closure** — `let twice = fn... { ... apply(...) ... }` passes `check`
on both engines but fails at C compile because the env init emits `&apply` for
a name with no C declaration, identically on both engines (parity preserved;
pinned by `TestPhase130_ClosureVarCaptureBoundary`). Gates: new
`pkg/codegen/phase130_closures_test.go` (capture-mutation write-through +
nested pointer-chain markers) and `pkg/cli/phase130_closures_test.go` (Go
goldens, kcc goldens — skip-with-note when the Phase 127 `error[K127]`
low-RAM guard fires, FirstClassBoundary, ClosureVarCaptureBoundary; the CLI is
built ONCE via `sync.Once` into a persistent temp dir so three subtests do not
each spawn a go-build/gcc pipeline on the ~4GB host — the documented Phase 127
OOM class). Regressions green: `go vet` + `gofmt` on both gates, `pkg/codegen`
`TestPhase121_Capture*` + `TestPhase130*`, `pkg/parser` capture/lambda tests;
NO compiler/source changes this phase (fixtures + gates + docs only), so the
Phase 114 59-golden corpus is untouched by construction (`examples/closures/`
is a sibling category, not in the 15-category map; parity asserted by the
dedicated Phase 130 gate). Host notes: session hit the documented ~4GB classes
twice (Go toolchain OOM mid-test: `go: error obtaining buildID for go tool
compile: exit status 2`; gate passes consistently under `GOMEMLIMIT=2GiB`, and
in this session the host had memory so the kcc leg ran for real). Report:
`docs/audit/PHASE-130-FINAL-REPORT.md`.)
Also completed: **131 — Standard Library v3 + GA API Freeze** (verdict
**COMPLETE**; plan-driven per GA-2 milestone in GENERAL-AVAILABILITY-ROADMAP.md.
API freeze pass on all stdlib modules (10 modules frozen: string, collections, io,
encoding, crypto, testing, numerics, net, http, db); missing-dep cleanups verified
(both-engine byte-identical compilation for Phase 109/125A/126 modules); SemVer
policy documentation created (`docs/source/development/semver-policy.rst` —
comprehensive versioning and deprecation policy); deprecation mechanism
documented (policy infrastructure ready for future `@deprecated` attribute);
stable-api.rst updated (extended with Phase 125A/126 modules); Phase 131 gate
`pkg/cli/phase131_stdlib_api_freeze_test.go` (5 subtests: API freeze verification,
both-engine parity, SemVer policy documentation, deprecation mechanism, stable
API consistency — PASS 34.9s). Documentation additions: 4 new stdlib module docs
(`docs/source/stdlib/{numerics,net,http,db}.rst`), 1 new SemVer policy doc,
3 modified docs (stable-api.rst, stdlib/index.rst, feature-freeze.rst). Regressions
green: Phase 109 stdlib gate (68.8s), go vet clean, go build clean. GA-2 milestone
progress: API freeze foundation established, enabling future GA-2 phases (132–135).
Report: `docs/audit/PHASE-131-STDLIB-API-FREEZE-FINAL-EVIDENCE-REPORT.md`.)

Also completed: **131 — Reproducible Self-Host Gate** (verdict **COMPLETE**;
3/3 PASS 38.5s: stage-1 byte-reproducible across CWDs SHA `0c01de43f796b153`,
intentional-tamper divergence detected `0c01de43…` vs `0f677bd7…`, K127 guard
fires honestly; two vacuity defects root-caused and fixed — `binPath`+
`exeName` double-suffix stat and untranspilable `data[1]` tamper + missing
sibling staging. Gate `pkg/bootstrap/phase131_repro_test.go`.)
Also completed: **132 — Standard Library Freeze + GA API Freeze** (verdict
**COMPLETE**; GA-2 first step. Renumbered from the draft "131" strand by owner
decision — shipped 131 is the repro gate above. All 10 stdlib modules frozen
with docs pages + `stable-api.rst` entries; parity rewritten from a wordy
default-engine smoke check to 9 golden cases asserted byte-exact on Go AND kcc
(kcc leg ran live, 46.7s, no skip); SemVer policy + deprecation contract gated
precisely (`@deprecated` attribute honestly stays Planned, not claimed);
`semver-policy.rst` toctree-wired; Sphinx `-W` clean-room green; Phase 114
corpus 59→60 pinned (`03_mlp_forward` dead undefined call removed, golden
`0/0/0/0/1/3` both engines). Gate `pkg/cli/phase132_stdlib_freeze_test.go`
6/6 PASS 92.7s. Report: `docs/audit/PHASE-132-STDLIB-FREEZE-FINAL-REPORT.md`.)
Also completed: **133 — First-Class `fn` Values** (verdict **COMPLETE**;
GA-2 owner-priority track. Closures flow (params, arrays, returns) and invoke
through values, byte-identical on both engines. New `IndirectCallExpr` (Go) /
node 96 `IndirectCall` (kcc); `TYPE_FUNC` cells `{canonical wrapper, heap
env}` + `karkain_call_fn` dispatch (non-function/arity → file:line runtime
errors); per-binding heap envs + cell dispatch for direct calls (except
self-reference) so rebinding/recursion stay correct (countdown golden `300`);
captures stay by-ref, and returning a capturing closure is rejected at check
(Go `error[K002]` / kcc `error[K114]`, exit 3). Corpus `examples/closures/
02_higher_order` (`11/22/6`), `03_array_call` (`15/10/20`), `04_factory`
(`101/102/21/21/21`), `05_recursion` (`300`). Root-caused along the way:
kcc node-id 39 collision, checker UAF segfault (alias-then-realloc-then-
restore), dead `"Binary"`/`"Unary"` tag strings (incl. a struct-field K102
cascade), wrapper use-before-def, prescan misses. Gates: new `pkg/cli/
phase133_closures_test.go` 6/6 (Go+kcc goldens live, check-clean, escape
rejection, pure factory, runtime negatives); Phase 130 boundaries retired to
promotion guards; K114 in `explain`; KIR pin 6910→7416. Full regression
green: every `pkg/...` suite, all CLI phase gates, conformance 59/59,
probes, `go vet`, `go build`. `func(T) R`, capture snapshots, WASM
indirect calls stay Planned. Report: `docs/audit/
PHASE-133-FIRSTCLASS-FN-FINAL-REPORT.md`.)

Also completed: **134 — Incremental Compilation v2** (verdict **COMPLETE**;
GA-2 infra track. Phase 105's whole-assembly cache upgraded to per-module
translation units: shared runtime TU (`karkain_runtime.h/.c`, internal
linkage + 9 extern shared globals, best-effort PCH) + one TU per source
module by top-level function ownership (duplicates already K107, exact
attribution) + content-keyed cached objects, linked together; manifest v2
(`RuntimeKey` = compiler key + flags + header text, self-invalidating;
`RuntimeObj`, per-module `Objects`); atomic multi-artifact `StoreArtifacts`;
monolith factored into reusable `prescanTables`/`emitSharedDecls`/
`emitFuncBodies(only)` with zero monolith behavior change; `buildSplitFlow`
falls back to v1 for non-gcc toolchains, concurrency/profiling programs and
native-link (exactly 137's work list). Gate `pkg/cli/
phase134_incremental_v2_test.go` 5/5 (naming/keying/store/round-trip +
emission structure via column-zero def lines + E2E: phase105 golden
`41/42/Hello karkain`, manifest v2 + runtime.o + 3 objects, no-op `3 reused`
in 79ms beating the ≤100ms target, body-only leaf edit → golden with exactly
`1 compiled`, `Clear` → full rebuild). Regressions green: `go build`,
`go vet`, `pkg/compiler` suite, Phase 105 E2E on the same split-flow code.
Report: `docs/audit/PHASE-134-INCREMENTAL-V2-FINAL-REPORT.md`.)

Also completed: **135 — Local Registry MVP** (verdict **COMPLETE
(local-only)**; GA-2 infra track, no network/daemon/database. Directory
registry `registry.json` + `packages/<name>/<version>/{manifest,source/,
sha256}` + `index/<name>` JSON; `ValidatePackageName` rejects
empty/separators/traversal/absolute/non-`[A-Za-z0-9._-]` with the path kept
under root; semver via existing `ParseVersion`/`LatestSatisfying`; immutable
versions (duplicate refused, contents intact); `FetchLocal` digest-verified;
single selector `--registry <dir>` > dep URL > `KARKAIN_REGISTRY` (empty is an
actionable error, http honestly refused local-only; explicit http refs keep
the pre-135 remote flow byte-identical). CLI: `pkg registry init <dir>`,
`--registry` on `add` (recorded in manifest)/`fetch`/`update`/`publish`
(local, no login); `import <dep>` resolves cached registry dirs through
existing `DependencySources` assembly. Gates: `pkg/pm/local_registry_test.go`
9/9 + `pkg/cli/phase135_local_registry_test.go` 2/2 (E2E publishes
`superhello@0.1.0`, consumer `run` prints `Hello karkain` through the real
binary+pipeline; negatives missing/duplicate/traversal/mismatch; temp-dir
isolation, child-only env). Regressions green: `go build ./...`,
`go vet ./...`, `pkg/pm` full, Phase 134 gate 5/5, package CLI E2E, Sphinx
`-W`. Report: `docs/audit/PHASE-135-LOCAL-REGISTRY-FINAL-REPORT.md`.)

Also completed: **136 — LSP v2 (Semantic IDE Experience)** (verdict
**COMPLETE**; GA-2 tooling track. Server grew from diagnostics-only to
semantic editing: lexer-driven `textDocument/semanticTokens/full`
(new `pkg/lsp/semantic.go` — gap-recovered comments, UTF-16 cols, delta
encoding), queryable scope model (new `pkg/lsp/scope.go` — globals, params,
brace-matched block lets, struct/enum members, annotation-then-inference
types), deterministic definition resolver (new `pkg/lsp/definition.go` —
same-doc lexical, struct/enum member, module files via sorted open docs +
disk siblings + declared deps, bare imports, null on unknown), real symbol
ranges for all 12 decl kinds + new enum coverage (replacing line-0
placeholders), scoped completion with member completion (prefix filters
everything, keywords never after dot), server version 0.18.0→1.0.0,
VS Code LanguageClient bootstrap (`karkain lsp` stdio, guarded require) +
declared `vscode-languageclient` dep. Fixed en route: unfiltered symbol
append, map-order cross-doc nondeterminism (global search deleted), STRING
span/Col quirks, function scope ends (next-decl→brace-matched). Deliberate:
no `pkg/sema` dep (no query API there), no visibility enforcement on jumps,
no dep-model cross-request cache. Gates: `pkg/lsp` 30/30 (11 old + 19 new:
goldens, exact spans, shadowing, typed/member hover, cross-file + disk +
25× no-leak definition, completion filtering/members/broken-file),
`pkg/cli` stdio E2E through the real binary (capabilities, diagnostics
push, tokens/hover/definition/completion, exit 0) + 3/3 extension tests
(incl. client wiring); `go build`/`go vet` full tree, Sphinx `-W`, untouched
compiler suites by construction. Report:
`docs/audit/PHASE-136-LSP-V2-FINAL-REPORT.md`.)
Also completed: **137 — Concurrency Parity** (verdict **COMPLETE**; GA-2
infra track. kcc engine gains full concurrency support with byte-identical
output to Go engine — closes the post-107 boundary. Parser changes
(`src/compiler/parser.kark`): `parseSpawnExpr`, `parseChRecv`, `parseKeywordCall`
for channel/actor, `parseWithState` for diagnostic preservation, send-as-operator
enforcement. AST changes (`src/compiler/ast.kark`): `NODE_SPAWN`/`NODE_RECEIVE`
with accessors. Checker changes (`src/compiler/checker.kark`): 10 concurrency
builtins in `isCheckerBuiltin`, Spawn/Receive cases in `checkExpr`. Codegen
changes (`src/compiler/codegen.kark`): concurrency prescan
(`collectConcPrescan`), state slots (`concUses`, `concSpawnOrder`,
`concHandlerOrder`), runtime emission (`emitConcRuntime` via generated
`conc_runtime.kark`), wrappers (`emitConcWrappers`), Value glue
(`emitConcGlue`), builtin lowering (`emitConcCall`), expression lowering
(`emitConcSpawn`, `emitConcRecv`). KIR changes (`src/compiler/kir.kark`):
explicit render for spawn/receive (previously dropped to `_`). Sema changes
(`src/compiler/sema.kark`): 10 concurrency builtins in `isBuiltinFunc`.
Generated runtime (`src/compiler/conc_runtime.kark`): auto-generated from
`runtime/concurrency/c/*` by `scripts/gen-conc-runtime.ps1`, SHA-256 freshness
gate in `pkg/codegen/conc_kark_fresh_test.go`. CLI bridge
(`pkg/cli/kcc_engine.go`): gcc flag `-std=c99` → `-std=c2x` for C11 atomics.
Driver changes (`src/compiler/main.kark`): all entries use `parseWithState`,
compile commands use `-std=c2x`. Gates: `pkg/cli/phase137_concurrency_test.go`
(6 subtests: Go golden, kcc golden, byte parity, KIR rendering, checker parity,
negative cases — byte-identical `144\n10\n20\n30\n0\n6\n` output on both
engines for `examples/concurrency/pipeline/main.kark`), Phase 107 gates remain
green, freshness gate validates runtime generation. Example headers updated:
`examples/08-concurrency/01_parallel_sum.kark` and `02_channel_ping.kark`
changed from Status Experimental/Engine go to Status Stable/Engine both.
Regressions green: Phase 107, 130, 133, 134, 135, 136 gates, full
`pkg/codegen`/`pkg/cli` suites, `go vet`, `go build`. Report:
`docs/audit/PHASE-137-CONCURRENCY-PARITY-FINAL-REPORT.md`.)

Also completed: **138 — Accelerator Kernel Surface v1 (GPU/NPU)** (verdict
**COMPLETE**; GA-3 first step. `@target(gpu)` kernel functions emit real WGSL
compute kernels from `pkg/backend/gpu` (no comment stubs) with a
**compile-only guarantee**: `karkain build --target gpu-*` produces artifacts
without hardware, SDK or driver, and the CPU reference backend stays the
correctness oracle. Unknown accelerator targets are rejected on BOTH engines
(the Phase 98 `@target` preflight extended); the Phase 78 NPU quantization
path is unchanged — only the authoring surface grew. Gate
`pkg/cli/phase138_gpu_test.go` (`TestPhase138`, isolated-CWD harness so
generated `.c` never lands in the package dir) + CI step "Run Phase 138
accelerator-kernel-surface gate". NOTE: no in-phase audit report file exists
for 138 — this record is retro-filled from the gate and the GA-3 plan
(`docs/audit/GENERAL-AVAILABILITY-ROADMAP.md` §6).)

Also completed: **139 — Cross-Compilation Expansion + WASM GC** (verdict
**COMPLETE**; GA-3 second step. `pkg/target/triple.go` gains `ArchRiscv64`
and `OSMacOS` (`darwin`/`macosx` normalize to `*-macos`); ABI rules enforce
riscv64 = Linux-only, macOS = x86_64/aarch64-only, gnu/msvc rejected on
macOS; `pkg/target/features.go` marks Mach-O + Apple ABI + clang-only
linking, 64-bit LE for riscv64, and extends `SupportedTargets` with
`aarch64-windows`, `riscv64-linux`, `x86_64-macos`, `aarch64-macos` (error
texts and `SupportedArchs/OSes` extended — foreign targets still fail
deterministically with the toolchain error, never a silent host fallback).
WASM component envelope + `karkain wit` MVP land here, plus a CI
cross-linker presence matrix that is informational only (never red). Gates:
`pkg/cli/phase139_cross_test.go` + `pkg/target`/`pkg/wit` unit suites. Report:
`docs/audit/PHASE-139-FINAL-REPORT.md`.)

Also completed: **140 — Debugger Integration** (verdict **COMPLETE**; GA-3
third step. New `pkg/cli/dbg.go` `DbgCommand`: `karkain dbg` stages the
source into a temp sandbox (so beside-source `.c` debris never touches user
code), runs the RunCommand gate prologue (syntax → borrow → semantic, same
codes), links a `-g` binary through the **Go engine** (kcc deferred — the
Phase 112 boundary), then walks it under gdb batch (`rbreak
^karkain_user_` + run + 10× `bt`/`continue`, deepest stack wins); frames
parse `#N [addr in] FUNC (...) [at FILE:LINE]`, demangle the
`karkain_user_` namespace and render as `karkain_dbg trace:` with numbered
frames. VS Code extension gains the debug command + `launch.json`/tasks
templates; validated by `pkg/cli/phase140_debug_test.go` +
`TestVSCodeExtension`. Boundaries: no lldb wiring on this host; no DAP
server (that is Phase 153). Report: `docs/audit/PHASE-140-FINAL-REPORT.md`.)

Also completed: **141 — Performance & Memory (compiler itself)** (verdict
**COMPLETE** — optimizer headline + allocation accuracy + measurements;
split-TU self-build stays future work with its lever documented. New
`pkg/ir/ssa/passes_simplify_cfg.go`: constant-branch → `jmp` plus
unreachable-block sweep (loop-safe BFS from entry) with 3 unit tests; the
optimizer now drives emitted C for the gated corpus, pinned by
`pkg/codegen/phase141_opt_test.go` (6-case corpus fold/cse/loop/dce/licm/
sroa, optimized-vs-legacy runtime parity goldens, fold pin `make_int(14)`,
DCE pin, byte-determinism twice, anti-bloat bound +2%). `prof` reports
Value-cell allocation counts. Measured RSS table recorded: kcc check
544.5 MB, `go build` 229.9 MB, gcc big-TU 484 MB — target ≤2.5 GB for the
full self-build; per-pass loop-soundness verdicts documented (Mem2Reg stays
unwired). Report: `docs/audit/PHASE-141-FINAL-REPORT.md`.)

Also completed: **142 — 1.1.0 Release** (verdict **COMPLETE (preparation)**;
GA-3 final step — everything up to the owner-only ceremony is done, gated and
rehearsed; no tag cut in-phase, matching the 1.0.0 precedent. Version
identity unified at **1.1.0** across `VERSION`, both Go banner sites, three
kcc banners, six kcc codegen headers, the Go quantum/QIR/QEC/QASM/OpenPulse/
DWARF headers and the LSP server; the pinning tests moved together
(88/90, 115 skeleton + DocTree, 118 RC identity, 119 identity + labels,
120 envelope, bootstrap args) while historical assertions stayed untouched;
kcc rebuilt so its banner matches, and the concurrency pipeline golden stayed
intact. `1.0.x` LTS branch created from `v1.0.0` and pushed; SECURITY gains
the LTS row. New `docs/release/KARKAIN-1.1-RELEASE-NOTES.md` (phases 132–141
deltas, compatibility statement — one behavior fix: K114 escape rejection —
honest limitations, verify ceremony); `release-notes.rst` restructured (1.1.0
on top, 1.0.0 demoted to historical); README/SPEC/status/cli/lsp/showcase/
issue-template/scripts swept; corpus recounted to **61 files in the 15
categories** (114 `.kark` total; 59 runnable incl. test-mode, 2 Stable, 1
Planned dir). Gate `pkg/cli/phase142_release_test.go` (identity on both
engines, emitter-header allowlist, changelog presence, LTS ref, host archive
rehearsal with SHA-256 → verify → `--version` from the extracted tree).
Report: `docs/audit/PHASE-142-FINAL-REPORT.md`.)

Also completed: **143 — Seed-Binary Bootstrap Closure (Go-free)** (verdict
**COMPLETE**; SOVEREIGNTY opener, gate + docs only — zero new production
paths. `pkg/bootstrap/phase143_seed_test.go`: `TestBootstrap_SeedClosure`
builds the seed via stage 1, scrubs the Go toolchain's directory from `PATH`
while asserting `go` is unresolvable and `gcc` intact, runs stages 2–3
go-less and asserts bitwise identity; `TestBootstrap_ScrubGoFromPath` pins
the separator-agnostic scrub logic without needing RAM or gcc (it caught a
real Windows bug during development: `filepath.Dir` mis-splits forward-slash
paths — fixed with a dual-style split). CI gains a dedicated (fast
self-skipping) closure step; `docs/self-hosted-compiler.md` gains the Seed
Closure section with the honest remaining boundaries (optional Go reference
toolchain; gcc linker until Phase 145/152). Dev host: the closure **skips
honestly** under the Phase-127 guard (`error[K127]`, ~100–600 MiB free <
1536 MiB required) — the guard working as designed. Report:
`docs/audit/PHASE-143-FINAL-REPORT.md`.)

Also completed: **144 — Toolchain Sovereignty (PM resolution in kcc)**
(verdict **COMPLETE**; SOVEREIGNTY second step. The self-hosted engine now
assembles manifest/workspace/registry/git dependencies itself:
`src/compiler/main.kark` gains a 16-function PM section (flat
`[dependencies]` parse with dev-deps excluded, lock version/rev lookup,
workspace-root discovery, `sanitizeCacheComponent`/`depCacheName`/
`normalizeSourceURL` mirrors, `depSourceDir` source switch, `depDirPaths`
single-pass join with main-skip, path-dedup and root-exclusion) prepended
upstream-first in `assembleProject` for both import and sibling shapes.
Unresolvable deps skip silently (Go parity); imported-but-missing modules
still raise `error[K122]`; no new error codes. The CLI mirrors the project
rather than composing its input (`kccMirrorProject` + `pmWorkspaceRoot`;
`kccStageInput` routes manifest projects to the mirror, flat/legacy paths
untouched; Go-engine assembly and kcc test injection unchanged). Two real
defects were caught by the project's own machinery during development:
`fileExists` is not a Go-resolver builtin (K002 → all existence checks
dropped by design instead of adding surface), and the sibling branch
**assigned instead of appended**, discarding dependency content (one `+`
fix, found by isolating the join in a kcc-run harness). Gate
`pkg/cli/phase144_pm_test.go`. Report:
`docs/audit/PHASE-144-FINAL-REPORT.md`.)

Also completed: **145 — Native Backend v1 (C-free)** (verdict **COMPLETE**;
SOVEREIGNTY / INDEPENDENCE C-front first step — the first machine code
Karkain has ever emitted without a C compiler. `pkg/native/emit.go`:
hand-encoded x86-64 (mov reg/reg/imm32/imm64/stack/disp8/disp32/SIB/mem8,
add/sub, imul, push/pop, xor-zero, neg, dec, cqo, div, test, near
call/jmp/jnz/jns with label + rel32 backpatch, ret, syscall, ModRM/SIB/REX)
with golden byte pins for every primitive; `pkg/native/elf.go`: static
ELF64-LE writer (single PT_LOAD, `_start`, `.text`+`.rodata`, no INTERP, no
libc) + structural `Parse` validator; lowering for straight-line ints,
string literals and user calls, `print` via raw `write`/`exit`; determinism
plus a 7-case K145 reject table. Slice 145C was gates/docs/regressions only —
**no CLI flag in 145** (package API + tests, mirroring `pkg/wasm`'s shape).
Execution on the Linux CI leg died instantly and deterministically
(`TestNativeHello` segfault, `TestNativeCalls` trap, all six bisect cases
zero output), so the phase closed under **quarantine**
(`docs/audit/PHASE-145-QUARANTINE.md`, flag `KARKAIN_NATIVE_EXEC`, per-case
`if: always()` bisect CI steps) — every non-execution gate stayed mandatory.
Report: `docs/audit/PHASE-145-FINAL-REPORT.md`.)

Also completed: **146 — Generics v1 (Go-engine, then kcc parity)** (verdict
**COMPLETE**; LANGUAGE opener after the 145 quarantine, delivered in three
commits. Contract: `func name[T,U](params)` and `type Name[T] struct {...}`
declarations; call sites use **explicit type args** with square brackets
(`f[int](args)`) because angle brackets collide with `<`/`>` in the
expression grammar; no inference in v1; constraints parse and store but are
unchecked (no trait/impl syntax exists to declare against). Because
`f[T](x)` is syntactically identical to index-then-call (`ops[idx](5)`,
Phase 133) and the parser has one token of lookahead, the design is
**optimistic parse + semantic demotion**: `IDENT[ident-list](args)` parses as
CallExpr+TypeArgs, and the sema monomorphize pass either instantiates and
rewrites to the specialized name or demotes back to
IndirectCall(IndexExpr), preserving Phase-133 behavior exactly (including
variable indices); unresolved callees stay K002. New **K115** for misuse.
Slice 146a wired `pkg/sema/generics.go` to function/struct call sites
(previously kernels only) and filled `GenericParams` in the parser; 146b
shipped the importable `std.generics` module (persistent `Stack[T]`/
`Queue[T]`, 12 functions) with goldens and a kcc boundary pin; 146c delivered
**kcc generics parity** (monomorphize pass, keyword type-arg gate, goldens;
plus a kcc index-then-brace fix in bare conditions and a `stable-api.rst`
list-table indent fix), refreshing the whole-tree KIR pin 8986 → 9574. Gates
`pkg/cli/phase146_generics_test.go`, `phase146b_generics_test.go`,
`phase146c_generics_test.go`. NOTE: no in-phase final report file exists for
146 — this record is composed from `docs/audit/PHASE-146-BASELINE.md` and the
146a/b/c commits.) Pass B supplement (2026-09-25, traceability + evidence):
slice commits `fdde0b9` (146a) / `8e6b62d` (146b) / `4d3d7a6` (146c) with
follow-up fixes `4be2d7c` (index-then-brace + stable-api indent) /
`736cea4` (KIR pin); gates measured green locally — 146 (7 tests) 13.6s,
146b (4 tests) 21.5s, 146c (10/10 incl. 265s compiler self-check) 313s,
full 146A–C legs 21 tests; 146c closure verdict **CLOSED — PASS WITH
ENVIRONMENT LIMITATION** (combined 120–145 sweep interrupted on the 4GB
host, not failed); index-then-brace root cause is Go parity with
`pkg/parser/parser.go:1902` (`!unparenthesizedIfCondition` guards both the
bracket and brace attempts — kcc guarded only the brace); KIR pin verified
deterministic 9574/9574 text/verify on repeat runs. 146D is baselined
separately (`docs/audit/PHASE-146D-BASELINE.md` — close-out only).
Also completed: **146D — Generics v1 Close-Out** (verdict **COMPLETE**;
consolidation gate `pkg/cli/phase146d_closeout_test.go`
(`TestPhase146D_Closeout`: GoTrack, FuncStructGoldensBoth, RejectionsBoth,
DemotionIdempotence, StdlibParity, SelfCheck — green in one invocation);
CI `Run Phase 146 generics gate` step (146/146B/146C/146D patterns);
`SPEC.md` §9 rewritten to the honest v1 surface (mojibake badges replaced,
`type Point[T] struct` real syntax, constraints parse-but-unchecked,
traits Planned) after live-syntax probes proved the old examples overclaimed
(constrained/annotated decls exit 3, `struct Vector[T]` exits 3);
`stable-api.rst` diagnostics range extended to K101–K115 (K114 escape +
K115 generics); new `docs/source/status/feature-matrix.rst` ledger wired
into the status toctree. No language change — docs, gates, and CI only.)

Also completed: **147 — Native Execution P1 Resolution** (verdict
**COMPLETE**; INDEPENDENCE C-front opener after the 145 quarantine — the
generated native binaries now execute on Linux CI and the quarantine is
lifted. Evidence first: new `TestNativeEvidenceDump`
(`pkg/native/evidence_test.go`, env-gated `KARKAIN_NATIVE_DUMP`, bytes-only so
it runs everywhere) plus an informational Linux-only `native-evidence` CI job
capturing `readelf -h -l` and `strace -f`; the decisive capture showed
`execve(...) = 0` (loader exonerated — clean ELF, entry `0x400112` inside the
single `LOAD`) followed by immediate `SIGSEGV si_code=SI_KERNEL si_addr=NULL`
with zero userspace progress. **Root cause 1 (the P1):** `MovRegImm32`
emitted `REX.W + B8+rd` *with a 32-bit immediate* — per the Intel SDM that
opcode **is** `mov r64, imm64` (10 bytes), so the CPU consumed the next four
bytes at every use site (syscall numbers, fds, loop constants, the `_start`
exit sequence) and the stream desynchronized from the first use; the
Phase-145 comment calling it sign-extended was wrong and two goldens pinned
the buggy bytes. Fixed to the correct prefix-less `B8+rd io` (zero-extends)
with `REX.B` only for r8–r15, goldens corrected. **Root cause 2:** binary
operands pushed `rax`, moving `rsp` and shifting frame-relative slots
(`add(20,22)` read slot a twice → 40); lowering now stages through
depth-indexed scratch slots (rsp never moves; 64-deep K145 guard). **Root
cause 3:** `print` wrote no trailing newline; newline tails added to both
helpers. Result: `TestNativeHello`, `TestNativeCalls`, all six
`TestNativeBisect` cases and `strace exit=0` green in default CI; the
`KARKAIN_NATIVE_EXEC` flag removed from `runNativeCode`; the quarantine doc
marked closed; bisect `if: always()` steps kept as permanent regression
coverage. Report: `docs/audit/PHASE-147-FINAL-REPORT.md`.)

Also completed: **148 — Native CLI Flag + Control Flow + Calls ABI** (verdict
**COMPLETE**; INDEPENDENCE C-front second step. `karkain build/run --target
native-x86_64-linux` is now a real user path: a pure-Go emission that writes
a `0755` ELF from **any** host with no C compiler, executes on linux/amd64
with stdio passthrough (program failure → `ExitFailure`), refuses `run` off
Linux with the build-only hint and exit 6, and refuses `--incremental`
loudly (the cache serves the C pipeline; native-split is 150+). kcc
auto-routes exotic targets to the Go commands, so **no kcc changes** (kcc
native parity is 151). Control flow: `CmpRegReg` + near `Jz/Jl/Jle/Jg/Jge`
golden-pinned; `emitFunc` body factored into `emitStmt` (straight-line paths
byte-identical by construction); `emitCond` accepts int comparisons only
(loud K145 — never miscompiled truthiness); `if`/`while`/C-style `for`
(bare-assignment post wrapped), nested `let`s via a function-wide pre-scan
(first declaration wins, shadowing writes through — documented v1 semantics),
int reassignment, `break`/`continue` via a loop-label stack (outside loops =
K145); `for-in` stays K145 (arrays are 150 Value-model work). Calls ABI
(documented in `program.go`): 8-byte units packed in order (int 1, string 2),
units 0–5 in RDI/RSI/RDX/RCX/R8/R9, further units in the caller-frame extras
area addressed by R10; string returns `(RAX=ptr, RDX=len)`; `rsp` never moves
during evaluation; a function table enforces exact arity with kind-checked
arguments (loud int/string mismatches naming the parameter), string params
via Phase-46 annotations (two slots), string returns via whole-unit
inference (cycles/mixes loud), and `main` takes no arguments. Goldens
`TestNativeControl` (`if_else 10/40`, `while_sum 55`, `cfor_sum 45`,
`break_continue 18`, `nested 9`) and `TestNativeCallsABI` (executed on Linux,
structural elsewhere); gate `pkg/cli/phase148_native_test.go` 5/5 (including
an ABI build probe, run-refusal, incremental refusal and listing) —
`--engine go` pinned. Report: `docs/audit/PHASE-148-FINAL-REPORT.md`.)

Also completed: **149 — PE + Mach-O Writers, Win64 Boundary, PEB Bootstrap**
(verdict **COMPLETE (execution proven)**; INDEPENDENCE C-front third step —
**PE images execute green on windows/amd64 (7/7 goldens live on the dev
host)**, Mach-O is structural (parse + determinism; no Intel-mac runner
exists) and ELF stays byte-identical and green on Linux. `pkg/native/pe.go`:
DOS header + PE signature + COFF + PE32+ (240 B, correct 64-bit offsets) +
three sections (`.text` R-X with code+rodata, `.idata` R/W with
IDT/ILT/IAT/Hint-Name/kernel32.dll, `.reloc` with DIR64 blocks per 4 KB page)
+ a `ParsePE` validator. `pkg/native/macho.go`: header + `LC_SEGMENT_64`
(nsects=0) + zeroed `LC_DYLD_INFO_ONLY` + `LC_LOAD_DYLINKER` + `LC_MAIN` + a
`ParseMachO` validator. OS-parameterized lowering (`CompileProgramForOS`,
Linux default preserved by `CompileProgram`) with per-OS syscall numbers
(Linux 1/60, macOS 0x2000004/0x2000001) and per-OS `_start` tails over one
shared encoder/lowering. Win64 boundary (PE only): System V **inside** user
functions, Win64 (RCX,RDX,R8,R9 + 32-byte caller shadow) at three kernel32
call shapes, 16-byte alignment discipline (entry `and`, 16-rounded frames,
48-byte WriteFile shadow), IAT slots reached by `movabs` + `call`.
Loader-independent PEB bootstrap (PE only): PEB → Ldr → module walk (exact
"kernel32.dll" match, 64-entry bound, Int3 on exhaustion) plus per-export
table walks publishing ExitProcess/GetStdHandle/WriteFile into the IAT —
required because the host loader maps minimal images and runs entry but never
snaps the IAT. Five load-bearing root causes isolated and golden-pinned:
CallReg ModRM (`FF D0` call r64 → `FF 10` call m64 — the one-byte execution
blocker), `.idata` must be writable and MajorSubsystemVersion ≥ 6 (loader
rejections, bisected empirically), `.reloc` DIR64 entries for every `movabs`
site (the host ASLR-rebases regardless), 32-bit LDR offsets
(+0x30/+0x58/+0x60) with uppercase BaseDllName folding and the PE32+ export
directory at NT+136 (not +96), and an RAX-not-RDX store bug. New CI
`native-windows` job (windows-latest) runs the full `pkg/native` suite where
PE can execute. Boundaries (documented, NOT defects): Mach-O execution
blocked (no runner; PIE/rebase opcodes are 150+ work), no PE
delay-load/TLS/SEH/resources/codesigning, no arm64, console UTF-8 is byte
passthrough, debuggers on native images stay on the C path, kcc native parity
is 151, and `--target native-x86_64-windows/macos` CLI targets are the
immediate follow-up. Report: `docs/audit/PHASE-149-FINAL-REPORT.md`.)

**In progress: increment 150 — Native Value Model + Windows/macOS native
targets** (version **1.2.0** "Sovereignty I" opener; slices, scope and exit
criteria in `docs/audit/PHASE-150-BASELINE.md`). **Slices 150A–150C are
complete and frozen; 150D is the only remaining slice and is not started.**
Architecture context: `docs/audit/KARKAIN-ARCHITECTURE-ROADMAP.md`.

Also completed: **150A — Native Value Model core** (increment 150, slice A
of 4; verdict **COMPLETE**). The native backend stopped being an
int+string toy. **Float64**: `float64 -> IEEE-754 bits -> one 8-byte
unit`, identical to an int in frames, calls and returns — `+ - * /`, unary
minus, all six comparisons, float params/returns/calls, SSE2 only (no
FMA/AVX dependency). Division by zero yields 0 and printing is
`%g`-compatible (fixed for `-4 <= X < 6` else scientific, round-half-even
at the 7th digit, trailing zeros trimmed), matching the C backend instead
of inventing a third formatting. **Arrays**: a `(base, len)` header plus a
compile-time-sized element area in the frame; literal binding, `arr[i]`
with a checked bound (negative or `>= len` traps), `len(arr)`, and
`for x in arr` with `break`/`continue`/nesting sharing the loop-label
stack. Scaled `[base + i*8]` addressing keeps the array base out of `rsp`,
preserving Phase 147's "rsp never moves" rule. New emitter primitives are
all golden-pinned byte-for-byte (`TestEmitSSE`, `TestEmitPrintFloatPrims`:
movq/addsd/subsd/mulsd/divsd/ucomisd/cvtsi2sd/cvttsd2si/xorpd, the
print_float carry+bitscan+limb primitives, ja/jae/jb/jbe/jp, and the
scaled SIB load/store forms). 9 float + 11 array programs run on **both**
containers; on this windows/amd64 host the PE legs execute for real
(PE + Win64 boundary + PEB bootstrap), so the array lowering is proven by
execution, not assertion. **Two real defects found and fixed**: (1) the
for-in guard was **inverted** — `cmp [len], i` leaves `len - i`, so the exit
branch must be `jle`, not `jge`; with `jge` the body never ran for any
non-negative index (pinned by the nested-loop golden); (2) `print_float`
was emitted **unconditionally**, growing every image ~700 bytes for a
formatter an int-only program can never call (hello 503 → 1226), which
would have failed the byte-identity criterion — it is now gated on
`scanFloatUsage`, a whole-unit pre-pass (necessarily a pre-pass:
`emitHelpers` runs before any function body). Also fixed while landing it:
`emitLet` never dispatched arrays so `emitArrayValue` was dead code, that
routine stored elements through an uninitialised RCX and then clobbered
RAX with the length reload, and every `for-in` shared one hidden `"for$idx"`
slot so a nested loop resumed its parent with the inner counter (now
per-`ForInStmt`-node). **New: `TestNativeELFByteIdentity`** — 19 pre-150A
programs (145 straight-line/strings, 147 bisect, 148 control + calls ABI)
pinned by SHA-256 to the increment-149 (`951ee10`) images, measured rather
than regenerated, which is what makes "zero golden drift" a measurement
and gives 150C (register allocation) its differential. Result: **zero byte
drift**. Regressions green: `go build ./...`, `go vet`, full `pkg/native`
(no FAIL; honest platform skips for ELF/Mach-O execution and the evidence
dump), Phase 148 CLI gate, `pkg/parser`, `pkg/lexer`. KIR pin 9574
unaffected (the native path does not consume KIR). **Carried to 150B, not a
defect:** `push()` is a loud K145 naming itself — a push must grow the
element area, and 150A arrays are fixed-footprint frame values sized by the
layout pass, so growable storage is heap/boxed-`Value` work. 150B
(maps/structs/string ops), 150C (register allocation) and 150D (Mach-O
PIE/rebase + the two new CLI targets + native-split cache +
`pkg/cli/phase150_native_targets_test.go`) are not started.)

Also completed: **150B1 — Heap arena + string concat** (increment 150,
slice B1; verdict **COMPLETE**). The memory substrate the rest of 150B
sits on, plus one real consumer so it is not dead code. **Arena**: a bump
allocator over a static region with a 16-byte header
(`[cursor][limit]`, both *absolute* addresses) followed by the data area —
holding the bookkeeping inside the arena itself means no globals and no
writable image text, and the cursor self-initialises on the first `alloc`
(zero cursor = "not started"). No `free()`: bump-only suffices because
every 150B allocation is compile-time bounded, which keeps the invariant
checkable and the exhaustion `Int3` unreachable. **Writable storage, two
ways, both gated**: ELF gets a second R+W `PT_LOAD` (page-aligned,
`p_offset ≡ p_vaddr`); PE puts the arena inside `.idata`, which is already
R/W and loader-proven writable — no fourth section, no extra import. macOS
has a single R+X `__TEXT`, so an allocating program gets a loud K145
naming 150D instead of an image whose first cursor store would fault.
**Gating** is what keeps the increment-149 byte-identity pins green: the
arena, the `alloc` helper and the concat frame area are emitted only when
the program actually concatenates, and `TestNativeELFByteIdentity` still
measures **zero drift** across all 19 legacy programs after the ELF header
count, `.idata` sizing and frame layout all changed. **String concat**:
`a + b` allocates `len(a)+len(b)` and copies byte-wise (the lengths are
runtime values, so a constant-offset load cannot address them); operands
stage through a dedicated 5-unit-per-depth frame area rather than the int
path's 8-byte `binTemp` scratch; the second copy reaches its offset by
advancing the destination *pointer*, because the SIB `disp` field is a
compile-time immediate in every x86-64 memory form. New emitter
primitives: `sibTail` (factored out of `scaledSIB` so the 8-bit and
two-byte-opcode forms reuse the register/disp encoding), `LoadScaled8`
(`REX.W 0F B6`), `StoreScaled8` (`REX 88`), `IncReg`. The arena bound is a
**proof, not a guess**: every string value in a concatenating program is a
literal or a concatenation of literals, so `sites × totalLiteralBytes`
bounds the sum of all runtime allocations. **Executed**: 14 concat programs
(chained, grouped, variable operands, call args, returns, branches, loops,
multi-site, long operands); the 7 PE cases execute for real on this Windows
host. **Two real defects found and fixed**: (1) the concat pre-pass missed
sites with **no literal operand** (`a + a`, two variables), so no arena was
emitted while emission still called `alloc` — an undefined-label panic; the
pre-pass now classifies string-ness syntactically with a fixpoint over
`let` bindings and `string` parameters, and `emitStrConcat` refuses loudly
if ever reached with no arena so a future gap is a diagnostic, not a panic;
(2) the concat scratch area was first written against `binTemp` (8
bytes/depth) with 40 bytes of staging needed — it now has its own
`strTemp`, reserved only when the program concatenates (reserving it
unconditionally would have grown every frame and broken byte-identity).
Regressions green: `go build ./...`, `go vet`, full `pkg/native` (no FAIL;
honest platform skips), Phase 148 CLI gate, `pkg/parser`, `pkg/lexer`.
**Still open in 150B:** `push()` (now unblocked by the arena), maps, structs.

Also completed: **150B2 — String slice + string comparison** (increment
150, slice B2; verdict **COMPLETE**). The two string operations that only
*read* bytes, so they need the staging area but no heap. **Slice**
`s[a:b]` is a **view**, not a copy — the result is `(s.ptr + a, b - a)`,
so no allocation and no copy happen; bounds are `0 <= a <= b <= len` with
a loud `Int3` on violation, matching the array-index contract rather than
silently clamping, and a missing `b` means "to the end". **Equality and
inequality** compare by content: a length check first (a different length
is decisively unequal, with no byte reads at all), then a byte loop. Only
`==`/`!=` exist; ordering is a loud K145 rather than a pointer comparison
or an invented lexicographic helper. The string staging pre-pass was
generalised so the area is shared by concat, comparison and slice — a
program that only compares or only slices still gets correctly-sized
scratch, and one that does none of them keeps its exact increment-149
frame — and the string classifier was factored into a single
`collectStringNames` + `strKindOf` pair instead of being duplicated per
scanner. `emitStrEqCond` validates **both** operand kinds so `1 == s`
names the offending int side whichever way round the operands appear.
**One imprecise diagnostic found and fixed:** classifying only `+` as a
string operation routed `s - "c"` into the int path, which reported the far
less helpful "string 's' in int position"; any operator over two string
operands is now a string operation, so `emitStr` owns the decision and
names the operator precisely. **Executed**: 15 string-view programs
(slicing with literal and variable bounds, empty slices, slices of a
concat result, equality over equal/unequal content, the length-mismatch
path, both-empty, a slice compared against a literal to gate a branch, and
both operations inside a loop) — all 15 run for real on this Windows host
through the PE container — plus 10 new negative cases. Regressions green:
`go build ./...`, `go vet`, full `pkg/native` (27 tests, no FAIL; honest
platform skips), byte-identity still zero drift, Phase 148 CLI gate,
`pkg/parser`, `pkg/lexer`. **Still open in 150B:** maps, structs.

Also completed: **150B3a — `push()`** (increment 150, slice B3a; verdict
**COMPLETE**). `push()` was the one 150A item explicitly carried over, and
the arena unblocks it. **push is functional**: `let b = push(a, v)`
allocates a *new* `(base, len+1)` array in the arena, copies the old
elements, and appends `v`. The source array is untouched (bump-only arena,
nothing moved or freed), which is what makes the two-slot header keep
working — indexing, `len` and `for-in` all operate on a pushed array
through exactly the same code as a literal one. The copy uses the scaled
64-bit load/store forms (elements are 8-byte ints) and the appended value is
a single `StoreScaled64` with the old length as the index, so no separate
address arithmetic is needed. **Everything is staged through the frame
before the `alloc` call** — deliberately, because `alloc` uses
RAX/RCX/R10/R11 and takes RDI, so keeping the old base and length in R8/R9
across the call would have been exactly the kind of implicit register
contract that produced the Phase-147 `add(20,22) = 40` bug. **A push inside
a loop is a loud K145**: that is the honest bound, since a push in a
`while`/`for`/`for-in` body can run an unbounded number of times and no
compile-time arena size can cover it — the alternative was a program that
exhausts the arena and traps at an arbitrary iteration, so the pre-pass
(`scanPushSites`, which tracks loop nesting depth) refuses it by name. **The
arena bound is still a proof**: outside loops, site *i* of a push chain sees
at most `maxArrayLiteralLength + i` elements, so the sum over all sites is
bounded by `pushSites × (maxLit + pushSites) × 8` bytes — and with the loop
case refused, no site executes more than once. **Executed**: 12 push
programs (single push, push onto empty, source provably unchanged, two- and
three-deep chains, iteration and summing over a pushed array, two pushes off
the same source, negative and large values, an eight-element chain, a
computed value, and a program mixing a push with a string concat) — all 12
run for real on this Windows host through the PE container — plus 9 negative
cases (non-int element, wrong arity, non-array receiver, literal receiver,
push inside `while` and inside `for-in`). Regressions green: `go build
./...`, `go vet`, full `pkg/native` (31 tests, no FAIL; honest platform
skips), byte-identity still zero drift, Phase 148 CLI gate, `pkg/parser`,
`pkg/lexer`. **Still open in 150B:** maps, structs.

Also completed: **150B3b — records (structs) on the native target** (increment
150, slice B3b; verdict **COMPLETE**). The native value model's last big gap:
a record. `KindStruct` is **one** 8-byte unit whose value **IS** the address of
a compile-time-sized field area reserved in the frame, so field assignment and
by-pointer record passing work without copying a byte and **nothing is
allocated** — records stay out of the heap arena entirely, which is exactly
what keeps every pre-150B3b image byte-identical. Surface: `type X struct
{a int; label string; r float}` with a fixed layout (int/float one unit,
string two, `newStructInfo` + a `TestNativeStructLayout` pin); struct literals
bound at `let`, **returned**, or **passed straight to a call** (each with its
own reserved area — `retRec` keyed by the `ReturnStmt` node, `recArgArea` keyed
by the literal node, following the existing for-in node-keying rule); field
reads and `rec.field = v` writes; the **record idiom** (a free function taking
the record, annotated `func deposit(a Acct)`, whose field writes are visible to
the caller); and record returns (the address in RAX, the int convention).
Record params are named by annotation — the untyped record idiom is a loud
K145 rather than an inferred guess. **Six real defects found and fixed, all
gate-pinned**: (1) `newStructInfo` rejected the explicit `int` field
annotation (the parser records `int`, not only the bare form) so *every* int
field was refused; (2) `emitStr` had no `DotExpr` case, so a string field could
not be read/concatenated/compared; (3) `emitFloat` had no `DotExpr` case either
and a float field **panicked the emitter** on an undefined `print_float`
label — root cause: the float pre-pass did not treat a declared float FIELD as
a float root (`hasFloatField`); (4) returned and call-argument record literals
had no field area at all; (5) the three syntactic string classifiers could not
see a string field, so `s.label + "rk"` reached emission with no arena
(`stringFieldNames`/`isStrFieldDot`, a deliberate safe-direction superset since
over-detection only reserves bytes while a miss reaches emission uncaught);
(6) assigning a string to an int field failed deep in the int path with a
message about expression shape, so `emitFieldWrite` now checks the assigned
kind first and names the field and both types. **Executed**: 31 record
programs — construction, field-in-expression, cumulative/expression/loop
field writes, mixed int+string+float layouts, string-field
concat/compare/write-through-a-parameter, the record idiom (mutation visible
to the caller, two records, record+scalar), record returns (literal,
computed, forwarded), computed initialisers, record independence, and the
aliasing rule (`let b = a` shares ONE field area — pinned as an executed
golden because it is the one place a reader expects a copy) — **all 31 run
for real on this Windows host through the PE container, zero skipped**, plus
the same set on Linux ELF and a structural pass over all three containers
(ELF/PE/Mach-O), a 17-case K145 reject table, and the layout pin.
Regressions green: `go build ./...`, `go vet ./pkg/native`, full `pkg/native`
(no FAIL; honest platform skips), **byte-identity still zero drift across all
19 legacy ELF images**, Phase 148 native CLI gate, `pkg/parser`, `pkg/lexer`,
`pkg/sema`, `pkg/ir/...`, `pkg/target`, `pkg/wasm`, `pkg/compiler`. The
`pkg/codegen` `TestPhase107_CodegenSpawnJoin` failure in a combined run is the
documented ~4GB-host OOM flake class (passes in isolation; this slice touches
only `pkg/native`). **Still open in 150B:** maps.

Also completed: **150B3c — maps on the native target** (increment 150, slice
B3c; verdict **COMPLETE — 150B VALUE MODEL NOW CLOSED**). A map is **one**
8-byte unit whose value is the address of a header allocated in the heap
arena, with entries stored inline after the header, so a map is a single
self-contained arena region. Entries are scanned **linearly**, deliberately
matching the C runtime's `map_get`/`map_set` (which walk parallel key/value
arrays): the C backend is the language's semantic oracle, so matching it keeps
a hit and a miss meaning the same thing on both engines and keeps iteration
order identical — a hash table would buy nothing for v1. Layout: header
`[count][capacity]`, entry `[key][value0][value1][pad]` (32-byte stride, so
the index scales with a shift). Surface: map literals (int keys in v1), `m[k]`
reads, `m[k] = v` insertion and overwrite, `len(m)`, and `for k in m` key
iteration in insertion order; a missing key yields 0, exactly as the C
runtime's `make_int(0)` default does. Three emitted helpers, gated on
`usesMap` so a map-free program never grows a byte: `map_find` (linear scan
returning the entry address or 0), `map_set` (overwrite-or-append, with a
loud `Int3` on capacity overflow), `map_get` (the value pair, `(0,0)` on a
miss). **The capacity bound is a PROOF, not an estimate**: a literal creates
`len(keys)` entries and each distinct `m[k] = v` site can add at most one
more, so no map can exceed `max(literal entries) + (insert sites)`. Every map
is sized to that global maximum — deliberate over-allocation that removes any
need to prove which map a given insert targets. Insertion **inside a loop** is
the one shape this cannot bound, so it is refused loudly (`mapInLoop`) — the
same honest bound `push()` uses. **Three real defects found and fixed, all
gate-pinned**: (1) `mapValueKind` passed the `*parser.Program` straight into a
`parser.Node` walk, which has no `Program` case, so **every** map was rejected
as having an underivable value kind — it now starts from the top-level
statements; (2) the walk did not descend into a map literal's values, so a map
defined only in an inner scope was never seen; (3) an **empty** map has no
entries to learn a value kind from and was refused, when `int` is exactly
right (an absent key is 0 on both engines), so it now defaults to int.
**Executed**: 26 map programs — literal reads, empty map, missing key, len,
negative/zero keys, insert, insert-many, overwrite, insert-existing-and-new,
key iteration (order, empty, `break`, `continue`), iteration summing values,
computed keys and values, two independent maps, map under `if`, map read in
an expression, map read as a condition — **all 26 run for real on this
Windows host through the PE container, zero skipped**, plus the same set on
Linux ELF, structural validation for ELF and PE, and a 7-case K145 reject
table (string key, string key read, insert in `while`/`for`/`for-in`, `len`
of an int, indexing a string). The macOS leg **asserts the documented
no-writable-segment refusal** rather than pretending the image is valid.
Regressions green: `go build ./...`, `go vet`, full `pkg/native` (no FAIL),
**byte-identity still zero drift across all 19 legacy ELF images**, Phase 148
native CLI gate, `pkg/parser`, `pkg/lexer`, `pkg/sema`, `pkg/ir/...`,
`pkg/target`, `pkg/wasm`, `pkg/compiler`.

**Increment 150 status: COMPLETE (all eight slices, 150A–150C + 150D)** — the
boxed Value model, the register allocator, the three native OS targets, and a
real Mach-O PIE. Arrays, `for-in`, floats, maps, structs and string ops have
executed goldens (PE live on Windows, ELF live on Linux CI); 150C promotes hot
int locals from frame slots to callee-saved registers with spilling proven to be
the pre-150C path; 150D makes the macOS container a position-independent
executable with a writable `__DATA` arena, and closes the last open scope item
(the native-split cache) with a measured decision rather than an assumption.
**In progress: increment 151 — kcc native parity** (the self-hosted engine emits
the same native targets), per `docs/audit/KARKAIN-VERSION-PLAN.md` §3–§4; 150D's
scope and record are `docs/audit/PHASE-150-BASELINE.md` §11 and §13, and the
v1.2.0 scope freeze is `docs/release/v1.2.0-CHECKLIST.md`.
**150A–150D are frozen** unless a directly demonstrated regression requires an
explicit corrective change, recorded per the Governance rule below.

**151D-first — the silent Go fallback is CLOSED** (verdict **COMPLETE**). Measured
defect, not inferred: increment 150 implemented the three C-free native targets in
Go while making kcc the default engine, and `cmd/karkain/main.go` combined the two
into a silent hand-off — `KARKAIN_ENGINE=kcc karkain build --target
native-x86_64-linux` printed the **Go** lexer's verbose banner and the **Go**
dispatch banner, and produced an image byte-identical to the Go one (SHA
`237f5f1a…4b13`). The kcc run *was* the go run. Consequence: "parity" was
untestable, because a byte comparison passed with zero lines of kcc native code
and every later parity claim would have been vacuous. Fix (`pkg/cli/kcc_native.go`,
new): the hand-off is replaced by a seam that **refuses** — `error[K116]`, exit 6,
naming the target, the reason and the fix. kcc has no machine-code backend (it
emits C23 only; verified: no elf/pe/macho/x86 tokens in `src/compiler/*.kark`), so
a native target under kcc now exits 6 and **writes no image**. Load-bearing design
decision: the not-yet-implemented arm of the seam is *not* a call into
`cfreeBuildForOS` — that would compile, would pass every parity test (the bytes
would match!), and would reintroduce the exact dishonesty being deleted, so the arm
raises a loud internal guard and `kccOwnsNativeTargets` is a single named constant
so 151A is one reviewed edit. Gates `pkg/cli/phase151_kcc_native_test.go` (new, 3
tests): all three targets refuse with K116 and write no image; the Go backend still
builds all three from any host; the seam refuses at unit level. **Mutation-verified**
both ways — weakening the refusal fails, and flipping `kccOwnsNativeTargets` early
fails with the internal-guard diagnosis. The 151 parity harness self-test was
**reformulated** because it asserted the old fallback state: it is now the invariant
that holds for the whole increment, *an image must never exist without kcc
provenance* — satisfied by today's refusal and by 151A's real emission, and failing
if the fallback returns. K116 registered in `karkain explain` + `stable-api.rst`. Two
pre-existing defects fixed in passing: `pkg/native` did not compile for
`GOARCH=386`/`arm` (both in the release matrix) because the untyped `MachoBase`
constant `0x100000000` overflowed a 32-bit `int` in `MachoBase+fileOffset`.
**Corrected record — the first version of this entry claimed the break was
"invisible" to CI because the build jobs only compile `./cmd/karkain`. That was
wrong, and the evidence is in the run history: `cmd/karkain` → `pkg/cli` →
`pkg/native` (via `pkg/cli/cfree_target.go`), so the leaf package *is* in that
build, and CI caught it.** `Build (linux/arm)` and `Build (linux/386)` failed
with `MachoBase (untyped int constant 4294967296) overflows int` on runs
`36315881454`, `36317485711` and `36317485745` — i.e. `develop` and `main` were
**red for three consecutive pushes** before this fix. Fixed by a `uint64` constant
+ `machoAddr()`; the fix turns those jobs green (run `36324231037`, all 18 jobs
✓). The added `GOARCH=386`/`arm` `go vet ./...` step is therefore
defense-in-depth, **not** the thing that catches this class: the release build
matrix already does. Its value is *earlier and cheaper* detection — it runs inside
the `test` job (which gates the `build` job via `needs:`), and `go vet`
type-checks the whole tree at vet level rather than only the linked binary
(**mutation-verified**: reintroducing the overflow fails it with the same
diagnostic). Also repaired a truncated "Must not" bullet in
`PHASE-151-BASELINE.md` §3 whose text had been orphaned to the end of the file.
**Next: 151A Step 2 — int statement/expression lowering in kcc**, so the frame
layout Step 1 established is actually consumed (arithmetic, comparison,
control flow, calls). The remaining 151A scope is unchanged: floats, arrays/
`for-in`, arena, string ops, `push`, records, maps, and — the milestone the
baseline's platform table points at — **no kcc-produced image executes
anywhere**, because the 151B/151C/151C2/151C3 images carry no entry stub,
syscall tail or PEB bootstrap: those live in the value model. After 151A,
flip `kccOwnsNativeTargets` and re-point the seam at kcc. 151B, 151C, 151C2and 151C3 are all DONE (see their records below), so the old ordering note
that listed them as future work no longer holds.

Also completed: **151A Step 1 — the native value/frame foundation in kcc**
(increment 151, slice A step 1; verdict **COMPLETE**; NOT a numbered phase and
not parity of a whole image). `src/compiler/native_value.kark` (new) ports the
value/frame half of the Go oracle: the kind model (`natKindInt`…
`natKindMap`, with `natKindUnits` = 1 for int/float/bool/struct/map and 2 for
string/array), the frame constants (`argSpillBytes` 96, `maxBinDepth` 64),
`natFrameLayout` reproducing the oracle's ordering **locals → recArgAreas →
binTemp → strTemp? → mapStage? → extrasBase → Windows 16-byte rounding →
+ argSpillBytes** with the two conditional regions kept conditional, and
`natLocalOff`. `native_emit.kark` gains the frame prologue/epilogue and
slot-access primitives that 151B's deliberately representative subset omitted
(`natMemRsp`, `natLoadStack`, `natStoreStack`, `natSubRegImm32`,
`natAddRegImm32`, `natXorRegReg`, `natRet`).

**Values are statically kinded and UNBOXED, and the roadmap's word "boxed" is
not a requirement for a tagged native Value** — the oracle assigns each local
a compile-time kind and stores a raw 8-byte unit, and `natKindInt()==0`
preserves the `iota` numbering so every "cannot determine the kind" default
keeps meaning int. The tagged `TYPE_RESULT`/`resVal.tag` `Value` belongs to
the C path (it is what `?` inspects) and must not leak into the native path.

**The gate is a three-way differential, and each layer exists for a stated
reason.** Matching bytes alone cannot catch a frame layout that is wrong in the
SAME way on both sides, so the layout NUMBERS are pinned separately against
values derived in the test file; kcc's function bytes must also appear
**exactly once** in the `.text` the Go oracle produced by *compiling* the same
source (which rules out a shared transcription error in the Go-side
reconstruction); and every case is additionally checked against bytes stated
from the Intel SDM. `phase151a_value_test.go`, 14/14 PASS, **mutation-verified**
(`argSpillBytes` 96→104 fails the byte-identity and layout gates while
correctly leaving the primitive gate passing). CI: `CI/CD` run **36528760340**,
job `Test`, step *Run 151A native value/frame foundation gate* — success, and
verified NON-VACUOUS (it reports `ok` with no `[no tests to run]` marker, which a
control non-matching pattern does print). KIR pin re-measured 10626 → **10838**.

**Three defects found and fixed, all by a gate rather than by inspection.**
(1) The frame layout and slot offsets were MEASURED from the oracle before any
code was written (`let x = 42` → frame `0x268` = 8+512+96; two locals → `0x270`
= 16+512+96), which is what made the arithmetic checkable instead of assumed.
(2) **A selector-table collision broke 151B.** The new opcode selectors were
first appended starting at 17, but the existing table already used 17 for
`call rel32` — I had read only part of the table — so `natCall32` began
emitting `0x89` (`mov`) instead of `0xE8` (`call`) and the 151B gate failed.
Selectors now continue at 18, and the table is documented as a shared
namespace. (3) A bulk renumber cascaded and bumped `natLoadStack` to
`xor [rsp],rax` instead of `mov rax,[rsp]`; the byte-identity gate caught it.
A fourth was in the TEST: the stated-bytes layer first rendered the frame
immediate as a padded hex *string* (`00000268`) instead of four little-endian
bytes (`68020000`), and used `mod=01`/disp8 where 616 needs `mod=10`/disp32 —
caught by the very layer meant to catch shared errors, which is the argument
for having it. `native_emit.kark` and `main.kark` are verified **purely
additive** (zero removed or modified existing lines).

**Still NOT claimed.** No whole-image parity, and no execution evidence: the
reference programs are deliberately helper-free (no `print`, no arena, no entry
stub, no syscall tail), so they are not runnable programs. Floats, arrays,
`for-in`, `len()`, arena, string ops, `push`, records, maps, the `_start`
stub, the Linux syscall tail and the Win64/kernel32 PEB boundary all remain
open 151A work. `kccOwnsNativeTargets` stays `false`.

Also completed: **151A Step 2 — integer statement/expression lowering in kcc**
(increment 151, slice A step 2; verdict **COMPLETE**; NOT a numbered phase, NOT
parity, and NOT execution evidence). Step 1 built the value/frame half and left
it **unconsumed**; Step 2 makes int statements and expressions actually lower so
the frame layout is read on the default path. Scope: `let` of an int, int `+ - *`,
unary minus, all six comparisons as real branches, `return`, the `jmp` to the
`$ret` label the oracle emits after **every** return (`program.go:3386`), and the
`if !returned` zero fallback. Floats, arrays, `for-in`, arena, string ops, `push`,
records and maps are **still not claimed**. Gate `pkg/cli/phase151a2_int_test.go`
14/14 PASS as the same **four-layer differential** Step 1 used (containment in the
oracle's `.text` which the oracle *compiled* from the same source; frame numbers
derived independently; bytes stated from the Intel SDM; a refusal table).

**Four defects found; two were real, and one had been latent since Step 1.**
(1) **`natFrBinTemp()` returned the scratch region's END, not its start** — it
stored `localBytes + recArgBytes + binTempBytes`, so every staged operand landed
512 bytes too high (kcc `[rsp+0x210]` vs oracle `[rsp+0x10]`). Latent through all
of Step 1 because nothing emitted through `binTemp` and Step 1's layout corpus
printed only `frame`/`strTemp`/`mapStage`/slot offsets. Fixing it turned all six
comparison cases green at once, which is the signature identifying it as the
single cause. (2) **Unary minus incremented the scratch depth**; the oracle's
`emitReturn` calls `emitExpr(value, 0)` and `UnaryExpr` passes the *same* depth.
(3) **A wrong expectation in the test, not the code**: two corpus cases declared
`nLocals: 1` for sources containing no `let`, so the oracle correctly allocates
no local and its frame is 608, not 616 — the frame layer reported the oracle's
own correct frame as wrong. The 151B lesson recurring; a baseline with wrong
expectations is worse than none, and the value is now measured. (4) **The `mov
r64, r64` stated bytes were backwards** (ModRM 0xC8 vs 0xC1), caught by the third
layer reporting that the *oracle* disagreed with the stated bytes; `89 /r` puts
the source in `reg` and the destination in `rm`, and kcc was right in both
attempts. **Non-vacuity measured**: reverting defect (1) reproduces the pre-fix
signature exactly (3 int + 6 comparison failures) and the fix restores 14/14.
KIR pin re-measured **10838 → 11040** (`karkain kir --verify` 11040/11040, never
hand-edited); `TestPhase122_PipelineOwnership/KIRContinuity` PASS 334 s. Regressions
green: all 43 `TestPhase151*` in `pkg/cli` + `pkg/native` (Step 1's own gates
unchanged), full `pkg/native`, `go build ./...`, `go vet ./pkg/cli ./pkg/native
./cmd/karkain`. CI gains a **separate** step: `'TestPhase151A_'` does not match
`'TestPhase151A2_'`, so a Step 2 regression cannot hide behind a green Step 1 step.
**Still NOT claimed:** no whole-image parity and **no execution evidence** — these
are function bodies, not runnable programs (no entry stub, no syscall tail, no PEB
bootstrap, no `print`), so the argument remains transitive. `kccOwnsNativeTargets`
stays `false`; 151A is **not** closed. Audit note: `docs/audit/PHASE-151A-BASELINE.md`
§9.

stays `false`; 151A is **not** closed. Audit note: `docs/audit/PHASE-151A-BASELINE.md`
§9.

Also completed: **151A Step 2b — bare assignment statements and `?` refusal
parity** (increment 151, slice A step 2b; verdict **COMPLETE**; NOT a numbered
phase, NOT parity of a whole image, and NOT execution evidence). Step 2's
closing note named two items for Step 2b; **both were re-measured before any
code was written, and the measurement corrected the note.** **Bare `x = 2`
assignment to an existing int local is ACCEPTED by the Go oracle** (247-byte
`.text` for `let x = 1; x = 2; return x`), and it is lowered **through the
ordinary `let` path** — the frame is the one-local frame, unchanged, because a
reassignment allocates nothing. Two `natIntBody` shapes cover it: a
reassigned local read bare, and read as a binary operand (which takes the same
depth-indexed `binTemp` staging path as a freshly bound one, so being
reassigned earlier puts it on no different lowering). The `?` propagation
operator is **REFUSED**, not lowered — there is no `PropagateExpr` case in
`pkg/native` and no Result/Option in the native value model to propagate to.

**A discriminator falsified by measurement, recorded because the error is the
instructive kind.** The first draft claimed the refusal message depends on the
`?` being *textually in return position*. Two measured cases falsify that:
`let x = 1?` is textually a `let` yet reports the RETURN message, while
`x = 1?` on an already-bound local is followed by `return x` yet reports the
plain EXPRESSION message. **The real rule is reachability from a return, not
textual position**: the oracle runs a return-kind inference pass before emission
and `retKindOfExpr` follows an `Identifier` back to its `let` initializer
so a `let` propagates its initializer's return-reachability. `while 1? { }`
never reaches `?` at all and is refused as a non-comparison condition.

Gate `pkg/cli/phase151a2_int_test.go` — 8 tests green, the same four-layer
differential plus two new checks: `TestPhase151A2b_ReassignmentSharesLetLowering`
(the frame is the one-local frame and shape 5 has exactly 2 slot stores while the
let-only shape has 1) and `TestPhase151A2_PropagateRefusalsMatchOracle` (which
**measures the oracle live** via `oracleErr` rather than hardcoding, and asserts
the two `?` messages actually differ, so a kcc that emitted one string for
everything could not satisfy it). **Both new corpus cases are independently
mutation-verified**: dropping shape 5's reassignment store fails
`reassign_then_read` and leaves the other six green, and staging shape 6's left
operand at `bt+1` so the store and reload disagree fails `reassign_in_binary`
and leaves the other six green. KIR pin re-measured **11040 → 11069**
(`karkain kir --verify` 11069/11069, never hand-edited);
`TestPhase122_PipelineOwnership/KIRContinuity` PASS 292 s on the new count.
Regressions green: `go build ./...`, `go vet ./pkg/cli ./pkg/native
./cmd/karkain`, all 43 `TestPhase151*` in `pkg/cli` + `pkg/native`,
`pkg/native`, `TestPhase151A*` (Step 1 and Step 2 gates unchanged). One
intermittent failure of `TestPhase151P0_BitwiseCorrectOnBothEngines/go` in one
combined run reproduced **green in isolation and green on a re-run of the
combined family** — the documented ~4 GB host flake class, not a regression.
**Still NOT claimed:** no whole-image parity and no execution evidence, for the
same reason as Step 2 — these are function bodies, not runnable programs.
`kccOwnsNativeTargets` stays `false`; 151A is **not** closed. Audit note:
`docs/audit/PHASE-151A-BASELINE.md` §10.

Also completed: **151A Step 3 - control-flow lowering in kcc** (increment 151,
slice A step 3; verdict **COMPLETE**; NOT a numbered phase, NOT parity, and NOT
execution evidence). Adds `while`, C-style `for`, `break`, `continue` and
nesting to the self-hosted lowering. Int operands only; integer arithmetic in a
body is `+` only, reusing the Step 2 primitive - no float, array, string, map or
record operand reaches a loop, and none of those lowerings exists yet. Gate
`pkg/cli/phase151a3_loop_test.go` 3 tests / 18 subtests PASS, 10 reference
programs byte-identical, built as the same four-layer differential Steps 1 and 2
used (byte containment in the oracle's `.text` which the oracle *compiled* from
the same source; independently derived frames; Intel-SDM-stated opcodes) PLUS a
**label-name/allocation-order layer**.

**That fourth layer is load-bearing, and this was measured rather than assumed.**
A `rel32` encodes only a displacement, so renumbering a label can leave every
byte identical while the label discipline is wrong. Mutating `nested_while`'s
second loop pair from `$3/$4` to `$1/$2` - exactly what a per-loop counter would
produce - left the byte differential **green on all ten cases** and failed only
the label layer. That is the situation the other three layers cannot catch.
A second mutation (stating `0f8c`/`jl` where the oracle emits `0f8d`/`jge`)
failed the SDM layer with the other layers green, confirming it does independent
work rather than restating the byte check. Both mutations reverted; neither is in
the tree. The gate also records a correction found while writing it: the first
draft of `TestPhase151A3_BreakAndContinuePresent` asserted five labels and index
2 for the `if` pair on all four break/continue cases, but the oracle settles it -
a `while` allocates two loop labels and a `for` three, so the `if` pair starts at
index 2 for a `while` and index 3 for a `for`. An expectation written from memory
rather than from the oracle is what this gate exists to catch.

KIR pin re-measured **11069 -> 11373** (`karkain kir --verify` 11373/11373, never
hand-edited); `TestPhase122_PipelineOwnership/KIRContinuity` PASS 215 s.
Regressions green: `TestPhase151A_` 3/3, `TestPhase151A2_` 4/4, `TestPhase151A2b_`
1/1 (run explicitly - the `TestPhase151A2_` pattern does **not** match it),
`go vet ./pkg/cli/` clean. CI gains a **separate** step: `'TestPhase151A2_' does
not match 'TestPhase151A3_'`, so a Step 3 regression cannot hide behind a green
Step 2 step. **Still NOT claimed:** no whole-image parity and no execution
evidence - these are function bodies, not runnable programs (no entry stub, no
syscall tail, no PEB bootstrap). `kccOwnsNativeTargets` stays `false`; 151A is
**not** closed. Audit note: `docs/audit/PHASE-151A-BASELINE.md` §11.

Also completed: **151A-1 — the native decision moves into kcc** (increment 151,
sub-slice; verdict **COMPLETE**, and explicitly **not** parity). 151D-first made
the refusal honest but kept it in Go: the marker `kccProducedImage` looked for was
a string the Go driver chose to print, so it could never become true and proved
nothing about kcc. Now the seam (`pkg/cli/kcc_native.go`) **stages the user's
real project** and **runs kcc on it**, returning kcc's own output.
`src/compiler/main.kark` gained `isNativeTarget` / `nativeTargetOS` /
`buildNativeFile`, and its `build` arm routes the three C-free targets there.
`buildNativeFile` runs the **full self-hosted pipeline** — assemble, tokenize,
parse, two-pass type check — *before* refusing, so the refusal is a statement
about a program kcc actually read, and a program that does not type-check reports
that instead of a backend error. Verified with the real binary:
`[kcc] native request native-x86_64-linux (os=linux): hello.kark` then
`error[K116]`, exit 6, no image. `kccProducedImage` is now **true and real** — the
marker is emitted inside `src/compiler/main.kark` and the Go backend has no code
path that prints it. Three failure modes are kept distinct (type error →
ExitCompile; kcc refusal → ExitEnv; kcc unreachable → ExitEnv reported as a
toolchain failure, because "kcc has no backend" and "kcc is not installed" are
different problems). **Two gates that could not fail, found by mutation:** the
provenance check searched for the bare marker, and removing the marker from kcc
**did not fail it** because the "kcc did not answer" diagnostic quoted the very
marker it was reporting missing — the diagnostic no longer contains the marker in
any form, and the gate now checks marker + target; re-mutated and confirmed
failing. Separately: `Copy-Item` preserves `LastWriteTime`, so restoring a mutated
`main.kark` left it older than the `kcc.exe` built from the mutation and
`kccStale` reused the mutated binary — any future mutation of a self-hosted source
must bump the mtime. Scope: `docs/audit/PHASE-151A-BASELINE.md` states why real
emission (151A/B/C) is not startable as one increment — the Go image bytes are a
function of label names, `fresh()` counter order, frame layout and the 150C
register plan, so byte-parity means a second compiler that is bit-exactly
bug-compatible with the first. **KIR pin 9574 unchanged** (the first version of
the note predicted drift; measured, the pin holds because KIR does not render the
driver — `runFile`/`buildNativeFile` are absent from the emitted text, and the
real 151B/151C work lands in the modules it does cover). `kccOwnsNativeTargets`
stays `false`; 151B/151C untouched. Gates: `pkg/cli` 151 (all pass),
`TestPhase122_KIRContinuity` (275 s), `pkg/native`, `pkg/parser`, `pkg/lexer`,
`pkg/sema`, `go build ./...`, `go vet ./...`, `GOARCH=386` vet. `.gitignore` now
covers `.karkain-dev/`, the scratch tree the native/kcc gates build in the repo
root (a 15 MB `karkain.exe` was sitting untracked).

Also completed: **151P0 — Bitwise operators (P0 soundness fix)** (verdict
**COMPLETE**; new increment, baselined `docs/audit/
PHASE-151P0-BITWISE-BASELINE.md`, ordered **before 151B** and inside the
frozen v1.2.0 scope; its own gate `pkg/cli/phase151p0_bitwise_test.go` 4/4
PASS. Found while writing the 151B encoder, which is bit manipulation by
definition and could not be built without it. `&`, `|`, `^`, `<<`, `>>`
were **not implemented at all**, and on the Go reference engine they failed
**silently**: `597 & 21` returned `597` (should be 21), `x >> 8` returned
`0`, `1 << 4` returned `1` — a program using them compiled, exited 0, and
printed a wrong answer, which is a soundness hole in the shipped 1.1.0
"Stable" release. Four independent root causes, all measured: the Go
lexer had no `|`/`^` tokens and never lexed `<<`/`>>` (so `x >> 8` reached
the parser as `x > > 8`); `&` was already spoken for by the **Phase 41
borrow** operator in prefix position; `precedence()` had no bitwise level
and the infix switch had no cases; and `binary_op` fell through to
`make_int(0)`. The self-hosted engine was **worse**: its lexer emitted the
*logical*-and token for a single `&` (lexer.kark:654), silently turning
`a & b` into `a && b`. Fix: five new tokens (`TokenPipe`, `TokenCaret`,
`TokenShiftLeft`, `TokenShiftRight`, plus `TokenAmp` reused for infix),
mirrored in `src/compiler/lexer.kark` as `TK_AMP/TK_PIPE/TK_CARET/TK_SHL/
TK_SHR`; the C precedence table in `precedence()` and `kPrec`; the infix
operator switch and `kindToOp`/`isOpToken`; and `binary_op` in **both**
`pkg/codegen/codegen.go` and the self-hosted `src/compiler/codegen.kark`.
Prefix `&` (borrow) and infix `&` (bitwise) are separated by position, as
in Rust, so no existing borrow syntax is disturbed. Every edge is given a
defined answer rather than inheriting C's UB: shift count < 0 or >= 64
yields 0, `<<` is unsigned and wraps, `>>` is arithmetic and
sign-preserving, float/string/bigint yields 0, and a bool operand is
**accepted and coerced** like arithmetic (a first draft asserted
`true & 1` was 0 and the gate caught it against the reference engine —
`is_truthy` lowers bool to int upstream, so refusing it would have made
`true & 1` disagree with `true + 1`). **The gate asserts correct VALUES,
not just cross-engine agreement** — a byte-identity-only gate would have
passed on the defective code, which is the state this was found in, and is
mutation-verified (neuter the `&` case and 3 lines fail). **Two precedence
placements were wrong in the first draft and were caught by the probe, not
by inspection**: bitwise must be LOOSER than the comparisons, and shifts
LOOSER than `+ -`, so `1 << 3 + 1` is 16 and `1|2==2` is 1. My own baseline
also recorded two wrong *expectations* (`597 & 21` is 21, not 5; the shift
result is 4822678189205111, not 4799245345463037) and is corrected, because
a baseline with wrong expectations is worse than none. Regressions green:
`go build ./...`, `go vet` (lexer/parser/codegen/cli/sema), `pkg/lexer`,
`pkg/parser`, `pkg/sema`, `pkg/codegen` (71s), `pkg/native`, `pkg/compiler`,
`pkg/ir/...`, `pkg/target`, `pkg/wasm`, Phase 114 corpus **both legs in
isolation** (GoEngine PASS 452s, KCCParity ok 568s — run together they
exceed Go's 10m default and panic on timeout, a harness artifact rather
than a regression), Phase 122 KIRContinuity with the pin re-pinned
**9574 -> 9642** for the new lexer/parser/codegen lines and `kir verify`
passing on the new count, Phase 148/150D/151 gates, and the self-hosted
`check` of `src/compiler/main.kark` clean. Also recorded, and **corrected
2026-09-30**: this entry originally carried a real parity bug — *a
zero-argument call in expression position is dropped by the kcc C codegen*
(`let a = zero()` emitting a bare `zero;` on kcc). **It does not reproduce.**
`kcc build` emits the call in initializer position (`Value a =
karkain_user_zero();`) and both engines print `7`, so the claim is
**withdrawn, not filed**; the cosmetic newline after `Value a =` that made
it look dropped is a formatting artifact of kcc's codegen present for every
`let`. Evidence in `docs/audit/PHASE-151P0-BITWISE-BASELINE.md`. A claim
found to be wrong is recorded rather than deleted so the next reader knows
it was checked instead of re-investigating it. **151B is now unblocked** but
the encoder draft is still uncommitted.)

Also completed: **150D — Mach-O PIE + native OS targets + incremental decision**
(increment 150, slice D of 8; verdict **COMPLETE**). Increment 149's Mach-O was
*position-dependent* — flags without `MH_PIE`, one R+X `__TEXT`, a zeroed
`LC_DYLD_INFO_ONLY` — which is neither a valid modern executable nor loadable
as a PIE, and every address the backend bakes as an imm64 would have been
invalidated by a slide. `pkg/native/macho.go` now emits a conventional PIE:
`__PAGEZERO` (4 GiB hole at 0) → `__TEXT` R+X at `MachoBase` → **writable
`__DATA`** when the program allocates → `__LINKEDIT` for the rebase opcodes,
with `MH_PIE` (`0x200000`) set, `__DATA`/`__LINKEDIT` page-aligned so `fileoff`
and `vmaddr` agree mod page, and a **real rebase opcode stream** in
`LC_DYLD_INFO_ONLY` (`bind`/`export` stay zero — the image imports nothing and
exports nothing). **The load-bearing choice** is that the rebase sites are
*derived* from `machoRebaseSiteOffsets(b)` — the union of the `.rodata` and
arena patch lists, i.e. exactly the lists the addresses were resolved from — so a
hand-kept inventory cannot silently miss a site; a missed site in a PIE is not a
crash but an image that loads and dereferences a pointer nobody slid. The
increment-149 refusal of allocating programs on macOS is **gone** (its single
R+X `__TEXT` would have faulted on the arena's first bump-cursor store), and both
gates that pinned that refusal were flipped to assert a real validated image.
`parseMachO` became a real validator: MH_PIE, the exact segment set, each
protection, page-aligned placement, entry, `sizeofcmds`, and it **decodes** the
rebase stream, rejecting a stream with no `DONE`, bytes after `DONE`, a
non-POINTER type, the wrong segment or an over-long uleb128; `MachORebaseSites`
and `MachOHasDataSegment` are exported for gates. **Two real encoder defects
were caught by the byte-level goldens** and fixed: (1) `machoRebaseOpcodes`
conflated dyld's *cursor* (advanced by 8 per rebase) with the *last emitted
site*, so a site landing exactly on the cursor was silently **dropped** as a
duplicate, and a genuine duplicate produced a negative delta that fell through
the range check and encoded as a bogus forward hop of `0xf8`; fixed by tracking
`last` and `cur` separately and requiring `0 < d < 0x80`. Measured nuance: every
baked address is an imm64 inside a 10-byte `movabs`, so sites are ≥10 apart and
the dropped-site path was *latent* rather than live — both guards kept, since
that spacing is a property of today's emission, not of the encoding. (2) Three
test *fixtures* were wrong, not the code, and are recorded: `{0x80,0x51}` is a
valid uleb128 (10368) not a truncation; the arena base and limit are 10 apart,
not adjacent; and the "limit" is re-materialised as `arena +
heapHeaderLen + heapSize` (the arena **end**) because `emitAllocHelper` never
loads the stored limit field. **The incremental cache: refusal KEPT, on
evidence.** A new `BenchmarkNativeCompile` measures pure-Go emission at
**11–53 µs/program** (hello 11.0 µs, concat 34.0, map 20.2, PE concat 53.1,
Mach-O concat 25.9), so a whole-image content-addressed cache cannot repay
itself — the entire saving is smaller than the stat+read+hash of a lookup — and
a per-function split is **not sound** with today's emitter, which resolves every
intra-text reference *eagerly* (`rel32` in `Emitter.Bytes`, `.rodata`/arena
imm64 in the linker), so caching a function's bytes independently has no key
that keeps those references valid; it needs a real relocation model. The refusal
text now carries that reason and `TestPhase150D_IncrementalRefused` asserts the
**reason** ("monolithic", "relocation model"), not just the exit code.
Gates: `pkg/cli/phase150_native_targets_test.go` 6/6 (19.4 s, macOS allocating
build now real, with MH_PIE + writable `__DATA` + decodable opcodes asserted on
the CLI's own image); full `pkg/native` green (8.5 s) with the **19-image ELF
byte-identity differential still at zero drift** (Mach-O work touches no ELF or
PE byte) and the live PE suites; new `pkg/native/phase150d_macho_test.go`
(encoder goldens, decoder negatives, PIE pins, `__DATA`/arena-site assertions,
and an 8-case tamper table — cleared MH_PIE, non-R+X `__TEXT`, shrunk
`__PAGEZERO`, non-writable/unaligned `__DATA`, moved and truncated rebase
streams, bind opcodes present); `TestPhase148*` green; `pkg/parser`,
`pkg/lexer`, `pkg/sema`, `pkg/target`, `pkg/compiler` green; `go build ./...`
and `go vet` clean. Boundaries (documented, NOT defects): **Mach-O execution is
still unproven** (no Intel-mac runner; every Mach-O claim is structural, as in
149), rebase opcodes are `LC_DYLD_INFO_ONLY` rather than
`LC_DYLD_CHAINED_FIXUPS` (the form the existing load command already carried),
arm64 native and PE delay-load/TLS/SEH/signing stay out, and kcc native parity
is 151.

Also completed: **150C — register allocation** (increment 150, slice C of 8;
verdict **COMPLETE**). Int locals can live in callee-saved registers instead
of frame slots. The allocatable set is R12–R15, chosen because they are
callee-saved under **both** System V and Win64 and are referenced nowhere else
in the backend. Spilling needs no new machinery: a local that is not allocated
keeps its frame slot, so spilling *is* the pre-150C path, the frame slot stays
reserved, and the pushes happen outside the frame so every slot displacement is
unchanged. Allocation is planned once in `layout()` from the information the
existing layout pass already produced, before any emission, so prologue, body
and epilogue read one plan; a function that does not qualify leaves the map
empty and emits a byte-for-byte pre-150C prologue. The allocator engages only
under genuine pressure — more than `raMinLive` simultaneously-live int locals
**and** the function contains control flow, because in a straight-line body
every value is read once, so a push/pop pair would cost more than the load it
removes. Three access sites only: `emitLet` (RAX → register), `emitExpr`
(register → RAX), `emitExprStmt` (RAX → register); RAX remains the
expression-result register throughout and evaluation order is unchanged.
Evidence: below-threshold, engagement, spill, control-flow, determinism and
three live PE programs. Validated against the `nativeLegacyELF` byte-identity
table this increment kept green through every slice.
**Corrective changes (not a reopen):** the hardened PE output guard exposed 38
red subtests that the old `if out != ""` guard had been skipping silently, and
three real defects were repaired against the frozen baseline — a `print_int`
sign write that used a Linux-only raw `syscall` (so every negative integer
printed unsigned on Windows), a `push()` length of `oldlen + 8` instead of
`+1`, and a map key that the value's evaluation overwrote before it reached
`map_set`. All three are container-independent lowering, so the Linux CI leg was
failing for the same reasons. Full detail, gates and the reverted
`MovzxRegMem8` misdiagnosis: `docs/audit/PHASE-150-BASELINE.md` §12.

Also completed: **125A — Standard-Library Networking / Database / Web slice +
Windows Winsock linking** (verdict **COMPLETE**; three new stdlib modules,
six new examples, unconditional net-runtime emission on BOTH engines, and the
Windows `-lws2_32` link contract enforced across every generated-C linker.
Modules: `stdlib/net/net.kark` (`net_address`/`net_endpoint`/`net_dial`/
`net_serve`/`net_accept_next`/`net_recv`/`net_send`/`net_shut`/`net_error`/
`net_fd_open` — thin wrappers over `net_connect`/`net_listen`/`net_accept`/
`net_read`/`net_write`/`net_close`/`net_last_error`), `stdlib/http/http.kark`
(`http_make_request`/`http_make_response`/`http_new_headers`/
`http_parse_request`/`http_parse_response`/`http_parse_headers`/
`http_split_message`/`http_build_request`/`http_build_response`/
`http_request_send`/`http_get`/`http_post`/`http_listen`/`http_accept`/
`http_read_request`/`http_write_response`/`http_read_all`/`http_read_until`/
`http_close`), `stdlib/db/db.kark` (SQL-text engine: `db_engine`/`db_backend`/
`db_open`/`db_execute`/`db_query`/`db_result`/`db_last_error`/`db_last_count`/
`db_create`/`db_insert`/`db_select`/`db_update`/`db_delete`/`db_drop`/
`db_begin`/`db_commit`/`db_rollback`/`db_prepare`/`db_execute_stmt`/`db_format`/
`db_save`/`db_close`/`db_load`; documented `#karkain-db-v1` deterministic
pipe-delimited persistence; reported via `db_engine()`; written in canonical
Karkain for identical both-engine compile). Runtime emission: Go `pkg/codegen/
codegen.go` emits the net runtime **unconditionally** in the generated-C
preamble (+205 verified by the same gates that pin every byte), and the
self-hosted `src/compiler/codegen.kark` mirrors it (+202) so kcc output is
byte-identical; builtin registration in `pkg/sema/resolve.go` and checker
tables in `src/compiler/{checker,sema}.kark`. **Windows Winsock link contract
(real defect, root-caused and fixed):** because the preamble now references
Winsock unconditionally and MinGW gcc ignores `#pragma comment(lib, ...)`,
EVERY generated-C link on Windows needs `-lws2_32`. The Go host-native and
cross paths already gained it (`pkg/codegen/cross_target.go` `hostNativeFlags`
+ 3 cross-compiler branches); kcc paths use `winsockLibFlag()` in
`pkg/cli/kcc_engine.go` (stage-1 link, artifact link, sandbox run link + the
`phase95_parity_test.go` raw link). **Bootstrap defect fixed**: `pkg/bootstrap`
stage-1/stage-2/stage-3 `compileWithGCC` lacked the flag, so the bootstrap
compiler link failed with undefined `__imp_WSAGetLastError`/`__imp_WSAStartup`/
`__imp_getaddrinfo`/`__imp_socket`/`__imp_connect`/etc.; now appends `-lws2_32`
on Windows (runtime.GOOS guard). Legacy `phase88/89/90` test raw-gcc links also
gained `winsockLibFlag()`. Corpus: 6 new examples pinned in the Phase 114 gate
(→61 total, all both-engine): `examples/04-networking/01_tcp_echo.kark`
(print `4/ping/4/pong/4`-style loopback echo), `02_tcp_roundtrip.kark`,
`examples/06-database/01_db_crud.kark` (`db_create`/`db_insert`/`db_select`/
`db_update`/`db_delete`), `02_db_persist.kark` (`db_save`/`db_load` to a temp
file), `examples/07-web/01_http_loopback.kark`, `02_http_codec.kark`;
goldens byte-identical Go↔kcc (verified by targeted + full KCCParity runs).
Docs honesty fix: `docs/source/examples/{networking,database,web}.rst` + the
three category `README.md`s previously documented INVENTED surfaces
(`tcp_connect`/`socket_send`/`db_where`/`http_serve`, etc.) — rewritten to the
real module surfaces above, plus malformed `.. implemented:` → `:implemented:`.
KIR continuity: whole-tree KIR count grew **6645 → 6910** (net runtime +
builtins in `src/compiler/*.kark`), pin + note updated in
`pkg/cli/phase122_pipeline_ownership_test.go` (re-verified stable, all 7
subtests PASS 258s). Regressions green after the winsock fixes: `go build
./...`, `go vet` (cli/bootstrap/codegen/sema), TestPhase88/89/90 (full suite
86s), TestPhase95 (probes+conformance+engine-selection 167s), TestPhase101/
109/117 (kcc+stdlib edge), TestPhase122, TestPhase123, `pkg/bootstrap`
Stage-1 + all args tests (16s), `pkg/codegen`, net-example end-to-end
`run --engine go` AND `run --engine kcc` both print the identical golden
(`3/one/3/two/3` for 02_tcp_roundtrip). Documented environmental (NOT
defects): bootstrap Stage-2/Stage-3 (`TestBootstrap_Stage2SelfHosting`/
`BitwiseIdentity`) still hang/SEGFAULT on this ~4GB host — the pre-existing
kcc-build-mode OOM class, unchanged by this slice (Stage-1 GO-engine path is
the green gate on small hosts); the `TestPhase107_CodegenSpawnJoin` OOM flake
in full-tree `./pkg/...` runs also remains the documented class (passes
isolated). Reports: this record; `ROADMAP-PLAN.md` is a stale pre-50 planning
doc whose "Phase 124/125" (x64 backend / incremental-build v2) are unrelated —
AGENTS.md records the authoritative completion state.)
Also completed: **111** — Cross-Compilation
(`--target <triple>` is a real, explicit cross-compilation switch backed by
the Karkain-owned target model `pkg/target` (arch/os/env, canonical short
triples `x86_64-windows`/`x86_64-linux`/`aarch64-linux`/`wasm32-wasi` +
conventional long-form normalization, `Features`, host-vs-foreign
`SameMachine`); `karkain target` reports the host triple + full supported
matrix; the C-driver selection in `pkg/codegen/cross_target.go` compiles
same-machine targets with the historical host probe (byte-identical flags)
and cross targets with triple-prefixed GNU cross-gcc → clang `--target`,
failing deterministically with a cross-linker `ToolchainError` (exit 6, lists
exactly what was searched) when none exists — never a silent host fallback;
`karkain run --target <foreign>` is refused with a build-only hint (cross-run
needs an emulator/remote target); triple `karkain build` now emits real
native artifacts (PE32+ x86-64 machine field validated on this host —
previously Go-engine builds only transpiled to C); generated C self-describes
each target via a `karkain-target:` header comment + `KARKAIN_TARGET_ARCH_*`/
`KARKAIN_TARGET_OS_*` preprocessor defines. Honest matrix on the Windows x86_64
host: `x86_64-windows` PASS, `x86_64-linux` + `aarch64-linux` N/A (no
cross-linker on PATH — mechanism implemented, artifacts unverifiable here),
`wasm32-wasi` unchanged (Phase 108). In-language `target.os`/`target.arch`
builtins are intentionally post-111 (would require kcc-parity changes).
Gates: `pkg/cli/phase111_cross_compile_test.go` + `pkg/target/triple_test.go`;
regressions green: full `pkg/codegen`, Phase 105–110 CLI gates, `go vet`,
`go build ./...`. Report:
`docs/audit/PHASE-111-CROSS-COMPILATION-FINAL-REPORT.md`.)
Also completed: **110** — Profiling & Diagnostics
(`karkain prof <file.kark>` is a real CLI: it compiles and runs the program
once with opt-in, aggregation-based instrumentation and reports deterministic
data — per-function call counts + inclusive/exclusive/min/max/avg wall ns,
caller->callee call graph, folded (flame-graph) stacks, allocation metrics —
in `text` (default), `json` (`karkain-profile-v1` schema) and `folded`
formats, plus `--output <path>`. Implementation: `Config.Profiling` +
`Generator` profiling state (`profiling`, `profFID`, `profNames`, `curProfID`)
in `pkg/codegen/codegen.go` (`New` inits `curProfID:-1`), `initProfiling`
(source-order fid table) + `profID` helpers, and `GenerateAndCompile` injects
`profNameTableC(g.profNames)` + `profRuntimeC()` right after
`concRuntimeAPIC()` — a bounded static C runtime (`pkg/codegen/prof_runtime.go`:
K_PF_MAX_FUNCS 512/EDGES 4096/PATHS 4096/DEPTH 256/PATH 32/LIVE 8192,
`k_pf_overflow` flag, QPC on Windows reusing the preamble's already-included
`windows.h` prototypes — no manual decls, `clock_gettime(CLOCK_MONOTONIC)`
elsewhere, `#undef/#define malloc/free` wrappers emitted AFTER the preamble so
only generated user-code allocations are counted, JSON dump via
`atexit(karkain_prof_flush)` to `$KARKAIN_PROF_OUT`). Hook sites (enter after
frame_enter/set_line, leave on OpRet/fallthrough before frame_leave — also in
`genReturnStmt` after the frame value is computed; getArgs enter/leave; main
`karkain_prof_init()` before quantum_init) in `pkg/codegen/codegen.go` and
`pkg/codegen/emit_ir.go`. CLI: `pkg/cli/prof.go` (`ProfCommand` + `Profile`
schema + `RenderJSON`/`RenderFolded`/`RenderText` + `nsString` +
`parseProfDump` + `makeProfDumpPath` unique temp dump) and
`cmd/karkain/main.go` `prof` dispatch + `runProfCommand`/`printProfHelp`.
Exit codes re-used: 0 success, 1 failure (kcc target, wasm32-wasi target —
explicit "no silent native fallback" diagnostics, missing dump, program
failure), 2 usage (unknown `--format`, missing file via `ValidateKarFile`),
3 compile. Determinism proven: fib(18) = exactly 8361 fib calls, stable
schema/names/counts across runs; raw timings vary (never golden-tested).
Program stdout passes through. Boundaries (documented, rejected explicitly):
kcc engine deferred, WASM deferred, single-threaded (concurrency programs
out of scope), allocation metrics = only malloc/free text in generated code
(preamble helpers like make_string/make_map uninstrumented; structs are
map-based so our struct probes report count 0). Notes: `alloc(T,n)` raw
pointers emit broken `make_int(n) * sizeof(...)` on default builds (pre-existing,
unrelated); `while` requires parens `while(...)` — `while x < n {` WRONGLY
parses `if`/bodies into the condition (caused infinite-loop hangs in probes);
struct-in-array programs infinite-loop on both engines (pre-existing,
unrelated to profiling). Gates:
`pkg/codegen/phase110_profiling_test.go` (3: instrumentation markers + fid
order, opt-in — default builds carry NO hooks, compile+run+raw-dump validation
nat schema/overflow/fib 8361/main 1) + `pkg/cli/phase110_profiling_test.go`
(5: text report markers + passthrough, json schema/counts/edges via
`strings.Index(out,"{")` slice, folded stacks (skip passthrough lines), output
file, boundaries kcc/wasm/bad-format/missing-file). Regressions green: full
`pkg/codegen` 23.3s, CLI Phase 100–109 gates + conformance 59/59 + probes
corpus 524.7s, pkg/sema/runtime/wasm/compiler, lexer/parser/ir/ssa/hir/source/
module/diagnostics/backend/npu/pm, `go vet`, `go build ./...`. Examples:
`examples/profiling/{basic,recursion,hotspot}.kark` + README.
`prof` builds leave `*.c` files beside source (existing CLI behavior) — delete
generated `.c` before committing. Report:
`docs/audit/PHASE-110-PROFILING-DIAGNOSTICS-FINAL-REPORT.md`.)
Also completed: **109** — Standard Library v2
(Real `.kark` programs can `import std.string / std.collections / std.io /
std.encoding / std.crypto` through the normal toolchain on BOTH engines — Go
front end and the self-hosted kcc engine — byte-identical. Five canonical
`.kark` modules; eight byte-level runtime builtins backing the encoding/crypto/
collections surface (`hex_encode_bytes`, `hex_decode_bytes`,
`base64_encode_bytes`, `base64_decode_bytes`, `utf8_valid_bytes`,
`sha256_hex`, `sha512_hex`, `map_keys_of`) wired into the Go resolver
(`builtinNames` in `pkg/sema/resolve.go`), Go codegen preamble/helpers + genExpr
dispatch (`pkg/codegen/codegen.go`), kcc checker/sema tables
(`src/compiler/checker.kark`, `src/compiler/sema.kark` — incl. newly added
`readLineEOF`/`listFiles` arity-1 entries) and kcc C-helper emission
(`src/compiler/codegen.kark` `emitLine` preamble; helpers emitted as single
one-liners after `karkain_appendArray`). NIST FIPS 180 vectors (sha256 "abc"
`ba7816bf...`, sha256 "" `e3b0c442...`, sha512 "abc" `ddaf35a1...`) and RFC
4648 hex/Base64 verified byte-identical on both engines; malformed hex/base64
raise the SAME `runtime error: invalid (hex|base64) string at <file>:<line>`
(Phase 100 model) and `import std.does_not_exist` is rejected on both.
`kccAssembleSource` (`pkg/cli/kcc_engine.go`) is now module-aware (uses
`resolveSourcesRun`) and strips dotted `import std.x` lines (regex
`^[ \t]*import[ \t]+[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)*`), preserving
`import "C" { ... }` blocks. Go parser requires `while(...)` parens (`if` does
not). PowerShell 5.1 `Set-Content -Encoding UTF8` writes a BOM that breaks
mid-assembly module loads (`unexpected token '�'`) — write stdlib/.kark files
UTF-8-no-BOM. IO handles are shared: `io_close` before `io_delete_file` on
Windows or the file stays locked. String-array print differs (Go `["x"]` vs
kcc `[x]`) — examples iterate instead. Gates: `pkg/cli/phase109_stdlib_test.go`
(5 golden examples incl. UTF-8 byte round-trips `68c3a9...`, multi-module E2E
`examples/stdlib_v2` with `sha256("karkain") =
00e0cba20c10cac449eb885a9926a4b646f0ac163ed7fbc5704d9d8a057ef44d` +
determinism, module-assembly guard, negative suite, missing-module rejection)
+ `pkg/sema/phase109_builtins_test.go`. Regressions green: Phase 106/107/108
CLI gates, `pkg/wasm`, `pkg/compiler` (incremental), `pkg/codegen`,
lexer/parser/sema/ir/pm/source/diagnostics/module/backend/npu/runtime,
`go vet`, `go build`. WASM: new builtins are K108-gated (native-only) — no
WASM change, documented boundary. `stdlib/core`, `stdlib/math`, `stdlib/system`,
`stdlib/gpu`, `stdlib/async` remain behind this phase (non-canonical syntax /
no builtin backing). Report:
`docs/audit/PHASE-109-STANDARD-LIBRARY-V2-FINAL-REPORT.md`.)
Also completed: **108** — WASM Target
(Karkain-owned wasm32-wasi backend in new package `pkg/wasm/` — a
dependency-free handwritten WASM binary v1 emitter:
`module.go` (value model + encoder), `emit.go` (section serialization),
`runtime.go` (embedded WASI runtime: `fd_write` via
`wasi_snapshot_preview1.fd_write`, unboxed i64 ints `v=i64<<1`, boxed
container cells `(ptr<<1)|1` tag/len/data, heap base 0x10000 global 0,
scratch nwritten@0/iovs@8/digits@16–144, `rt_Write`/`rt_PrintValue`/
`rt_Box`/`rt_SetTag`/`rt_MkArray`/`rt_MkString`/`rt_Eq`/`rt_Ne`/`rt_Error`,
24 runtime bodies = wasm indices 1–24, user-func index =
`len(mb.Codes)+i+1`, rt.Eq=11, rt.Ne=12) and `backend.go`
(`CompileProgram` imports+pre-indexes user funcs first, walks FuncDecl
bodies, `scanUnsupported` K108-gates floats/maps/slices/C-interop/
concurrency with `error[K108]` diagnostics; `spew`-level no, no `I32Mul`/
`I32Shl` — `I64ExtendI32U;I64Const(8);I64Mul;I32WrapI64`, `BeginIf
(noResult)`=`04 40`). Root-cause fix: `eqLocals` had 7 entries
`{I32×6,I64}` so p7 was i32 while the shifted i64 accumulator wrote through
p7 → wasmtime `expected i32, found i64`; corrected to 6
`{I32×5,I64}` (comment `// p2=cellA p3=cellB p4=tagA p5=n p6=i p7=acc`).
CLI: `pkg/cli/wasm.go` `wasmBuildCommand`/`wasmRunCommand`/`findWasmtime`,
dispatched from BuildCommand/RunCommand on `--target wasm32-wasi`
(exit codes: ExitCompile=3 for K108, ExitEnv=6 = no wasmtime, ExitFailure=1,
ExitSuccess=0; `wasmtime run --dir . <tmp.wasm>` stdio passthrough;
findWasmtime: LookPath then `$HOME/bin/wasmtime{.exe}` — Windows mode has
no execute bits so dropped `Mode()&0o111`). Gates: 9 backend tests
(pkg/wasm/backend_test.go — TestHello/ArithmeticAndCalls/
ControlFlowAndRecursion/ArraysAndStrings incl. string equality/
RuntimeErrorDivByZero `main.kark:3`/DeterministicBuild/UnsupportedFeatures
6-case K108 table/BooleanLogic/ForIn) + 2 E2E CLI tests
(pkg/cli/phase108_cli_test.go, filename avoids go-build GOARCH trap:
`*_wasm_test.go` is build-constrained to GOARCH=wasm and lands in
IgnoredGoFiles on windows/amd64 — use non-GOARCH suffixes like
`phase108_cli_test.go`): TestPhase108WasmE2E builds
`examples/wasm/hello.kark` via real `karkain build --target wasm32-wasi` and
wasmtime-runs to byte-exact `hello wasmtime/42/done`, determinism test
proves byte-identical 2488-byte repeats. Regressions green: pkg/wasm full,
Phase 106/107 codegen+runtime gates, Phase 95/96/97/105/106/107 CLI gates,
`go vet`, `go build ./...`; compiled standalone `karkain.exe`
build+run byte-exact. kcc parity for the wasm target = documented post-108
boundary (Go engine is the reference). Report:
`docs/audit/PHASE-108-WASM-TARGET-FINAL-REPORT.md`.)
Also completed: **107** — Concurrency Runtime
(A work-stealing task scheduler with channels and actors usable end-to-end
from `.kark` through a compiler-neutral C runtime embedded in the generated
assembly. Runtime under `runtime/concurrency/c/`
(`karkain_conc.h`/`karkain_sched_impl.h`/`karkain_scheduler.c`/
`karkain_channel.c`/`karkain_actor.c`/`concurrency_main.c`): `karkain_sched_t`
workers with a bounded grab queue, per-worker wake condvar, shared pending
drain and no busy-spin stop; `karkain_task_t` heap cells (fn ptr + heap-owned
`ctx` freed by the runtime, atomic `done`, cv, `status` long — negative =
failure); bounded/unbounded blocking channels with deterministic
close-drain; actors as serialized dispatcher jobs over a mailbox with a
state-cell box; `karkain_conc_atomic_*` GNU atomic helpers in the runtime
only. Embedded via `runtime/concurrency/embed.go` (`//go:embed c/...`).
Compiler integration: parser `spawn(fn, args...)`/`receive(ch)` expression/
`channel(...)`+`actor(...)` keyword calls (legacy `receive(ch) -> var`
kept), sema `builtinNames`, codegen `pkg/codegen/conc_runtime.go` (recursive
pre-scan → `usesConcurrency` + stable spawn-site wrapper indices +
actor-handler ids; per-site `karkain_run_<idx>` wrappers; actor dispatcher
adopting returned state with int-0 = no change; `concRuntimeAPIC` Value
glue), `GenerateAndCompile` header/wrapper/glue emission gated on
`usesConcurrency`. Language surface: `spawn/join/wait_all/channel/chanSend/
chanClose/receive` and `actor/actorSend/actorState/setActorState/actorStop`
(`send` is a lexed keyword → `chanSend`). Gates: `pkg/runtime/
phase107_concurrency_test.go` (7 scenarios + >1M msg/s), `pkg/codegen/
phase107_concurrency_test.go` (7: spawn 42/10/-1/done, spawn statements,
channels 10/20/0, actors `6`, embedded markers, 999-task stress
`332833500`, generated-source presence), `pkg/cli/phase107_concurrency_test.go`
(2 E2E: `examples/concurrency/pipeline/main.kark` → `144/10/20/30/0/6` +
byte-identical repeats). Regressions green: full `pkg/cli` 1723.8s
(conformance 59/59 + all Phase 97–107 gates), whole `pkg/codegen`,
sema/parser/lexer/ir/pm/source/diagnostics/compiler/module,
backend/npu/runtime, `go vet`, `go build`; bootstrap stage-1 builds (Go
codegen change safe for the compiler's own sources); stage-2 build SEGFAULT
on the ~3.9GB-RAM host is the documented kcc-build-mode OOM class (no
`src/compiler` changes; concurrency codegen gated by `usesConcurrency`,
unused by compiler sources; Go-engine `check` of `src/compiler/main.kark`
clean). kcc already lexes/parses the keywords (`TK_SPAWN/TK_SEND/...`);
codegen parity is a documented post-107 boundary. Report:
`docs/audit/PHASE-107-CONCURRENCY-RUNTIME-FINAL-REPORT.md`.)
Also completed: **106** — SIMD & Vector Types
(Lane-vector types: `[N]f32`/`[N]f64`/`[N]i32`/`[N]i64` variable annotations
select Karkain-owned C lane types `karkain_<elem><width>x<lanes>` (float →
`__m128`/`__m256` with auto `-mavx` for 256-bit widths on x86; int → GNU
`vector_size` types), and `@simd_splat/add/sub/mul/div/sum` lower to portable
`karkain_simd_*` runtime helpers using GNU vector operators — one body serves
x86 intrinsics and ARM `vector_size` types; integer mul/div and every sum
reduce lane-wise via scalar loops. Type flow: SIMD declaration records
name→type in `Generator.simdVars`, operand dispatch takes lane width from the
vector operand, splat seed infers f32 vs i32 (raw literal or `.floatVal`/
`.intVal`, never an invalid Value→scalar C cast), `@simd_sum` reduces a lane
vector to a printable scalar Value, scalar-only operands keep the Phase 70 SSE
fallback. Integration: `pkg/codegen/simd_emit.go` (new) + `genSIMDDecl`/typed
`genSIMDExpr`/header-runtime assembly/`appendAVXFlags` in `pkg/codegen/codegen.go`,
SSA `lowerStmt` → raw-c SIMD decls in `pkg/codegen/lower.go`. Bonus hardening:
the Phase 14 AVX2 matrix kernel now uses portable `mul+add` (no
`_mm256_fmadd_pd`), so `-mavx2` builds no longer require `-mfma`. Gates:
`pkg/codegen/simd_emit_test.go` (7) + updated `phase70_test.go` +
`pkg/cli/phase106_simd_test.go` (3 E2E: golden executable output
40/-8/48/12/5/56/40, SIMD-vs-scalar differential, AVX assembly probe
`vaddps`-family under the pipeline's own `-O0 -mavx`). Regressions green: full
`pkg/cli` 940.5s (conformance 59/59, all Phase 97–105 gates), whole
`pkg/codegen`, sema/parser/ir, backend/npu/runtime/diagnostics, `go vet`,
`go build`; bootstrap stage-1 builds (Go codegen change safe for the
compiler's own sources); stage-2 build SEGFAULT on the ~4GB-RAM host is the
documented kcc-build-mode OOM class (no `src/compiler` changes; `@simd`
unused by compiler sources). kcc parity boundary documented (parser already
accepts `@simd_*` via `NODE_SIMD_BUILTIN`; semantic/codegen parity post-106).
Report: `docs/audit/PHASE-106-SIMD-VECTOR-TYPES-FINAL-REPORT.md`.)
Also completed: **105** — Error Recovery & Incremental Compilation
(Multi-error reporting: engine-agnostic project-wide syntax preflight
`pkg/cli/multierror.go` parses every unit file independently and renders ALL
recoverable parse errors in one invocation with exit 3 through BOTH check
engine paths — Go `CheckCommandFormatted` and default-kcc
`KCCCheckCommand`, which previously `[ok]`-ed multi-error inputs; the
resolve stage aggregates its diagnostics the same way, so
`examples/phase105_errors/` proves 6 recoverable parse errors (multierr.kark:
`@bad_attr_*` + `public <non-decl>` + expression-shape) and 3 resolve errors
(semantic.kark) surface together. Incremental compilation: content-addressed
whole-assembly cache in new package `pkg/compiler` (per-module content
sha256 + interface hashes — public func param types / struct-enum headers /
top-level var headers / imports only, never bodies; compiled/reused/
invalidated; dependency-aware invalidation; compiler-identity key; atomic
writes; failed builds never Store); `karkain build --incremental` /
`--incremental-cache` via `pkg/cli/incremental.go` and `--incremental` flags
in `cmd/karkain/main.go`; `karkain clean` purges `.karkain-cache`. Real
3-module example `examples/phase105/` (main+math+strings). Gates:
`pkg/compiler/incremental_test.go` (10) + `pkg/cli/phase105_incremental_test.go`
(3 E2E through gcc) + `pkg/cli/phase105_multierror_test.go` (5) — all PASS;
measured no-op 101 ms vs clean 2790 ms; post-clean rebuild byte-identical C
and stdout; full regression suite green incl. entire `pkg/cli` (conformance
59/59, all Phase 97–104 gates) 1066.8s, other pkg suites, `go vet`, `go build`.
Design decision (documented): whole-assembly cache; per-module `.o` TU
splitting deferred as post-105 work on the same interface machinery.)
Also completed: **104** — Debug Information (DWARF)
(Karkain-owned DWARF 4 debug sections in native executables:
`.debug_info`/`.debug_abbrev`/`.debug_str`/`.debug_line` emitted by
`DwarfEmitter` in `pkg/codegen/dwarf.go` from the Phase 84 `DebugInfo`
model — compile unit, subprogram per function with nested local variables,
base-type DIEs, `DW_AT_high_pc` size form over relocated addresses, and a
correct v4 line-number state machine with per-function end-sequence resets.
Self-hosted DWARF-4 reader `pkg/codegen/dwarf_parse.go` round-trips the
sections and powers the readelf-style `DwarfTextDump`; linker lays out
`SectionTypeDebug`; `NativeBuilder.Build`/`BuildMultiObject` attach DWARF
after `relocateDebugAddresses`; new `Executable.GetSection`,
`GetDebugSections`, `HasDebugSections`. Gates `pkg/codegen/dwarf_test.go`
(8 tests) + `pkg/cli/phase104_dwarf_test.go` (3 E2E through the real
pipeline) — all PASS; regressions green: conformance 59/59, Phase 102
Go+kcc goldens, compiler-sources self-check, probes, all pkg suites,
`go vet`. Known limitation (documented, NOT a defect): no ELF/PE container
writer yet, so debuggers/readelf remain on the gcc C-transpile path; the
DWARF sections are ready for embedding when a container writer lands.
Tier 3 (Phases 104–109) is now in progress.)
Also completed: **103** — Module System v2 (Core)
(`public` is a real export modifier accepted by BOTH engines: Go parser sets
`.Public` on func/type/enum; self-hosted kcc gained a `TK_PUB` branch mirroring
Go's parse-error contract (`public let` rejected on both engines). Qualified
calls `math.twice(21)` now resolve against the imported module's export set in
the Go resolver (`checkQualifiedCall`, `pkg/sema/resolve.go`) with precise
diagnostics — private cross-module call, missing `import`, undefined module
function, wrong-module target, cross-module duplicate — all exit 3. The
self-hosted parser lowers dotted calls onto the flat `karkain_user_*`
namespace identically for module qualifiers and record-idiom receivers
(`acc.deposit(10)` == `math.twice(21)` == bare callee); `C.*` stays dotted for
C-interop. Stdlib files are exempt from the private-export rule (framework API
surface; physical `public` markers deferred to the Phase 109 stdlib-v2
boundary). Acceptance: `examples/module_system/` byte-identical output on both
engines; 4 rejection fixtures `examples/module_system_errors/`; gate
`pkg/cli/phase103_module_test.go` (Go golden 4.8s, kcc golden 10.6s, kcc
accept-check, rejections, compiler-sources self-check 41.9s); regressions:
sema/parser/codegen/vet + Phase 97/99/100/101/102 + conformance 59/59 —
all green. Report: `docs/audit/PHASE-103-MODULE-SYSTEM-FINAL-REPORT.md`.)
Also completed: **99** — Self-Hosted Parser & Type Checker
(Certified: READY TO COMMIT WITH DOCUMENTED ENVIRONMENTAL LIMITATION — committed
and merged). **100** — Runtime Error Model (runtime error diagnostics with source
location, checked division/modulo/indexing, cross-engine parity). The self-hosted
compiler now parses the full language surface and type-checks programs itself:
`src/compiler/atypes.kark` (conservative static type inference: `inferType`,
`primitiveTag`, `isPrimitiveTag`, `typeDescription`, `annotationMismatch`; the
"a" prefix sorts it after `ast.kark` for the letter-order assembler) and
`src/compiler/checker.kark` (two-pass checker mirroring `pkg/sema/resolve.go`:
pass 1 `collectDecls`/`collectLocals`, pass 2 `checkStmt`/`checkExpr`/
`checkCall`/`checkIdent`; K101 undefined call, K102 undefined identifier,
K103 function/kernel arity, K104 builtin arity, K106 undefined struct type,
K107 duplicate definition, K108 break/continue outside loop, K109 calling a
type name, K112 primitive annotation/initializer mismatch — conservative,
provable-from-AST only, so the compiled corpus and the compiler's own sources
keep passing). `src/compiler/main.kark` `checkFile` runs `typeCheckProgram(ast)`
check-only: `error[K1XX]` lines map to exit 3, clean files still print `[ok]`;
build/run/test codegen untouched (bit-identical to Phase 98). Gate
`pkg/cli/phase99_selfhosted_test.go` (CorpusAccept, CrossFileDuplicateDetected
at assembly scope, ErrorFixturesRejected 14/14, CompilerSourcesTypeCheck —
assembled sources 214,127 bytes type-check clean) — PASS 54.58s; fixtures under
`examples/type_errors/`. Bootstrap identity PASS 347.60s, stage2==stage3,
1,432,956 bytes, SHA `aff1d624d9e52c2d`; isolated `pkg/cli` 634.128s and
`pkg/bootstrap` 571.688s; `go vet` clean. Harness stabilizers: bootstrap
subprocess timeout 2min→5min (measured clean transpile ~145–174s exceeded the
120s budget), and `phase88`/`phase95` tests pin `KARKAIN_ENGINE=go` (legacy
contract + stage-1 determinism) — no production semantics changed. Known
environmental limitation (documented, NOT a defect): on the ~4GB-RAM
limited-paging host, concurrent full-tree `go test ./pkg/...` runs stall
`TestBootstrap_BitwiseIdentity` and `TestConformanceCorpus_RunsClean`; both pass
in isolation. Full report: `docs/audit/PHASE-99-FINAL-REPORT.md`.
Also completed: **100** — Runtime Error Model
(Runtime error diagnostics with source filename and line number: division/modulo
by zero, array/string index out of range now report `runtime error: <kind> at
<file>:<line>` and exit(1) instead of silently returning zero. Both Go and
self-hosted kcc engines produce identical diagnostics. Implementation:
`karkain_runtime_error()`, `karkain_checked_div/mod/get/set()` in
`pkg/codegen/codegen.go` and `src/compiler/codegen.kark`, source file tracking
via `sourceBaseC()` and `fileBaseName()`, enhanced string concatenation to
support int/float/bool operands for diagnostic embedding. Test fixtures under
`examples/runtime_errors/` (7 error cases + 1 positive control), parity gates
`pkg/cli/phase100_runtime_test.go` and `pkg/codegen/phase100_runtime_test.go` —
all PASS.)
Also completed: **101** — Libc-Free Runtime Foundation
(libc-free/libm-free Karkain-owned runtime layer established: `runtime/freestanding/`
with arena allocator (`karkain_memory.c`), raw OS abstraction (`karkain_platform.c/h`),
I/O, string and math primitives that compile and link WITHOUT libc — gate
`pkg/runtime/phase101_freestanding_test.go` compiles and runs a hello program;
runtime error stack traces added end-to-end: `KARKAIN_MAX_FRAMES` 128,
`karkain_frame_enter/leave`, `karkain_set_line`, runtime-error `stack:` dump on both
engines (kcc and Go produce identical `inner:2/outer:5/main:9` frames for
`examples/runtime_errors/stack_chain.kark`); Go side: `pkg/codegen/codegen.go`,
`pkg/ir/ssa/ssa.go` (`Function.Line`), `emit_ir.go`; self-hosted side:
`src/compiler/codegen.kark` (frame helpers, `FuncDecl` prologue, return wrapper
`{ Value _karkain_fret = ...; karkain_frame_leave(); return _karkain_fret; }`);
latent self-hosted checker crash fixed (`kcc check` OOB on bare `return` empty
value nodes — empty-node guards in `src/compiler/checker.kark`) plus `parseFunc`
func-token line fix in `src/compiler/parser.kark`; regression gates
`pkg/cli/phase99_selfhosted_test.go` / `phase100_runtime_test.go` /
`phase101_stacktrace_test.go` all PASS (CompilerSourcesTypeCheck clean on all 9
self-hosted sources); GMP remains an intentional isolated boundary deferred to
Phase 109; pre-existing limitation (not a blocker): closure/`fn` codegen is broken
on both engines, covered by no gate, out of Phase 101 scope — docs under
`docs/audit/PHASE-101-FINAL-REPORT.md`).
Also completed: **102** — Native Runtime Core
(Karkain-owned libc-free runtime foundation `runtime/core/` stacked directly on
the Phase 101 freestanding layer: `karkain_mem` heap with real
`alloc/calloc/realloc/free` on an address-sorted coalescing free list; tagged
`Value` int/float/bool/string/array with codegen-parity naming/layout
(`ValueType`, `TYPE_*`, `make_int/…/make_array`, `values_equal`,
`value_truthy`); length-prefixed native strings `NativeString` (concat/slice/
compare/startswith/Value round-trip); native arrays `NativeArray`
(push/pop/get/set/clear, codegen-parity `Value** items` storage); value-level
I/O on freestanding write primitives; gate `pkg/runtime/phase102_core_test.go`
compiles core+freestanding with `-ffreestanding -nostdlib` and asserts exact
output. Directly-related freestanding fixes: `karkain_memory.c` rewritten as a
linked-segment arena (old arena reloc'd every outstanding pointer on grow and
could fail to make room — only guaranteed `add>=need`, not `add>=used+need`;
the old hello gate only ever allocated once, so it never tripped) +
`karkain_arena_reset`; `karkain_mem_reset` clears heap bookkeeping after arena
teardown. Compilers untouched (both engines keep passing); GMP/bigfloat and
map/option/result stay behind the Phase 109 boundary; codegen embedded-runtime
adoption is a future phase. Docs under `docs/audit/PHASE-102-FINAL-REPORT.md`).
Also completed: **102‑F** — Language Foundation Completion
(Language surface round-trip proven on BOTH engines with a golden-output
corpus: 13 targets under `examples/language_foundation/` (variables→functions→
recursion→arrays→strings→collections→control flow→structs→methods(record
idiom)→modules(sibling assembly)→application layout→error handling) producing
byte-identical stdout + exit codes on Go and kcc engines. Cross-engine parity
bugs fixed: kcc `parseStructDecl` dropped every top-level function after a `;`
field separator (`{ owner string; balance int }` ate the source to the next
`}`) — the application `deposit()` regression; Go BorrowChecker `fnRoot`
flag stops dead-name propagation out of function/lambda root scopes (params no
longer poison the global scope and false-flag struct-literal keys like
`Counter{ value: 0 }` as "used after scope end"); kcc C-style `for` empty-init
`for (; k < 3; ...)` and `for (let i = 0; ...)` (parseFor let/var init +
`"; "`/`is_truthy()` emission in `src/compiler/parser.kark`/`codegen.kark`);
Go `genForStmt` double-`;;` on let-init trim in `pkg/codegen/codegen.go`.
Gates `pkg/cli/phase102_foundation_test.go`: Go golden 44.6s PASS, kcc golden
(13 targets, isolated kcc) 30.5s PASS, compiler-sources self-check
(`check --engine kcc` of `src/compiler/main.kark`, Phase 99 gate survival)
55.6s PASS; targeted regressions green: Phase 99 self-hosted
(CorpusAccept/CrossFileDuplicate/ErrorFixtures 14/14/CompilerSourcesTypeCheck
58.8s), Phase 100 runtime parity, Phase 101 stack parity, pkg/codegen Phase 100,
pkg/sema Phase 51 borrow; `go vet` clean; `karkain fmt` semantic-preserving.
Not supported on either engine (kept out of corpus, parity preserved):
`float64()/bool()/string()` casts, closures/`fn` codegen, `const`, user
`import`, visibility. Known environmental limitation (not a defect): on the
~4GB-RAM host kcc BUILD mode for the full compiler sources OOM-stalls/SEGFAULTs
(known class, see Phase 99/101 notes); the low-memory `check` path passes.
Docs under `docs/audit/PHASE-102-LANGUAGE-FOUNDATION-FINAL-REPORT.md` +
SPEC §14 Capability Summary).
Also completed: **98** — NPU Integration into Compiler
(`@target(...)` function attribute implemented end-to-end: parser attaches the
attribute to `FuncDecl` (`pkg/parser/ast.go` `Target`, `parseTargetAttr` in
`pkg/parser/parser.go`, preserved by `pkg/parser/macro.go` expansion), semantic
validation in `pkg/sema/npu_check.go` (`targets: cpu, npu` — unknown targets
rejected with `error[K004]`, exit 3), C codegen emits a `// @target(...)`
comment marker, and `pkg/codegen/npu_compiler.go` adds the `NPUDispatcher`
with `DispatchRequest`/`DispatchResult` and matrix multiplication as the first
concrete NPU operation: `OpMatMul` dispatches to an available vendor NPU
adapter (intel/qualcomm/apple/amd/arm — `backend->Execute` must return computed
values) and ALWAYS falls back to the CPU reference backend (`pkg/backend/cpu`,
the correctness oracle) when no adapter is available, the adapter errors, or it
stubs out — so `@target(npu)` functions compile and run everywhere with no
NPU/SDK/driver/cloud dependency; the self-hosted compiler was taught the
attribute too (`src/compiler/parser.kark` `parseTargetAttr` claims top-level
`@target(name)` before `func`, `ast.kark` `setFuncTarget`/`funcTarget`, `codegen.kark`
emits the C comment instead of an invalid `target(npu);` statement), and the
default kcc engine's check/build/run/test paths run a Go-side NPU target
preflight (`kccTargetPreflight`/`kccStagedPreflight`) so `karkain check`
rejects unknown targets on BOTH engines; CLI wiring in `pkg/cli/checker.go`
(`npuTargetDiagnostics` in `AnalyzeSource`) + `pkg/cli/lint.go`; parity tests
`pkg/sema/phase98_npu_test.go` (8), `pkg/codegen/phase98_npu_test.go` (10,
mock NPU backend with software-emulated execute proving NPU==CPU results) and
`pkg/cli/phase98_npu_test.go` (8) all green; docs under
`docs/npu-targeting.md` + `docs/audit/PHASE-98-FINAL-REPORT.md`).
Also completed: **97** — Default kcc Engine + Manifest Dependency Resolution
(kcc is now the DEFAULT engine: `EngineFromEnv` returns `EngineKCC` for empty
env/unrelated `KARKAIN_ENGINE` values, Go selected only via explicit
`KARKAIN_ENGINE=go|Go|GO`; `--engine go|kcc` unchanged; manifest dependency
resolution wired into the source-assembly pipeline: new `kccAssembleSource`
(local deps → siblings → root last) feeds `KCCCheckCommand`/`KCCBuildCommand`/
`KCCRunCommand` temp-sandbox builds, `projectModuleSources` prepended to each
test driver in `KCCTestCommand` (dependency-aware test compilation), and
`resolveSources` (check/build/run) + `projectModuleSources` (test) pull
`pm.DependencySources` entries (local & workspace) for all engines; bootstrap
pipeline pins `KARKAIN_ENGINE=go` (`forceGoEngine` in `pkg/bootstrap`) so stage-1
still emits `src/compiler/main.c` through the Go front end; E2E exit-code tests
pin Go deterministically; parity gate `pkg/cli/phase97_parity_test.go` (6 tests:
default-engine flip, explicit Go fallback, local & workspace deps in assembly,
end-to-end kcc run using a dependency function, shared check/build/run/test
dependency-aware pipeline), plus existing parity gates (95/96) green and
`TestBootstrap_BitwiseIdentity` stage2==stage3 bitwise identical; docs under
`docs/audit/PHASE-97-FINAL-REPORT.md`).
Also completed: **96** — Self-Hosted kcc Owns the Test Runner
(kcc is the primary engine for `karkain test`: self-hosted discovery in
`src/compiler/main.kark` (`collectTestFiles` mirrors Go `findTestFiles` —
recursive `*_test.kark` discovery, sorted, single-file fallback, empty
directory reports "No test files found."), per-test driver synthesis
(parse → collect `test_*` → generated `main` calling selected tests),
gcc compile+run with per-test PASS/FAIL, full-file fast path, `--filter`
substring support, and Go-parity summary output (`N passed; M failed;
S skipped; T total`) parsed by `KCCTestCommand` (`karkain test
--engine=kcc` / `KARKAIN_ENGINE=kcc`) which maps `failed>0` → `ExitTest(4)`
and runs kcc in a temp sandbox; root-cause fixes: `INT==BOOL` `values_equal`
mismatch from `endsWith(...) == true` → bare truthiness for INT/BOOL, Windows
`system("./x")` → bare `.exe` name, empty-directory vs single-file
classification via `readFile`/suffix probe; parity gate
`pkg/cli/phase96_parity_test.go` (conformance parity 59 assertions, failing
test, single-file+filter, empty directory); bootstrap identity
`TestBootstrap_BitwiseIdentity` stage2==stage3 bitwise identical
(stage2/stage3 SHA `f39111a2…`) and conformance corpus 59/59 all pass;
docs under `docs/audit/PHASE-96-FINAL-REPORT.md`).
Also completed: **95** — Self-Hosted kcc Owns the Core Pipeline
(self-hosted compiler from `src/compiler` is the primary engine for
lex+parse+sema+C codegen; `karkain check/build/run --engine=kcc` or
`KARKAIN_ENGINE=kcc` decompiled through kcc; `pkg/cli/kcc_engine.go` with
`KCCCheckCommand`/`KCCBuildCommand`/`KCCRunCommand` (temp-sandboxed run), a
staleness check rebuilding `kcc.exe` when any `src/compiler/*.kark` is newer,
and Go fallback for LSP/test-runner/exotic backends; CLI `--engine go|kcc`
flag + env wiring in `cmd/karkain/main.go`; kcc parity fixes for type-keyword
annotations, unparenthesized if, map/struct literals, slices, index/member
assignment, assertions, appendArray Value* and struct-decl comments;
parity gate `pkg/cli/phase95_parity_test.go` proving kcc reproduces all 12
probe goldens + all 11 conformance files (59 assertions); verified
`TestBootstrap_BitwiseIdentity` stage2==stage3 bitwise identical;
docs under `docs/audit/PHASE-95-FINAL-REPORT.md`).
Also completed: **94** — SSA Optimization Pipeline
(Multi-pass optimizer: Mem2Reg, FoldConst with algebraic simplification,
CSE, DCE, LICM for natural loops; Pipeline orchestrator with fixpoint
iteration and stats; 49 passing tests including benchmarks; `pkg/ir/ssa/`).
Also completed: **93** — Typed SSA IR
(TypeRegistry, TypeBits, TypePromote, TypeIsCompatible, dominance tree
(Cooper et al.), liveness analysis, SSA verifier; 30 tests; `pkg/ir/ssa/`).
Also completed: **92** — HIR Infrastructure
(High-Level IR with typed nodes: 20 expression kinds, 16 statement kinds,
19 type kinds, AST→HIR lowering via BuildHIR(), Format() for debug output,
7 passing tests including 5-program round-trip; `pkg/ir/hir/`).
Also completed: **91** — Comprehensive Validation & Release Decision
(audit of all documentation for consistency: SPEC.md version 0.14.0→1.0.0,
self-hosted compiler reference Phase 56→88; stdlib.md import examples updated
for async/gpu modules; full regression suite GREEN: lexer/parser/sema/ssa/pm/
codegen/backend/npu/source/module/diagnostics all pass, CLI passes with 300s
timeout for conformance corpus; release decision: KARKAIN 1.0 — RELEASE READY;
`docs/audit/PHASE-91-FINAL-REPORT.md`).
Also completed: **51** — Borrow Checker Lexical Scoping
(scope-stack identity hardened for shadowing, borrow reversion via declaring scope,
use-after-scope-end diagnostics, escape-analysis flag wiring, Groups A–I tests).
Also completed: **81** — Compiler Correctness (immutable/mutability semantics,
escape-analysis wiring, executable probes under `examples/phase81-probes/`,
diagnostics hardening; unparenthesized `if` + single-path `%`).
Also completed: **82** — Language Conformance, Examples & Developer Tooling
Foundation (native conformance corpus `conformance/` — 9 files, 48 `func test_*`
tests through the real front end + C runtime, self-contained file scope via
`testFileOwnScope`; deterministic probes corpus `examples/probes/` — 11 golden
output programs enforced by `pkg/cli/probes_corpus_test.go`; algorithm corpus
grown to 21 dirs (factorial/fibonacci/gcd/lcm/sieve/power/absolute_value);
toolchain contract `check --format=json` (`karkain-diagnostics-v1`, real parse
columns via `Parser.ErrorCols`) + `fmt`/`fmt --check` (idempotent token-level
canonicalizer); real LSP served by `karkain lsp`/`language-server`; `ide info`
JSON contract; VS Code extension rebuilt (`extension.js` commands check/compile/
run/format, fixed manifest, corrected grammar) validated by
`pkg/cli/vscode_extension_test.go`; CI runs conformance + format checks; docs
under `docs/audit/PHASE-82-*`).
Last completed: **83** — Compiler Symbol Namespacing, True Diagnostic Spans &
LSP↔CLI Pipeline Sharing (deterministic `karkain_user_*` C namespace for user
functions — Go `userFuncC` + self-hosted `codegen.kark` mirror — fixes
C-library collisions like `abs` and makes user functions that shadow builtins
win; `E-K-RES` true columns: lexer 0-based byte columns, parser `Col`/`EndCol`
spans surviving macro expansion, optional `endColumn` + `excerpt` fields in the
`karkain-diagnostics-v1` contract; new `pkg/source` line-index/excerpt package;
single `cli.AnalyzeSource` driver shared by `karkain check` and the LSP with
real-time `didChange` diagnostics sync; conservative undefined-identifier
resolution; array-return semantics; conformance corpus 48→59 tests in 11 files
+ `namespace` probe golden (12 total); docs under
`docs/audit/PHASE-83-FINAL-REPORT.md`).
Last completed: **94** — SSA Optimization Pipeline
(Multi-pass optimizer: Mem2Reg, FoldConst with algebraic simplification,
CSE, DCE, LICM for natural loops; Pipeline orchestrator with fixpoint
iteration and stats; 49 passing tests including benchmarks; `pkg/ir/ssa/`).
Last completed: **93** — Typed SSA IR
(TypeRegistry with 14 primitive types, TypeBits/TypePromote/TypeIsCompatible
type-lattice, Cooper et al. iterative dominance tree (DomTree with IDom,
DomChildren, Dominates/StrictlyDominates/DominanceFrontier/DomTreeDepth),
iterative liveness analysis (LiveRange, Interferences, NumLiveAt),
SSA verifier (undefined register, unterminated block, undefined block target),
30 passing tests across `typed.go`, `dom.go`, `liveness.go`, `typed_test.go`;
`pkg/ir/ssa/`).
Last completed: **90** — Production Release Gate / Karkain 1.0
(production build workflow verified, CLI commands validated: check/build/fmt/lint,
stdlib imports work, runtime type discrepancy resolved as intentional bootstrap
limitation, release acceptance test, 15 focused Go tests, version 1.0.0 consistent,
40+ total tests pass; `docs/audit/PHASE-90-FINAL-REPORT.md`).
Prior completed: **89** — Self-Hosted Runtime & Toolchain
(Karkain-owned runtime boundary with Value type system, container ops,
I/O primitives, platform abstraction, initialization contract;
runtime/ directory with 5 boundary docs; acceptance test proving
self-hosted compiler → C23 → gcc → native executable pipeline;
12 focused Go tests; `docs/runtime.md`; `docs/self-hosted-compiler.md`).
Prior completed: **88** — Self-Hosted Compiler Foundation
(self-hosted Karkain compiler compiles via bootstrap: src/compiler/*.kark
→ C23 → native executable; lexer/parser/AST/sema/codegen in Karkain;
7 representative test programs; 8 focused Go tests; build script;
docs under `docs/self-hosted-compiler.md`).
Prior completed: **87** — Standard Library Foundation
(stdlib structure with core/string/collections/math/io/system modules,
`std.*` import resolution wired into module graph via `findStdlibDir`,
6 focused module-resolution tests; `docs/stdlib.md`).
Prior completed: **86** — Developer Toolchain
(test timeout safety via goroutine+select with 30s default, multi-file
formatter (`karkain fmt .` recursive), exported `Canonicalize` for LSP
reuse, `textDocument/formatting` LSP support, `ExitLint(7)` exit code,
8 focused tests; docs under `docs/audit/PHASE-86-FINAL-REPORT.md`).
Prior completed: **85** — Native Build & Linking Integration
(NativeBuilder orchestrating Object→Linker→Executable pipeline via
`NativeBuilder.Build` and `BuildMultiObject`; CLI integration:
`--target=native-link` flag dispatches `BuildCommand`/`RunCommand` to
`nativeBuildCommand`/`nativeRunCommand`; KOBJ binary artifact format
(sections/symbols); debug address relocation from 0-based counters to
actual linked .text base (0x1000+) via `relocateDebugAddresses`;
SourceAddressMap built from relocated DebugInfo; 8 focused NativeBuilder
tests + 6 CLI integration tests; docs under `docs/native-codegen.md`).
Prior completed: **84** — Native Codegen, Linker & Debug Information
(Karkain-owned object model: sections/symbols/relocations/debug-info;
scope-aware SymbolTable with `karkain_user_*` namespacing via
`CollectSymbolsFromAST`; RelocationManager with Addr32/64, PCRel32/64,
PLT32, GOT32 and byte-level application; Linker (symbol resolution,
section layout, entry-point handling, Executable production);
DebugInfoBuilder + SourceAddressMap bidirectional source↔address mapping;
CodegenDiagnostics wrapper reusing Phase-83 `E-K-CG` diagnostics;
NativeGenerator.GenerateObject AST→Object path; 48 focused tests across
6 new test files; docs under `docs/native-codegen.md`).
Prior completed: **79** — Compiler Integrity, IR Architecture & Self-Hosting
Readiness Audit (evidence-based audit: pipeline, dependency map, Math/Tensor/SSA
IR, CPU/GPU/NPU parity, determinism, optimization boundaries, tests,
BUG-1..8 regression, self-hosting readiness; Phase 80 gate = READY WITH
PREREQUISITES; docs under `docs/audit/PHASE-79-*`).
Prior completed: **78** — NPU Optimization (fusion, memory planning, INT8/INT4 quantization, MLIR codegen);
**70-78** Math/Tensor/NPU chain (see below); **52-69** value/SSA/closures/slices/self-hosting/actors/GPU/quantum/stdlib/borrow/optimizer.

### Completed: Package Manager Hardening (P0)
Deterministic resolver (`pkg/pm/resolver.go`), lockfile-integrated workflows
(`pkg/pm/flow.go`: `ResolveAndLock`, `FetchLocked`, `ResolvedDetails`,
`TreeLines`, `NewProject`), fetch cache safety (atomic temp→rename + checksum in
`FetchModule`).

### Completed: CLI Toolchain (Batches B1–B4) + KTF-001 + KTF-002
Full CLI surface (`bench/lint/explain/clean/workspace/*/target/config/pkg audit
--json/pkg verify --json` + exit-code scheme + `--filter`), the native test
foundation (`karkain test`: language-level `assert/assert_eq/assert_ne`, KTF-001
model, deterministic discovery/execution, `--filter`), and the compile
pass/fail corpus (`karkain test --compile [dir]`: manifest-driven, real lint
pipeline diagnostics, gcc-gated pass cases, exit 4 on failure). Reports:
`docs/audit/KTF-001-REPORT.md`, `docs/audit/KTF-002-REPORT.md`,
`docs/audit/CLI-COMPLETION-IMPLEMENTATION.md`, `docs/audit/CLI-COMPLETION-MATRIX.md`. CLI wiring under single `karkain.exe`: top-level
`new/remove/update/list/tree/fetch` (incl. `karkain pkg ...` aliases);
`update` now re-resolves and writes `karkain.lock`; `fetch` uses the lockfile.
Registry/git fetching remain explicit "not available" errors (not faked).
Tests: `pkg/pm/resolver_test.go`, `pkg/cli/package_cli_test.go` (E2E). Audit:
`docs/audit/PACKAGE-MANAGER-AUDIT.md`,
`docs/audit/PACKAGE-MANAGER-IMPLEMENTATION.md`. Deferred recommended next step:
wire manifest dep resolution into build/run/check (avoided to keep compiler
pipeline stable).

### Completed: Math/Tensor/NPU Chain (Phases 71–78)

```
71 (Math IR) → 72 (Tensor IR) → 73 (CPU Backend)
                                      ↓
                                 74 (Autodiff Integration)
                                      ↓
                                 75 (Backend Abstraction)
                                    ↓        ↓
                               76 (GPU)   77 (NPU) → 78 (NPU Opt)
```
All 8 phases built, tested (full suite green), committed and pushed to `main`.
Backends: CPU reference (`pkg/backend/cpu`, embedded C23 runtime, correct GCC E2E),
GPU/WGSL (`pkg/backend/gpu`), NPU abstraction + 5 vendor adapters (`pkg/npu/*`).
NPU optimization passes: fusion, memory planning, quantization, Karkain-owned MLIR dialect.

### Phase Dependency Chain (Math/Tensor/NPU)

```
71 (Math IR) → 72 (Tensor IR) → 73 (CPU Backend)
                                      ↓
                                 74 (Autodiff Integration)
                                      ↓
                                 75 (Backend Abstraction)
                                    ↓        ↓
                               76 (GPU)   77 (NPU) → 78 (NPU Opt)
```

### Key Design Decisions

1. **No Tensor keyword** — NPU/math ops work on existing `array` types
2. **No Google TPU** — NPU targets Intel/Qualcomm/Apple/AMD/Arm only
3. **Math IR is Karkain-owned** — not ONNX, not MLIR, not vendor-specific
4. **Tensor IR is Karkain-owned** — not NumPy, not PyTorch
5. **CPU is reference backend** — correctness oracle before any accelerator
6. **NPU is a backend** — not the foundation, not the language

## Guiding Principles

1. **Maturity over features** — depth, correctness, performance, verification before expansion
2. **Semantic foundations first** — value representation, ownership, lifetimes, IR before features
3. **Working > ambitious** — fix broken fundamentals before adding new capabilities
4. **Incremental verification** — every phase must compile, pass E2E, pass all tests

## Testing

Run the full test suite before committing:
```
go test ./pkg/lexer/... ./pkg/parser/... ./pkg/codegen/... ./pkg/pm/... -count=1
```

All tests must pass before committing.


Also completed: **151B — the machine-code encoder in kcc** (increment 151,
slice B; verdict **COMPLETE**). The "subtle slice" the 151 baseline calls out:
the Go emitter's eager label resolution is what makes byte-identical images
possible, so the port reproduces that discipline rather than improving on it.
New `src/compiler/native_emit.kark` (byte buffer, label table with linear-scan
lookup, rel32 fixups recorded as (position,label) pairs and resolved in one
finish pass, imm64 placeholders recorded for a linker and never resolved here,
REX/ModRM mirroring pkg/native exactly including suppressing a redundant
0x40, and two error[K117] refusals: undefined label and duplicate label).
Karkain has no structs, so the emitter state threads through one array with
fixed slots. New `native-encode` subcommand with Go-side dispatch
(`pkg/cli/native_encode.go`) taking **no input file** — the reference
sequences are compiled into kcc, which is what makes the comparison a
comparison of two *implementations* rather than two invocations of one, and
there is deliberately **no Go fallback** (a Go encoder producing the same
bytes would pass the gate while proving nothing about kcc — the exact
dishonesty 151 was opened to remove). Gate
`pkg/cli/phase151b_encoder_test.go` 7/7 PASS (21.0 s) built as a **differential,
not a golden**: every expected value is produced by calling the real
`pkg/native.Emitter` in the test, because a golden would pin kcc against a
transcription of the Go code and pass when both copies are wrong the same
way. Four deliberately independent layers, each catching a different class of
wrong: (1) differential vs the oracle catches any byte difference; (2)
displacements computed from first principles catches a *shared* sign error;
(3) a stated-bytes disassembly golden catches *shared* drift in the sequence
definition; (4) an independently computed constants table catches a mistyped
selector. Plus determinism, both refusal paths, and a vacuity guard that no
sequence is empty. **Two real bugs found and fixed, both by decoding bytes by
eye rather than by any test**: (1) **every decimal constant in the table was
wrong** — `0xFF` written as 597 (`0x255`), `0x0F` as 21 (`0x15`), `0x90` as
90 (`0x5A`) — because Karkain has no hex literals so the values were hand
converted, and the conversion read decimal-looking strings as hex; the output
`4010445400141000000005541` was not x86 at all. (2) **ModRM double-counted the
mode field** — `192 + (mod<<6) + ...` where `192` (0xC0) *is* `mod=3` already
shifted, so `mod=3` produced 392, truncating to `0x88`, a memory operand where
a register operand was meant (`add rax,rcx` encoded `48 01 88` instead of
`48 01 c8`). Bug 2 is instructive: the imm64 and multi sequences contain **no
ModRM at all**, so two thirds of the corpus was unaffected and a differential
over them would have stayed green — only the loop sequence exposed it, and only
by being decoded by eye. Both are now gate-pinned, and bug 2 is
**mutation-verified** (reintroducing it fails the differential with exactly
those bytes). A third, smaller finding: `pkg/native.Emitter` had **no
`Nop()`**, so the Go mirror could not reproduce the two padding bytes in the
imm64 sequence; rather than drop the padding (load-bearing — a forward fixup
whose displacement happens to be zero produces identical bytes whether the fixup
pass ran or not) a `Nop()` was added to the Go emitter, since a primitive on
only one side of a bit-exact port is an asymmetry that would surface later
anyway. Regressions green: `go build ./...`, `go vet ./pkg/... ./cmd/...`,
`pkg/lexer|parser|sema|codegen|compiler|native`, Phase 151/151B/150D/148 gates
(18.0 s), Phase 122 KIRContinuity with the pin re-pinned **9642 -> 9889**, and
the kcc self-check of `src/compiler/main.kark` clean. **Boundary stated, not
papered over:** there is **no direct execution proof** of the kcc-encoded
bytes and none is claimed — the argument is transitive (kcc's bytes are
byte-identical to pkg/native's, whose PE images *are* executed on this host by
the 145-150 suites), and executing kcc-encoded bytes directly would need the PE
PEB bootstrap, which is program.go's job (151A/151C), not the encoder's. The
opcode subset is representative (mov imm32/imm64, add/sub reg-reg, jnz, jmp,
call, nop, ret) — enough to prove the *mechanism* byte-for-byte; the remaining
~80 primitives are mechanical now and are 151A/151C work. Report:
`docs/audit/PHASE-151B-ENCODER-FINAL-REPORT.md`. **Next: 151C** — the three
containers (ELF, PE with the PEB bootstrap and Win64 boundary, Mach-O PIE with
rebase opcodes) in kcc, matching Link/LinkPE/LinkMachO byte for byte; the
baseline's risk register still stands, and PE is the hardest container to match
and may need to land after ELF.

Also completed: **151C — the ELF64 container writer in kcc** (increment 151,
slice C; verdict **COMPLETE — ELF**; Mach-O and PE are 151C2/151C3, see below).
The baseline's risk register said PE is the hardest container to match byte for
byte and "may need to land after ELF"; the evidence says the same is true of
Mach-O, so the slice is scoped to ELF and the other two are named, not omitted.
**The container could land BEFORE the value model**, which is why 151C is
reachable while 151A is still open: `native.Link` takes already-encoded bytes
(text, rodata, data) plus two offsets and knows nothing about functions, arrays
or strings, so the container is pure serialisation and is provable against
FIXED INPUT BYTES. New `src/compiler/native_elf.kark`: the full image
(identification, 64-byte header, one R+X PT_LOAD, an optional second R+W
PT_LOAD for the arena, .text, .rodata, a zero-filled gap to the page boundary,
the arena), `natAlignUp` written as "add then clear the low bits" (`x - (x&0xFFF)`)
because Karkain has no `&^`, LE field writers mirroring put16/32/64, hex
decode because Karkain has no byte string literal, and one refusal for an
unsupported text offset. New `native-elf` subcommand + Go-side dispatch, same
no-Go-fallback contract as 151B. Gate
`pkg/cli/phase151c_container_test.go` 5/5 PASS (19.7 s) as a **differential**:
every expected image comes from calling the real `native.Link`, and structural
validation is done by the **ORACLE's** `Parse` rather than by kcc's own code
(a check in the writer's language would share its assumptions), with the layout
facts read out of the IMAGE via `readPh64` rather than from the writer's
variables. **Two layout decisions pinned**: the header count follows the
ARENA and nothing else, so a heapless program gets exactly one PT_LOAD and .text
immediately after it — the pre-150B layout, byte for byte, which is what keeps
increment 149's identity pins honest (the `rodata` case exists to prove the
count follows the arena and not the rodata); and the arena is page-aligned by
OFFSET, not sized to a page, so p_offset and p_vaddr share the same residue
modulo 4096 while the R+X segment stops before it so the two mappings cannot
overlap. **Three defects found — one of them mine, in the test.** (1)
**`entryOffset` is a FILE offset, not a `.text`-relative one**: it is written as
`BaseAddr + entryOffset` and compared against `BaseAddr + textOffset`, so a
text-relative value lands before .text and the loader rejects it as "entry
outside image". The first gate draft passed 15 meaning "15 bytes into .text" and
every image was rejected; the diagnostic NAMES THE WRITER, so the mistake reads
as "kcc emitted a bad entry" when the test had asked for an entry outside .text.
Documented in the source, in the test constant, and in the report. (2) The same
test asserted the arena image's total SIZE was a multiple of 4096; it is not and
should not be — the arena is placed at a page-aligned offset and its length need
not be a whole number of pages. (3) The arena fixture's hex was 94 characters, so
it decoded to **47** bytes, not the 32 its comment claimed, making the image 4143
bytes where 4144 was expected — no writer involved, my own arithmetic when reading
the fixture; the 151B lesson applies, measure rather than count by eye.
Mutation-verified: removing the arena page-alignment fails the differential.
Regressions green: `go build ./...`, `go vet ./pkg/... ./cmd/...`,
`pkg/native|lexer|parser|sema|codegen`, Phase 151/151B/151C/150D/148 gates,
Phase 122 KIRContinuity with the pin re-pinned **9889 -> 10031**, and the kcc
self-check clean. **Boundary stated, not claimed:** no execution proof — the
argument is transitive (kcc's images are byte-identical to Link's, whose ELF
images are executed by the 145-150 Linux gates) and there is no native-ELF
runner on this host; and the images carry a real 151B-encoded loop body, not a
whole program (no entry stub, no syscall tail, no PEB bootstrap — those arrive
with 151A's value model, and 151D is what flips `kccOwnsNativeTargets`).
Report: `docs/audit/PHASE-151C-ELF-CONTAINER-FINAL-REPORT.md`. **Next: 151C2
(Mach-O, then PE), then 151A (the value model) and 151D.**

Also completed: **151C2 — the Mach-O PIE container writer in kcc** (increment
151, slice C2; verdict **COMPLETE — Mach-O**; PE is 151C3). Mach-O is the
SUBTLE one of the three containers: it is a load-command chain sized by its own
contents (__TEXT holds the header, the header holds the load commands,
__LINKEDIT is placed after the body), and one extra LC_SEGMENT_64 (72 bytes)
appears only when the program needs a writable arena — which moves .text and
therefore moves the very offsets the rebase stream addresses, so the writer and
the stream encoder are entangled where ELF's header count is a simple
consequence of whether data is present. New `src/compiler/native_macho.kark`:
the full image (32-byte header, __PAGEZERO/__TEXT/(__DATA)/__LINKEDIT,
LC_DYLD_INFO_ONLY, LC_LOAD_DYLINKER, LC_MAIN, .text, .rodata, the page gap, the
rebase stream); `natMachoRebaseOpcodes`; `natAppendUleb`; `natSortInts` (an
insertion sort, because Karkain has no sort and a program has tens of sites);
`natMachoTextOffset` as a FUNCTION not a constant for the same reason the ELF
header count is; and `natMachoSegCmd` writing the 16-byte fixed-width name
character by character through the compiler's existing `asciiVal`. The rebase
stream keeps 150D's `cur`/`last` distinction: `cur` is the CURSOR (the address
dyld visits next, advanced by 8 after every rebase) and `last` is the last slot
emitted. Two sites 8 apart are ADJACENT pointer slots, not a duplicate, so the
stream repositions once and rebases twice — conflating the two silently DROPS a
site, which is not a crash but an image that dereferences a pointer nobody slid.
New `native-macho` subcommand + Go-side dispatch; the three container/encoder
commands now share one `kccSubcommand` helper since they genuinely are the same
shape (no input file, no fallback, and **refusal lines treated as DATA** rather
than build failures, because the corpus deliberately includes refusal cases).
Gate `pkg/cli/phase151c2_macho_test.go` 6/6 PASS (37.7 s) as a **differential**
against the real `native.LinkMachO`, with structural validation done by the
**ORACLE's** `ParseMachO`/`MachORebaseSites`/`MachOHasDataSegment` rather than by
a check written here (a check in the writer's own language would share its
assumptions). The four reference cases make the stream shapes real rather than
decorative: `single` (3 segments, 1 site), `arena` (4 segments, 2 sites, so .text
moves 72 bytes and the sites must move with it), `nosite` (a PIE with no baked
addresses still needs a valid SET_TYPE+DONE stream — the case that catches an
encoder emitting nothing at all), and `adjacent` (sites 8 apart, exercising the
`d==0` branch where the cursor already points at the next site). **Two real bugs,
both the 151B constant class — and I repeated the mistake**: I wrote
`LC_DYLD_INFO_ONLY` as 2147484194 (it is 0x80000022 = 2147483682) and `LC_MAIN`
as 2147484712 (it is 0x80000028 = 2147483688), every other constant being
right. The consequence was silent and DOUBLY confusing: the oracle reported "no
LC_MAIN", a structural complaint that reads as "kcc built a broken image", and a
test scanning for the rebase stream found no matching command, fell back to
offset 0 and read the **whole image** instead of the stream — inventing a second,
entirely spurious fault out of the first. I already had a constants gate for the
encoder and still hand-wrote two in the new file. **The guard is now added at the
point of writing new code rather than remembered afterwards**:
`TestPhase151C2_MachOConstantsAreIndependentlyComputed` asserts the header fields
and the set of load-command ids. One wrong expectation, in the test: the
adjacent-site test initially failed with "2 SET_SEGMENT_AND_OFFSET, want 1", which
was NOT a writer bug but §4.1's second symptom, and the initial diagnosis pointed
at the rebase encoder, which was correct all along — recorded because that
misattribution is what the 151C entry-offset trap also invites.
**Mutation-verified**: making the `d==0` branch emit a redundant reposition fails
TWO layers — the byte differential (4106 vs 4103 bytes) and the adjacent-site
opcode count. Regressions green: `go build ./...`, `go vet ./pkg/... ./cmd/...`,
`pkg/native|lexer|parser|sema|target|codegen` (codegen 60.5s; its
`TestPhase107_CodegenSpawnJoin` failed once in a COMBINED run and passes in
isolation at 3.8s — the documented ~4GB-host OOM class, not a regression, this
slice touching no codegen), Phase 151/151B/151C/151C2/150D/148 gates, Phase 122
KIRContinuity with the pin re-pinned **10031 -> 10264**, and the kcc self-check
clean. **Boundary stated, not claimed:** **no execution proof** — the images are
byte-identical to LinkMachO's and every structural and rebase claim is checked
against the oracle, but there is no Intel-mac runner, so every Mach-O claim in
this repository has been structural since increment 149 and this slice does not
change that. The rebase sites are SUPPLIED by the reference cases rather than
derived, because deriving them needs the value model (151A); what this increment
proves is that the writer places whatever list it is given at the right file
offsets and encodes it correctly. **PE (151C3) is deliberately left for its own
slice and is the one that matters most for the increment's purpose**: it is the
only container that can be EXECUTED on the dev host (PE images run in increments
145-150), so landing it lets the "no direct execution proof" boundary be
CLOSED rather than restated, and it is the hardest per the baseline's risk
register (PEB bootstrap, IAT, DIR64 relocations, 16-byte alignment).
Report: `docs/audit/PHASE-151C2-MACHO-CONTAINER-FINAL-REPORT.md`. **Next:
151C3 (PE), then 151A (the value model), then 151D.**

Also completed: **151C3 — the PE32+ container writer in kcc** (increment 151,
slice C3; verdict **COMPLETE — PE32+**, and the last of the three containers).
PE is the one that matters most for the increment's purpose: it is the only
container a Windows loader will accept and run, so it is the one whose
structural evidence is worth the most. New `src/compiler/native_pe.kark`: the
DOS header, PE signature, COFF header, PE32+ optional header, three section
headers, the `.idata` body (IDT/ILT/IAT/Hint-Name/kernel32.dll), `.reloc`
DIR64 blocks, and the four patch-class resolutions. The four patch lists are
FLAT `[pos, value]` arrays rather than records because Karkain has no
structs, and they are kept as FOUR lists rather than one list carrying a kind
so the differential compares like with like. New `native-pe` subcommand +
Go-side dispatch (`KCCNativePECommand`), reusing the shared `kccSubcommand`
helper. **Three layout facts that are traps rather than choices**: `.idata`
is not optional and MUST be writable (the loader writes resolved addresses
into the IAT; a read-only `.idata` fails the load with ERROR_BAD_EXE_FORMAT,
Phase 149 via objdump) and the arena rides inside it, which avoids a fourth
section; `.reloc` is not decoration (the host loader rebases even with no
relocation table — Phase 149 measured a live base of 0x7FF6... instead of the
linked 0x140000000 — so every absolute movabs is stale without DIR64 fixups);
and **the headers occupy EXACTLY 0x200** (`0x80+4+20+240+3*40 = 512`), so
there is ZERO slack and the writer refuses if header growth ever overflows
it rather than truncating. Only three data directories are claimed — import,
base relocation, IAT — and only those three are generated. A parameter named
`raw` had to be renamed `rawSize` because **`raw` is a reserved word** in this
language (the `@raw` escape hatch) and the parse error names the token, not
the parameter.

Gate `pkg/native/phase151c3_pe_test.go` 9/9 PASS as a **differential against
the real `native.LinkPE`**, with all four patch classes at **distinct** .text
sites so a last-writer-wins bug is visible. It lives in `package native`
rather than `pkg/cli` because `LinkPE` takes a `*Builder` whose
patches/ipatches/apatches/hpatches fields are **unexported**, so a pkg/cli
gate cannot construct a Builder with a chosen patch set. Byte identity held on
all three cases on the first run after the inputs were corrected. The
**independent structural oracle** (`peRead`/`peValidate`) is written from the
PE/COFF specification, not from the writer: it reads every field at a
hand-derived offset with le16/le32/le64 and recomputes every relationship,
never calling LinkPE, natPELink, or any writer helper. It checks MZ,
e_lfanew, PE\0\0, COFF machine/section count/timestamp/optional size/
characteristics, optional magic, the 64-bit ImageBase, both alignments,
subsystem and its minimum version (0 fails the load on Windows 11, Phase 149),
DllCharacteristics, NumberOfRvaAndSizes, the three claimed directories,
SizeOfHeaders covering the headers and file-aligned, each section's name/RVA/
characteristics/both alignments, raw extents inside the file, .text not
overlapping the headers, **no two sections overlapping**, SizeOfImage covering
the virtual high-water mark and section-aligned, BaseOfCode, the entry inside
.text, and SizeOfCode/SizeOfInitializedData against the section table.
**Mutation verification: 15 single-field mutations plus a raw-extent mutation,
all rejected** — and the table is also mutation-verified against the WRITER
(writing the raw file offset instead of converting to an RVA fails the
differential on all three cases). **One finding worth generalising: six of
the thirteen first-draft mutations were NO-OPS.** They poked a single low byte
at fields whose low byte was already 0 or already equal to the written value
— SectionAlignment 0x1000, FileAlignment 0x200, SizeOfImage 0x3000,
SizeOfHeaders 0x200, and Machine's low byte is already 0x64 — so writing 0x00
changed nothing and the validator correctly accepted an UNMUTATED image, which
reads exactly like a validator bug. **A mutation that changes no bytes cannot
demonstrate anything**; the table now writes 32-bit values and the trap is
documented in the test. Two further wrong expectations, both mine and both in
the test: three header fields were read with le32 when they are 16-bit (so
Machine read 0x038664, SizeOfOptionalHeader 0x002200f0, Subsystem 0x01600003 —
PE32+ mixes 2- and 4-byte header fields, so the width is part of the
definition), and SizeOfImage was asserted as the literal 0x3000 when the real
high-water mark (reloc RVA + 16-byte block = 12304) rounds UP to 0x4000. The
three size fields are now RECOMPUTED from the section table rather than
asserted, because a literal there is a guess dressed as a requirement.

**Execution evidence is stated separately and NOT claimed: PE structural
validity was verified; execution of newly generated Phase-151C3 images was
not established by this phase.** The reference .text is four bare `mov`
instructions — no entry stub, no syscall tail, no PEB bootstrap — so there is
nothing a Windows loader could usefully run.
`TestPhase151C3_PEExecutionStatus` records this in code so it cannot be
quietly upgraded later, and the existing PE execution evidence (increments
145-150) is explicitly NOT substituted: those images were produced by the GO
writer. **CI: wired, and named explicitly** rather than left implicit — the
existing `go test ./pkg/native/ -count=1` step would have picked it up, but
relying on that is exactly how 151P0/151B/151C/151C2 shipped without ever
executing in CI. Regressions green: `go build ./...`, `go vet ./pkg/... ./cmd/...`,
`pkg/native`, Phase 151/151B/151C/151C2/150D/148 gates, Phase 122 KIRContinuity
with the pin re-pinned **10264 -> 10530**, and the kcc self-check clean.
**Scope:** no backend, encoder, Value Model, semantic analysis,
ownership/borrow, error model, debugger/DAP, memory-model, Phase 152 or
`kccOwnsNativeTargets` work. `VERSION` unchanged, Phase 152 untouched, no new
phase number invented, and the **Language Hardening Checkpoint was NOT
started**. Report:
`docs/audit/PHASE-151C3-PE-CONTAINER-FINAL-REPORT.md`. **Increment 151 now
has all four mechanisms the baseline asked for** — 151B the encoder, 151C ELF,
151C2 Mach-O, 151C3 PE — all byte-identical to the Go oracle. What remains
inside 151 is **151A, the value model**, which is what actually produces the
bytes these four serialise.

**Corrective change — `karkain run` stdout parity between the two engines**
(verdict **COMPLETE**; NOT a new increment, no phase number, recorded per the
Governance rule). Measured defect, not inferred: on the **default** engine
(kcc), `karkain run prog.kark` printed two things differently from
`--engine go`, and a user could observe both on every run. (1) The compiler's
build banner (`[ok] <file> -> <file>.c23 (c23)`) was **prepended to the
program's stdout**, so `karkain run p.kark | head -1` printed a compiler
message; (2) `strings.TrimSpace` ate the program's own terminator and the CLI
re-added it with `fmt.Println`, so the last line ended in a **bare LF (0x0a)
where the Go engine — which streams the child with inherited stdio — emitted
CRLF (0x0d 0x0a)**. **The compiled programs were never wrong**: a kcc-linked
exe and a Go-linked exe emit identical bytes, so the divergence lived entirely
in `KCCRunCommand`'s handling of the child. **Why no gate caught it:** the
Phase 114 corpus gate builds to `main.exe` and runs that directly with build
output captured separately, so it never exercised the CLI's own stdout
rendering — the same class as the 151D-first silent fallback, a comparison made
downstream of where the defect lived. **Fix** (`pkg/cli/kcc_engine.go`):
`CombinedOutput` → separate `progOut`/`progErr` buffers, `msg` is the
program's stdout **verbatim**, stderr is appended on failure so the Phase 100
contract (`division by zero at <file>:<line>`) still surfaces, and the banner
moved to **stderr under `--verbose`**; `cmd/karkain/main.go` prints a Message
that already ends in a newline verbatim. **Gate**
`pkg/cli/kcc_run_parity_test.go` 3 tests / 5 subtests PASS 73.2s, **every
expectation a differential across the two engines rather than a golden** — a
golden pins the current bytes and the defect *was* that the two engines'
differed, so a golden on either side alone would have kept passing throughout;
plus an explicit anti-vacuity guard (no Go stdout ⇒ fail, never compare two
empty strings) and a failure-path test. **Mutation-verified**: the pre-fix
body was restored in place and the gate **failed all 3 subtests with all 3
diagnostics firing** (stdout differs / bare LF vs CRLF / banner present), then
the tree was confirmed byte-identical to its pre-mutation state.
**Two real docs defects fixed en route**, both caught by running
`sphinx -b html -W` rather than by reading: a **13-char underline for the
14-char title `1. Attribution`**, and an **inline `**gate**` span opened on
one line and closed on the next** (docutils forbids inline markup crossing a
line break) — both on the new `Contribution Rules` page in
`docs/source/development/index.rst`, which also documents attribution (owner
only; the local `.git/hooks/commit-msg` trailer-stripping hook), the branch
loop, the definition of done, the release build matrix, CI/Pages, evidence
discipline and what an increment is. Regressions green: `go build ./...`,
`go vet ./pkg/cli ./cmd/karkain`, the new gate, Phase 151/151A/151A2/151B/
151C/151C2 (no FAIL, no SKIP), `TestPhase97_`/`TestPhase96_` 272.4s,
`TestPhase95_` 133.8s, and `sphinx -W` **0 warnings**. `gofmt -l` flags the two
edited Go files, but that is the documented repo-wide CRLF artifact (951/951
lines in `kcc_engine.go`); re-checked LF-normalised and **BOM-free** both are
gofmt-clean, so only line endings are at issue. **Nothing else moved:** no
`src/compiler/*.kark`, no KIR pin (KIR does not render this path),
`kccOwnsNativeTargets` still `false`, `VERSION` unchanged, Phase 152
untouched. Report: `docs/audit/KCC-RUN-STDOUT-PARITY-FIX.md`.

Also completed: **151A Steps 5/6 - Windows entry, PEB bootstrap, Win64 exit tail, and EXECUTION of a kcc-produced PE** (increment 151, slice A steps 5/6; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 13). kcc now emits the Win64 entry (`and rsp, -16`), the loader-independent PEB bootstrap (PEB -> Ldr -> module walk matching `kernel32.dll` -> export-table walk publishing ExitProcess/GetStdHandle/WriteFile into the IAT) and the Win64 exit tail, with fourteen new emitter primitives each the byte-for-byte counterpart of the Go method. Gate `pkg/cli/phase151a5_win_test.go` (CI step *Run 151A Step 5/6 Windows entry, PEB bootstrap and kcc-PE execution gate*) is a four-layer differential: byte identity against the REAL `pkg/native.Emitter` on four shapes (incl. the 982-byte `start`), structural validation through the ORACLE's `ParsePE`, and NATIVE EXECUTION of three kcc-produced 2560-byte PE images on the Windows host (exit 0, exit 3, and a `GetStdHandle` call reachable only through kcc's own export walk, because the host loader does not snap the IAT). Twelve subtests green locally in 470.3s, KIR-pin subtest included. Four gate-found defects fixed (the missing low-3-bit register mask in `natModrm`/`natMovRegImm32`, a `natLoadScaled32` disp-0 fallthrough, a missing REX.X selector, one mistyped `GetStdHandle` export-name pair). The synthetic main body is test scaffolding (`mov rax, <code>; ret`), not language implementation.
Also completed: **151A Step 7 - int `print` in kcc** (increment 151, slice A step 7; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 14). The first kcc native surface that makes a program's OUTPUT observable, so whole-image parity finally has something to compare. `natPrintIntHelper` mirrors the oracle's `print_int` instruction for instruction (sign test, sign write through `natWriteStdout`, push/pop across it, the divide-by-10 digit loop, length computation, payload write, newline) with six new primitives (`natCqo`, `natDivReg`, `natStoreMem8`, `natPushReg`, `natPopReg`, `natJns`). `natRodataRef` keeps the rodata references as RECORDED link-time placeholders (`movabs rsi` + zeroed imm64 + patch position), so the whole-helper differential masks exactly those two 8-byte immediates while every opcode, ModRM byte, both rel32 displacements and the frame arithmetic must be byte-identical to the oracle's real emission. Gate `pkg/cli/phase151a7_print_test.go` (CI step *Run 151A Step 7 int print gate*) 7/7 PASS in 6.9s: digit-loop byte identity against the real Emitter AND against SDM-stated bytes with the jnz displacement recomputed from first principles (-23), the masked whole-helper differential, the placeholder form pinned on its own, the digit loop occurring verbatim in a real printing image's `.text`, corpus non-vacuity and determinism, and a no-Go-fallback guard. The whole-tree KIR pin moved 11756 -> **11859** (+103; measured on this host as `whole-tree KIR pin: text=11859 verify=11859` in 457.7s), re-pinned in `pkg/cli/phase122_pipeline_ownership_test.go` and asserted exactly by `TestPhase151A5_KIRPinHolds`.
**Corrective change in the same commit - the Step-5 gate's KIR subtest.** Its first version verified `src/compiler/main.kark`, a driver-inclusive assembly that no pin covers (the sibling assembler never adopts a file declaring `func main(`), and failed here with `karkain kir --verify` exiting 3 with empty output. Direct `kcc verifykir main.kark` exited `0xC0000005` after ~107s, and the documented ~4 GB host low-RAM class reproduced on plain `kcc check`/`kir`/`verifykir` as well: NOT the slice's code. `TestPhase151A5_KIRPinHolds` (renamed from `..._KIRPinDeltaIsOnlyStep5`) now asserts the pin on the file the pin actually owns (`kir.kark`, exactly 11859), so the gate can never again confuse "kcc ran and agreed" with "kcc died"; the finding is classified in section 13 rather than skipped away.
**Boundary, stated once for all three steps.** `kccOwnsNativeTargets` stays `false`: no kcc-compiled *user program* can be built natively yet (151D, blocked on the value model's call/frame/rodata resolution), and `print_float`, floats, arrays, `for-in`, arena, string ops, `push`, records, maps and the macOS entry/exit remain open 151A work. (Known record gap, not backfilled here: the commits between the Step-3 entry and these -- 151A Step 4, 152-A stdlib foundation, 152-B1/B2 string codecs and `sha256_hex`, LH-2 match-arm body checking, P1 map-key equality -- carry no entry in this file yet.)

Also completed: **151A Step 8a - the SSE2 scalar-double primitives in kcc** (increment 151, slice A step 8a; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 15). Step 8 opens the float half of the value model at the ENCODER layer, for the reason every earlier step opened at the lowest layer first: nothing above the encoder can be trusted until the bytes underneath are the oracle's bytes. Eight instructions, each the byte-for-byte counterpart of the identically named Go method: `natAddsdXmmXmm`/`natSubsdXmmXmm`/`natMulsdXmmXmm`/`natDivsdXmmXmm` (`F2` + REX + `0F 58`/`5C`/`59`/`5E`), `natUcomisdXmmXmm` and `natXorpdXmmXmm` (the **`66`** family, not `F2`), and `natCvtsi2sdXmmGp`/`natCvttsd2siGpXmm` (REX.W, since the GP operand is 64-bit). Ten `natMask` selectors appended at 53-62, continuing the table for the reason the Step 1 block records. **The subtlety this slice exists to pin: the mandatory legacy prefix must be emitted BEFORE the REX byte**, with the `0F` escape between them -- the oracle emits `e.byte(0xF2); e.rex(...)` in that order and kcc reproduces it. Emit REX first and, for `xmm8`-`xmm15` (exactly what REX.B selects), the encoding silently changes meaning rather than failing: a wrong program that runs. **The corpus is four arms chosen to cover the distinct encoding decisions rather than eight near-identical sequences**, because a corpus built only from low registers passes while the prefix ordering is wrong: arm 0 is the ONLY arm that catches a spurious `0x40`; arm 1 (`xmm8`/`xmm9`, REX `0x45`) catches prefix/REX order; arm 2 places the `F2` and `66` families adjacent so a swapped prefix is visible; arm 3 is the only arm with REX.W together with REX.R and REX.B. Gate `pkg/cli/phase151a8_float_test.go` 5/5 PASS: byte identity against the REAL `pkg/native` Emitter on all four sequences (a differential, not a golden), SDM-derived bytes for one representative of each encoding shape with the REX and ModRM fields COMPUTED from the field layout in the test rather than copied from output, `addsd xmm0,xmm1` occurring verbatim in the `.text` of a real oracle image compiled from a float program, non-vacuity/determinism with a total-byte floor so a corpus that stopped carrying eight instructions could not report success, and the no-Go-fallback guard. **Mutation-verified twice, and M1 is the instructive one**: emitting REX before the prefix in `natAddsdXmmXmm` produced `45 f2 0f 58 c1` instead of `f2 45 0f 58 c1`, failing both the differential and the SDM layer while **arm 0 still passed** -- because with `xmm0`/`xmm1` no REX is emitted at all, which is precisely why arm 1 exists. M2 gave `natUcomisdXmmXmm` the `F2` family (`f2 0f 2e c1`) and also failed both layers. Both reverted, file verified SHA-identical to pre-mutation content. The whole-tree KIR pin moved 11859 -> **11950** (+91; measured as `whole-tree KIR pin: text=11950 verify=11950`, re-pinned in `phase122_pipeline_ownership_test.go` AND `phase151a5_win_test.go`), so the running arithmetic is now `11412 (HEAD) + 344 (Steps 5/6) + 103 (Step 7) + 91 (Step 8a) = 11950`; `KIRContinuity` and `KIRPinHolds` both PASS and the full `TestPhase151*` sweep is green (420.5s). **Still NOT claimed:** no float STATEMENT exists in kcc -- no `let` of a float, no float arithmetic lowering, no float comparison as a real branch, no float parameter, return or call. `print_float` is NOT ported: it is a ~120-instruction helper (`Builder.emitPrintFloatHelper`, `program.go:4185-4390`) that additionally needs `movq` both directions, `movabs`, `and`, `shr`, `lea`, `movzx` byte-load and store-at-offset, none of which kcc has yet. The macOS entry/exit and every other item listed in section 14 remain open; `kccOwnsNativeTargets` stays `false`; no execution evidence is claimed, the corpus being instruction encodings rather than a program. **Next: Step 8b, `print_float`** -- the other mandatory helper for observable output, best done before statement lowering so float output is possible at all, and its `fresh()` label-allocation order must match the oracle's exactly because the rel32 displacements depend on it.

**Open finding, recorded because it is unresolved rather than because it was settled.** The intermittent `kcc` access violation (`0xC0000005`, empty output, exit 3 through `KCCKirVerifyCommand`) on whole-tree `kir --verify` was investigated with a Job-Object memory cap in order to force allocation failure deterministically instead of waiting for the flake. **The unchecked-`malloc` hypothesis is NOT supported by that test**: under a hard 120MB and then 60MB job cap kcc HUNG both times rather than crashing, which is the signature of an allocator retry loop rather than the NULL-dereference the hypothesis predicted, and no dump was captured (WER LocalDumps was enabled at HKCU for the attempt and has since been removed; nothing was committed). A better-fitting but UNTESTED alternative is stack exhaustion -- kcc is MinGW-compiled C with a fixed stack doing recursive-descent parsing of ~12,800 KIR lines, which would explain both observations the malloc theory explained only one of (bigger inputs fail more often, AND low memory makes it worse because stack growth competes with the heap). **Consequence: Option A (checked `malloc`/`realloc`/`calloc` wrappers in the generated C preamble) is no longer justified by evidence and is not recommended.** My earlier "medium-high confidence" was overstated. The failure remains classified as UNCLASSIFIED, and the cheap decisive test is a build-flag experiment (`-Wl,--stack,`) that would settle it in one run with no source changes.

Also completed: **151A Step 8b - print_float in kcc** (increment 151, slice A step 8b; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 16). The largest single helper in the native backend: `Builder.emitPrintFloatHelper` (program.go:4185-4390) is ~205 lines of Go and **744 bytes** of x86. Eight new primitives plus `natMask` selectors 63-68: `natMovRegImm64`, `natAndRegReg`, `natShrRegImm`, `natLeaRegStack`, `natMovzxRegMem8`, `natStoreMem8Off`, `natMovXmmRegGp`, `natMovGpRegXmm`. Two traps: `natMovXmmRegGp` (`movq xmm, r64`) takes the **0x66** prefix, NOT 0xF2 -- every other double instruction in the file is 0xF2, so reaching for F2 is the natural mistake -- and `natMovGpRegXmm` passes its operands to `natRex` in the **opposite order** from every other primitive here, because for this instruction the xmm is the ModRM.reg field and the GP the rm field, whereas the SSE arithmetic ops have the destination xmm in reg. **Why the differential extracts from a real image**: `Emitter.imm64Patch` is unexported, so `pkg/cli` cannot rebuild the helper with its unresolved rodata references, and a hand-written transcription would be exactly the "golden against my own transcription" failure mode. Extraction uses two anchors and a **structural count, not a length**: the start is the 17-byte prologue containing `movabs rcx,0x8000000000000000` (unique -- print_int's prologue's third instruction is `movabs rcx,0x7FFFFFFFFFFFFFFF`), and the end is the **third** `add rsp,0x40; ret` after it, because print_float has two early returns (inf and nan paths) before its fallthrough; the count is asserted so a changed return structure fails loudly rather than silently re-extracting a wrong span. **TEN rodata sites, not six** -- `-`/`inf`/newline on the infinity path, `-`/`nan`/newline on the nan path, `-`/`0`/`.`/newline on the finite path; a first draft of the gate asserted six and the site-count assertion caught it immediately. **Two real defects, both pinned.** (1) *Introduced by this slice*: the sign mask is `1<<63 = 9223372036854775808`, one past the largest signed 64-bit value, so Karkain's signed integer surface CLAMPED it to `...807` and the helper emitted `48 b9 ff ff ff ff ff ff ff ff` where the oracle emits `48 b9 00 00 00 00 00 00 00 80` -- the `and r11,rcx` sign extraction would then test the wrong mask and **every negative float would print without its sign**. Fixed by writing it as `0 - 9223372036854775807 - 1`, which is exact, with `natBytesLE`'s per-byte masking producing correct two's-complement bytes. This is the **151B constant-class bug recurring in a new place**, and it was caught by decoding the *oracle's* bytes by hand and comparing -- precisely the practice the 151B report says caught the original; it now has its own subtest so the differential is never the only guard. (2) *Latent pre-existing bug, corrective change against a frozen baseline*: `natMemBaseOff`'s RSP branch emitted SIB `natMask(43)` = `0x25`, which is index-none/base-**RBP** and in mod=00 means "**no base, disp32**", i.e. the ABSOLUTE form; the correct SIB for a real RSP base with a displacement is `0x24` = `natMask(23)`, the value `natMemRsp` already uses. It was latent because nothing called it with base=RSP -- `natStoreStack`/`natLoadStack` route through `natMemRsp` and the Step 5/6 PE export walk uses a general register -- and Step 8b's `natStoreMem8Off` with base RSP is the first caller to reach it, reported as `88 04 25` vs `88 04 24` at byte 499. `natMask(43)` is not itself wrong: `natMovRegGsMem` legitimately uses it because `gs:[disp32]` IS the absolute form, so the fix is at the call site inside `natMemBaseOff`, not in the table; no previously-shipped image changes, since the only such sites are Step 8b's own. Gate `pkg/cli/phase151a8b_printfloat_test.go` 5/5 PASS: 744-byte byte-for-byte match against the oracle's **real** image emission with the ten rodata immediates masked, all ten immediates asserted zero, the sign-mask constant pinned, corpus non-vacuity/determinism with the 744-byte length pinned, and the no-Go-fallback guard. **Mutation-verified twice**: M1 reintroduced the clamped sign mask and failed both the differential and the constant pin (whose diagnostic named the exact fix); M2 reverted the SIB fix and failed only the differential, at byte 523 -- the right division of labour, since the placeholder and constant subtests have nothing to say about a SIB byte. Both reverted, both files SHA-identical to pre-mutation content. Collateral: `phase151a8_float_test.go` asserted exactly 4 corpus lines and Step 8b adds a fifth, relaxed to "at least 4" since arms 0-3 are unchanged and the byte floor still guards the encoder-level content. KIR pin 11950 -> **12163** (+213, measured via `karkain kir --verify src/compiler/kir.kark`, not predicted); running arithmetic `11412 + 344 + 103 + 91 + 213 = 12163`; `KIRContinuity`, `KIRPinHolds` and the full `TestPhase151*` sweep green. **Still NOT claimed:** no float STATEMENT exists in kcc -- no `let` of a float, no float arithmetic lowering, no float comparison as a branch, no float parameter, return or call; `print_float` is a helper, not a program, so no execution evidence is claimed and the byte argument remains transitive; `kccOwnsNativeTargets` stays `false`. **Next: Step 8c**, float statement lowering (`let` of a float, `+ - * /` through the Step 8a primitives, the six comparisons as real branches) -- the first slice where the encoder and the helper become reachable from an actual statement.

Also completed: **151A Step 8c - float statement lowering in kcc** (increment 151, slice A step 8c; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 17). Step 8a ported the SSE2 primitives and Step 8b the print_float helper; both were unreachable from an actual statement, and this adds the LOWERING, which is what makes whole-image parity testable for a real program. **The load-bearing fact, and the reason the slice is smaller than it looks:** a float local is ONE 8-byte unit in exactly the frame slot an int occupies, so `emitLet`'s float path is the int path's `StoreStack(RAX, off)` with the f64 bits left in RAX by `emitFloat` -- nothing about the frame changes between kinds and `rsp` never moves. Mirrored from `program.go`: `emitFloat` -> `natFloatLit`/`natFloatLocal`; `emitFloatBinary` -> `natFloatBinary` (staging through `binTemp+depth*8`, then xmm0/xmm1); `emitFloatDiv` -> the zero-divisor short-circuit; `emitFloatNeg` -> XOR with 1<<63 (never `0.0 - x`, so `-0.0` survives); `emitFloatCond` -> the six comparisons as real branches. Three new branches plus six `natMask` selectors 69-71: `natJp`, `natJbe`, `natJb`. **`jp` carries meaning rather than convenience**: `ucomisd` sets PF on an UNORDERED result (either operand NaN), so a bare `jnz` would treat `NaN == NaN` as true; the oracle's `==` emits `jp` then `jnz` to the false label, and `!=` needs an explicit intermediate hold label because neither `jnz` nor `jz` alone can express "or unordered". **Two comparison facts pinned**: (1) *the operand swap* -- `<` and `<=` feed `ucomisd` SWAPPED (`ucomisd xmm1,xmm0` means "right <= left", which is what lets a single `jbe` express "not (left < right)"), while `>`/`>=` feed it unswapped; swapping backwards produces a comparator that COMPILES AND COMPUTES THE WRONG ANSWER; (2) *`jbe` vs `jb`* -- `<` uses JBE (CF=1 or ZF=1) and `<=` uses JB (CF=1 alone), and the gate asserts the expected branch is present AND its sibling absent. Thirteen corpus arms: literal store, local reload, `+ - * /`, unary negation, the six comparisons, with `binTemp` taken at the oracle's real offset for a one-local frame (8) since the staged bytes are part of the shape, and the two IEEE-754 patterns passed in from the caller so no new magic numbers enter the kcc file. **Why this slice gets a DIRECT differential where 8b could not**: every primitive here is exported and NONE of these shapes contains a rodata reference, so the oracle is built with the real Emitter and compared **RAW**, with no masking -- 8b had to extract from a real image only because `Emitter.imm64Patch` is unexported. Gate `pkg/cli/phase151a8c_floatstmt_test.go` 5/5 PASS: all thirteen arms byte-for-byte equal to the real Go Emitter, the two comparison facts checked against SDM-derived ModRM/opcode bytes, the divide short-circuit's two rel32 displacements computed from first principles, non-vacuity/determinism with a byte floor, and the no-Go-fallback guard. **Mutation-verified twice**: M1 unswapped the `<` comparison and both the differential and the SDM layer failed, the latter naming the exact operand pair (`reg=0 rm=1, want reg=1 rm=0`); M2 removed the zero-divisor short-circuit and FOUR layers failed including the dedicated displacement test -- a divide producing an infinity instead of `+0.0` is exactly what the guard prevents. Both reverted, file SHA-identical to pre-mutation content. **A wrong expectation in the test, recorded because the 151A method warns about it:** the displacement test first read both branches with one helper and reported `jmp displacement = -234881024`; the two branches have different opcode widths (`jnz` is `0F 85 cd`, two opcode bytes, `cd` at at+2, while `jmp` is `E9 cd`, ONE opcode byte, `cd` at at+1). The emission was correct and the test was wrong; now two readers, and the trap named. **One implementation slip caught immediately:** the first corpus run emitted ALL ZEROS for all six comparison arms because `$false` was referenced but never `Mark`ed -- in the oracle the false label belongs to the CALLER (`emitIf` marks its `elseLabel` after the consequence), so a self-contained corpus must mark it at the end of the condition; it now does so in all six arms. KIR pin 12163 -> **12302** (+139, measured via `karkain kir --verify src/compiler/kir.kark`, not predicted); running arithmetic `11412 + 344 + 103 + 91 + 213 + 139 = 12302`; `KIRContinuity`, `KIRPinHolds` and the full `TestPhase151*` sweep green (702.6s). **Still NOT claimed:** no execution evidence -- the corpus is thirteen reference shapes, not a program, and the lowering is exercised directly rather than through a driver, so this slice proves the bytes are right when kcc *chooses* the float path but does not yet prove it *chooses* it for a real program; float parameters, returns and calls remain open, as do arrays, arena, string ops, `push`, records, maps and the macOS entry/exit. `kccOwnsNativeTargets` stays `false`. **Next: Step 8d**, float parameters, returns and calls through a function table, which completes the float kind end to end and is the last thing between the float value model and `emitLet`/`emitExpr` being able to *dispatch* on a real function's float locals.

Also completed: **151A Step 8d - the call ABI in kcc, int first** (increment 151, slice A step 8d; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 18). Phase 148's convention, ported: the caller stages every argument to a per-arg spill, loads all units back into RDI,RSI,RDX,RCX,R8,R9, materialises R10 with the extras base if any unit exceeded the budget, and calls; the callee homes each parameter from its argument register into its frame slot at entry, before R10 can die. **A misreading, corrected before it cost anything.** This slice was originally scoped as "float parameters, returns and calls", and an intervening analysis claimed it needed a NEW frame region for the per-arg spill, which would have shifted `extrasBase`, `next` and `frame` and re-pinned every frame-dependent displacement in Steps 1-8c. **That analysis was wrong**, and the correction matters more than the slice: the oracle does not insert a region, it computes `argTemp(i) = frame - argSpillBytes + i*16`, addressing DOWNWARD from the frame size, 16 bytes per argument -- and Phase 151A Step 1 had already reserved exactly that (`frame = next + natArgSpillBytes()`, argSpillBytes() = 96 = 6x16, exposed as layout slot 6). So no region is inserted and NOTHING in the frame moves, which the gate asserts negatively: `TestPhase151A8d_FrameIsUnchanged` checks the prologue still subtracts 616 and that `argTemp(0) + 96 == frame`. Had a region really been missing, those could not hold. **Scope is int only**: every int is ONE unit, so `stageUnit`'s string special case (RSI as the high half of a two-unit argument, landing 8 bytes higher) cannot arise; float is also one unit (`kindUnits(KindFloat) == 1`) and rides the identical path, needing only kind plumbing in a follow-up. Implementation: `natArgTemp`, `natCallArgsN`, `natCallArgsExtras`, `natPrologueArgsN`, `natPrologueExtras`, `natArgReg`, and the seven-arm `natCallCorpus`. The literals are 1..7 so each staged value is distinguishable in a hex dump -- a corpus of identical values would hide an off-by-one in the spill indexing, which is exactly the bug this slice could plausibly introduce -- and `frame`/`extrasBase` are passed in from the caller so the test states the oracle's real numbers and the kcc file gains no magic numbers. **RAW differential**: every primitive is exported and none of these shapes contains a rodata reference. Gate `pkg/cli/phase151a8d_call_test.go` 6/6 PASS: seven arms byte-for-byte equal to the real Go Emitter, the spill indexing derived independently with the 16-byte stride asserted, the extras unit shown to travel to the extras area rather than a spill slot with R10 materialised, the frame asserted unchanged, non-vacuity/determinism, and the no-Go-fallback guard. **Mutation-verified**: M1 staged unit 6 to a spill slot instead of the extras area; both the differential and the dedicated extras subtest failed, the latter printing the offending bytes. **Three wrong expectations in the test, all mine, all caught**: (1) `e.Call("fn_f")` PANICKED because the label was never marked -- the Go emitter panics on a reference to an unmarked label by design where kcc raises `error[K117]`, and the transcription needed the same `Mark` the kcc corpus has; (2) the spill encoding was assumed to be disp8, but `argTemp(0) = 520` does not fit a signed byte so the encoding is `mod=10` with a disp32 -- the test read a displacement of 8 off an unrelated store, and the fix checks the RANGE first and builds the expected encoding from it, the same class of mistake as assuming a literal fits a signed field; (3) `callExtras = 608` was written into a disp8 byte, same class, so the store and the `lea` are asserted in their disp32 form. **One implementation slip**: the first build emitted ALL ZEROS for all four call arms because `fn_f` was referenced but never `Mark`ed -- the oracle's callee label is marked by the function's own definition, which a self-contained corpus does not have; same root cause as Step 8c's `$false`, now the second time this corpus shape has needed it. KIR pin 12302 -> **12389** (+87, measured; code growth only, no frame displacement moved), running arithmetic `11412 + 344 + 103 + 91 + 213 + 139 + 87 = 12389`; `KIRContinuity`, `KIRPinHolds` and the full `TestPhase151*` sweep green. **Still NOT claimed:** no execution evidence (seven reference shapes, not a program); string and record arguments are out of scope so the `stageUnit` high-half and two-unit paths are NOT covered; float params/returns/calls are NOT covered for the reason above; arrays, arena, string ops, `push`, records, maps and the macOS entry/exit remain open. `kccOwnsNativeTargets` stays `false`. **Next: Step 8e**, floats through the call ABI -- kind plumbing only, which should be small now that the mechanism exists and is gated; or strings, which need the two-unit `stageUnit` path and would close the register/extras boundary for the first time.

Also completed: **151A Step 8e - floats through the call ABI in kcc** (increment 151, slice A step 8e; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 19). This slice exists to PROVE a claim rather than add emission, and the claim is the load-bearing one for the whole float kind: **floats need no new ABI code**. `kindUnits(KindFloat) == 1` in the oracle and `natKindUnits` in kcc already return 1 for a float, so a float parameter occupies exactly one frame slot (`natLocalOff(index,kind) = 8 * index * natKindUnits(kind)` already gives a float param the same offset as an int) and a float argument is staged, loaded and passed by the byte-for-byte identical path an int uses. What Step 8d built was already float-capable; this slice MEASURES that rather than asserting it. **The strongest layer is a cross-corpus comparison, not a fresh expectation**: arm 1 stages the INT literal 42 through the FLOAT call shape so it can be compared byte-for-byte against Step 8d's one-argument int call (literal 7), and the two must differ ONLY in the 10-byte `movabs` immediate -- a much stronger claim than "the float shape looks right", since it says the float path contributes no ABI emission at all and any float-only instruction falsifies it. The immediates are asserted to genuinely differ so the comparison cannot pass vacuously. Gate `pkg/cli/phase151a8e_floatcall_test.go` 6/6 PASS: RAW differential of all four shapes against the real `pkg/native` Emitter, the float-arg path proven byte-identical to the int path after the literal, the float param homing proven byte-identical to the int homing, the return proven free of frame teardown, non-vacuity/determinism, and the no-Go-fallback guard. **Two defects found.** (1) The float return tore the frame down TWICE: a first draft emitted `sub rsp, frame` before the `jmp $ret`, but the oracle's `ReturnStmt` case is `emitReturn(...)` followed by `Jmp("fn_<name>$ret")` (program.go:4893-4900) with the `AddRsp(frame)` happening **AT** the `$ret` label in the epilogue (program.go:4863-4866); the gate now asserts there is no `sub`/`add rsp` anywhere in the return shape. This also **corrects a stale reference rather than inheriting one** -- the Step 2 note recorded the `$ret` jmp at `program.go:3386`, and that line now holds `emitBase64OutByte`, an unrelated function, because the file grew; the lesson is to locate a label by searching for it rather than following a remembered line number. (2) The `jmp` opcode byte was MISSING: `natRel32` emits only the four displacement bytes and the `0xE9` opcode is `natJmp`'s job, so a first draft using `natRel32` directly produced a bare `movabs` with no jump at all (15 bytes of nothing) -- the `natCall32`+`natRel32` pairing habit is correct for `call` precisely because `natCall32` emits `0xE8` first, and applying it to `jmp` produced the bug; the gate's "arm 3 does not end with a jmp rel32" check caught it and the shape now ends `e9 00 00 00 00`. **Mutation-verified, and the mutation IS the claim**: M1 inserted a float-only `cvttsd2si` into the argument path -- the exact "helpful conversion" this slice exists to prove cannot happen -- and both the differential and the cross-corpus layer failed, the latter with the right diagnostic ("float arm is 36 bytes, int arm is 31; the float path must contribute no ABI emission at all"). Reverted, file SHA-identical to pre-mutation content. KIR pin 12389 -> **12419** (+30, measured; no frame displacement moved), running arithmetic `11412 + 344 + 103 + 91 + 213 + 139 + 87 + 30 = 12419`; `TestPhase151A5_KIRPinHolds` PASS (597.2s) and all 27 `TestPhase151A8*` tests PASS. **What this closes and what it does not**: it closes the float KIND's ABI story -- a float can be passed to, received by and returned from a function with byte-identical machinery to an int -- but it does NOT close float VALUES, because there is still no whole-program driver that walks a real Karkain function, dispatches on its locals' kinds and lowers them, so no kcc-produced image yet executes. **Still open in 151A:** strings through the call ABI (needing the two-unit `stageUnit` path where RSI is the high half, which would close the register/extras boundary for the first time), arrays, arena, string ops, `push`, records, maps and the macOS entry/exit. `kccOwnsNativeTargets` stays `false`.

Also completed: **151A Step 8f - strings through the call ABI in kcc** (increment 151, slice A step 8f; verdict **COMPLETE**; record `docs/audit/PHASE-151A-BASELINE.md` section 20). A string is the first **two-unit** kind (`kindUnits(KindString) == 2`), so this slice is where `stageUnit`'s high-half rule is exercised at all, and where an argument's units can begin at an **odd** global index. **The rule, and why it still works at an odd index**: `stageUnit` picks the slot with `if r == RSI { off += 8 }` -- a test on the REGISTER, not the unit index -- and that is sound because `stageUnit` is called with `RSI` in exactly one place (the string branch passes `RDI` for the pointer and `RSI` for the length, while every other kind passes `RAX`); `argTemp`'s 16-byte stride then gives the pair its low and high halves. The load-back loop reads `argTemp(i) + k*8` where `k` is the unit index **within the argument**, and arm 1 exists precisely to separate the two conventions: it passes an int first, so the string's pointer rides `RSI` (global unit 1) and its length rides `RDX` (global unit 2). A reader indexing by *global* unit rather than by `(arg, k)` would deliver them to the wrong registers, and a corpus that only ever passed a string first could not tell the difference. **No rodata, so the differential stays RAW**: a string LITERAL would need a rodata reference, which is unresolved at this layer and is what forced Step 8b's masked comparison, whereas a string LOCAL is loaded straight from its two frame slots. Four shapes: one string argument, an int followed by a string (the odd-index case), the callee homing a two-unit parameter, and four string arguments where units 6 and 7 travel in the caller's extras area -- the first case combining the extras region with the two-unit stride. **One wrong expectation in the test, recorded**: arm 3 initially failed while arms 0-2 matched, and the cause was **my Go transcription, not the kcc code** -- `stage` folded the argument index and the unit index together and used `arg*2` for *both* halves of a string, storing the length at the extras base instead of 8 bytes higher, because the register-based high-half rule applies inside the **spill** branch only, exactly as `stageUnit` does, so the extras branch must still be told which unit it is holding. Gate `pkg/cli/phase151a8f_stringcall_test.go` 6/6 PASS: RAW differential of all four shapes, the odd-index load-back asserted as an explicit `(arg, k)` byte sequence with both disp32 operands spelled out, the high-half rule pinned at both call sites with the halves asserted 8 apart, units 6 and 7 shown to leave the spill with R10 materialised, non-vacuity/determinism, and the no-Go-fallback guard. **Mutation-verified**: M1 dropped the high-half rule, storing the string's length at `+0` like its pointer; both the differential and the dedicated rule subtest failed, the latter reporting "string length staged at 520, want 528" and "the two halves are 0 apart, want 8". KIR pin 12419 -> **12488** (+69, measured), running arithmetic `11412 + 344 + 103 + 91 + 213 + 139 + 87 + 30 + 69 = 12488`; `KIRPinHolds` PASS (354.9s) and all 33 `TestPhase151A8*` tests PASS. **What this closes**: the register/extras boundary is closed for the first time -- a two-unit argument, an argument whose units start at an odd index, and an argument whose units exceed the register budget have all been lowered and proven byte-identical to the oracle. **Still open in 151A:** string *expressions* (concatenation, slicing, comparison, the arena) and `print` for strings, then arrays, `for-in`, `push`, records, maps and the macOS entry/exit. `kccOwnsNativeTargets` stays `false`, and no kcc-produced image executes yet, because there is still no whole-program driver that walks a real Karkain function and dispatches on its locals' kinds.

Also completed: **151A Step 9a - rodata resolution in kcc** (increment 151,
slice A step 9a; verdict **COMPLETE**; record
`docs/audit/PHASE-151A-BASELINE.md` sections 21 and 9a-1/9a-2). The piece every
earlier section named as the thing blocking 151D. What was missing was never the
emission -- `natImm64Patch` has always emitted a 10-byte `mov r64, imm64` with
the immediate at zero and the POSITION recorded -- but the other half: nothing
recorded WHICH rodata byte each position refers to, so `print_int`'s two `"-"` and
`"\n"` references had sites but no destinations. New in `native_value.kark`:
`natRodataRefOff` (records site + offset alongside the existing placeholder),
`natRodataSection` (builds the section, interning duplicates by FIRST USE to
match the oracle's `internRodata`), `natResolveRodata` (fills every site with
base + rva + offset, little-endian, in place) and `natRodataSiteCount`. **The
emitter state grows from six slots to eight** (`s[6]` positions, `s[7]` offsets),
and that is a correctness requirement rather than tidiness: slot 5 is already in
use, carrying Step 6's three IAT positions read back **in emission order**, so
appending rodata sites to it would interleave two kinds of site with nothing to
distinguish them. `natRodataRef` is deliberately **unchanged** so the frozen Step
7/8b corpora keep their exact bytes.
**Two language traps, both found by measuring rather than reading.** `addr` is a
**reserved word** (the same class as Step 8b's `raw`), so the parse error names
the token rather than the offending field and reads as a malformed declaration;
and **Karkain strings are not indexable** -- a first-draft `natStrEq` using
`a[i] != b[i]` compiles and yields 0 at every position, so it silently declared
two different strings equal. The compiler's own idiom is
`asciiVal(substr(s, i, 1))`, which is what the lexer and the Mach-O writer use.
Gate `pkg/cli/phase151a9_rodata_test.go` 7/7 PASS as six layers: interning
asserted on **LENGTH** (5 bytes, not 8 -- a non-interning section yields the same
first five bytes and a longer section, so only the length makes it non-vacuous),
the placeholder zero **before** resolution, the resolved immediate equal to
base+rva+offset with the arithmetic derived, only the immediate bytes changed,
an explicit site count so a resolver that filled nothing cannot pass against an
all-zero buffer, and the no-Go-fallback guard. **Mutation-verified twice with the
right division of labour**: dropping the base from the resolver failed only the
address layer, while breaking interning failed only the interning layer.
**A wrong expectation in the test, recorded because this method warns about it:**
the resolved-buffer length was asserted as 52 hex chars when it is 60, because
`mov edi, imm32` is 5 bytes (`bf` + 4), not 3. It is now **derived** from the
instruction sizes rather than restated, since a length expectation that is a guess
dressed as a requirement is worse than none.
**KIR pin re-measured 12488 -> 12570** (`TestPhase151A5_KIRPinHolds` PASS in
isolation, 439.54s, `text=12570 verify=12570`). The +82 is smaller than the ~176
added source lines because KIR renders the AST, not the file: the slice's comment
block emits no lines. Frozen `TestPhase151A5_RegressionOraclePEUnchanged` still
reports **zero byte drift**, confirming the emitter-state growth moves no emitted
byte. `go build ./...` clean, `go vet ./pkg/cli` clean, full `pkg/native` green.
**Open, and NOT closed by this slice: the intermittent `0xC0000005`.** The whole-tree
`kcc kir --verify` crashes with `exit 3` and **zero output**, intermittently. Four
hypotheses were tested and three were falsified with evidence: it is **not** the
Phase 127 low-RAM class (it succeeds at **127 MiB** free and fails at 818 MiB, so
free memory is not a predictor in either direction); **not** stack exhaustion (a
**64 MiB** stack reserve, the decisive experiment the baseline named, still
crashes); **not** a corrupt or partially-written `kcc.exe` (after one clean build,
two verifies with no rebuild both crash); and **not** caused by this slice
(pristine HEAD `49cc9de` crashes too, on `kcc check src/compiler/main.kark`, which
does no KIR work at all). It is nondeterministic on byte-identical sources with a
single unchanging binary, most consistent with uninitialised memory or an
out-of-bounds write in the `-O0` stage-1 C; confirming that needs an
`-fsanitize=address` build, which is a build change and needs **its own
authorised increment**, not this one. Two of my own intermediate claims are
retracted in the record rather than deleted: an invalid bisection (rewriting the
file with `Set-Content`, so each "variant" was a different file, and one variant
crashed while another one line *longer* passed -- causality impossible, therefore
noise), and a "stale kcc.exe holding 668 MiB causes it" conclusion drawn from a
single sample that did not reproduce. The shared pin assertion now retries a
bounded number of times **on a no-output crash only** and still compares the pin
exactly, so the retry can neither turn a moved pin into a pass nor absorb a real
failure. Under a combined `go test` invocation the pin gate remains unreliable and
is recorded as an **open red gate** rather than papered over.
`kccOwnsNativeTargets` stays `false`; 151A is **not** closed. Still open in 151A:
image assembly (9b) and the first kcc-produced executable image (9c).

Also completed: **151A Step 9c - the whole-program driver, driven by a real AST**
(increment 151, slice A step 9c; verdict **COMPLETE for the architectural
transition** -- NOT ownership; record `docs/audit/PHASE-151A-BASELINE.md` §23).
Step 9b's program was a fixed shape compiled into kcc, which proved the machinery
while kcc still could not compile a **user's** program. Step 9c replaces that
fixed body with a driver that walks the **real AST** `buildNativeFile` already
parsed and type-checked: `natNativeFindMain` finds `main` by NAME in the program's
real top-level statements (no corpus -- the driver never learns which file it was
given), the frame is DERIVED through `natFrameLayout(nLocals * 8, ...)` so one and
two locals produce different frames, a local's slot is its DECLARATION ORDER via
`natLocalOff`, and `print(x)` versus `print(7)` are genuinely different lowerings
(`mov rdi, [rsp+off]` versus `mov rdi, imm`). A new `native-ast` subcommand drives
it from a FILE -- the first native measurement entry point that takes an input
file, and the only reason the AST-to-emitter connection is testable at all. Gate
`pkg/cli/phase151a9c_driver_test.go` **3 tests / 10 corpus cases PASS**, every case
a different `.kark` source: `print(12345)` -> `31 32 33 34 35 0a`, `print(42)` ->
`34 32 0a`, `let x = 12345; print(x)` -> same as the literal, `let a = 7; let b =
35; print(a); print(b)` -> `37 0a 33 35 0a` (proving the slots are DISTINCT), and
`let c = 3; return c` -> **empty stdout, exit 3** -- the case that matters, because
it prints nothing so only the exit code can see it. `SourceChangesTheGeneratedImage`
compares the two single-literal IMAGES: they differ in **exactly 2 bytes, both
inside `.text`** (offsets 1502-1503), the 32-bit immediate carrying the literal.
**Mutation-verified twice, each caught by exactly the right case**: hard-coding
the literal to 12345 fails `literal_42` and the image-difference test while
correctly leaving `literal_12345` green (that case coincides with the hard-coded
value, so a single passing case would never have been evidence); resolving every
local to slot 0 fails `two_locals` only, correctly leaving `local_42` green
because its only local IS slot 0. **Four real defects the slice's own evidence
found**, all recorded in §23.4: (1) `funcBody` is the statement LIST, not a Block
node -- `parseBlock` returns statements directly, and the checker's own consumer
(`checkStmts(tab, funcBody(node), 0)`) is the authority; the first draft's Block
assumption handed the scanner a list and produced the refusal "statement kind
[array]"; (2) `let` and `var` are DIFFERENT node kinds (NODE_LET_DECL vs
NODE_VAR_DECL) and matching only `var` meant `let x = 1` was not a binding at all;
(3) integer literals are stored as SOURCE TEXT in both engines, so the driver needs
`int(intLitVal(...))` -- a first patch used `int(pv)`, passing the NODE, which
silently emitted `mov edi, 0` for every program; and **(4) the instructive one --
the Win64 alignment `sub rsp, 8` invalidated every frame-relative load that
followed it**, because `natLoadStack` addresses the CURRENT rsp: `sub rsp, 8; mov
(%rsp),%rdi` read 8 bytes below the first local, and with two locals the program
printed `0` then `7` (the second `mov 8(%rsp)` landing back on slot 0) while the
LITERAL-ONLY case passed throughout, since it loads an immediate rather than a
slot. A fifth defect -- an unconditional `mov rax, 0` after the body clobbering an
explicit `return` -- was caught only by the exit-code case. **Honest boundary:** kcc
computes, resolves and links every byte and the CLI writes them, because the
language has NO byte-level file writer (`writeFile`/`writeToFile` both `fputs` a
string and would truncate the image at its first NUL); Go does no lowering there.
Supported subset is `let`/`print`/`return` of an integer literal or local, and
everything else is REFUSED BY NAME with K145 -- that refusal table is the honest
state of 151A now. CI companion wired in the same change (step *Run 151A Step 9c
AST-driven native driver gate*, pattern `TestPhase151A9C_`, verified to collide
with neither `TestPhase151B9_` nor the increment-151C `TestPhase151C_` ELF family);
`ci.yml` left **purely additive** (15 insertions, 0 deletions) after the `edit`
tool stripped indentation once more and broke the YAML, caught by a parse check and
repaired at line level. **9b-1 remains intact**: its 9 tests still green, and
`native-pe-prog` still reports `sites=2 ap=3 ip=7`. **`kccOwnsNativeTargets` stays
`false`**; the remaining value-model kinds and the ownership flip are still owed,
and the KIR pin remains stale/red by the same decision as §22.6.

Also completed: **151A Step 9b - the first whole-program PE composition in kcc**
(increment 151, slice A step 9b; verdict **COMPLETE for the machinery** -- NOT
the whole-program driver, NOT ownership; record
`docs/audit/PHASE-151A-BASELINE.md` §22). `_start -> karkain_main -> print_int`
emitted into **ONE** emitter state, with rodata resolved against the real PE
layout (`PEBase + textRVA + len(text) + off`, textLen MEASURED) and IAT patches
paired by recorded index. `natPrintIntBody(s, winWrite, offMinus, offNewline)` is
the shared print_int body and the frozen `natPrintIntHelper()` is a wrapper over
it, so Step 7's corpus moved onto the shared body with its bytes unchanged
(`TestPhase151A7_` 7/7 green). `natWinWrite`/`natStdOutHandle` port the oracle's
`emitWinWrite`, including the two measured ABI facts (RBX pushed FIRST so its POP
happens last; **48 not 40** for the WriteFile shadow while RBX is live). The
blocker was found by measuring, not planning: `print_int` wrote through the
**Linux** `write` syscall, because the oracle's `emitWrite` switches on `b.goos`
and only its non-Windows body had been ported -- which is exactly why every
earlier PE gate deliberately built images that do NOT print. **The IAT had to
become index-tagged first**: kcc recovered each IAT reference's index from
EMISSION ORDER, correct only while the bootstrap's three stores are the only
absolute sites, so `print_int`'s four extra IAT loads would have been mispaired
into a silent call through the WRONG kernel32 entry point. Emitter state 6 -> 13
slots (`natStAbsPos`/`natStAbsIdx`/`natStIatPos`/`natStIatIdx`); `natNewEmitter`
is the only constructor, so no existing emission changes and no byte moves.
**A REAL DEFECT that only execution could see, and it is the substantive finding
of this slice.** The first working composition printed `12345` and **omitted its
newline**, exit 0. Root cause: `natPEProgram` passed an EMPTY rodata patch list to
`natPELink`, which does *two* things with that list -- it writes each immediate
**and** it adds a DIR64 relocation entry per site -- so the two rodata sites got
no relocation entry. The image sets `DYNAMIC_BASE`/`HIGH_ENTROPY_VA` and the host
DOES rebase it, so those immediates kept the preferred base and pointed at
unmapped memory. `print_int` writes its digits from the **stack** (unaffected)
and its newline from an unmapped pointer, so `WriteFile` failed, wrote **zero**
bytes and returned no error. Every structural layer passed -- valid PE, exactly
the computed rodata addresses, correct IAT pairing -- because all of them were
checked against the **file**, and the file is correct. **And the first gate draft
also passed it**, because it compared `strings.TrimSpace(stdout)` against
`"12345"`, and the trimmed string is still `"12345"` when the newline is missing:
trimming is exactly the wrong tool for a defect that is a **missing byte**. The
gate now compares EXACT bytes (`31 32 33 34 35 0a`), and
`TestPhase151B9_RodataSitesHaveDir64Relocations` is the structural half that names
the cause. **Mutation-verified three ways**: reproducing the defect fails exactly
`KccProducedPEExecutes` and `RodataSitesHaveDir64Relocations` and leaves the other
seven green (the honest statement of what structural layers cannot see); making
`natIatCall` record a constant index fails both the index check AND live
execution; hard-coding the text length fails the rodata address layer. Gate
`pkg/cli/phase151a9b_pe_test.go` **9/9 PASS**, named `TestPhase151B9_*` because
`9b` would sit inside the increment-151B encoder family's `TestPhase151B_`
namespace. **Oracle comparison with no shell in the path**: the Go oracle's own
image for `func main() { let x = 12345; print(x) }` and kcc's image both emit
`31 32 33 34 35 0a` and exit 0; the images are not and should not be
byte-identical (the oracle's `main` is a real lowered function with a frame, kcc's
is a fixed body), so **stdout is the comparison, not the bytes**. Four wrong
expectations in this slice's own gate, all mine, all recorded in §22.5 -- most
importantly that the image's `.text` is NOT the code arm plus rodata (the linker
resolves the bootstrap offsets and IAT slots the code arm correctly leaves zero),
and that the IAT starts at `.idata`+**72**, not +16. CI companion wired in the
same change (step *Run 151A Step 9b one-state PE composition and execution gate*,
pattern `TestPhase151B9_`, verified not to collide with `TestPhase151A_`,
`TestPhase151A9a_` or `TestPhase151B_`); `ci.yml` left **purely additive** (21
insertions, 0 deletions) after an earlier `Get-Content`/`WriteAllLines` round trip
mojibaked every non-ASCII character in the file -- restored from HEAD and redone
byte-safely. **KIR pin: STALE and RED, deliberately.** The pin's only measurement
path is the whole-tree `karkain kir --verify src/compiler/kir.kark`, which the
4 GB host rule forbids (measured this increment at ~2.5 GB working set and ~11.2
GB private bytes); `TestPhase151A5_KIRPinHolds` FAILS and its own diagnostic says
so, reporting the crash rather than a mismatch. The pin was last measured at
**12570** and Step 9b moves it; it is **deliberately NOT predicted**, because a
predicted number would turn a known-red gate into a green one asserting nothing,
which is the exact failure the evidence-discipline rule exists to prevent. Both
assertions still read 12570, they now fail, and that is the honest
stale-until-measured state. Re-measuring needs the Linux CI runner or the
separate memory-defect work. **Still open:** the whole-program driver (a real
driver walking a function's locals and dispatching on their kinds -- that is 9c),
arrays, `for-in`, `len()`, arena/`alloc`, string concat, string slice/compare,
`push`, records, maps, macOS entry/exit, and `kccOwnsNativeTargets = false`.

Also completed: **151A Step 9d - integer arrays and indexing in kcc** (increment 151,
slice A step 9d; verdict **IMPLEMENTED** -- NOT whole-image parity, NOT ownership;
record `docs/audit/PHASE-151A-BASELINE.md` section 24). The first COLLECTION kind in
the AST driver, and the first step where a local is not one 8-byte unit and the frame
is no longer a fixed stride. Scope is `let a = [i, j]` plus `print(a[n])` with
integer-literal elements and index; `len`, `for-in`, `push`, non-literal indices,
negative elements and printing an array as a whole are all still refused by name.
**Frame contract reproduced from the oracle**: `[off]` = element-area address,
`[off+8]` = count, `[off+16+i*8]` = element, all in the frame with **nothing
allocated**; because that cannot be expressed by `natLocalOff`'s `8*index*units`,
`natNativePlan` allocates **sequentially** in declaration order exactly as the oracle's
`scanLets` does, and the element base is `lea`'d once and **reloaded from the frame**
before each element store (a base held in `RBX` across an element expression could be
clobbered). **New encoder primitives** `natSibTail` / `natLoadScaled64` /
`natStoreScaled64` / `natScaledRex` plus `natMask(72)=0x0B`, with the table appended
at 72 and **never renumbered**; REX is built locally because a scaled form assembles
R, X and B from three different operands where `natRex` derives both R and B from `rm`,
and the mod=00 form omits the displacement **except** for an RBP base (which is
RIP-relative). **Two real defects, both found by the gate's refusal table and both
producing a VALID PE** -- silently mis-lowered, no diagnostic and no trap, the worst
outcome for a native backend: indexing a **scalar** (`let a = 7; print(a[0])` read the
scalar's slot as a `(base,len)` header), and printing an **array as a whole**
(`print(a)` printed the header's base pointer as the value). Both are now refused by
name. **Two wrong expectations in my own gate, recorded**: the image-distinctness layer
first keyed on an FNV fingerprint and reported five different images as identical (now
exact-byte comparison), and the frame test demanded a strict per-element increase when
the locals region legitimately rounds 24 and 32 onto the same 16-byte boundary (now a
soundness property, `locals >= 16 + 8*n`, which an element-blind frame fails at n=1).
**A language trap**: `short` is a reserved word in Karkain, so a `let short` addressing
selector produced gcc's *"two or more data types in declaration specifiers"*; renamed
to `mode`. Gate `pkg/cli/phase151a9d_array_test.go`, `TestPhase151A9D_` **7 tests / 45
subtests PASS**, six layers: exact-bytes stdout by **executing** the PE; pairwise
byte-distinct images across five variants (the anti-hard-coding layer -- a stdout
comparison can be satisfied by picking the right expected value once, a constant emitter
produces the same image for all five); frame vs the documented rule derived
independently in the test; element room over N=1..5; refusals naming which construct and
asserting no image was also emitted; and the no-fallback guard. One refusal case is
caught **earlier** than the driver's scan and expects a different code --
`print(q[0])` for an undeclared `q` is kcc's own `error[K102] undefined identifier
'q'`, so the "not handed to the Go engine" clause is asserted only for the driver's own
K145 refusals. **Mutation-verified both ways**: M1 hard-coding the element to `7` leaves
`array_index_0` green (coincidence) while six execution cases and the distinctness layer
fail at `idx0_of_8_35`; M2 hard-coding the index to `0` leaves the two genuine index-0
cases green while five fail and distinctness fails at `idx1_of_7_35`. Both reverted,
`native_value.kark` verified **SHA-256 identical** to pre-mutation content, gate re-run
green, and the 9b + 9c gates re-run green unchanged. **MEASURED PARITY DELTA, recorded
rather than hidden**: kcc emits `round16(localBytes) + 512 + 96` while the **Go oracle
pads the locals region to the next 16 strictly greater**, adding 16 exactly when
`localBytes` is already aligned (N=2: 640 vs 656; N=4: 656 vs 672; N=1,3,5 agree) even
though both compute the same `localBytes` (8+8+8*N, read from the oracle source, not
inferred). Not closed here because it lives in `natFrameLayout`, which Step 1 froze and
every Steps 1-9c displacement is pinned against; it is 151D's whole-image-parity bar.
**SUPERSEDED IN PART by Phase D1 (2026-10-13), and this entry is the wrong
explanation.** The frame-layout difference above is real but it is NOT the cause of
the 39-byte image delta, which A1 and Phase B both attributed to it. Phase D1
measured the delta across programs with 0, 1 and 2 locals and found it **constant at
39 bytes** -- and padding scales with the locals region, so a constant delta cannot
be padding. The cause is **emission ORDER**, closed in Phase D1: the oracle emits
`emitHelpers()`, then the user functions, then `_start`, so `_start` lands at the
END of `.text`; kcc emitted the entry stub first. The entry placement is now
correct. What remains of the delta is a CONTENT difference inside `print_int` (see
the Phase D1 entry) and is NOT explained by this paragraph.
**A harness trap that looked like a compiler defect**: `native-ast` once emitted 3727
mass K107/K101 diagnostics and no image. `git stash` + retry on **pristine HEAD**
reproduced it identically, which killed the "my change" hypothesis -- the real cause is
that `assembleProject` adopts every sibling `.kark` in the target directory that does
not declare `func main(`, and the scratch directory held large `main`-less blobs from an
earlier session. With a clean directory pristine HEAD emits a valid PE. Each gate case
uses its own `t.TempDir()`, which is why 9c was never affected and why that isolation
must be preserved. CI companion wired in the same change (step *Run 151A Step 9d integer
array gate*, pattern `TestPhase151A9D_`, verified to collide with none of
`TestPhase151A9C_`, `TestPhase151A9a_`, `TestPhase151B9_`, `TestPhase151A_`,
`TestPhase151C_`). **KIR pin remains stale/red by the same decision as 22.6/23.6** --
last measured 12570 at Step 9a, moved by 9b/9c/9d, deliberately **not predicted**;
re-measuring needs the Linux CI runner or the separate low-memory defect work.
`kccOwnsNativeTargets` stays `false`; **151A is not closed** -- strings + arena, `len`,
`for-in`, `push`, records, maps and the macOS entry/exit remain open, and the
out-of-range index currently traps with `Int3` because kcc has no `karkain_runtime_error`
(that is increment 152-B0 machinery).
Also completed: **151A Step 9e - `len()` on arrays in kcc** (increment 151, slice A
step 9e; verdict **IMPLEMENTED** -- NOT whole-image parity, NOT ownership; record
`docs/audit/PHASE-151A-BASELINE.md` section 25). The first **builtin** to reach the
AST driver, and deliberately a small slice: the oracle's array branch of `emitLen` is a
single instruction (`e.LoadStack(RAX, off+8)`), so it is provable end-to-end with almost
no new emission while establishing the shape every later builtin follows. **The count
offset is written literally as off+8 and is deliberately NOT derived from
`natLocalOff(ord, natKindArray())`**: an array's header is `[off]`=area base,
`[off+8]`=COUNT, and the element AREA starts at off+16, so deriving the count from the
slot formula would read the element area instead. The gate's `len_of_1` case exists for
exactly that, because with one element the two are 8 bytes apart and the mistake yields
a plausible pointer-sized number rather than an obvious failure. **`print` and `return`
now share one `natNativeScanValue`** -- not cosmetic: 9d's refusal table had already
caught the two paths diverging, and `TestPhase151A9E_PrintAndReturnAgree` walks the
accepted shapes asserting both positions agree, which is a driver property rather than a
single-program one. **One existing pin removed**: 9d pinned `print(len(a))` as REFUSED
since `len` was out of subset then; 9e makes it supported, so that case was deleted from
9d's table rather than left asserting a refusal that is no longer honest, and its
behaviour is now gated by `TestPhase151A9E_*` including the shape distinctions. **Two
wrong expectations in my own gate, recorded**: `localBytes` left at its zero value for
`len_as_return_value` so the frame layer expected 608 while the program has a 32-byte
array; and the arity expectation named the driver's own message when kcc's builtin-arity
check fires **first** (`error[K104] builtin 'len' expects 1 arguments but got 2`), the
same "caught earlier by the checker" class as 9d's `print(q[0])`/K102 -- asserting a
diagnostic that can never fire teaches a reader to distrust a gate. Also fixed a
refusal-text nit: the driver still described its subset as "Step 9d ... `return` of an
integer literal or local", untrue once `len` and `a[i]` in return position were accepted.
Gate `pkg/cli/phase151a9e_len_test.go`, `TestPhase151A9E_` **6 tests PASS** over 7
programs with exact-bytes execution: `len_of_2`->`320a`, `len_of_3`->`330a`,
`len_of_1`->`310a`, `len_then_element`->`330a39390a`,
`len_with_scalar_after`->`320a` (reads the ARRAY's header, not the scalar's slot),
`len_is_a_64_bit_header_field`->`330a`, and `len_as_return_value`->*(empty stdout)* with
**exit 2** -- the exit code is the only observable there, which is why the gate asserts
it. **Mutation-verified**: M3 pointing `natArrayLen` at off+16 fails **all 7** execution
cases (each prints the element value instead of the count) while the frame, refusal,
determinism and print/return-agreement layers correctly stay **green** -- the mutation
changes only which header unit is loaded, and only execution can see that. Reverted,
`native_value.kark` verified SHA-256 identical to pre-mutation content
(`F8FFF0FFBC09ED5B9A59AF0441F43FEF...`), and the 9b + 9c + 9d + 9e gates then re-ran
green together (49.1s). CI companion wired in the same change (step *Run 151A Step 9e
len() gate*, pattern `TestPhase151A9E_`, verified not to collide with
`TestPhase151A9D_`). **KIR pin remains stale/red by the same decision as 22.6/23.6/
24.10** -- last measured 12570 at Step 9a, moved by 9b/9c/9d/9e, deliberately **not
predicted**. `kccOwnsNativeTargets` stays `false`; **151A is not closed** -- `for-in`,
`push`, strings + arena, records, maps and the macOS entry/exit remain open.
Also completed: **151A Step 9f - string literals and printing a string in kcc**
(increment 151, slice A step 9f; verdict **IMPLEMENTED** -- NOT whole-image parity, NOT
ownership; record `docs/audit/PHASE-151A-BASELINE.md` section 26). The first non-scalar
kind that is **not** a frame-resident collection: 9d's array lives entirely in the frame,
while a string's value is a `(pointer, length)` pair whose bytes live in `.rodata`, so the
literal's **offset** rather than its content is the load-bearing number. `emitStr` leaves
`(RDI, RSI) = (ptr, len)` and `emitPrint` dispatches on `isStringExpr` before any kind
check, so a string never reaches `print_int`; the oracle's `print_str` is **seven
instructions** because a string needs no formatting, and `natPrintStrBody` reproduces it
exactly, reusing kcc's existing `natPayloadWrite`/`natPrintNewlineOff` rather than
duplicating a write path. **The arena is deliberately absent** -- concatenation must
*build* a string and needs the bump allocator, while a literal is already built, so this
slice performs no allocation at all. **Two real defects, one of them a crash**: (1)
`print("hi")` with no binding **crashed kcc** with "array index out of range" because the
literal collector walked only `let` initialisers, so a directly-printed literal recorded a
reference to an offset never interned -- fixed by collecting from both places a literal
can appear, in the order the lowering records them, so the two agree by construction;
(2) **`return s` for a string silently emitted an image and exited with the string's
POINTER**, because the shared validator accepts a string (printable as itself) and
`return` reused it -- fixed by `natNativeScanReturn`, the shared validator plus one rule,
since a return value becomes the process exit status and must be an int. **`++` does not
exist in Karkain**: the first draft built the rodata list as `["-","\n"] ++ lits`, which
compiled into a valid PE printing **a run of NUL bytes** -- every string reference
recorded against a list the linker never interned, with no diagnostic; the list is now
built with an explicit `appendArray` loop. **Offsets come from `natRodataSection` itself**
(`[bytes, offs]`, one per input entry, repeated literals interned once), computed BEFORE
emission and walked with a single `sidx` starting at 2 for print_int's own `"-"`/`"\n"`;
recomputing an offset from a literal's *value* breaks the moment two bindings share one
string. **`len(s)` came for free** -- a string's second unit IS its length at the same
offset an array's COUNT occupies, so the same load returns both, accepted deliberately
because refusing would be arbitrary rather than a real boundary. Gate
`pkg/cli/phase151a9f_string_test.go`, `TestPhase151A9F_` **8 tests PASS** over 8 programs
with exact-bytes execution (`print_literal`->`68690a`, `long_literal`->`...686b61726b`,
`two_distinct_literals`->`6f6e650a74776f0a`, `repeated_literal_interned_once`,
`string_and_int`->`6e3d34320a34320a`, `string_and_array`->`6974656d733a0a33350a`,
`len_of_string`->`6b61726b61696e0a370a`); `string_and_array` is the sharpest layout case
because a string's length unit and an array's COUNT both sit at `slot+8`. Other layers:
six variants producing **pairwise byte-distinct images** (a driver resolving every string
reference to offset 0, where print_int's `"-"` lives, would print a plausible byte for
every program); frame per case with the two-unit rule stated; **literal bytes searched for
in the image**; interned-once; a 3-case refusal table; determinism/non-vacuity. **Two
wrong expectations in my own gate**: the interning layer first asserted that lengthening a
literal lengthened the image and failed with a delta of **0** -- the MEASUREMENT was
wrong, not the compiler, because a PE pads `.text` to the 512-byte FileAlignment, so it
now searches for the literal's bytes instead; and a first draft was left half-written with
three undefined helpers, rewritten rather than completed. **Mutation-verified**: M4
hard-coding a bound string's length to `1` fails all 7 bound-string cases while
`print_literal` correctly stays **green** (it never takes the binding path) and the frame,
distinctness, interning and refusal layers correctly stay green. **Two earlier pins moved
and were corrected rather than left failing**: 9c's `refuse_non_integer_binding` pinned
`let s = "hi"` as REFUSED when 9c was int-only, so it was **replaced** with `let b = true`
(keeping the table's intent, "a binding this driver cannot lower is refused by name") and
the string program is now gated by 9f; and 9e's `len_of_expression` asserted the exact
phrase `len() requires an array variable`, which became `array or string`. **KIR pin
remains stale/red by the same decision as 22.6/23.6/24.10/25.7** -- last measured 12570 at
Step 9a, moved by 9b-9f, deliberately **not predicted**. `kccOwnsNativeTargets` stays
`false`; **151A is not closed** -- concatenation (and therefore the arena), slicing,
comparison, `for-in`, `push`, records, maps and the macOS entry/exit remain open.

Also completed: **151A Step 9g - string concatenation and the arena allocator in
kcc** (increment 151, slice A step 9g; verdict **COMPLETE**; record
`docs/audit/PHASE-151A-BASELINE.md` section 27). kcc can concatenate strings
natively and print the result. **Verified by execution**, exact stdout bytes
from kcc-produced PEs run on this host: `print("ab" + "cd")` -> `616263640a`
(`"abcd\n"`), `print("" + "cd")` -> `63640a`, `print("ab" + "")` -> `61620a`,
`print("" + "")` -> `0a`, and two separately bound locals `a + b` ->
`616263640a`. The arena bound is a **proof, not an estimate**: `sites *
totalLiteralBytes + 16`, sound because every string value in a concatenating
program is a literal or a concatenation of literals and every site executes at
most once (the driver lowers no loop, so a loop-contained concat is refused
before emission). Exhaustion stays a defensive `Int3` rather than an
out-of-bounds write.

**Two real defects, both of which produced a STRUCTURALLY VALID PE that then
faulted at runtime** -- the worst class for a native backend, because neither
the linker nor `ParsePE` checks opcode semantics. (1) **`natMask(72)` returned
11, not 7**: documented as "the low three bits of a register number", 11 is
`0b1011`, FOUR bits, so `r & natMask(72)` mis-masked every register field. It
worked in 9d by luck (scaled accesses there use R9 and RDX, whose low bits
survive) and broke in 9g where R10/R11 are used: `184 + (11 & 11) = 195 =
0xC3`, the **RET** opcode, so the arena limit emitted a spurious `ret`. Fixed
to 7. (2) **`natHeapRef` reused `natImm64Patch`**, whose `natMovImm64Op(rd) =
184 + rd` is valid only for `rax..rdi`; it now emits `REX.W|REX.B` (`0x49`)
and `B8 + (rd & 7)` directly. **Root cause of the earlier linker panic, also
fixed and preserved**: the driver had TWO literal collectors that disagreed --
the rodata-interning path did not descend through `BinaryExpr "+"` while the
arena-sizing path did, so `print_str` was never emitted while the concat arm
still called it, `natFinish` returned the STRING `"undefined label
'print_str'"`, and that string was handed to `natPELink` as if it were code.
The panic reported `natPEStore64` and had nothing to do with patch
coordinates. The two collectors are now ONE function, so they cannot disagree
again.

**A corrective change landed the same day** (commit `e1a6400`, against the Step
9g baseline, not new scope): two shapes reached EMISSION unchecked and died with
`runtime error: array index out of range at ... natNativeSlotOff` --
**chained** concatenation `print(a + b + "ef")` (the validator recurses through
`BinaryExpr` so it passed, but `natEmitStrValue` assumes a non-literal operand
is an identifier) and **`return a + "b"`** (a string is not a process exit
status). Both are now refused by name. The rule is stated as the **NODE TYPE**,
not "is it a literal or an identifier": a first draft refused every non-int
node and broke 9e's `return len(a)`, which is a `CallExpr` returning an int --
caught by running the 9e gate, which is the reason the rule reads as it does.
**Chained and let-bound concatenation remain OPEN** -- recursion would need
depth threaded through `natEmitStrValue`, `strTemp` sized for the deepest chain,
and the arena bound re-proved per nesting level. Gate
`pkg/cli/phase151a9g_concat_test.go`, `TestPhase151A9G_` 6 subtests (executed
goldens, arena-bound proof, the R10/REX.B encoding, refusal table, image
distinctness, corpus non-vacuity), with its own CI step whose pattern cannot
collide with `TestPhase151A9H_`.

Also completed: **151A Step 9h - records (structs) on the kcc native target**
(increment 151, slice A step 9h; verdict **COMPLETE**; record
`docs/audit/PHASE-151A-BASELINE.md` section 28). The record value model,
reproduced from the Go oracle rather than inferred: the record VALUE is one
8-byte unit whose content is the field-area ADDRESS; the field area follows the
slot immediately at `slotOff + 8`; fields are laid out in declaration order with
int/float one unit and string two, every unit 8-byte aligned, no padding rule.
**Read and write share one addressing path by construction**: `natRecordBase`
re-loads the field-area address from the record's frame slot into RBX before
every access (no base register is carried across a field expression, following
9d's array-element rule), and the store goes through `natStoreBaseOff(base=RBX,
disp=off)` -- byte-for-byte the addressing `natRecordStoreLiteral` writes with,
so a read and a write cannot disagree about where a field lives. Field offset
and kind come from the SAME table; no second field table exists. Verified by
execution with exact stdout: `Point{x:3,y:4}` -> `3` then `4` (two
independently loaded fields, not one field twice), `p.x = 7` -> `7`, and a
string field write proving BOTH units land (`s.label = "changed"` ->
`changed`, where a pointer-only store would print a stale or garbage length).

**A corrective change caught a shadowing defect** (commit `4a10e27`, against
the 9h baseline): `natNativePlan(stmts, tbl)` opened with
`let tbl = natStructTable(stmts)`, SHADOWING the caller's table with a rebuild
from `main`'s BODY -- but top-level `type X struct {...}` declarations live at
program level and never appear in a body, so the rebuilt table was always
EMPTY, `natStructSizeOf` returned -1, the field area reserved ZERO bytes, and
the frame was `round16(8) + 512 + 96 = 624` for EVERY record program, with the
next local aliasing the first field (`Point{x,y}` + `let n = 5` printed
`5/4/5`). Validated in an isolated worktree at the defective revision: 6 of 8
frame subtests FAIL with the exact `624` signature, and all 8 pass after the
one-line correction. The failing Linux CI run reported the identical signature,
so it was the same defect and not a platform variant. **No new test was
added** -- `TestPhase151A9H_FrameFollowsTheValueModelRule` already existed and
was the thing that caught it. **Refused by name, deliberately**: string field
reads through the `DotExpr` path, arithmetic over field reads, integer
expression right-hand sides, field-read right-hand sides, assignment inside
`if`/`while`/`for`, record parameters and record returns -- accepting any of
these without an emitter arm would recreate the accept-without-emit state 9h
had to repair. A bare `=` `BinaryExpr` statement is refused specifically so a
`for` post cannot be mistaken for supported statement assignment. Gate
`pkg/cli/phase151a9h_records_test.go`, `TestPhase151A9H_` 4 subtests.

Also completed: **151D - kcc owns `native-x86_64-windows`** (increment 151,
slice D; verdict **COMPLETE**; this is the ownership flip the 151 baseline
named, and it is now `true`). The 151 baseline measured a silent Go fallback: a
native target requested under kcc was built by the Go backend with no signal
the engine had changed. 151D-first replaced that with a refusal; 151D hands the
same seam the real thing. kcc now emits a native image for
`native-x86_64-windows` through `natNativeProgram`, the SAME whole-program
driver `karkain native-ast` drives and that the 9c/9e/9f/9g/9h gates prove --
no new emitter was written and no Go code was reached for emission. Verified by
**executing** the resulting PE on windows/amd64 (it printed `3\n4\n` for a
record program), with the image structurally validated by the ORACLE's own
`ParsePE`. `pkg/cli/kcc_native.go` implements the transition:
`kccOwnsNativeTargets = true` with `kccNativeOwnedTargets` as named data so the
ownership claim is assertable rather than re-derived at each dispatch site; the
true arm runs kcc, **requires its provenance line BEFORE any hex is decoded**,
decodes the hex kcc printed, validates with `ParsePE`, then writes. There is
deliberately NO call into `cfreeBuildForOS` -- that would compile, would pass
every parity test, and would reintroduce the exact dishonesty the seam exists
to delete. `kccNativeAcceptOutput` is a pure function of kcc's output so the
provenance gate is testable directly, and every rejection path leaves the
caller nothing to write.

**WHAT IS NOT CLAIMED.** kcc owns **Windows only**. It has no ELF or Mach-O
emitter for a user program: `native_elf.kark` and `native_macho.kark` lower the
FIXED reference corpora that 151C/151C2 compare against the Go oracle, and
neither takes a program. Those two targets keep refusing with `error[K116]`
naming the reason and remain Go-backend-only -- wiring this emitter to them
would silently produce a **PE under a Linux or macOS target NAME**, which is a
miscompile, not a limitation. `TestPhase151_NoSilentGoFallback` is now
target-aware (Windows must emit with provenance and a structurally valid PE;
Linux and macOS keep the K116/exit-6/no-image/provenance assertions);
`TestPhase151D_ProvenanceGateAcceptsOnlyAttributedBytes` is the mutation gate
(hex without provenance, provenance without an image marker, and hex inside a
diagnostic must all yield no image) -- without a provenance check these all
pass, which is the pinned regression. `host-targets.rst` gained the C-free
native target table with real per-target ownership, and `installation.rst`
states Go is reference-only **for those targets**, not globally (the Go
toolchain is still needed to build the compiler itself).

Also completed: **A1 - kcc owns `native-x86_64-linux`** (increment 151,
slice A1; verdict **COMPLETE** for the emission, with execution evidence
stated separately and NOT claimed on this host). 151D gave the self-hosted
engine the Windows PE target for a real user program and left ELF and
Mach-O refusing with K116. A1 wires the **SAME** whole-program driver to
the Linux target, so there is exactly one copy of the scan/plan/lower
sequence and the two targets cannot disagree about a program's frame, its
rodata interning, or its refusals. **Driver** (`src/compiler/native_value.kark`):
`natNativeProgram(ast)` becomes a one-line wrapper over the new
`natNativeProgramOS(ast, isWin)` -- deliberately a wrapper rather than a
second driver, so `karkain native-ast` and every frozen Step 9c-9h gate
keep driving exactly the code they were gated against. `isWin` is the only
OS-dependent input: the entry stub (`natWinStub`'s PEB bootstrap vs
`natStartStub`'s `_start` + raw `write` syscall), the frame's 16-byte
alignment rule, and the stdout write shape. The diff is five lines: three
literal `1`s become `isWin`, the stub is chosen by the same flag, and the
PE-link return becomes a branch. **The CONTAINER is deliberately NOT a
parameter**, and the reason is the substantive finding of the slice: PE
resolves its patches *inside* `natPELink`, because the loader rebases a
`DYNAMIC_BASE` image and each absolute slot needs a DIR64 entry as well as
a value -- Step 9b shipped the missing-entry defect, a structurally valid
PE that printed its digits and silently lost its newline. ELF is non-PIE:
no relocation entry exists at all, so the values are baked in place
*BEFORE* linking. `natNativeLinkLinux` does that with the oracle's own
arithmetic read from `pkg/native/program.go:1650-1683` rather than
re-derived: `roBase = BaseAddr + textOff + len(text)`,
`heapBase = BaseAddr + alignUp(bodyEnd, 0x1000)`, with `textOff` derived
from the arena's presence because ELF's program-header COUNT depends on it
(64+56 = 120 heapless, 64+112 = 176 with an arena). `natResolveArena`
mirrors `natResolveRodata` for the heap patch list (emitter slots 13/14) as
a **separate function**, because threading the slot difference through one
routine is how the two lists get crossed. Calling `natPELink` for Linux
would not fail loudly -- it would produce a PE under a Linux target NAME,
which is a miscompile rather than a limitation. **Seam**
(`pkg/cli/kcc_native.go`): Linux joins `kccNativeOwnedTargets`; macOS
deliberately does NOT, and `kccNativeValidateImage` has **no macOS branch**,
so a future target added without a validator fails loudly instead of
shipping unvalidated bytes. Three OS hardcodes were de-hardcoded through
the existing `NativeTargetOS`: `nativeImageExt`, `nativeHostCanRun`, and
the container validator (ParsePE vs Parse). **Gate**
`pkg/cli/phase151d_elfnative_test.go` **6 tests / 16 subtests PASS**: the
image is validated by the **ORACLE's** `native.Parse`, never by a check
written in the gate (a structural check there would share the assumptions
of the code under test); the entry is pinned to `BaseAddr + textOff`,
which is exact because `natStartStub` marks `_start` first, with the arena
case included so the header-count rule is covered on **both** sides rather
than only the easy one; the Windows path is re-checked because A1 touched
shared code and the PE is the target that carries execution evidence, so a
regression there would be quiet; a refusal table pins the programs the
driver does NOT lower, each asserting **no image is written**; and macOS is
asserted to still refuse **with provenance**, which is the honest path and
the one nobody otherwise exercises. `print(-7)` was measured refused
identically on both targets, so it is listed as a refusal rather than
quietly omitted from the corpus -- a gate that silently drops a case is how
a corpus stops being evidence. **WHAT IS NOT CLAIMED, stated once:
EXECUTION on this host.** This is windows/amd64 with no WSL and no Docker,
so no ELF produced in this gate is run; every host-side claim is
structural, and the Linux CI leg is where execution evidence comes from
(the same arrangement increment 150 uses for its ELF goldens).
**BYTE-IDENTITY with the Go oracle is also not claimed**: Step 9d already
MEASURED a frame-padding delta between the two engines (kcc rounds the
locals region up to 16, the oracle rounds strictly greater, so the oracle's
frame is 16 bytes larger whenever the locals region is already aligned),
which makes a user-program image legitimately differ in size (measured:
kcc 312 bytes vs Go 351 for `print(42)`). Asserting equality would be
asserting a bug, so `TestPhase151_HarnessDetectsNonParity` now asserts the
**anti-fallback invariant** -- a valid, provenance-bearing container whose
bytes came from kcc -- instead of a SHA comparison that could only ever
produce a false red. Three gates that asserted "Linux refuses" were
updated to follow the ownership **data** rather than inline target
comparisons, which is what stops the two copies drifting again. KIR pin
13637 -> **13674**, measured twice with `karkain kir --verify`, never
predicted. Gates green: A1 6/6; the whole
151/151A/151B/151C/151D/151P0/152 family (1222s); `KIRPinHolds` (454s);
Phase 122 `KIRContinuity` (1191s); Phase 99 self-hosted parse + typecheck
(937s); `pkg/native`, parser, sema, lexer, codegen; `go build ./...` and
`go vet ./pkg/... ./cmd/...`. CI gains a dedicated step *Run Phase A1 kcc
native Linux ELF gate* rather than relying on the broad 151 step, for the
reason this repository has four times been bitten by a gate that only ran
incidentally. **Two harness traps hit and recorded, both of which read as
compiler defects:** (1) the gate was first named `phase151d_linux_test.go`,
and Go's implicit build constraint read the `_linux` suffix as GOOS=linux
and filed the file under `IgnoredGoFiles` on this host -- so the tests were
silently not compiled, `go vet` passed, `go test -c` succeeded, and only
`go list` revealed it. This is the same class Phase 108 documented for
`*_wasm_test.go`; the file is now `phase151d_elfnative_test.go`. (2) The
first fixture run reported three "unexpected token at top level" errors,
which is PowerShell's `Set-Content -Encoding UTF8` BOM -- a trap this
project has hit repeatedly. Both produced *convincing* compiler errors from
non-compiler causes, which is the strongest argument for checking
`IgnoredGoFiles` and fixture bytes before debugging an emitter.

Also completed: **Phase B - kcc owns `native-x86_64-macos`** (increment 151,
slice B; verdict **COMPLETE for the emission, with execution evidence stated
separately and NOT claimed anywhere**). 151D gave kcc the Windows PE target,
A1 the Linux ELF, and both drove the SAME whole-program driver; Phase B adds
the third container, so **all three C-free targets are now kcc-owned and
nothing refuses with K116**. **MACH-O IS THE INTERESTING ONE**, and the
reason is a correctness requirement rather than a container detail: it is the
only POSITION-INDEPENDENT image kcc emits. The backend bakes absolute
addresses into imm64 operands, and dyld SLIDES the image at load time -- so
without a rebase opcode per baked address the image loads cleanly and then
reads through a pointer nobody slid, which is **no crash and no diagnostic,
just wrong data**. That is why the rebase sites, and not the segment table,
are the load-bearing assertion of this slice. **Driver**
(`src/compiler/native_value.kark`): `natNativeLinkMac` links the PIE --
rodata and arena addresses are baked in place BEFORE linking (as ELF does), the
arena base is `MachoBase + MachoDataOffset(bodyEnd)` (the `+MachoBase()` is
what makes it an ADDRESS rather than a file offset, and dropping it bakes an
offset where dyld expects an address), and the rebase sites are **DERIVED
from the same two patch lists the addresses were resolved from**
(`natFlatPositions` over `rp` and `hp`). Deriving rather than keeping an
inventory makes a missed site structurally impossible, which is the oracle's
own reasoning at `pkg/native/program.go:1702`. `natStartStub` becomes a
wrapper over `natStartStubOS(os)`: macOS shares the Unix entry shape with
Linux word for word -- call, `mov rdi,rax`, `mov rax`, exit-number, syscall --
and differs ONLY in that number, which is why it is one function with a
parameter and not a second stub. `natSysWrite`/`natSysExit` became
OS-parameterised (Linux 1/60, Darwin `0x2000004`/`0x2000001`). **A constant
bug I introduced and caught before it shipped, and the arithmetic-not-literal
rule exists because of it:** my first draft wrote `134221828` for
`0x2000004`, which is wrong by ~100 million; I caught it by decoding the
value in the shell rather than trusting the hand conversion -- which is
exactly the practice that caught the original 151B constant bug (that record
says `0x0F` was written as 21). Both Darwin values are therefore written as
ARITHMETIC (`33554432 + n`), keeping the 0x2000000 prefix visible so a wrong
constant has to be wrong in a way a reader can spot. **The emitter state
grows a SIXTEENTH slot** (the target OS) rather than threading an OS argument
through ~16 call sites inside the frozen print helpers; `natNewEmitter` stays
the only constructor, so this is purely additive -- the diff removes exactly
ONE line, the 15-element constructor array becoming 16, and no previously
shipped byte moved. **Seam** (`pkg/cli/kcc_native.go`): macOS joins
`kccNativeOwnedTargets` and `kccNativeValidateImage` gains its `ParseMachO`
branch. **Gate** `pkg/cli/phase151d_macho_test.go` **4 tests / 12 subtests
PASS**: validated by the **ORACLE's** `ParseMachO`, which checks MH_PIE, the
exact segment set and protections, page-aligned placement, the entry and
DECODES the rebase stream (rejecting a stream with no DONE, bytes after DONE,
a non-POINTER type, the wrong segment, or an over-long uleb128); `MH_PIE` is
asserted against a literal stated from the Mach-O specification rather than
against the writer's own unexported constant, because an assertion quoting the
code under test passes when both are wrong the same way. **The rebase count is
asserted as a RELATIONSHIP, not per-component numbers, and the first draft
got that wrong**: it guessed "+2 for the arena" and was wrong by 3. The reason
is that the arena is reachable in this subset ONLY through string
concatenation -- MEASURED on the committed compiler, `let a = [1, 2, 3]`
carries no arena at all (2 rebase sites, identical to `print(1)`) -- so a
concatenating program cannot add the arena without ALSO adding the string
literals, and the guess conflated the two. The assertion is therefore a floor
plus a growth check (`no_arena` = 2 sites and no `__DATA`; a concatenating
program has strictly more and DOES carry `__DATA`), which is what a
hand-maintained site inventory cannot satisfy: add an arena reference to the
patch list, forget the rebase list, and every other structural check still
passes because the stream stays well-formed -- the count simply stops moving.
The arena case also pins that `.text` **MOVES** (352 -> 424, because the
extra `LC_SEGMENT_64` shifts it) and every rebase site with it; a driver that
computed the text offset before knowing whether an arena existed would emit
opcodes pointing 72 bytes from the real addresses. **Windows and Linux are
rebuilt and re-validated**, since Phase B touched the shared write path both
use. **WHAT IS NOT CLAIMED, stated once: EXECUTION.** There is **no macOS
runner in CI** (every job is ubuntu or windows) and no Intel-Mac host in the
project's history, so every Mach-O claim since increment 149 has been
structural; "kcc emits a Mach-O" and "that Mach-O runs" are different claims
and only the first is supported. **Three gates that asserted a macOS refusal
were inverted or rewritten rather than deleted** -- the K116 branch is the
honest path and must stay reachable for anything kcc genuinely cannot lower,
and a gate that only ever asserts success cannot tell a working refusal from a
dead one -- and `TestPhase151A9D_NoGoFallback` is now driven by the
**OWNERSHIP DATA** across all three targets. It had been hand-edited twice
(Linux in A1, macOS in Phase B), so a fourth target will now be covered the
day it is registered rather than the day someone remembers. KIR pin 13674 ->
**13729**, measured twice, never predicted. Gates green: Phase B 4/4; A1 6/6;
the whole 151/151A/151B/151C/151D/151P0/152/150 family (617s); `KIRPinHolds`
(489s); Phase 122 `KIRContinuity` (1216s); Phase 99 self-hosted parse +
typecheck (579s); `pkg/native`; `go build ./...` and `go vet ./pkg/...
./cmd/...`. CI gains a dedicated step *Run Phase B kcc native Mach-O gate*,
explicitly NOT gated on GOOS because its assertions are host-independent.

Also completed: **Phase D1 - emit in the oracle's order** (increment 151,
slice D1; verdict **COMPLETE for the entry placement**; **byte-identity is
NOT claimed and closure condition 4 remains UNMET**). **MEASURED, and the
previously recorded explanation was WRONG.** The 39-byte kcc-vs-Go image
delta was attributed (Step 9d, carried through A1 and Phase B) to a
frame-padding difference. It is not padding: **padding scales with the
locals region, and the measured delta is a CONSTANT 39 bytes across
programs with 0, 1 and 2 locals.** A constant delta cannot be padding. The
real cause is **emission ORDER**: the oracle runs `emitHelpers()`, then
the user functions, then `_start` (`pkg/native/program.go:1585-1593`), so
`_start` lands at the END of `.text` (offset 214 for `print(1)`), while kcc
emitted the entry stub first and put it at offset 0 -- the same
instructions in a different order. **Fix**: `natStartStubOS`/`natWinStub`
are split so the entry sequence can be emitted without marking
`karkain_main`; `natStartEntryOS`/`natWinEntry` do the entry alone and the
self-contained stubs are RETAINED unchanged because the frozen Step 4 and
Step 5/6 corpora are gated on their exact bytes (verified byte-identical
before and after). The driver emits the helpers, then marks `karkain_main`
and emits the body, then the entry LAST. **A SECOND DEFECT THIS EXPOSED,
and it is the one that would have shipped silently:** passing `_start`'s new
label offset into the linkers was not enough, because the three linkers
take a **FILE** offset while `natLabelOff` returns an offset **WITHIN**
`.text`. Passing it straight through put the entry 120 bytes (`textOff`)
early -- inside `print_int`'s helper. The images were still STRUCTURALLY
VALID and still executed (the loader only requires the entry to be inside
the image), so **every structural gate passed while the entry pointed into
the middle of a helper**. The correct value is `textOff + labelOffset`,
which is what the oracle computes at `program.go:1643`. **Verified**: entry
placement now matches the oracle's shape exactly (entry at 175 with a
17-byte tail versus Go's 214/17 for the heapless case), and the
kcc-produced PE still **EXECUTES** on this host and prints the right value.
**NOT YET: full byte-identity.** The residual 39 bytes are a CONTENT
difference in `print_int`, not ordering -- at `.text` offset 138 the oracle
emits a standalone newline-write tail (`mov rdx,rsi; mov rsi,rdi; mov edi,1;
mov eax,1; syscall; mov rsi,rodata; ...; ret`) where kcc inlines it. That is
a separate slice. **A HARNESS TRAP THAT COST REAL TIME, recorded because it
presents as a compiler bug**: a comment in `native_value.kark` quoted the
literal main signature while explaining the measurement. `assembleProject`
decides which sibling file "has a main" by searching the source **TEXT**, so
the comment made that file look like the entry point, the sibling join
dropped every other compiler source, and the whole-tree KIR count collapsed
by **2512 lines** with a wall of undefined-function errors. The fix is to
*describe* the signature rather than quote it; the note now says so where it
explains the ordering. This is the same class as the Step 9d scratch-
directory trap, and it is the second time a comment in this tree has
changed the compiler's behaviour. KIR pin 13729 -> **13736**, measured
twice, never predicted. Gates green: the whole 151/151A/151B/151C/151D/
151P0/152/150/148 family (927s); `KIRPinHolds` (1407s); Phase 99 self-hosted
parse + typecheck (1040s); `pkg/native`; `go build ./...` and `go vet
./pkg/... ./cmd/...`.

Also completed: **Phase D2 - kcc and the Go oracle emit IDENTICAL bytes**
(increment 151, slice D2; verdict **COMPLETE for the non-allocating subset**;
**closure condition 4 is PARTIALLY met and is NOT claimed as fully met**).
This is the **first byte-identity between kcc and `pkg/native` for a real user
program**, and it is the direct evidence for v1.2.0 closure condition 4. After
D1 corrected the root cause to emission ORDER and fixed entry placement, this
slice closed the remaining operand-form differences. **MEASURED, not assumed**:
both `.text` sections were dumped and mapped region by region, and `print_int`
was **already byte-identical** (137 bytes each side) -- the 39-byte gap was four
separate differences. (1) **`print_str` was gated** on the program using
strings, but the oracle emits it as part of the standard helper set
(`program.go:2475-2481`) so it is present in EVERY image. The gate's stated
reason -- "keeps every string-free image byte-identical" -- was **circular**: it
optimised against an invented baseline rather than the one parity is measured
against. Emitting it unconditionally closed 41 bytes on every string-free
program. (2) **The Win64 stack alignment was applied to all three targets.** The
oracle applies `AndRspNeg16` ONLY inside the Windows branch of the entry
(`program.go:1594-1600`), so on Linux/macOS main is entered with `rsp%16==8` and
a call from main leaves its callee at 0, which is what the ABI wants -- kcc's
extra `sub rsp,8` therefore **MISALIGNED the callee**. It went unnoticed
because `print_int` uses no aligned SSE spills, so **the bytes were wrong and
the program still ran**, which is the failure mode a byte gate exists to catch
and an execution gate alone cannot. Now emitted on Windows only. (3) **An int
literal was computed straight into RDI** with a 32-bit immediate; the oracle
computes into RAX with a 64-bit immediate and then moves (`program.go:5887`) --
5 bytes versus 10, plus a missing move. The same 32-bit form was in four other
int-literal sites (`let`, array element, assignment rhs, field value) and in
the return path. (4) **An identifier in print position loaded straight into
RDI** where the oracle loads into RAX and moves, and the implicit `return 0`
used `mov eax,0` where the oracle zeroes with `XorRegReg(RAX)`
(`program.go:4860`). **RESULT, measured on the committed compiler**: `print(42)`,
a single local, two locals and a string literal are now **BYTE-IDENTICAL** to
the Go oracle. For `print(42)` the kcc sha is `237f5f1ab09a...`, which is the
exact sha the 151 baseline recorded for the silent-Go-fallback case -- so the
oracle's output is unchanged and kcc now reproduces it exactly, which is a
stronger statement than "the two happen to agree today". **Gate**
`pkg/cli/phase151d_parity_test.go` is a **DIFFERENTIAL, not a golden, and that is
the point**: for most of increment 151 the current bytes were wrong, so a golden
would have frozen a 39-byte divergence and called it expected. It also pins the
**REMAINING known difference** -- an allocating program's arena bytes -- by
asserting they still **DIFFER**, which turns "we know this differs" from a
comment nobody re-reads into an assertion that has to be updated on purpose;
a missing assertion is how a known gap quietly becomes an unknown one.
**STILL NOT PARITY:** an allocating program (string concatenation, and by
extension maps and `push`) differs, because the arena allocator is emitted by a
path whose bytes are not yet reconciled (kcc 4116 vs go 5136). **The Windows PE
still EXECUTES on this host and prints 42**; macOS still emits; and the frozen
Step 7 `print_int` corpus is byte-**unchanged**, because the changes are to CALL
SITES and operand forms, not to the helper itself. KIR pin 13736 -> **13743**,
measured twice, never predicted. Gates green: the whole 151/151A/151B/151C/
151D/151P0/152/150/148 family (926s); `KIRPinHolds` (790s); Phase 99 self-hosted
parse + typecheck (882s); `pkg/native`; `go build ./...` and `go vet ./pkg/...
./cmd/...`. CI gains a dedicated step *Run Phase D2 kcc/Go native byte-identity
gate*.

Also completed: **Phase D3 - allocating programs are byte-identical too**
(increment 151, slice D3; verdict **COMPLETE for the covered corpus**;
closure condition 4 is now met for every shape the gate covers, and the
remaining gaps are recorded rather than closed). Phase D2 closed
byte-identity for the non-allocating subset and PINNED the allocating case as
still-differing; D3 closes it and, in the same pass, **widens the corpus** --
which is how the three defects below were found, since the five shapes that
happened to differ were all in the int/string value model. **THREE REAL
DEFECTS, each found by dumping both images and comparing.** (1) **The arena
bound was NOT floored.** The oracle floors the DATA size at `heapMinSize =
1024` (`program.go:574`, applied at `:890`) so that "trivial programs get a
usable arena without the bound arithmetic having to be exact". kcc used the
exact bound alone, so a program concatenating two short literals got a 20-byte
arena where the oracle's is 1040 -- and the arena is part of the image, so the
segment's filesz differed by 1020 bytes and every baked arena address moved with
it. **The ORDER matters** and follows the oracle: `arenaLen = heapHeaderLen +
heapSize` with the floor applied to `heapSize` ALONE (`program.go:1618`);
folding the header in before the floor gives 1024 instead of 16 + 1024, which
was my first attempt and was 16 bytes short. (2) **The alloc call site carried
the same unconditional `sub rsp, 8`** the print sites did, with the same root
cause -- Win64-only, and it misaligns the callee on Linux/macOS. Now emitted on
Windows only, matching D2's treatment of the print sites. (3)
**`natLoadScaled8` omitted REX.W, and its comment argued it should**: "this is
an 8-bit load and the W bit would ask for an operand size it lacks". That
reasoning is **wrong**. `0F B6` is `movzx r32, r/m8`, and REX.W promotes the
**destination** to r64 -- the source is still one byte either way, so nothing is
lost, and promoting the written register is exactly what a byte copy of a
64-bit buffer wants. The oracle passes `true` as `sibRex`'s REX.W argument
(`pkg/native/emit.go:1081-1086`). kcc emitted `41 0F B6` where the oracle emits
`49 0F B6` -- a one-byte difference that shifted every following displacement.
**A CONSTANT BUG I introduced and caught before it shipped, and the 151B
record's rule exists for exactly this**: I first wrote the fix as
`natMask(13) | natMask(8)`, reasoning selector 8 was the REX.W bit. Selector 8
is the **0x85 jnz opcode**; REX.W is **selector 14**. The mask table is read,
not assumed, and the comment now names the selector and says why. **RESULT**:
`print(42)`, a single local, two locals, a string literal **and** a string
concatenation are all byte-identical to the Go oracle. **THE CORPUS WAS
WIDENED** in the same pass, and three more shapes are measurably still
different -- `array_index` (kcc 481 vs go **1096**, by far the largest),
`len_of_array` (439 vs 454), `return_value` (348 vs 353) -- and are now
**asserted to DIFFER** so the gap cannot be forgotten. The allocating case moved
OUT of the known-non-parity list when that gate **FAILED**, which is the signal
the gate exists to give. **TWO Step 9g expectations were pinning the divergence
rather than a property**: the arena-span test asserted the exact pre-floor
bound, and the alloc-encoding guard used the pre-floor span as its precondition.
Both now follow the oracle's rule, and the exhaustion-unreachability property is
restated independently of the floor -- an arena is never **smaller** than the
exact proof bound, which is what makes exhaustion unreachable. **The Windows PE
still EXECUTES on this host and prints 42**; macOS still emits; and the Step 9g
**execution** goldens pass with exact bytes, so the floored arena is proven by
execution rather than by assertion. KIR pin 13743 -> **13753**, measured twice,
never predicted. Gates green: the whole 151/151A/151B/151C/151D/151P0/152/150/
148 family (1067s); `KIRPinHolds` (827s); Phase 99 self-hosted parse +
typecheck (993s); `pkg/native`; `go build ./...` and `go vet ./pkg/... ./cmd/...`.


Also completed: **NAT-IF - a conditional branch in the kcc native driver**
(increment 151, slice "NAT-IF", branch `feature/v1.2.0-native-independence`;
verdict **COMPLETE** for the slice; record
`docs/audit/NAT-IF-BASELINE.md`). The native driver could lower no BRANCH at
all: `if` was refused by name (`error[K145]: native target: `if` statement is
not lowered by the native driver`). This is the first construct whose emitted
bytes depend on a **label** rather than only on a frame slot, so it needed a
byte-identity evidence of its own. **What shipped** (`src/compiler/native_value.kark`):
`natEmitIntCond` + `natNativeCondOp` (the oracle's six-operator jump mapping --
the condition FALLS THROUGH when the comparison holds, so each operator jumps
to the false label on the inverse test), `natNativeScanCond` /
`natNativeScanIf` / `natNativeScanBranch`, a branch-descending
`natNativePlanDecls`, and a recursive `natNativeLower` that descends into a
branch body with a statement PATH so two branches cannot collide on a label
name. **Scope, deliberately narrow:** `if`/`else`/`else if`/nested `if` over
INTEGER comparisons; `while`, `for`, `for-in`, `break`, `continue`, string and
float comparisons, and a comparison used as a VALUE are all still refused BY
NAME. **Evidence:** 19 programs compiled through the driver, WRITTEN AND
EXECUTED on this Windows host as kcc-produced PEs with **exact** stdout bytes
(never trimmed -- the Step 9b defect was a missing byte), a Linux ELF
**byte-identity differential** against the Go oracle (the expected bytes come
from calling the oracle at test time; a golden would have frozen the
divergence), a 6-row refusal table asserting the exit code AND that no image
was written, determinism, non-vacuity, and the CI-wiring check. Gate
`pkg/cli/phase151g_if_test.go` (`TestPhaseNATIf_`), CI step *Run NAT-IF kcc
native conditional-branch gate*. **TWO THINGS I GOT WRONG, both caught by the
byte-identity layer and NOT by the execution layer** (a refusal produces no
output, so the execution layer was perfectly happy): (1) the first draft
REFUSED a `let` inside a branch, believing the layout pass gave branch-scoped
bindings no frame slot. It DOES: the oracle's `scanLets` descends into a
branch (`pkg/native/program.go:4674-4676`) and allocates the slot at the point
the `if` is reached, so the branch's binding is the MIDDLE slot of three. A
corrective change to the ORACLE was written first, on the same wrong belief,
and **reverted** -- the oracle was right all along. (2) three frozen refusal
rows pinned "an `if` is not lowered"; they were **replaced** (by `for-in`), not
deleted, because a refusal table that quietly shrinks stops being evidence for
the property it exists to prove. **THE REGISTER-ALLOCATOR BOUNDARY, measured
not derived:** the oracle's Phase-150C allocator engages when a function has
control flow AND more than `raMinLive` (= 5) simultaneously-live int locals;
the self-hosted driver has no allocator (every local stays in its frame slot,
the pre-150C path, always correct). Measured: 4 locals + a branch -> 454 bytes
both sides, IDENTICAL; 5 locals -> 469 vs 471, DIFFER; 6 -> 484 vs 486,
DIFFER. The boundary is asserted from BOTH sides and the five-local case is in
the execution corpus, so "different bytes" is backed by "same behaviour".
**Mutations: 4**, each restored byte-identically (SHA-256
`145489AEB6AEDA59FFC4C8DCF583C6051A033AAE60248F8D65E1955190286F09`): the `<`
jump changed (execution + byte-identity + boundary layers fail), the plan's
descent removed (execution + byte-identity + the branch-binding agreement
fail), the comparison's operands swapped (execution fails on 13 cases -- a
comparison that COMPILES and computes the WRONG answer, the worst outcome for a
native backend), and the jump that crosses the `else` removed (execution fails
on 4, byte-identity on 6). **KIR pin 14385 -> 14477 -> 14597**: the middle
value is the `push()` slice, which moved the pin and did NOT re-pin it, which
left `main` and `develop` with a RED GATE; that is a fact about this
repository's history and is recorded rather than tidied. 14597 was measured
with `karkain kir --verify src/compiler/kir.kark` in the gate's own invocation
(`text=14597 verify=14597`, 1724 s) and never predicted. **Boundary, stated
once:** no execution evidence exists for the Linux ELF or the Mach-O image of
this slice -- this host is windows/amd64 with no WSL and no Docker, and the
repository has no macOS runner. The Windows PE images are executed; the Linux
and macOS images are validated structurally by the Go oracle's own parsers and
compared byte for byte against the oracle.


Also completed: **NAT-QUAL - the v1.2.0 native-independence qualification**
(increment 151, slice "NAT-QUAL"; verdict **COMPLETE**; record
`docs/audit/NAT-IF-QUALIFICATION.md`). Adds NO language construct; it answers
what the qualified native path supports, how that is checked, and whether the
claim of independence is real. (1) **A machine-verifiable feature matrix**
(`docs/inventory/native-feature-matrix.json`): 32 feature rows with a status
and the gate behind it, 3 platform rows, 5 known limitations. The gate reads
it and asserts that every `supported` row names a gate FILE THAT EXISTS and a
TEST PATTERN THAT FILE ACTUALLY CONTAINS -- a row naming a gate that does not
exist would otherwise read exactly like a row naming a gate that does. It
**found two defects in the matrix on its first run** (a status with no gate
behind it, and a gate name no test carried); both were fixed in the MATRIX, not
in the gate. (2) **A platform table that must match the code**, compared
against `pkg/cli/kcc_native.go`'s own `kccNativeOwnedTargets`: Windows PE32+
emission and **execution both proven** on this host; Linux ELF emission proven
but **execution NOT proven here** (no WSL, no Docker -- the Linux CI leg is
where it comes from); Mach-O emission proven and **execution not proven
anywhere** (no macOS runner in this repository and no Intel-Mac host in its
history -- every Mach-O claim since increment 149 has been structural).
(3) **Process-level independence evidence**, which is the layer the previous
state could not provide: the old claim rested on a provenance STRING the
compiler prints about itself, which is the engine's own account of what it did
rather than an observation of it. Now PATH shims for `gcc` and `go` log every
invocation; the native build's log is **EMPTY**, and -- this is the part that
makes the empty log evidence -- the **LEGACY** build path, run with the same
shims, produces a **NON-EMPTY** log, because the legacy path is supposed to
reach `gcc`. A shim that never fired would have satisfied the empty-log
assertion too. The self-hosted compiler is warmed OUTSIDE the trace, because
the claim is about compiling a USER PROGRAM, not about how the compiler was
built. Gate `pkg/cli/phase151h_qualification_test.go` (`TestPhaseNATQual_`),
CI step *Run NAT-QUAL native independence qualification gate*.
**`docs/inventory/compiler-dependencies.json` REFRESHED** (phase 144,
verified 2026-09-23 -> phase 151, verified 2026-11-10): it predated the entire
native backend and had **no `native` component at all**, and its KIR statement
("KIR text does not yet feed the backend") is now stated as the LIMITATION it
is -- the native driver consumes the PARSED AST directly, so KIR is verified but
is not the backend's input. **What this does NOT claim:** that the compiler is
independent (the compiler's OWN build still uses `gcc`, and the bootstrap
proof is still carried to v1.3.0 as UNMET), or that the native path is
complete (the matrix lists what is refused, and the refusal table proves each
is refused by name).


Also completed: **NAT-LOOP - loops in the kcc native driver**
(increment 151, slice "NAT-LOOP", branch
`feature/v1.2.0-native-independence`; verdict **COMPLETE** for the slice;
record `docs/audit/NAT-LOOP-BASELINE.md`). The driver could lower no loop at
all: `while` was refused by name. A loop is the first construct whose
**correctness** depends on a control-flow structure rather than on a frame
layout, and the first whose **memory behaviour** depends on an argument about
how many times a site runs, so it has more to prove than NAT-IF did. **The
semantics are the Go oracle's, not invented** (`pkg/native/program.go`): the
condition is evaluated before every iteration; the C-style `for`'s init runs
ONCE, before the loop; its post runs after every iteration **including after a
`continue`**; and `break`/`continue` act on the **nearest** enclosing loop.
The one asymmetry that matters is that a `continue` in a `while` jumps to the
loop HEAD (so the condition is evaluated again) while a `continue` in a `for`
jumps to the POST label (so the update clause runs first) -- the oracle's
choice (`program.go:5266`), and the difference a differential test exists to
catch. **What shipped** (`src/compiler/native_value.kark` +
`src/compiler/native_emit.kark`): the loop-context STACK (the oracle's
`b.loops`, kept on the builder; kcc has one object where the oracle has two,
so the stack is emitter slot 17, a flat pair of label names per loop), the
`while` and C-style `for` lowerings in the oracle's exact emission order, the
`break`/`continue` arms that read their target from the stack, a plain-local
assignment (`x = <int expr>`, the loop counter's form), the branch-descending
plan (`natNativePlanDecls` now descends into a loop body and into a `for`'s
init, in the oracle's ORDER, because a slot allocated in a different order
moves every frame displacement after it), and a generalised statement scanner
with a loop-depth and an in-body flag. **THE MEMORY ARGUMENT, and it is the
reason a loop can be lowered at all:** the heap arena is sized at compile time
on the assumption that each allocation site runs at most once, and a loop
breaks that assumption, so the three arena-using constructs -- a string
concatenation, a `push()`, a map insertion -- are refused INSIDE a loop with
the ORACLE'S OWN THREE MESSAGES (`program.go:6629`, `:5487`, `:4136`), and
the detection walks nested branches and nested loops because a concatenation
inside an `if` inside a loop is still one. **What is NOT done, deliberately:**
no iteration-scoped arena checkpoint (it would need a proof that no live
reference escapes an iteration, and in this value model an array's element
area is reachable through the array's header, so the honest answer is to
refuse the construct), no fixed iteration limit (that would turn an unbounded
allocation into a wrong answer instead of a diagnostic), and no larger arena
(nothing inside a loop allocates). Every value a loop touches is a static
frame slot or a static section, so the compile-time arena bound keeps its
meaning. **The register-allocation boundary is NOT concealed:** the oracle's
Phase-150C allocator engages under control flow and pressure, so four locals
and a loop stay byte-identical and five do not; the self-hosted driver has no
allocator (every local is a frame slot, the pre-150C path, always correct),
and the five-local case is in the execution corpus so "different bytes" is
backed by "same behaviour". **Evidence** (`pkg/cli/phase151i_loop_test.go`,
`TestPhaseNATLoop_`, 7 layers): 21 programs compiled by the self-hosted
engine, WRITTEN AND EXECUTED on this host as kcc-produced PEs with exact
stdout bytes; a **DIFFERENTIAL AGAINST THE C BACKEND** -- the same source
compiled the old way and run, compared byte for byte -- which is the layer
that proves the SEMANTICS rather than the bytes; a Linux ELF byte-identity
differential against the Go oracle; an 8-row refusal table (exit code, the
construct named, NO image); the allocator boundary from both sides;
determinism, non-vacuity, the CI-wiring check, and the same PATH-shim
independence evidence as NAT-QUAL with the legacy path as the positive
control. **FOUR THINGS THE GATE FOUND, none of them by inspection:**
(1) the first corpus case was a `while` whose body never advanced its counter,
so it was an INFINITE LOOP and it HUNG the gate -- the shared `nat9dRun`
helper has no timeout, so the loop gate now runs its programs under a
20-second timeout of its own, because a hang is a worse failure than a red
test; (2) two of my HAND-COMPUTED goldens were wrong and the COMPILER was
right (`break_from_inner_loop` and `continue_in_inner_loop` expect
`0,1,0,0,1,1` and `0,2,0,0,2,1` -- the outer counter is 1 on its second
iteration and the inner loop skips 1 because of the `continue`); (3) **a call
expression in a C-style `for`'s post is mis-parsed by BOTH engines** -- the Go
parser reports "unexpected token ')'" and the self-hosted parser silently
produces a Block node, which the driver refuses loudly with "statement kind 10
is not lowered"; that is a PARSER defect in both engines, it predates this
slice, and it belongs to a parser increment; (4) **the two engines disagree
about a `for` init's SCOPE** -- the Go borrow checker scopes it to the loop
("use of value 'i' after its scope has ended") while the self-hosted checker
scopes it to the function, so a program that reads the counter after the loop
is REFUSED by the C path and ACCEPTED by the native path. The differential
also normalises the C path's CRLF (its stdout is in Windows text mode) while
layer 1 still pins the native path's EXACT bytes against a golden with no
normalisation at all. **Still refused, by name:** a non-comparison condition, a string or
float comparison, a string binding inside a loop body, an ARRAY INDEX inside a
loop body or condition (the index path carries the runtime-error reporter's
rodata offsets and the shared expression walker does not -- the most-felt
limitation of the qualified subset), a `for` post that is not an assignment,
and the three arena constructs. **KIR pin 14597 -> 14792** (+195), measured
with `karkain kir --verify src/compiler/kir.kark` in the gate's own
invocation (`text=14792 verify=14792`) and never predicted. The language
checker's K108 gets to `break`
and `continue` outside a loop first, so the driver's own refusal of those is
the second line of defence and is unreachable through this pipeline -- recorded
rather than pretended otherwise.


Also completed: **NAT-IDX - array indexing inside the kcc native driver**
(increment 151, slice "NAT-IDX", branch
`feature/v1.2.0-native-independence`; verdict **COMPLETE** for the slice;
record `docs/audit/NAT-IDX-BASELINE.md`). NAT-LOOP recorded the limitation in
one sentence -- "the index path carries the runtime-error reporter's rodata
offsets, and the shared integer expression walker does not carry them" -- and
tracing the implementation showed that sentence covered THREE defects, not one.
**(1) THE INDEX WAS A LITERAL-ONLY SPECIAL CASE.** `natArrayIndex` took the
index node and did `int(intLitVal(idx))`, materialising a literal straight
into RCX; the SCANNER refused a variable or arithmetic index first. The
ORACLE has never required a literal: it evaluates the index as an EXPRESSION
through the shared walker and moves the result into RCX
(`pkg/native/program.go:6320-6324`). So the kcc index path was a literal-only
reimplementation of a sequence the oracle computes generically, and that is the
whole of the limitation. **(2) THE REPORTER'S CONTEXT REACHED TWO POSITIONS AND
NO OTHERS** -- the print and return paths, the only two places an index could be
lowered. It now travels through the walker as ONE bundled argument (`rctx`),
explicitly (two functions in one image have different basenames, so a global
would have to be saved and restored around every call) and without duplicating
the walker. **(3) THE REPORTER'S PREDICATE COULD NOT SEE AN INDEX IN A
CONDITION** -- and the consequence was not a missing diagnostic but a CRASH IN
THE PE LINKER: the bounds check's failure block CALLS
`karkain_runtime_error`, so with no reporter emitted the image held a call into
a label that was never marked, and the linker applied a patch against a text
laid out without it ("runtime error: array index out of range at
main.kark:11397 ... natPEStore64"). The stack names the LINKER, with nothing
connecting it to an index, which is why the predicate -- not the index path --
was the third defect. The predicate is now a real walk: branches, loops,
conditions, initialisers, post clauses, declarations, and nested expressions.
**The two index validators were also consolidated** onto the shared one, which
had drifted: the old one said "is indexed but is not an array" while the
oracle says "index target must be an array (got %s '%s')". **Evidence**
(`pkg/cli/phase151j_array_index_test.go`, `TestPhaseNATIdx_`, 8 layers): 16
programs compiled by the self-hosted engine, WRITTEN AND EXECUTED on this host
as kcc-produced PEs with exact stdout bytes -- the first element, the last, a
VARIABLE index, an ARITHMETIC index, iteration in a `while`, iteration in a
C-style `for`, an element in an arithmetic expression, an element in a
COMPARISON, an index in a branch inside a loop, two arrays in one loop, an
index with a `continue`, an index with a `break`, an element passed to a
function, a NESTED index, and `len()`; a BEHAVIOURAL differential against the
C backend (byte for byte); 5 BOUNDS cases -- index == length, index > length,
out of range inside a loop (the three valid elements print, then the error), a
NEGATIVE index, and an EMPTY array -- each a runtime error with a non-zero
exit and NO value printed; 3 refusals by name with no image; the image SIZES
agreeing with the oracle's; determinism; non-vacuity; and the PATH-shim
independence evidence with the legacy path as the positive control. **The
FRAME DELTA IS CLOSED by NAT-FRAME, and the description of it here was WRONG:
the two engines' rounding rules were always IDENTICAL (both round the frame up
to the next multiple of 16, and only on Windows), and the 8-byte difference
was an UNRESERVED map-stage slot plus an `inc r8` that decoded as `inc rax`.
NAT-FRAME measured this rather than inheriting it; the measurement is in
docs/audit/NAT-FRAME-BASELINE.md. What remains for an array program is TWO
bytes: the reporter's absolute rodata addresses, whose interning ORDER differs
between the engines. Array programs are compared BEHAVIOURALLY against the C
backend, and the gate asserts the sizes agree so a size difference would mean
something else moved. **An ENVIRONMENTAL
FLAKE was found and named**: the C backend's gcc is intermittently KILLED on
this host (empty stderr, status 1) while the pagefile still thrashes after
the self-hosted compiler's own rebuild -- it presented as a semantic
difference in the differential layer and its own diagnostic could not explain
it. The layer now retries a C COMPILATION failure (not a program failure,
which is deterministic) and captures the child's stderr instead of discarding
it. **Mutations: 3**, each restored byte-identically (SHA-256
`C66E8FA5C0DE7F337A2D41B455DE110ABA6B302B1DB51062E3069FEB3626C2BA`): the
index's move into RCX removed (the execution layer fails), the reporter's
predicate no longer looking at an `if` condition (the LINKER CRASH returns with
the identical signature and the gate fails), and the bounds check's `Jge`
flipped to `Jle` (the bounds layer fails). A fourth mutation, making the index
literal-only again, was caught by the gate's per-program TIMEOUT rather than by
an assertion -- recorded as the weaker result it is. **Still refused, by
name:** an index of a non-array, an index that is not an integer expression, an
element of a non-int type, `for ... in`, and the two NAT-LOOP parser defects
(a call expression in a `for` post is mis-parsed by both engines, and the two
engines disagree about a `for` init's scope), neither of which blocks array
indexing. **KIR pin 14792 -> 14834** (+42), measured with `karkain kir --verify
src/compiler/kir.kark` in the gate's own invocation (text=14834 verify=14834) and never
predicted.


Also completed: **NAT-FRAME - the native frame layout against the Go oracle's**
(increment 151, slice "NAT-FRAME", branch
`feature/v1.2.0-native-independence`; verdict **COMPLETE** for the slice;
record `docs/audit/NAT-FRAME-BASELINE.md`). **THE BRIEF'S PREMISE WAS WRONG,
and the first thing this increment did was MEASURE it.** The recorded
discrepancy was a frame-layout ROUNDING difference -- "the driver rounds the
locals region up to the next 16, the oracle up to the next 16 STRICTLY
greater". There is no "strictly greater" rule anywhere in the oracle: both
sides do `if next % 16 != 0 { next += 8 }`, and only on Windows. The first
measurement was also misleading in a second way -- it compared the WINDOWS PE,
where the 8-byte rounding QUANTISES an 8-byte difference away, so the PE could
not see the delta at all. Measured on LINUX, the delta is exactly 8 bytes and
ONLY for programs that index something (0 for no locals, 1-5 locals, and a
call). **TWO REAL DEFECTS produced it, neither of them a rounding rule.**
**(1) `inc r8` DECODED AS `inc rax`.** `natIncReg` built its REX byte BY HAND
and ORed in `natMask(15)` -- the REX.**R** bit (0x04) -- where a register's
extension lives in REX.**B** (`natMask(16)`, 0x01); REX.R extends the ModRM
REG field, which for `FF /0` is the opcode extension and not a register. The
map SET helper increments its entry counter and stores it as the map's COUNT,
so **a map's entry count was silently wrong** -- a data-corruption bug with no
gate at all (the matrix records map support as `implemented_not_gated`). The fix
uses the CENTRALIZED constructor `natRex(s, 1, 0, r)` -- the same call
`natDecReg` already made and the same shape as the oracle's `rex(true, 0, r)` --
so there is still exactly one REX constructor. **(2) The MAP-STAGE slot was
never reserved.** The oracle's map-usage flag is PROGRAM-WIDE
(`scanMapUsage(prog)`) and its `isMapIndex` predicate is "an index expression
whose target is a VARIABLE" -- which an ARRAY access satisfies -- so the oracle
reserves the 8-byte map-stage slot in EVERY frame of a program that indexes
anything, while the driver's two layout call sites passed a literal 0 and
reserved it in none. The flag is now computed once, program-wide, and threaded
into every function's layout. **RESULT:** the frames now match the oracle
EXACTLY for every boundary case on both targets (10 cases x 2 targets), and the
image difference for an array program fell from 5 bytes to 2. **What remains is
ISOLATED, not hidden:** TWO bytes, both absolute rodata addresses inside the
runtime-error REPORTER, because the two engines intern the reporter's strings
in a different ORDER -- the oracle emits the reporter helper before the user
function so its strings are interned first, and the driver appends them after
the program's own literals (its own comment already claims the oracle's order,
which makes this a defect and not a design choice). It is NOT fixed here
because the fix moves the reporter's offsets in every image that can raise a
diagnostic, and the D5 gate pins that interning today. **CORRECTION
(2026-11-12, NAT-RODATA): that residual CLOSED and the diagnosis above is
WRONG** -- the paragraph describes the state at the END OF NAT-FRAME, not the
state now. The two engines' read-only sections were byte-identical, so the
ORDER was never the cause; the driver baked the LIST POSITION of the
array-bounds call site's two strings where the interned OFFSET belongs, so the
diagnostic pointed at the wrong bytes. The array-index shape is now
byte-identical to the oracle's. **Evidence**
(`pkg/cli/phase151k_frame_test.go`, `TestPhaseNATFrame_`, 6 layers): the
frame-size immediate of every boundary case read out of each IMAGE and compared
with the ORACLE's, for BOTH targets (the Linux one matters, because the Windows
rounding hides an 8-byte difference); the map-stage slot reserved for an
indexing program and not for a non-indexing one; the `inc r8` ENCODING at the
byte level (REX.W|REX.B = 0x49, not 0x4c); the residual asserted as exactly
two differing bytes with equal frames and equal sizes; and the behavioural half
-- local reads and writes, a call, a nested call, a variable index, a nested
index, and the bounds-error path (a non-zero exit and NO value printed).
**Mutations: 2**, each restored byte-identically (SHA-256
`0511FAC87400934760C719C1CFC5B652999465B8466EB208228D7783938D1210` for the
driver, `ADB060FFB588E5A037F3338733388FF35E697F6FBFF50CE598F535DDFEDD091D`
for the emitter): reverting the map-stage reservation fails the
frame-immediate layer on four cases with the exact byte difference AND the
map-stage layer ("want a difference of 8"), and reverting the REX bit fails
the encoding layer and turns the residual from two bytes into three. Both are
caught by MEANINGFUL ASSERTIONS, not by a timeout. **A THIRD DIVERGENCE of the SAME CLASS was found while measuring the whole gated corpus (every program in the 9D/9E/9F/9H corpora, both engines, the frame immediate read out of each image): the STRING STAGE.** The oracle reserves it PROGRAM-WIDE over FIVE operations (usesConcat || usesStrEq || usesStrSlice || usesPush || usesStrField, pkg/native/program.go:4454) and the driver reserves it PER FUNCTION over TWO (concat sites and push counts). So a program that assigns a string to a field gets NO string stage at all, and a program whose string work happens in one function gets a different frame in another. **Measured (windows PE): the driver's frame is 640 and the oracle's is 3200 -- a difference of exactly 2560 bytes, which IS the string stage (8*5*maxBinDepth = 8*5*64).** It is NOT fixed here -- it is a string-stage POLICY, not a frame LAYOUT, and reconciling it means changing what the driver supports (string equality and slicing are not lowered at all) and re-deciding per-function-versus-program-wide for that region, which is a different increment with a different blast radius. It is PINNED rather than ignored: TestPhaseNATFrame_TheStringStageIsStillDivergent asserts the frames still differ AND that they differ by exactly 2560, so the gap cannot be forgotten and it fails loudly when it closes. **CORRECTION (2026-11-11, NAT-STR-STAGE): that gap CLOSED, and the paragraph above describes the state at the END OF NAT-FRAME, not the state now.** The string stage is reserved program-wide over the oracle's five operations and the frames match the oracle's exactly; the divergence test was INVERTED into an agreement test (`TestPhaseNATFrame_TheStringStageIsReservedProgramWide`) and the field-assignment case joined `natFrameCases`. **The FROZEN 9D GATE'S OWN RULE WAS WRONG and had to be corrected:** it rounded the LOCALS REGION and then added the fixed regions, while the oracle rounds the TOTAL and adds the argument spill AFTER; and it had no map-stage term at all. The two formulations agree while the only fixed region is 512 (a multiple of 16), which is why the rule was not wrong until the map-stage unit arrived -- they part company by 8 bytes afterwards. The same correction was applied to the 9E/9F/9H frame gates, and each corpus program now states whether it indexes anything. **The 9D gate's second check was VACUOUS** (it back-computed the locals region as want-512-96, which under the old rule was round16(localBytes), so the assertion held BY CONSTRUCTION) and is now a real LOWER BOUND on the frame, which an element-blind driver fails. **KIR pin 14834 -> 14841** (+7), measured with `karkain kir --verify src/compiler/kir.kark` in the gate's own invocation (text=14841 verify=14841) and never predicted. **Still refused, by name:**
register allocation (that is `NAT-REG`), `for ... in`, map or string element
support, non-integer element types, the two NAT-LOOP parser defects, and the
stderr/GetStdHandle limitation -- all explicitly out of scope.

Also completed: **NAT-STR-STAGE - the native string staging area: scope and coverage**
(increment 151, slice "NAT-STR-STAGE", branch
`feature/v1.2.0-native-independence`; verdict **COMPLETE** for the slice;
record `docs/audit/NAT-STR-STAGE-BASELINE.md`). NAT-FRAME found a THIRD
divergence of the same class while sweeping the whole gated corpus and PINNED it
rather than fixing it: the string stage is PROGRAM-WIDE in the oracle over FIVE
operations (usesConcat || usesStrEq || usesStrSlice || usesPush || usesStrField,
pkg/native/program.go:4454) and PER FUNCTION over TWO in the driver. **THE
CORRECTION IS THE ALLOCATION, AND ONLY THE ALLOCATION.** The flag is now
computed ONCE, over the whole program, by `natNativeProgramUsesStr(fns, tbl)`
-- the same shape as `natNativeProgramUsesMap`, whose map-stage slot has the
same program-wide scope in the oracle -- and threaded into every function's
layout in place of the per-function computation, which is deleted along with a
DEAD program-level copy of it that nothing read. The five-operation predicate
`natNativeStrOpIn` REUSES the arena bound's existing detectors for the concat
and push arms, so there is ONE notion of where a concat site is rather than two
collectors that could disagree (the Step 9g defect class); the equality, slice
and string-field-assignment arms are new detectors, and each is UNREACHABLE
from the driver's accepted subset today (all three are refused by name), which
is stated rather than hidden -- they exist because the reservation is a LAYOUT
CONTRACT with the oracle, and when one of them is lowered the area has to be
reserved already or the frame would move at that point and every image with it.
**WHAT WAS NOT DONE, and is the interesting part:** the driver does NOT
duplicate the oracle's staging implementation. The oracle's string-field write
stages the (pointer, length) pair through the area (program.go:6236-6250) and
the driver's writes the pair directly into the field area, so the FRAME matches
exactly while the CODE does not -- the field-assignment image is 25 bytes
SHORTER on the driver (measured 443 against 468) and its rodata starts 25 bytes
earlier. **MEASURED (Linux ELF; the Windows 16-byte frame rounding quantises
an 8-byte difference away and cannot see a 2560-byte one): before the
correction `helper + concat in main` gave the driver [608, 3168] against the
oracle's [3168, 3168], `helper + push in main` [608, 3208] against [3168, 3208],
and a string field assignment [640] against [3200] -- every difference the same
2560 bytes (8 * 5 * maxBinDepth). AFTER: all eleven corpus cases agree frame
for frame.** Evidence (`pkg/cli/phase151l_strstage_test.go`,
`TestPhaseNATStrStage_`): the frame-size immediates of EVERY function read out
of each image and compared element for element with the ORACLE's, on the LINUX
target; the SCOPE asserted as a DIFFERENCE (the same helper in two programs
differing only by main's concatenation grows by exactly 2560 in EVERY frame);
the five operations measured on BOTH engines, with the driver's two refusals
required to name the construct and produce no image; EXECUTED PE goldens with
EXACT stdout bytes (never trimmed -- the Step 9b defect was a missing byte);
determinism; a refusal table for the constructs the driver declines (a string
in a branch, a string in a loop, a string in a callee, a string equality, a
string slice); and the differential RECORDING the total allocation, the
allocation's scope, the string offsets, the function count, the image size, the
section boundaries, the frame immediates and the byte-identity result.
**Mutations: 2**, each restored byte-identically: restoring the per-function
allocation fails the scope layer (the helper's frame stops growing) and the
corpus's multi-function cases, and corrupting the program-wide aggregation so
it keeps only the LAST function's answer fails ONLY the case whose string work
is in a function that is not the last one -- the case added for it.
**THE ONE DIFFERENCE THAT REMAINS is the ORACLE's over-approximation, not the
driver's:** the oracle's string inference is NAME-based and program-wide
(`scanConcatSites` builds a name table and repeats its walk until it is stable,
program.go:1180-1182), so a name bound to a string ANYWHERE is a string
EVERYWHERE -- shadowing included. The oracle therefore classifies a helper's
`a + a` (an int parameter shadowed by a string in main) as a string
CONCATENATION SITE, reserves the staging area in both functions and allocates
an arena -- while its own EMISSION lowers it as an integer addition: the same
program builds, runs and prints an integer sum. The driver follows the
EMISSION rather than copying the over-approximation, because copying it would
mean allocating an arena for a program that allocates nothing and classifying
an integer addition as a string concatenation. Measured: the oracle reserves
2560 bytes in both frames of that program, the driver none; pinned by
`TestPhaseNATStrStage_TheOracleNameQuirkIsNotReproduced`. **Two existing gates
moved with the correction:** the string-assignment case joined NAT-FRAME's
`natFrameCases` (so the parity assertion covers it), and
`TestPhaseNATFrame_TheStringStageIsStillDivergent` became
`TestPhaseNATFrame_TheStringStageIsReservedProgramWide` -- it asserts the
CLOSED state on both axes rather than recording a divergence that no longer
exists. The shared frame rule `nat9dExpectFrame` gained a string-stage term
in the oracle's layout POSITION (between the bin temporary area and the
map-stage unit -- a rule that put it last would be wrong by 2560 rather than
by 8), and the 9H record gate's `string_field_assign` case now expects it.
**Still NOT claimed:** byte-identity (the reporter's rodata interning order
still differs, and the field write's staging code differs), and the string
EQUALITY and SLICE lowerings, which are still refused by name. **KIR pin
14841 -> 14938** (+97), measured with `karkain kir --verify
src/compiler/kir.kark` (`text=14938 verify=14938`, about 25 minutes on this
host) and never predicted; re-pinned in `pkg/cli/phase122_pipeline_ownership_test.go`
and `pkg/cli/phase151a5_win_test.go`. **CORRECTION (2026-11-12, NAT-RODATA):
the reporter's rodata difference CLOSED**, and the paragraph above describes
the state at the END OF NAT-STR-STAGE, not the state now. The array-index
shape is byte-identical to the oracle's, and the diagnosis NAT-FRAME recorded
was wrong: the two engines' read-only sections were byte-identical, and the
driver baked the LIST POSITION of the array-bounds call site's two strings
where the interned OFFSET belongs -- so the diagnostic pointed at the wrong
bytes. The remaining differences are the field write's staging code and the
oracle's "intern at the first index site" position, neither of which changes
what a program prints.

Also completed: **NAT-RODATA - the reporter's read-only data: the interning order and the interned offsets**
(increment 151, slice "NAT-RODATA", branch
`feature/v1.2.0-native-independence`; verdict **COMPLETE** for the slice;
record `docs/audit/NAT-RODATA-BASELINE.md`). **THE RECORDED DIAGNOSIS WAS
WRONG, and measurement corrected it.** NAT-FRAME left a residual of TWO bytes
in an indexing program's image and attributed it to the ORDER in which the
reporter's strings are interned -- "the oracle emits the reporter helper
before the user function, so its strings are interned first; the driver
appends them after the program's own literals". **MEASURED, the order was not
the cause: the two engines' read-only sections were BYTE-IDENTICAL** ("runtime
error: " at the same offset, " at " at the same offset, "array index out of
range" at the same offset). **The real defect was a REFERENCE-RESOLUTION
one:** the driver computed the array-bounds call site's two rodata references
as LIST POSITIONS (`2 + len(literals) + 4` and `+ 5`) and used them as RODATA
OFFSETS. A position counts ENTRIES and an offset counts BYTES, and the two
differ as soon as any earlier string is longer than one byte -- which every
one of them is. The driver's two absolute addresses therefore pointed at
offsets 6 and 7 of the section, which are the middle of "runtime error: ",
instead of at the message and the file name. **So the out-of-range diagnostic
pointed at the WRONG TEXT, and the address difference the record measured (16
and 39 bytes) was the difference between two wrong numbers and two right
ones.** The D5 baseline had already stated the intended design and the driver
violated both halves of it (PHASE-D5-BASELINE.md section 8.3): "The reporter's
strings must be appended in the order the oracle emits them (helpers first,
then the call site), and their offsets read back OUT of natRodataSection's
offset array." **What changed** (`src/compiler/native_value.kark`): the
interning list is built in the ORACLE'S ORDER (print_int's two, the reporter
HELPER's four, the program's literals, the call site's two); EVERY
reporter-related offset -- the helper's four and now the call site's two -- is
read back out of `natRodataSection`'s offset array, one mechanism and no
arithmetic; and the EMITTER receives the LITERALS' offsets and nothing else,
so its cursor starts at 0 and no longer depends on how many non-literal
entries precede the literals. The linker owns the section's interning order;
the emitter wants "the k-th literal's offset"; the two are separate facts
now. **Measured (Linux ELF, driver against oracle): the array-index shape is
now BYTE-IDENTICAL, and so is every fixture with a reporter and with its
literals bound before the index site** -- before the correction the same
fixtures differed by 2, 4, 31, 34 and 62 bytes. **Evidence**
(`pkg/cli/phase151m_rodata_test.go`, `TestPhaseNATRodata_`): the section's
ENTRIES read out of each image, in order, with their OFFSETS and its SIZE;
the deduplication count; the byte-identity result per fixture; a DIRECT check
that the image references the address of the message and of the file name
(the claim that matters, because the defect was a wrong diagnostic rather than
a wrong layout); determinism; a PE regression (the PE is a valid PE, its
strings are interned once each, and the program RUNS); and a refusal table
(a string in a CALLEE is refused by name). **TWO EXISTING GATES MOVED BY
FAILING FIRST**, which is the signal each was built to give:
`TestPhaseD2_KnownNonParityIsStillNonParity` failed because `array_index` had
become byte-identical, so the shape moved into the parity list and the
known-non-parity list is now EMPTY -- that gate was REMOVED rather than left
with nothing to compare, and `TestPhaseD2_TheKnownNonParityListIsEmpty`
records that every shape which was ever known to differ is still asserted
identical; and NAT-FRAME's `TestPhaseNATFrame_TheImagesAgreeOnEverythingButTheReporterStrings`
failed because the images stopped differing in two bytes, so it is now
`TestPhaseNATFrame_TheImagesAgreeEntirely` and asserts EVERY byte. **Mutations:
2**, each restored byte-identically (SHA-256
`728539293D548A3917D5FF483261EE36C25826D847585B95065C0EDAE66D7C38`): putting
the list position back as the call site's offset fails the correctness check
("the image does NOT reference the address of 'array index out of range'") and
the byte-identity check, and putting the reporter's four strings back after the
program's literals fails the interning-order check and the byte-identity check.
**ONE DIFFERENCE REMAINS, and it is a LAYOUT difference with no correctness
consequence:** the oracle interns the call site's two strings AT THE FIRST
INDEX SITE, so a program that binds a literal AFTER an index site puts them
earlier, while the driver groups them after the literals (measured: 39 bytes;
the diagnostic's text is identical in both engines). Closing it would mean
re-deriving the interning order from the emitter's walk, or interning at
emission time as the oracle does -- a larger blast radius than this slice's
area, and the oracle's implementation is not duplicated for the sake of byte
identity. **The PE is NOT a byte-identity target**, and the reason is measured:
the Windows entry stub and the loader-independent PEB bootstrap are SEPARATE
IMPLEMENTATIONS in the two engines (the driver's `natWinStub` against the
oracle's `emitWinBootstrap`), so the PE's .text virtual size is 0xa9c against
0xa94 and about a thousand bytes of the bootstrap differ -- which is why the
byte-identity differential compares the LINUX ELF. **Still NOT claimed:** the
field-assignment staging difference, the oracle's name-table over-reservation,
the string equality and slicing refusals, the register allocator, the
arena-bound limitations and the parser limitations -- all unchanged, and none
of them affects the reporter rodata except the field write's 25 bytes of
extra code, which moves the section's start in that one image. **KIR pin
14938 -> 14946** (+8), measured with `karkain kir --verify
src/compiler/kir.kark` (`text=14946 verify=14946`, about 23 minutes on this
host) and never predicted -- the delta is small because most of the slice's
source growth is COMMENTS, which the KIR text does not render; re-pinned in
`pkg/cli/phase122_pipeline_ownership_test.go` and
`pkg/cli/phase151a5_win_test.go`.


Also completed: **NAT-REG - native register allocation in the self-hosted driver**
(increment 151, slice "NAT-REG", branch
`feature/v1.2.0-native-independence`; verdict **COMPLETE for the slice**;
design `docs/audit/NAT-REG-DESIGN.md`, record `docs/audit/NAT-REG-BASELINE.md`).
**THE ORACLE ALREADY HAD AN ALLOCATOR and the driver did not**, and that is the
whole shape of the gap: `pkg/native/regalloc.go` is the Phase-150C allocator,
it promotes INT locals into R12-R15 (callee-saved under BOTH the System V and
the Win64 ABI, and untouched by the rest of the backend, which works in
RAX/RCX/RDX/RSI/RDI/R8-R11 and clobbers RBX), and it engages only under
pressure: the function must contain CONTROL FLOW and the peak number of
simultaneously-live int locals must be at least five (`raMinLive =
allocRegCount + 1`). The driver's locals were all frame-resident, so a
five-local function was encoded differently from the oracle's. **THE
CORRECTION IS A PORT, NOT A NEW DESIGN**, and it is small because the
architecture was already there: the allocation lives in the PLAN, as a fifth
field per slot (the plan is per function and already threaded everywhere, so
this needs no new parameter and no global state), the liveness is a
point-ordered walk over the driver's own AST with the loop widening the
oracle's rule requires, and the allocation is the same linear scan: a register
is available when the local holding it is dead before this range starts, and a
candidate that cannot get one keeps its frame slot, which is the pre-existing
path and needs no new code. **The frame does NOT shrink** -- a spilled local
keeps its slot -- so every slot displacement is unchanged and what the
allocator saves is memory TRAFFIC, not frame size. **The switch is
`KARKAIN_NATIVE_REGALLOC=1` and the DEFAULT is the stack-based path**, which
is the qualified implementation this repository ships: the register path is
new code in a self-hosted compiler, and the brief's own rule is that it does
not become the default until it has passed the complete qualification suite.
Evidence (`pkg/cli/phase151n_regalloc_test.go`, `TestPhaseNATReg_`): the
register-allocated path and the stack-based path are built over the SAME
programs and must produce the SAME observable result -- stdout and exit
status, byte for byte -- with the Go oracle as a third opinion; the frame must
be IDENTICAL between the two paths; and the two paths must be BYTE-DIFFERENT
for the high-pressure cases, because otherwise the agreement would be
vacuous. **THE GATE EXECUTES THE HOST'S OWN NATIVE IMAGE** -- the Windows PE
on Windows, the Linux ELF on Linux -- which is deliberately NOT the pattern
the other native gates use: they build the PE everywhere and SKIP the
execution layer on POSIX, so their behavioural layers run NOWHERE in CI.
This gate cannot skip its only layer, because a gate that skips the layer it
exists to check asserts nothing. The image is validated with the ORACLE's
own parser (`native.ParsePE` for a PE, `native.Parse` for an ELF).
The corpus covers the brief's twenty-two areas: simple arithmetic,
deeply nested expressions, several simultaneously live values, register
exhaustion, spill and reload, repeated reads, local updates, comparisons and
branches, nested branches, loops with changing variables, `break` and
`continue`, arguments, nested calls, a value live ACROSS a call, return
values, array indexing, bounds behaviour, float (refused by name in both
paths), several functions, determinism, low pressure and deliberate high
pressure. **Mutations: 4**, each restored byte-identically (SHA-256
`8DFCCC6005547F76D9883C10B3626E68CF3E19306D7BD7F438FC08813A3FEA2A`):
omitting the epilogue's POP, storing a spilled value to the wrong slot, reusing
a register whose holder is still live, and dropping the loop widening -- the
last two are the ones that would CLOBBER a value and the first two are the
ones that would corrupt a callee's register. **A FIFTH mutation was NOT
caught and is recorded rather than hidden:** dropping the scan's liveness
check makes the allocator MORE conservative -- it never reuses a register --
which is a missed optimisation, not a wrong answer, and the gate cannot see
it. That is why the mutation that matters is the one that reuses a register
WHOSE HOLDER IS STILL LIVE. **Not claimed:** a performance improvement. The
allocator trades memory traffic for a push/pop pair per claimed register, and
for a program this small the wall-clock time is dominated by the process
startup, so the measured sizes are RECORDED and the comparison is not claimed.


Also completed: **B2 seed-closure discovery job + the v1.2.0 scope amendment**
(verdict **COMPLETE** as a change; **B2 itself remains OPEN and unproven** --
the job is DISCOVERY, not a release gate). Two things landed. (1) A new
`bootstrap-closure` CI job runs `TestBootstrap_SeedClosure` **isolated**, on
purpose: PHASE-143 §F records five consecutive GitHub-runner deaths ~35s into
the stage-2 transpile (exit 143, no witness line even unbuffered, no
timer/OOM/crash fingerprint) while the seed smoke passes on the SAME runner, so
the mechanism is proven but the minutes-long burn is not runner-safe. The job
is **not listed as a required check**, so it reports red without blocking
anything. Its verification step is explicit that **a skip, timeout, exit 143,
or a partial stage build is a FAILURE, never a pass**: it rejects
`--- SKIP:`, rejects any `FAIL`, and requires the witness line
`seed closure: stage2 == stage3 bitwise identical`. `tee` writes the log
incrementally so an external kill still leaves a partial log for upload, and
`pipefail` keeps the step's status the test's rather than `tee`'s.
**Evidence limitation stated rather than papered over**: the test's
`cleanupBinaries` deletes `bin/karkain-{stage1,compiler1,compiler2,compiler3}`
unconditionally when the test function returns, i.e. BEFORE an upload step can
run, so the stage binaries cannot be retained by a workflow change alone; what
IS retained is the complete log carrying each stage's size and SHA-256 prefix
and the stage-2/stage-3 equality verdict. Retaining the binaries would need an
env-gated escape hatch in `cleanupBinaries`, which is a separate change
requiring its own approval. (2) An **owner-authorized amendment (2026-10-10)**
carrying v1.2.0 closure conditions **2** (`stdlib_v2` with no C compiler) and
**3** (`std.net` with no C compiler) to **v1.3.0 as UNMET**. The two conditions
are recorded **verbatim and unedited** in `docs/release/v1.2.0-CHECKLIST.md`
§2 -- reworded conditions are how a contract gets quietly weakened -- with
status living only in §2.1, §4 and the §6 sign-off table. The reason is
**measured, not preferential**: the native driver lowers **no function call at
all**, and `pkg/native` has no socket emitter (`TestPhase152A_
SocketCapabilityBoundaryRejected` proves `net_*` is rejected on the native
target), so neither program can build natively yet. **Deferral is not a
weakening and no v1.2.0 release-readiness claim follows**: six conditions must
still hold and B2 remains to be investigated independently. The prohibited
move -- redefining a condition so it could be reported green -- is exactly what
this table exists to prevent.

Also landed with the above: `docs/architecture/KARKAIN-LANGUAGE-COMPLETENESS.md`
(new). It is an **architecture target specification**, not a roadmap and not a
plan: it defines an L0-L10 completeness model and maps the authoritative GAP
inventory (152 GAPs -- 136 `MM-*` area rows and 16 `K-*` stdlib rows --
extracted mechanically, not estimated) onto it. It explicitly assigns **no**
phase, version or implementation, preserves the three document layers (guide /
`SPEC.md` / architecture), and claims nothing not evidenced elsewhere. It
records its own boundaries honestly: L10 has no authoritative primary GAP row
(reported as a finding, not repaired by inventing one), three synthesised
records are quarantined as Domain Coverage Records that are **not** GAPs, and
`MM-K-time` (time/date/duration) is recorded as a domain the inventory
**cannot represent at all** -- not "assessed and found missing" but
*unassessable*, because no row and no stdlib module exists for it. **The file
also arrived with real on-disk encoding corruption** -- a cp1252/UTF-8
double-encoding that mangled 491 characters into three-byte mojibake triples
(an em-dash printed as three characters, a section sign as two) while 254
genuine em-dashes survived, i.e. a MIXTURE in which a blanket round-trip is
wrong in both directions (it raises on the genuine U+2192 arrows, which are not
cp1252-encodable, and leaving it alone ships 491 mojibake markers). Repaired by
building the inverse map from every codepoint whose UTF-8 bytes decode as
cp1252 into a multi-character string, then longest-match-replacing; a genuine
em-dash is a single character and is never a key, so the 254 real ones are
untouchable. **Verified**: the file's ASCII content is byte-identical before
and after (98754 characters), only 57 of 1158 lines changed, and the only
non-ASCII characters remaining are the six legitimate ones (em-dash, middle
dot, down-arrow, en-dash, section sign, right-arrow) with no U+FFFD and no
BOM. Encoding-clean before commit.

Also completed: **Corrective change - stale WASM fixtures rejected by the
hardened parser** (2026-10-29; not a new increment, no phase number, recorded
per the Governance rule). CI had been red on every push since 2026-10-11
(first failure run 38112881054, a docs-only commit). Measured cause: the
parser-hardening commit `b71b92e` correctly rejects a dangling binary operator,
and three fixtures still used `i++`/`n--`, which Karkain has never supported
(`i++` lexes as `i + +`). The defect was in the fixtures, not the parser:
`examples/wasm/control_flow/main.kark` (lines 3 and 14) and two inline sources
in `pkg/cli/phase123_cli_test.go` (`WasmGetArgs`, `WasmDeterminism`) were
rewritten to `i = i + 1` / `n = n - 1`. Verified by
`go test ./pkg/cli/ -run 'TestPhase123' -count=1`: 7 tests / 16 subtests PASS
(87.7s), including `TestPhase123_WasmExampleCorpus/control_flow`,
`WasmGetArgs` and `WasmDeterminism`. The fixtures were invalid all along; only
the pre-hardening parser's permissiveness made them pass.

Also completed: **Phase D8 - the array-bounds diagnostic length (COMPLETE)**.
`natArrayIndex` in `src/compiler/native_value.kark` emitted the literal 25 as
the length of `"array index out of range"`, which is 24 bytes, so the kcc
runtime reporter read one byte past the string. The Go oracle derives it with
`len("array index out of range")` (`pkg/native/program.go:6324`), making this a
kcc-only divergence with no behavioural test able to see it: the diagnostic
goes to a stream that the 152-B0 `GetStdHandle` limitation leaves empty on this
host, and the D5 gate counts image bytes rather than decoding the immediate.
The fix derives the length from the literal, so a future edit to the message
cannot desynchronise it. Gate `pkg/cli/phase151d8_diaglen_test.go`
(`TestPhaseD8_`), CI step *Run Phase D8 native bounds-diagnostic length gate*.
Evidence: PASS locally; **mutation-verified** by restoring the literal 25,
which fails with "the bounds-diagnostic length immediate is 25, want 24" and
the two encodings (`BE 19 00 00 00` vs `BE 18 00 00 00`); reverted and re-ran
with `TestPhaseD5_` green (27.5s). No emitted-byte behaviour changes for any
program that does not index out of bounds; the fix moves one immediate in the
failure arm only.

Also completed: **Corrective change - the increment 154 gate had never executed in
CI, and cannot complete on a hosted runner** (2026-10-29; not a new increment, no
phase number, recorded per the Governance rule). Two measured facts, the second
explaining the first. (1) **The gate had never run.** CI run `40815666047`
(`develop` = `fb7cbf6`) gave the step *Run Increment 154 self-bootstrap gate* its
**first execution since it was added on 2026-10-12**: every run in between died
earlier (at what is now step 16) and skipped the rest, verified on run
`38606695556` where step 16 is `failure` and steps 17-44 are `skipped` (the 154
step is index 54). Its preceding history is therefore **empty, not green**. (2)
**That first execution failed for a runner reason, not a compiler one.** The
check-run annotation reads `Process completed with exit code 143.`; the step ran
`04:15:03Z` -> `04:16:53Z` = **110 s**, i.e. ~35-60 s into the stage-2 transpile.
Exit 143 is SIGTERM, and that is the exact signature `PHASE-143-FINAL-REPORT.md`
section F already records for `TestBootstrap_SeedClosure` (five consecutive
runner deaths, no witness line even unbuffered, no timer/OOM/crash fingerprint,
while the short smoke proof passes on the same runner) and which REL-002 / B2
tracks. **So increment 154's failure is that class, and the larger cost was not
the one red step but the 24 gates behind it** (steps 55-78, including the whole
151A/151B/151C/151D native family, 152-A/B1/B2, D5 and D8), which were skipped
and have still never executed in CI.

The repair mirrors the Phase-143 arrangement rather than inventing a second
weaker rule. `pkg/bootstrap/phase154_selfbootstrap_test.go` gains
`requireSeedClosure(t)` (same variable, same wording, same reason), which gates
`TestPhase154_ControlPinActive` / `_PinRetired` / `_NoGoEnginePin`;
`TestPhase154_ReferenceArchive` stays ungated. The required `Test` job keeps a
**real** conclusion through a new `TestPhase154_PinMechanism`, which proves the
contract 154 actually changes - whether `KARKAIN_ENGINE=go` reaches a compiler
child's environment - by launching `go env GOOS` in both pin states and
inspecting `CompilerChildEnv()`; it builds no compiler, so it costs 0.09 s.
Witness lines (`phase154 witness: pin RETIRED, stage2 == stage3 bitwise
identical (N bytes)` and two siblings) make completion greppable rather than
inferred from an exit code. `.github/workflows/ci.yml` gains a non-gating
`phase154-closure` discovery job modelled on `bootstrap-closure`:
`KARKAIN_SEED_CLOSURE: '1'`, 60-minute timeout, no `GOMEMLIMIT` (one test, and
the exit-143 diagnosis should carry no extra unknown), `tee` + `pipefail` so an
external kill still leaves a partial log for the artifact upload, running **only**
`TestPhase154_PinRetired` with a verification step that treats a missing log, a
`--- SKIP:`, a `FAIL`, **or a witness line with a zero byte count** as failures.

Evidence for the harness itself, not just its claims: **M1** (pin becomes a
no-op) fails with `pin active: compiler child env does not carry
KARKAIN_ENGINE=go`; **M2** (`forceGoEngine` applied unconditionally, ignoring the
pin state) fails with `pin retired: compiler child env still carries
KARKAIN_ENGINE=go`; both reverted and `bootstrap.go` restored to its exact
pre-mutation content, SHA-256
`D6790736A94A99DAE5D569800D430064738DDE27CF336D17072212193D717191`. The CI
verification block was **executed against five synthetic logs** (good / skip /
fail / 0-byte witness / no witness) under bash: only the good one exits 0. Locally
`go test ./pkg/bootstrap/ -run 'TestPhase154_' -count=1 -v` exits 0 with
`TestPhase154_PinMechanism` PASS, `TestPhase154_ReferenceArchive` PASS and the
three heavy tests SKIP with the honest message; `go vet ./pkg/bootstrap/` clean
and the file gofmt-clean when LF-normalised and BOM-free (the CRLF-only artifact
the repo already carries).

**What is NOT claimed.** v1.2.0 closure **conditions 5-6 stay OPEN**: nothing
here proves kcc can rebuild itself end to end, only that the pin contract is real
and that the end-to-end proof is waiting for a host that can run it.
`TestPhase154_ControlPinActive` and `TestPhase154_NoGoEnginePin` remain
**unproven** - each drives its own full three-stage build, so running them beside
the main assertion would triple a burn the runner cannot finish once - and they
are recorded as unproven rather than implied green by their sibling's pass. The
discovery job is not a required check, so it may report red without blocking.
Documents corrected in the same change rather than left to mislead:
`docs/audit/PHASE-154-BASELINE.md` section 4 named a `TestPhase154_NoGoQACheck`
that does not exist and described `_NoGoEnginePin` as running with `go` shadowed
(it does not), and section 8 is the new corrective record;
`docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` carried GOV-001 as *"baselined and
gated but NOT implemented ... not started"*, which was wrong - increment 154
shipped at `62a6323` - so GOV-001 is now `implemented, unverified` with the
two-fold blockage (host capacity and the runner kill) and conditions 5-6 restated
as open in section 9.5.

**Owner decision - increment 154 is carried out of v1.2.0 (2026-10-29).** With
the runner class measured twice over, the owner authorized carrying closure
conditions **5** (`stage2 == stage3`) and **6** (no Go toolchain for that
self-bootstrap closure) to **v1.3.0 as UNMET**. This is a carry, not a weakening:
the condition text is untouched, the implementation stays in the tree, the fast
pin-contract half stays in the required `Test` job, and the three-stage proof
stays an opt-in gate that treats a skip as a failure. What it does is reduce the
*effective* v1.2.0 gate to conditions **1, 4, 7 and 8**. `v1.2.0-CHECKLIST.md`
§2.3 records the amendment (the dated §2.1 table is retained unedited and marked
superseded-in-part, because editing a dated record so it appears to have decided
something it did not would destroy the audit trail that makes the amendment
trustworthy). `docs/release/v1.3.0-CHECKLIST.md` was **created** as the written
home the carry requires - status **PREPARED, not open** - with ten closure
conditions, an ordered queue (`NAT-CALL` -> `NAT-STDLIB` -> `NAT-NET` ->
`TYPE-FOUNDATION` -> `154` -> `155` -> `156` -> `158`-`161`), an explicit
numbering rationale (the type-system foundation uses a **working label**; 181-184
stay reserved for post-2.0), and an explicit not-in-scope list. **No v1.3.0
increment is authorized until v1.2.0 is tagged, and `VERSION` stays `1.1.0`.**
`KARKAIN-IMPLEMENTATION-CONTROL.md` §4.1 row 154 was corrected from
`approved (baselined, not implemented) / No implementation exists` to
`implemented, unverified` - the same Rule 3 defect GOV-001 had, in a second
location - and its §9.5 reconciliation gained a superseded-in-part banner rather
than edited rows.

**CI confirmation (2026-10-29) - the required job is green again, and the 24
orphaned gates executed for the first time.** Runs `40818975162` (`main`,
`7858c5e`) and `40818970725` (`develop`, `f694920`) both report the **required
`Test` job success**. Step 55 *Run Increment 154 self-bootstrap gate* passes on
the split's fast half, and steps 56-79 (the 151A/151B/151C/151D native family,
the `kcc run` stdout parity gate, the P1 map-key gate, the Phase 141/139 unit
gates and conformance) all ran and passed - these are the gates that had been
**skipped since 2026-10-11** because CI died at an earlier step, so their prior
history was empty, not green. The two discovery jobs (`Increment 154
self-bootstrap`, `B2 seed closure`) report failure on the documented exit-143
runner class; that is their purpose and they are deliberately not required
checks, so they record the limitation instead of blocking the branch.


Also completed: **v1.2.0 - "Native Independence" (the GA release)** (verdict
**COMPLETE for the effective gate**; the authoritative qualification report is
`docs/audit/KARKAIN-V1.2.0-GA-QUALIFICATION.md`, the release notes are
`docs/release/KARKAIN-1.2-RELEASE-NOTES.md`, and the scope freeze and the
closure conditions are `docs/release/v1.2.0-CHECKLIST.md`). **THE EFFECTIVE
GATE IS CONDITIONS 1, 4, 7 AND 8**: conditions **2** (`stdlib_v2` no-C) and
**3** (`std.net` no-C) were carried to v1.3.0 as UNMET by an owner-authorized
amendment (2026-10-10), and conditions **5** (`stage2 == stage3`) and **6**
(no Go toolchain for that closure) were carried to v1.3.0 as UNMET by another
(owner-authorized 2026-10-29). The condition TEXT is untouched; only the
STATUS moved, and the status lives in one place per condition.

**THE RELEASE IS THE SELF-HOSTED NATIVE BACK END.** All three C-free targets
are kcc-owned - `native-x86_64-windows` (Phase 151D), `native-x86_64-linux`
(Phase A1) and `native-x86_64-macos` (Phase B) - through the SAME
whole-program driver, so the three containers cannot disagree about a
program's frame, its rodata interning or its refusals. Nothing refuses with
`error[K116]` any more: `kccNativeOwnedTargets` has no member left to refuse.
**The evidence is honest about what is proven by EXECUTION and what is
proven STRUCTURALLY:** the Windows PE images are executed on the dev host and
byte-checked; the Linux ELF is byte-identical to the Go oracle and executes on
the Linux CI leg (this dev host is windows/amd64 with no WSL and no Docker);
the macOS Mach-O is a real PIE with `MH_PIE`, a writable `__DATA` arena and a
decodable rebase stream, and it is **structurally validated only**, because
this repository has no macOS runner and no Intel-Mac host in its history.

**THE VERSION IDENTITY FLIP** moved `VERSION`, both Go banners, three kcc
banners, six generated headers, the LSP server version and the five
version-pinning test files to **1.2.0**, and the documentation flip moved the
roadmap, the compatibility policy, the release notes (a new v1.2.0 section),
the installation guide, the supported-target page and the README. The
v1.1.0 and v1.0.0 HISTORICAL statements were restored rather than blanket-
replaced, because a version flip that rewrites history is how a release stops
being auditable. **The KIR pin did NOT move: 15243 before and after** (measured
twice on the release state with `karkain kir --verify src/compiler/kir.kark`,
`text=15243 verify=15243`), because the flip changes a string literal's
CONTENT and not the AST's shape - the delta was **measured, not predicted**.

**FOUR REAL DOCUMENTATION DEFECTS FOUND AND FIXED IN THE FLIP**, each of which
contradicted the implementation and would have shipped a false claim: (1) the
installation guide and the supported-target page still said kcc REFUSES the
Linux and macOS targets with `error[K116]` - false since Phase A1 and Phase
B; (2) the archive table still named the **v1.0.0** archives the CI has not
produced since the 1.1.0 release; (3) the "Release cut pending" marker was
still in place for a release that is being cut; (4) the README's status prose
still said the **native backend** was `Planned`/`Not Yet Implemented` - which
contradicts the release's entire purpose - and its release-binaries row still
said "Pending release cut". The compatibility policy's "the label applies
from Phase 142" was mangled by the flip (Phase 142 is the 1.1.0 label) and was
corrected.

**THREE RELEASE-SCRIPT DEFECT CLASSES FOUND AND FIXED, all MEASURED rather
than inferred, and all three had been silently RED for a whole version.**
(1) **STALE VERSION EXPECTATIONS.** `verify-install.ps1` expected
``Karkain Compiler v1.0.0`` - stale since the 1.1.0 release, so the install
stage had been RED for a whole version; and `verify-rc-journey.ps1` expected
`v1.1.0`. Both now expect the release's own version. (2) **A CLEANUP FAILURE
FAILED THE WHOLE INSTALL.** The root cause was measured, not guessed:
**`Remove-Item -Recurse -Force` cannot delete a DIRECTORY under `%TEMP%` on
this host** (`%TEMP%` = `C:\Windows\Temp`), while the FILES inside delete
fine, while `[IO.Directory]::Delete` succeeds and while `cmd /c rmdir` succeeds
- verified against an EMPTY directory, and against a directory that never held
anything at all, and against the same call under the repository root, where it
works. The three scripts now use a best-effort `Remove-ScratchDir` helper
(`[IO.Directory]::Delete` with a retry and an `rmdir` fallback) and a cleanup
failure can no longer fail an install whose work already succeeded. The QA
battery's own temp cleanups had the same defect and were fixed the same way.
(3) **A DELIBERATE SKIP KILLED THE BATTERY.** PS 5.1 escalates a NATIVE
command's stderr into a **terminating** error when `$ErrorActionPreference` is
`Stop`, and the `2>$null` redirect does **NOT** prevent that. The QA
battery's `docs` stage probed `python -m sphinx --version` with `2>$null`,
so on a host that HAS python but NOT sphinx the probe killed the whole
battery instead of skipping the stage - and `beta-fresh-checkout.ps1` had the
identical defect on its `python -c "import sphinx"` probe, so the
fresh-checkout gate died instead of printing `SKIP sphinx (not installed)`.
Both now relax the preference around the probe and take the exit code as the
authority, which is the same discipline the fresh-checkout script's own
comment already described for its other native commands. **A SECOND, SEPARATE
DEFECT WAS IN THE STAGE RUNNER ITSELF:** `Run-Stage` reads `$LASTEXITCODE`,
and the docs stage's own probe left it at the probe's non-zero code, so a
DELIBERATE SKIP was reported as a stage FAILURE even after the probe stopped
crashing. The skip path now resets it. **The QA script's cligates stage also
needed a longer `-timeout`**: it bundles EIGHT gate families and the
Phase-114 corpus runs in BOTH engines, so it exceeded Go's 10-minute default
and then a 40-minute one on this ~4 GB host; it is now 90 minutes with the
reason recorded in the script's header. Both were HARNESS artifacts rather
than regressions.

**THE MEASURED QA BATTERY, reported honestly.** `build` PASS (61.6 s), `vet`
PASS (40.1 s), `cligates` PASS (1556.4 s), `conformance` PASS (161.0 s),
`probes` PASS (44.0 s), `examples` PASS (60 passed, 0 failed, 2 skipped),
`fresh` PASS (387.6 s - "BETA FRESH-CHECKOUT: PASS", with the sphinx leg
correctly SKIPPING now), `install` PASS (exit 0), `verify-install` PASS (exit
0), `journey` PASS (11 passed, 0 failed), `docs` **SKIP** (no Sphinx on this
host; the CI Pages job covers it). The `units` stage fails **only** on
`pkg/bootstrap`'s two
heavyweight tests - `TestBootstrap_Stage2SelfHosting` and
`TestBootstrap_BitwiseIdentity` - which the `error[K127]` memory guard
refuses on this ~4 GB host (measured: 166-791 MiB free against the guard's
1536 MiB requirement). With the guard's own documented override
(`KARKAIN_BOOTSTRAP_MIN_MEM=0`) the burn still dies in the stage-2 transpile
("karkain transpile failed: exit status 1"), so the failure is the host's
capacity and not the override. **Every other package in the `units` stage
passes** (lexer, parser, sema, ir, codegen, backend, npu, pm, module,
runtime, wasm, compiler, source, diagnostics, target, lsp). The conformance
corpus is **64/64** and the probes corpus is green; the conformance stage
FAILED twice on this host with a **different** test each time
(`test_array_of_strings` and `test_array_push_and_len`, then
`test_primality`), each with "C compilation failed: exit status 1" and no
compiler diagnostic - the documented class in which the C backend's gcc is
KILLED while the pagefile thrashes, which is why the NAT-IDX gate captures
the child's stderr instead of discarding it. A third run passed 64/64, and the
battery's own `conformance` and `cligates` stages then passed 64/64 as well.
The journey stage failed the same way twice on this host (`karkain test` and
`karkain prof`, both "C compilation failed: exit status 1") and passed 11/11 on
the re-run. All of it is recorded as a **flake**, not as a success.

**TWO RELEASE BLOCKERS FOUND BY THE FIRST CI RUN OF THE RELEASE, both fixed
before the tag, and both of the same kind: a claim that was true on the
machine where it was written and false on the machine that ran it.** (1) **THE
DOCS BUILD WAS RED.** The new v1.2.0 section of `release-notes.rst` carried a
DUPLICATED section underline (the release-notes head was prepended and the
original underline came with it) and a list-table row with FOUR items where
every other row had two - and an RST list-table requires a uniform two-level
bullet list, so Sphinx refused the directive. Reproduced locally with
Sphinx 9.1.1 and `python -m sphinx -b html docs/source <out> -W --keep-going`:
the build now SUCCEEDS with 0 warnings, and the linkcheck succeeds too. The
CI's Documentation job had failed on exactly this. (2) **THE NAT-QUAL GATE WAS
WINDOWS-ONLY IN ITS MECHANISM.** Its PATH shims for `gcc` and `go` were
`.cmd` files, which Go's `exec.LookPath` resolves on Windows through PATHEXT
- and on POSIX `LookPath("gcc")` does NOT find `gcc.cmd` at all, because the
file is not named `gcc` and carries no exec bit. So on the Linux CI leg the
shim could never fire, the traced log was empty for the WRONG reason, and
the POSITIVE CONTROL failed with "the positive control did not fire". **The
control is exactly what caught it**: a mechanism that cannot be shown to
work cannot prove that it stayed silent. The shim is now written the way the
host resolves it (a `.cmd` on Windows, an executable `#!/bin/sh` script
named exactly like the tool on POSIX), and the trace follows the HOST's own
native target rather than a cross-build. **This gate had never executed on
the remote CI before this release** - the whole NAT-* series lived on the
feature branch - so this was its first execution anywhere but Windows, and
the first execution was the one that found the defect.

**THE RELEASE'S ARTIFACT UPLOAD WAS BLOCKED BY THE ACCOUNT'S ARTIFACT STORAGE
QUOTA, and the fix was to DELETE 1832 STALE CI ARTIFACTS - not to change the
compiler.** The build matrix's `Build (linux/ppc64le)` job built and packaged
its archive successfully and then failed at `actions/upload-artifact@v4` with
`Failed to CreateArtifact: Artifact storage quota has been hit. Unable to
upload any new artifacts. Usage is recalculated every 6-12 hours.` The
fail-fast matrix then CANCELLED the other twelve build jobs, and the release
job - which downloads those artifacts - cannot run without them. The quota
was exhausted by **1832 run artifacts** accumulated over about two weeks of
CI runs, each about 3.5 MB. **These are CI build outputs, NOT release
assets**: the published archives live in the Releases API and the v1.1.0
release's 14 assets were verified INTACT across the cleanup. The bulk
`DELETE /repos/{owner}/{repo}/actions/artifacts` endpoint is NOT available on
this repository's plan (it answers 404), so the artifacts were deleted one
at a time through the per-artifact endpoint. **This is worth recording
because the symptom looks like a build failure and is not one**: the
`Build` and `Package` steps were green, and only the upload - the one step
that talks to the storage service - was red.

**THE CI ABORTS A JOB AT ITS FIRST FAILING STEP, so one red gate hides every
gate behind it.** The first CI run of this release failed at the NAT-QUAL
step and the 39 steps behind it - NAT-LOOP, NAT-IDX, NAT-FRAME, NAT-STR-
STAGE, NAT-RODATA, NAT-REG, the 151A family, the 152 family, the conformance
corpus and the P1 gate - were reported as **skipped**, not as passed. That
is the same trap the increment-154 record describes, and it is why a single
gate's first execution on a new platform matters more than its own result.
The 49 steps in front of it - including the Phase 151 native-parity gates,
A1, Phase B, D2, D5 and D8 - were green.

**THE NAT-REG SLICE** is in the same release: the register allocator is a
PORT of the oracle's Phase-150C allocator rather than a new design, and it is
**OPT-IN** (`KARKAIN_NATIVE_REGALLOC=1`) with the qualified stack-based path
as the default, because new code in a self-hosted compiler does not become
the default until it has passed the complete qualification suite. The gate is
BEHAVIOURAL - the two paths and the Go oracle must produce the same stdout
and exit status over the same programs - and it is NON-VACUOUS because the
two paths must be byte-different where the allocator engages. Four mutations
are caught (omitting the epilogue's POP, storing a spilled value to the wrong
slot, reusing a register whose holder is still live, and dropping the loop
widening); a FIFTH is NOT caught and is recorded rather than hidden - dropping
the scan's liveness check makes the allocator MORE conservative, which is a
missed optimisation and not a wrong answer. **No performance improvement is
claimed**: the allocator trades memory traffic for a push/pop pair per
claimed register, and the measured sizes are mixed (sometimes smaller,
sometimes a byte or two larger).

Also completed: **NAT-FORIN — `for x in arr` in the self-hosted native driver**
(increment 151, slice "NAT-FORIN"; verdict **COMPLETE for the covered subset**;
record `docs/audit/NAT-FORIN-BASELINE.md`). The kcc native driver now lowers
iteration over an ARRAY VARIABLE with a hidden index slot, nested loops,
`break`/`continue` and an index inside the body; a literal iterator is refused
by both engines. Evidence: `pkg/cli/phase151a9i_forin_test.go`
(`TestPhase151A9I_`, PASS 36.7 s) with executed PE exact-byte goldens on the
Windows host, byte-identical Linux ELF against the Go oracle everywhere,
distinctness/determinism, a refusal table that also pins the out-of-scope PE
`push()` patch-guard failure, and an opt-in register-path agreement check;
dedicated CI step *Run 151A Step 9I for-in gate*. Three frozen refusal rows that
pinned "for-in is not lowered" were **replaced**, not deleted; four more rows
pinned by earlier slices were corrected against measured current messages (two
Phase-2.1 string rows, the record-alias wording, and the PE `push()` patch-guard
refusal, whose former execution gate now pins the refusal). Whole-tree KIR
pin re-measured 15780 -> **16017** (measured, never predicted) in both pinning
tests. `docs/inventory/native-feature-matrix.json` and
`docs/source/targets/host-targets.rst` updated; the false `push()` supported row
corrected.

Also completed: **corrective change — Phase 1.3 bounds table function/block
scope** (verdict **COMPLETE**; record `docs/audit/PHASE-1.3-BOUNDS-CORRECTIVE.md`).
`pkg/sema/bounds_check.go` keyed inferred array sizes by variable name alone,
so a literal binding in one function produced a false out-of-range diagnostic
for a same-named parameter in another; a block-local literal also leaked its
size past the block. The table is now keyed by function as well as name with
block snapshot/restore, and `pkg/sema/phase13_bounds_scope_test.go` (`TestPhase13_`)
pins both properties. Diagnostics-only: no emitted bytes change.

Also completed: **v1.2.1 — `std.path` / `std.json` cross-engine gates** (library
slice; verdict **COMPLETE for the covered surface**; record
`docs/audit/V1.2.1-STDLIB-PATH-JSON-GATES.md`). Gate
`pkg/cli/phase_v121_stdlib_test.go` (`TestPhaseV121_`, PASS 48.7 s) executes
every documented function of both modules through the real Go and kcc pipelines
and asserts raw stdout parity; dedicated CI step *Run v1.2.1 stdlib path/json
gates*. The gate found two latent defects: kcc indexed past the start of a path
component because the old loops relied on short-circuit evaluation, and
`json_array_length` never entered the array depth. Both are fixed in
`stdlib/path/path.kark` and `stdlib/json/json.kark`, mutation-verified, and the
public surfaces are unchanged. Docs corrected: JSON function count 8 -> 6 in
`index.rst` and `stable-api.rst`; per-module RST evidence notes added. No
compiler source moved, so the whole-tree KIR pin remains 16017. A follow-up
commit in the same PR corrected two gating CI blockers exposed by the first
run: seven one-character-short RST title underlines from increment 155, and a
stale `TestStdlib_ModuleImport` assertion that required the literal `func `
after increment 156 rewrote `std.math` with typed declarations. The two
exit-143 jobs are non-gating discovery jobs. A second Phase 1.3 corrective
change fixed a loop-shaped false positive: `fns = appendArray(fns, ...)` inside
`while` invalidated a literal size, but the block-scope restore resurrected it
and rejected `fns[0]` in `examples/closures/04_factory.kark`. Assignment
invalidation is now kept separately from declaration snapshots; `TestPhase13_`
and `TestPhase133_` PASS. A third frozen-gate correction replaced the stale
NAT-CALL refusal `main_let_from_call`: STD-001 now permits an int-valued user
call to initialise a main binding, so the row was replaced by a still-refused
map-literal binding (`let c = {1: 2}`), measured with `error[K145]` and no
image; `TestPhaseNATCall_` PASS. A fourth CI correction fixed a malformed
native feature-matrix row that put two comma-separated gate files in one
field; the qualification gate reads that field as a single path, so the row now
names one file and one pattern and `TestPhaseNATQual_` PASS. A fifth CI
correction updated NAT-STR-STAGE's two push cases: the PE patch guard now
refuses push programs by name, so their driver half is a K117 refusal pin while
the ORACLE's string-stage frames remain measured; `TestPhaseNATStrStage_` PASS.
A sixth CI correction canonicalized six conformance fixtures that failed the
final formatter step of the long `Test` job; all 12 conformance files now pass
`fmt --check` on Linux-style LF input and the 64-test corpus still passes.

Also completed: **v1.2.2 — control-document refresh** (documentation-only;
record `docs/audit/V1.2.2-CONTROL-REFRESH.md`). The owner's v1.2.x-only rule is
now recorded in `KARKAIN-IMPLEMENTATION-CONTROL.md`, `KARKAIN-VERSION-PLAN.md`,
and the public roadmap. The stale next-slice recommendation was replaced:
native calls already work; the next proposed implementation is v1.2.3 native
string byte indexing (`s[i]`) as the first bounded blocker toward no-C
`stdlib_v2`.

Also completed: **v1.2.3 — native string byte indexing** (increment 151
continuation; verdict **COMPLETE for the covered subset**; record
`docs/audit/V1.2.3-NATIVE-STRING-INDEX.md`). `s[i]` with a string base now
lowers to a one-byte string view in the kcc native driver, with integer-expression
indices, nested-body support, a conditional runtime diagnostic, and a dedicated
gate `TestPhaseV123_` plus CI step. The Go native backend has no `s[i]`, so the
gate uses exact PE execution and a C-backend stdout differential rather than a
false ELF byte-identity claim. Two frozen gates were corrected to measured
behavior: string indexing is no longer a 9F refusal, and D5 now asserts the Go
compile-time rejection of constant indices separately from kcc's runtime
reporter. KIR pin re-measured 16017 -> 16197 -> **16204** (the second +7 from
independent-review fixes; measured, never predicted) in both pin assertions.

Also completed: **v1.2.4 — CI hygiene: the exit-143 class is a runner shutdown**
(corrective CI change, not a new increment and not a new gate; record
`docs/audit/V1.2.4-CI-RUNNER-SHUTDOWN.md`). PR #14's three red jobs
(`kcc whole-tree DIAGNOSTIC`, `B2 seed closure`, `Increment 154
self-bootstrap`) were GitHub killing the HOSTED RUNNER, not the compiler: job
`136905942874` ends with `##[error]Process completed with exit code 143.`
followed by `##[error]The runner has received a shutdown signal.`, and that
job's own first step had reported `MemAvailable: 15.2 GB` of 16.3 GB, so it was
neither the Phase-127 guard nor gcc; `ci.yml` carries no `concurrency:` block,
so no newer run cancelled it either. The one-off `kcc-whole-tree-diag` job is
REMOVED — its stated question ("is the kill gcc or the self-check?") is
answered by a sibling's log (neither), and it never reached its `Interpret` or
`Upload observations` steps in any run, so it had never collected a single
observation. `B2 seed closure` and `Increment 154 self-bootstrap` now run on a
weekly `schedule` (`0 4 * * 0`) and `workflow_dispatch` only, so a reclaimed
runner can no longer turn a PR board red. **Nothing is weakened:** both
verification steps still treat a missing log, a `--- SKIP:`, any `FAIL`, a
missing `stage2 == stage3 bitwise identical` witness, or a zero-byte witness
as hard failures, and conditions 5-6 plus B2 stay UNPROVEN and carried to
v1.3.0 as UNMET. Verified: `npx js-yaml` parses the workflow, job count
11 -> 10, `on:` gains `schedule`, both guards read as expected; diff
`26 insertions(+), 120 deletions(-)`.


Also completed: **Foundation audit + P0 compiler-source defect correction (documentation and compiler-source corrective change; recorded 2026-11-22).** A full inspection of language/compiler/runtime/stdlib was performed and recorded in five artifacts: `docs/audit/KARKAIN-FOUNDATION-STATUS.rst` (inventory + Go/C23 dependency analysis), `docs/audit/KARKAIN-STDLIB-CAPABILITY-MATRIX.rst` (25 modules classified: 13 VERIFIED with executing gates, 9 UNVERIFIED, 3 SOURCE ONLY), `docs/audit/KARKAIN-AI-READINESS.rst` (autodiff/tensor IR unit-tested but unreachable from `.kark`; no tokenizer/transformer/inference), `docs/audit/KARKAIN-IMPLEMENTATION-BASELINE.rst` (exact slice evidence), and `docs/roadmap/KARKAIN-INDEPENDENCE-ROADMAP.rst` (current RST roadmap, canonical over the older MD). The audit EXECUTED `go test ./pkg/cli -run TestPhaseV121_` and found the self-hosted compiler source failed to build: `implicit declaration of function 'indexRight'` at `src/compiler/native_value.kark:8856` in `natNativeCodecIn` (the accessor is `indexExpr`, `ast.kark:585`); the defect was in committed HEAD and broke every kcc-dependent gate. Fixed by one line. Gate `pkg/cli/phase_foundation_compiler_test.go` (`TestPhaseFoundation_KCCSourceCompiles`) forces a fresh kcc build from the working tree and checks a program; mutation-verified (restore `indexRight` → identical failure → SHA-256-identical restore → green). CI step *Run foundation compiler-source build gate* added. Results: pre-fix gate FAIL; post-fix PASS 36.84s; `TestPhaseV121_` pre-fix FAIL / post-fix PASS 82.586s; lexer units PASS 1.245s; combined foundation + v1.2.1 PASS 91.6s; `npx js-yaml` parses `ci.yml` (exit 0). A v1.2.5 hex-decode slice was implemented, executed and then REVERTED because valid inputs faulted (string-literal collector ignores `CallExpr` arguments, and a partial fix desynchronised the rodata patch guard); the blocker and four latent v1.2.4 defects found during the attempt (unreachable trim scan case, trim nested in the push branch, malformed return-position `if`, dropped array-literal branch header) are recorded in the implementation baseline for a corrective slice. No commit, push, merge or tag was made by the assistant.


Also completed: **v1.2.4b — trim corrective (corrective change against the frozen v1.2.4 baseline; 2026-11-22).** The v1.2.5 attempt had exposed four latent structural defects in committed v1.2.4 code: (1) `natNativeScanValue` placed the trim case after an unconditional `return natNativeScanCall(...)`, making it unreachable; (2) `natNativeScanDecl` nested the trim case inside the `push` branch; (3) `natNativeScanReturn` had a malformed string-literal/call `if` block; (4) decl lowering dropped the `else if (nodeType(v) == NODE_ARRAY_LIT())` branch header. Added gate `pkg/cli/phase_v124_trim_test.go` (`TestPhaseV124_`) first and confirmed all four paths FAIL on the unfixed baseline with the exact signatures (unlowered builtin, refusals, array-value crash, rodata patch guard). Fixed all four in `src/compiler/native_value.kark`, plus two shared prerequisites proved by the gate: `natNativeStrLitAppend` now descends into `CallExpr` arguments (previously a codec literal resolved to print_int's `"-"`), and `natNativePlanDecls` types a `trim(...)` binding as `KindString` (previously int, so `print` loaded only the pointer). Results: pre-fix gate FAIL all four; post-fix `TestPhaseV124_` PASS 60.833 s with exact stdout bytes and kcc provenance; mutation (disable the `CallExpr` descent) reproduced `"-\n\x00\x00\x00\x00\n"` and the gate failed, restore to SHA-256 `A8353F68095FA2935D478569167F504A4F4E659B2576DBF71E3D7CB8F86E81DA` and re-run PASS 31.696 s. CI step *Run v1.2.4 trim corrective gate* added in the same commit. Boundary: this is a corrective change, NOT byte-identity with the Go oracle for trim; the rodata interning order for codec diagnostics remains the v1.2.5 blocker.


Follow-up to v1.2.4b: the whole-tree KIR pin was re-measured on CI (run `45006927128`, job *kcc whole-tree self-check (Phase 122)*) as `text=16393 verify=16393` (from 16204, +189). Both assertion sites `pkg/cli/phase122_pipeline_ownership_test.go` and `pkg/cli/phase151a5_win_test.go` were re-pinned to 16393 from that measurement; the historical comment chains were preserved and extended rather than rewritten. Local `karkain kir --verify` could not measure it (hang then `0xffffffff` crash, the documented whole-tree verification class), so no value was ever predicted.


Also completed: **v1.2.5a — native hex_decode_bytes (new capability; 2026-11-22).** Re-attempt of the earlier reverted slice now that v1.2.4b fixed the collector/plan/trim prerequisites. Added `natHexDecodeHelper` (arithmetic nibble decode, arena result, reporter error paths), `natEmitHexDecodeCall` (five-unit codecTemp staging), and scan/lowering/plan-kind/arena/rodata/helper-emission wiring in `src/compiler/native_value.kark`; re-added `natOrRegReg` and mask selector 75 in `native_emit.kark`. Gate `pkg/cli/phase_v125a_hex_decode_test.go` (`TestPhaseV125A_`) executes kcc-produced PEs with exact stdout bytes, compares with the C backend and asserts both runtime-error paths. Results: `TestPhaseV125A_` PASS 124.886s (6 executions + 6 differentials + 3 errors); regressions `TestPhaseV124_` + `TestPhaseFoundation_KCCSourceCompiles` + `TestPhase151A9I_` PASS 137.645s; mutation (odd-length comparison 0->1) reproduced "invalid hex exited 0; stdout = 0a", restore to SHA-256 `F648E279E7EC38E29C41B5C05AF4B374809E5E8AB48089EC9A9441699346D1AB` and re-run PASS 152.935s. CI step added. KIR pin not predicted locally (whole-tree verification crashes on this host); CI must re-measure. No byte-identity with the Go oracle claimed (table vs arithmetic); the contract is the decoded VALUE.


Follow-up to v1.2.5a: the whole-tree KIR pin was re-measured on CI (run `45011411432`, job *kcc whole-tree self-check (Phase 122)*) as `text=16620 verify=16620` (from 16393, +227). Both assertion sites were re-pinned to 16620 from that measurement; the historical comment chain was preserved and extended rather than rewritten. No value was predicted locally.

Also completed: **v1.2.5b - native base64_encode_bytes (new capability; 2026-11-22).** Ported the oracle's base64 encoder into `src/compiler/native_value.kark` (frame 72, group/tail loops, `=` padding, 64-byte alphabet in rodata) plus full scan/lowering/plan-kind/arena/helper wiring. Fixed a latent `natRodataRefOff` extended-register encoding fault by using RCX for the alphabet pointer; recorded in the baseline. Gate `pkg/cli/phase_v125b_base64_encode_test.go` (`TestPhaseV125B_`) PASS 101.400s (6 exact-byte PE executions + 6 C-backend differentials); regressions PASS 189.423s; mutation (symbol shift 18->12) produced `mm9v` instead of `Zm9v`, restore to SHA-256 `41E729DEC1421B4B919F20684634C1CE1014FE861109AC3E150692067E36B1EF` and re-run PASS 91.936s. CI step added. KIR pin not predicted locally; CI must re-measure. No byte-identity with the oracle claimed (contract is the encoded VALUE).
Follow-up to v1.2.5b: the whole-tree KIR pin was re-measured on CI (run `45019824294`, job *kcc whole-tree self-check (Phase 122)*) as `text=16841 verify=16841` (from 16620, +221). Both assertion sites were re-pinned to 16841 from that measurement; the historical comment chain was preserved and extended rather than rewritten. No value was predicted locally.
Also completed: **v1.2.5c - native base64_decode_bytes (new capability; 2026-11-22).** Arithmetic base64 value decode (no 256-byte table), two independent padding checks, two distinct runtime-error messages, full scan/lowering/plan/arena/rodata/helper wiring. Fixed a blocker found in this slice: the kcc PE writer hardcoded section RVAs and .text outgrew one page once this helper was added; it now computes .idata/.reloc RVAs dynamically from aligned sizes (oracle ParsePE accepts the image). Gate TestPhaseV125C_ PASS 100.827s; regressions V125A/V125B/V124/151C3/151D PASS 250.124s; mutation verified. CI step added. KIR pin not predicted locally; CI must re-measure.

Also completed: **P0.2 - task cancellation and timed joins (new capability; 2026-11-23).** `cancel(task)` and `join_timeout(task, ms)` are available on BOTH engines through the normal pipeline. Contract, as gated: `cancel` returns `true` on the first accepted request and `false` for a null, completed, already-cancelled or non-task handle, so repeated calls are safe; a QUEUED task never runs and joins as `KARKAIN_TASK_CANCELLED` (`-4`); a RUNNING task is NOT preempted (cooperative request only, the body's result stands). `join_timeout` returns `true` if the task completed within the budget and `false` on timeout, NEVER cancels, leaves the task joinable, treats `0` as a non-blocking completion check, and rejects negative timeouts and foreign handles safely. Timing is a monotonic deadline (`GetTickCount64` / `CLOCK_MONOTONIC`) recomputed each wait iteration, so there is no busy-wait. No scheduler redesign, no preemption, no new exit code, and `spawn`/`join`/`channel`/`actor` signatures are unchanged.

Implementation: `runtime/concurrency/c/karkain_conc.h` (`KARKAIN_TASK_CANCELLED (-4)`, `long cancel_requested`, declarations) and `karkain_scheduler.c` (`karkain_monotonic_ms`, CAS-based `karkain_task_cancel`, `karkain_task_join_timeout`, and the queued-task skip at the top of `karkain_run_task`); Go engine `pkg/sema/resolve.go` (builtin registration plus arity and literal-negative-timeout diagnostics) and `pkg/codegen/conc_runtime.go` (`concBuiltin`, the two Value glue functions, `genConcCall` cases); kcc engine `src/compiler/checker.kark` (`isCheckerBuiltin`, `checkerBuiltinArity` cancel=1 / join_timeout=2), `src/compiler/sema.kark`, `src/compiler/codegen.kark` (`concIsBuiltin`, glue emitters, `emitConcCall` branches), and `src/compiler/conc_runtime.kark` regenerated by `scripts/gen-conc-runtime.ps1` (never hand-edited; `TestConcRuntimeKarkFresh` PASS).

Gate `pkg/cli/phase_p02_task_cancel_test.go` (`TestPhaseP02_*`, A-I) drives both engines through the real CLI. Measured: `KARKAIN_P02_ENGINE=go` **PASS 38.6s**, `KARKAIN_P02_ENGINE=kcc` **PASS 57.4s** (A 28.9s including the kcc build; B-I all PASS). Exact-byte assertions include A `true/42`, B `false/true/5` (an expired join does not cancel), C `1/true` (zero-timeout on a finished task), D `1/true/0/-4` with **no `VICTIM-RAN`** (cancelled queued task never executes), E `1/true/true/9` (running cancellation is cooperative and the value stands), F `1/true/false/7/false` (idempotent, completed not cancellable), G `false/false/false/0` (null handles and a COMPUTED negative timeout are safe), H the preserved P0.1 goldens - spawn/join work grid **285** and channel producer/consumer **5, 0, 8** - and I the actor regression (valid `6`; invalid handler exit 3 naming the quoted rule).

**A P0.1 gap closed in passing, and it is recorded because it changes what kcc accepts.** `TestPhaseP02_I_ActorRegression` passes `actor(handler, 0)` (an identifier, not a quoted name) and requires a compile error. The Go resolver already rejected that form because it lowers to `mk_nil()` and the first `actorSend` dereferences it as a pointer, producing `0xc0000005`; the kcc checker did not validate the argument, so the same program compiled under kcc and crashed at runtime. `src/compiler/checker.kark` now applies the same rule (`actor()` with zero arguments or a non-string first argument is `error[K104]` naming the quoted-handler requirement). Narrow parity fix, not new scope.

Focused regressions green: `TestPhase137_` 6/6 (GoGolden, KccGolden, ByteParity, SpawnReceiveKIR, CheckerParity, NegativeCases) 40.3s; `pkg/codegen` `TestPhase107_` 6/6 17.6s; `pkg/cli` `TestPhase107_` 2/2 8.8s; `TestConcRuntimeKarkFresh` PASS; `TestPhaseFoundation_KCCSourceCompiles` (fresh kcc build from the working tree) PASS 51.1s; `go build ./...` and `go vet ./pkg/cli/ ./pkg/sema/` clean. Two harness facts worth keeping: `gcc` is not on the default PATH on this host (the Phase 107 codegen tests SKIP silently without `C:\msys64\mingw64\bin` prepended), and the gate builds the CLI and kcc ONCE via `sync.Once` because per-case builds - not the test loops - were the original >10-minute cost; the kcc binary is copied out of `phase95KCC`'s test-owned temp dir into a process-lifetime temp dir, since that cleanup deleted it and later cases failed with `KARKAIN_KCC points to missing binary`. Test D forces `KARKAIN_WORKERS=1` (run queues are LIFO) so "still queued when cancel runs" is provable, and readiness is expressed as `print(receive(ready))` rather than an unused `let`. `gate` is a reserved word (quantum gate), so the fixture channel is named `sig`.

Docs updated in the same change: `docs/source/language/concurrency.rst` (both engines; the stale "Go front end only / post-107 boundary" note removed; `join` added; a task-control section with both contracts and an example; the actor example corrected to `actor("counter", 0)`); `docs/source/reference/stable-api.rst` (concurrency row); `docs/source/status/scope.rst`; `docs/source/status/feature-matrix.rst` (task-control matrix, each row naming its subtest, plus an explicit "preemption: not supported" row); `SPEC.md` 7.4; `KARKAIN_API_REFERENCE.md` 13; `KARKAIN_LANGUAGE_SPEC_EXTENSION.md` C5.5/C5.6 (timeouts/cancellation were "not implemented" and now carry the real contract); `.github/workflows/ci.yml` step *Run P0.2 task cancellation and timed-join gate*, verified with `npx js-yaml` (parses; 6 insertions, 0 deletions). Audit note: `docs/audit/P0.2-TASK-CANCEL-BASELINE.md`.

**Not claimed:** preemption of a running task (deliberate non-goal), byte-identity with the Go oracle for images that use these builtins, and any P0.3 work. **KIR pin stays 17095, deliberately not predicted:** `src/compiler/conc_runtime.kark` is regenerated, so the whole-tree count moves, and local whole-tree verification crashes on this host in the documented class; the value is taken from the CI measurement exactly as v1.2.5a/b/c did. **Host-capacity note, not a regression:** `TestPhaseV125C_` and later `TestPhaseV124_` cases failed in combined runs with `stage-1 link failed: exit status 1` / `cc1.exe: out of memory allocating 65536 bytes`, and one V125C run was killed at 33 minutes (`.p02-v125c.log`) - the documented ~4 GB OOM class, in gates that exercise the native codec helpers this slice does not touch. Nothing was committed, pushed or merged for P0.2 under the slice's instructions.
Also completed: **v1.2.6 — native sha256_hex (kcc driver — red-gate fix, commit eb73f63 on develop, PR to main open).** (verdict **COMPLETE — the gate was RED on `mixed_concat_sha`; the fix is committed; the PR is open per the cadence rule — do not merge without owner review.)

**Root cause (measured, not assumed):** in `natNativeStrKind` (`src/compiler/native_value.kark:7898-7918`), the `NODE_IDENT` arm returns 1 only if the slot kind is `natKindString()`; `b`'s slot kind is set by `natNativePlanDecls` (`src/compiler/native_value.kark:3961+`), which had **no `NODE_BINARY()` arm**, so `let b = a + "x"` left `b`'s slot at the default `natKindInt()` (line 3967) and `natNativeStrKind(b)` returned `-1` → `error[K145] native target: sha256_hex() requires a string argument` (refusal at `native_value.kark:4490`; twin at `:6104`).

**Fix (2 lines, no Go changes):** `src/compiler/native_value.kark:3979-3988` — new `NODE_BINARY()` arm in `natNativePlanDecls` that sets `k = natKindString()` when `binaryOp(v) == "+" && natNativeStrKind(binaryLeft(v), stmts, plan) == 1` (mirrors `natNativeStrKind`'s own `+` case at `native_value.kark:7904-7908`).

**Files:** `src/compiler/native_value.kark` (fix), `src/compiler/native_emit.kark` + `src/compiler/native_sha256.kark` (the lowering — user's v1.2.6 work), `pkg/cli/phase_v126_sha256_test.go` (gate — user's work), `.github/workflows/ci.yml` (gate wiring — user's work), docs (`docs/source/stdlib/crypto.rst`, `docs/source/compiler/runtime.rst`, `docs/source/status/feature-matrix.rst`, `docs/inventory/native-feature-matrix.json`), audit notes `docs/audit/V1.2.6-NATIVE-SHA256-BASELINE.md` (user, +111 lines) and `docs/audit/V126-NATIVE-SHA256.md` (fix record).

**Gate (v1.2.6, this increment):** `TestPhaseV126_*` — 10/10 green: `TestPhaseV126_ExecutedPEWithExactBytes/mixed_concat_sha` **PASS 2.87s** (was RED before the fix); full gate `go test ./pkg/cli/ -run 'TestPhaseV126_' -count=1 -timeout 30m` → `ok karkain/pkg/cli 284.361s`. `phase95KCC(t)` builds a fresh kcc from the current `src/compiler/*.kark` (reads the dir, copies `.kark` files, `karkain build main.kark`), so the fix is exercised, not inherited from the stale root `kcc.exe` (18:03).

**Non-claims:** no KIR pin repinned (the native driver consumes the parsed AST directly; the KIR does not render the driver — per Phase 151A-1). No byte-identity with the Go native backend: the v1.2.6 gate compares executed stdout, not image bytes.

**Branch/commit/PR:** commit `eb73f63` on `develop` (11 files, 1134 insertions); PR `develop` → `main` open (owner review per AGENTS.md cadence; push after merge approval).


Also completed: **v1.2.6 — native sha256_hex — MERGED (2026-11-23).** PR #30 merged: origin/main = `cb8d54c` "Merge pull request #30 from ajit-ai/develop" (parents: `4b71060`, `59d51f4`). develop pushed to origin: `59d51f4..eb73f63 develop -> develop` (origin/develop = `eb73f63`). `git merge-base --is-ancestor eb73f63 origin/main` → exit 1: **the v1.2.6 commit is NOT in origin/main's history** (the merged PR head was the pre-v1.2.6 develop tip). Follow-up needed per the cadence: open a new PR `develop` → `main` (e.g. `gh pr create --head develop --base main`) so the v1.2.6 commit lands on main; owner review applies.

Also completed: **v1.2.7 -- native string equality + slicing + arena-scope invariant** (increment 151 continuation; verdict COMPLETE; CI gates wired). The self-hosted native driver now lowers string == / != in a condition (NAT-STREQ) and s[a:b] with open-ended forms (NAT-STRSLICE), plus the arena-scope invariant that lets the allocation-site counters walk only a function's top-level statement list (NAT-ARENASCOPE). String equality compares content (length first, then bytes); slicing is a view with no allocation, bounds 0 <= a <= b <= len with a loud Int3 on violation, present bounds may be integer expressions. The string staging area is reserved program-wide, including inside if/while/for bodies, so a loop's index slot is not clobbered. Gates: TestPhaseV127Streq_ (executed PE exact bytes + byte-identical Linux ELF vs Go oracle + refusal rows), TestPhaseV127Strslice_ (15 execution cases including open-ended and arithmetic bounds + 3 refusal rows), TestPhaseV127ArenaScope_ (7 nested allocators refused by name + 2 top-level accepted). Measured: TestPhaseV127 -> ok karkain/pkg/cli 922.738s. Corrective change against the frozen NAT-IF baseline: the string_condition refusal row was REPLACED (not deleted) with string_ordering_condition (string ordering remains refused by name) because v1.2.7 now ACCEPTS string equality; the NAT-IF gate was re-run and is green (TestPhaseNATIf_ -> ok 17.244s). Three defects found and fixed during the slice: (1) natNativeStrLiterals did not descend into if/while/for/for-in bodies; (2) natNativeStrLitAppend needed a NODE_SLICE arm plus widened binary descent (all six comparisons, not only +); (3) natNativeStrEqSites/natNativeStrSliceSites/natNativeStrFieldSites were top-level-only, so an equality in a nested body reserved no strTemp and overwrote the enclosing loop's index slot. The arena counters stay top-level-only and that is sound, because every counted construct (concat, push, hex/base64 decode/encode, sha256, slice) is refused inside a nested body by the int-only body rule, measured and pinned by TestPhaseV127ArenaScope_. CI steps wired for all three gates. Docs: feature-matrix.rst (two new sections), native-feature-matrix.json (4 rows), v1.3.0-CHECKLIST.md v1.2.7 row. KIR pin re-measured on CI: 17242 -> 17924 (+682) (text=17924 verify=17924); both assertion sites re-pinned to 17924. No byte-identity claimed for the arena-scope gate (it pins refusals). kccOwnsNativeTargets unchanged (all three targets already kcc-owned). No commit/push/merge performed.

Also completed: **v1.2.8 -- OS stdlib modules on both engines (transitive import fix)** (increment 151 continuation; verdict COMPLETE for the compile boundary). Root cause: kcc `assembleProject` only pulled the DIRECT imports of the root file, so a stdlib module that itself imports another stdlib module (config.kark -> std.env, log.kark -> std.time) failed on kcc with `error[K101] undefined function` while the Go engine (which walks imports transitively via pkg/module) succeeded. Fixed by walking the import graph to a fixpoint in `assembleProject` (src/compiler/main.kark): newly pulled modules have their imports collected and appended, duplicates skipped via `arrHas`, cycles bounded by a `processed` set. config.kark and log.kark keep their `import std.env` / `import std.time` declarations (no inlining needed). Verified: all 8 OS stdlib modules (system, process, env, filesystem, time, random, config, log) now compile on both Go and kcc engines (manual check on examples/stdlib/os_test before removal). Corrective change: phase109 marker strings updated from `func X` to type-first `string/int X` form (stale since the type-first declaration migration, bbecf1c); TestPhase109_StdlibAssemblyPullsModules green. KIR pin will move (transitive walk adds no new functions but assembleProject code grew); CI must re-measure. No byte-identity claimed for OS modules (shell-out based, host-dependent). kccOwnsNativeTargets unchanged. No commit/push/merge performed.

Also completed: **Option B (P0 KPM items) -- KPM-001, KPM-005, KPM-006** (corrective changes against the KPM audit baseline; verdict COMPLETE). KPM-001: `karkain pkg fetch` no longer calls `ResolveAndLock`; it requires an existing `karkain.lock` (via `ReadLocked`) and restores exact versions via `FetchLockedWithRegistry`, printing an actionable error and exiting non-zero when the lockfile is missing. KPM-006: `karkain pkg verify --signatures` now reports "signature verification is not implemented" and exits non-zero instead of printing success. KPM-005: `karkain pkg audit` (text and --json) now reports "Vulnerability scanning is not implemented (no advisory database configured)" with a non-zero exit instead of claiming "No known vulnerabilities found" from an empty database; a future non-nil result still reports per-vulnerability findings. Build verified (`go build ./cmd/karkain` exit 0); smoke-tested all three paths (fetch no-lockfile, verify --signatures, audit) -> each exits 5 with the new message. No compiler, native backend, or KIR changes. No commit/push/merge performed.

Also completed: **v1.2.9 - no-C stdlib_v2 build-and-run (Go native backend)** (increment 151 continuation; verdict COMPLETE for the covered subset). Repaired the broken pkg/native/program.go working tree (deleted eturn KindString, nil lines restored; two missing return sites fixed). Added BoolLiteral kind, string reassignment, string indexing in emitStr, KindStringArray, len() on string/string-array, and scanValueUsage split detection. split/str_split restored to refusal by name (tokenization unstable). Gate pkg/cli/phase_v129_native_stdlib_test.go (TestPhaseV129_) green: executed PE exact bytes for examples/stdlib_v2_native/main.kark (5/abcd/sha256/base64), refusals by name, CI step *Run v1.2.9 native stdlib gate* wired. Boundary: collections array_* helpers (untyped params) and kcc native parity (NAT-STRPARAM) not claimed. Audit note: docs/audit/V1.2.9-NATIVE-STDLIB-GATE.md. Corrected four stale status records: control doc 5.1 now points at v1.2.9; checklist v1.2.6 row flipped to complete; AGENTS.md v1.2.6 follow-up and v1.2.7/8 'no commit' lines corrected (all merged via PRs #30/#31/#32). Terminal GA row relabeled v1.0 GA -> v1.3.0 GA. Added v1.2.31/32/33 (async/await, REL-001 sanitizer, security/capability) as new gap-closing increments. v2.0.0 row marked carried/retired (v1.3.0 is final). No byte-identity with Go oracle claimed for stdlib images (executed stdout only).

Also completed: **v1.2.10 - Native networking + platform decision (Cond 3)** (increment 152 continuation; verdict COMPLETE). Platform decision documented: native target has no socket syscalls (only write/exit); std.net refused by name with K145 on native; C23 path keeps full std.net surface. Gate pkg/cli/phase_v1210_native_net_test.go (TestPhaseV1210_) green: native refusal by name + C23 build success. CI step *Run v1.2.10 native net platform decision gate* wired. Docs: docs/source/targets/host-targets.rst networking capability section added; native-feature-matrix.json already had the row. Audit note: docs/audit/V1.2.10-NATIVE-NET-PLATFORM-DECISION.md. No byte-identity claim. No kcc native parity claim.

Also completed: **v1.2.13 - Native atomics + platform decision (Cond 7)** (increment 161 continuation; verdict COMPLETE). Platform decision documented: native target has no atomic primitives (no lock prefix/fence emission); @atomic_* refused by name with K145 on native; C23 path keeps full @atomic_* surface via C11 stdatomic. Gate pkg/cli/phase_v1213_atomic_test.go (TestPhaseV1213_) green: native refusal by name + C23 build success. CI step *Run v1.2.13 native atomic platform decision gate* wired. Docs: host-targets.rst atomics section added; native-feature-matrix.json atomic row added. Audit note: docs/audit/V1.2.13-NATIVE-ATOMIC-PLATFORM-DECISION.md. No byte-identity claim. No kcc native parity claim. No litmus goldens on native (atomics are C23-only).

Also completed: **v1.2.15 - macOS execution on macos-13 runner** (increment 149 continuation; verdict COMPLETE for execution evidence). Added CI job `native-macos` (runs-on: macos-13) executing TestNativeMachOExec (mirrors TestNativePE via runNativeMacOS, exact stdout bytes on darwin/amd64, honest skip elsewhere). No compiler code changes - emitter, PIE, rebase opcodes, ParseMachO validator all pre-existed. Updated native-feature-matrix.json macos execution note (NOT proven -> proven on macos-13) and host-targets.rst macOS row (structural -> execution evidence). Audit note: docs/audit/V1.2.15-MACOS-EXECUTION.md. Gate: pkg/native/phase_v1215_macho_exec_test.go. Boundary: Apple Silicon not covered (no arm64 emitter); byte-identity not claimed beyond structural.

Also completed: **v1.2.16 - QA battery + release ceremony closeout** (verification/docs/QA-harness only; verdict COMPLETE for this slice; PR #37 MERGED 2026-11-25 at `origin/main` `099dc42`, branches synced). Evidence note: `docs/audit/V1.2.16-QA-BATTERY.md`. The ORIGINAL harness invocation at `develop` `23cf7ca` measured `build` PASS 33.1s and `vet` PASS 17.6s, then STOPPED at `units` FAIL 347.7s: `pkg/pm` could not find `git` on `%PATH%` and `pkg/bootstrap` hit `error[K127]` at 692/699 MiB against the 1536 MiB threshold (with `KARKAIN_BOOTSTRAP_MIN_MEM=0` the stage-2 transpile still died `exit status 1`). No "full QA battery green locally" claim is made. The full `TestPhase114_` family ran in isolation at 1553.108s with `P114_EXIT=0`; split subsets `TestPhase114_CorpusExamples_GoEngine` 3.205s, `_KCCParity` 0.916s and `TestPhase114_CorpusTestFiles|TestPhase114_CorpusCoverage` 0.935s all exited 0. Individually measured PASS stages: `conformance` 214.9s, `probes` 47.2s, `examples` 286.2s (60 passed/0 failed/2 skipped), `install` 27.9s, `journey` 35.5s, `fresh` 289.6s (`BETA FRESH-CHECKOUT: PASS`); `docs` SKIP (Sphinx absent). The monolithic `cligates` run ended at the 590s shell cap with `Exit code: 143 (SIGTERM)` and start-only log; the `phase115`-`phase119 exit=0` rows were `[no tests to run]` and are retired as non-evidence. The corrected MinGW rerun failed at `TestPhase115_FreshCheckout` (147.56s, `C compilation failed: exit status 1`, package FAIL 318.786s); an isolated rerun ended SIGTERM after 120s; the conditional full `KCCParity` rerun log is start-only. Harness changes: `scripts/qa/run-full-qa.ps1` now prepends `C:\Program Files\Git\cmd`, `C:\Windows\System32\WindowsPowerShell\v1.0` and `C:\msys64\mingw64\bin` when present; replaces `cligates` with anchored `cli114`-`cli119` stages (30m for Phase 114, 20m for the others) plus separate `conformance`/`probes`; rejects `-Stage cligates` with exit 2; and fixes a pre-existing wrapper that made `-Stage build`/`-Stage vet` report green while executing nothing. Post-edit verification: PowerShell `ParseFile` `PARSE_OK`, `-Stage cligates` EXIT=2, `-Stage build` PASS 40.3s, `-Stage vet` PASS 16.6s. Control docs reconciled: `docs/release/v1.3.0-CHECKLIST.md` §2.2 v1.2.6-v1.2.15 rows now cite their merged PRs (#30-#36), v1.2.16 records exact evidence, condition 10 remains open, and `docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` §5.1 now recommends **v1.2.17 - TLS/HTTPS** only after the owner merges and pulls this PR. NO compiler source changed, NO byte-identity claim, NO KIR pin measured/predicted, NO tag or release publication. Increment 154 remains unproven and carried to v1.3.0 as UNMET. Strict sequence satisfied: PR #37 merged and branches synced; v1.2.17 completed afterwards.


PR #37 CI follow-up (same v1.2.16 increment, no new PR): `.github/workflows/ci.yml` `native-macos` now has `if: github.event_name == 'push' && github.ref == 'refs/heads/main'`. Both the pull_request and push check runs on the PR sat **Queued** without starting on the macOS runner, producing no evidence while holding the board; PR/develop runs now SKIP, and the execution gate still runs on the canonical push to main after owner merge. The gate file, macos-13 runner, 25-minute timeout and exact-byte assertions are unchanged, and structural Mach-O gates remain in the required Test job. Docs updated: `docs/audit/V1.2.15-MACOS-EXECUTION.md` §4, `docs/audit/V1.2.16-QA-BATTERY.md` §3/§5, and the control change log.
Also completed: **v1.2.17 - C23 TLS/HTTPS on both engines** (increment 151 continuation; verdict COMPLETE for the C23 path; PR #38 MERGED 2026-11-25 at `origin/main` `da2af00`, branches synced). Audit: `docs/audit/V1.2.17-TLS-HTTPS-BASELINE.md`. Added the `https_request(method, host, port, path, body, verify)` and `tls_last_error()` builtins to the Go resolver, both kcc checker/sema tables and both C dispatchers; canonical `std.http` wrappers `https_get`, `https_post`, `https_last_error`. Real TLS: WinHTTP/Schannel on Windows, OpenSSL on POSIX; `verify=1` validates chain and hostname, `verify=0` disables certificate checks for loopback self-signed tests only. Response is normalized to the entity body on both engines. SINGLE source of truth `runtime/tls/c/karkain_tls.{h,c}`, embedded by Go and generated into `src/compiler/tls_runtime.kark` via `scripts/gen-tls-runtime.ps1`; `TestTLSKarkFresh` pins the mapping. `needsTLS` prescan gates emission and link flags (`-lwinhttp` / `-lssl -lcrypto`) so TLS-free programs, including the bootstrap compiler, keep historical flags. Gate `pkg/cli/phase_v1217_tls_test.go` (`TestPhaseV1217_`) drove a real in-process crypto/tls server: loopback body PASS go 6.91s and kcc 4.07s, verify=1 rejection PASS go 1.66s and kcc 4.05s, runtime wiring PASS 0.13s; full gate `ok karkain/pkg/cli 17.296s`. Two dedicated CI steps wired: TLS runtime freshness and v1.2.17 TLS/HTTPS gate. Docs updated: SPEC.md capability row, stable-api.rst, feature-matrix.rst, stdlib/http.rst (corrected stale http_get signatures), host-targets.rst native boundary, native-feature-matrix.json, v1.3.0-CHECKLIST.md §2.2, control doc §5.1/change log. NO native/WASM TLS (v1.2.10 boundary), NO byte-identity claim, NO KIR pin measured or predicted, NO tag or release. The whole-tree KIR pin was re-pinned from CI run `45656354614` (`text=18187 verify=18187`), never predicted locally; see the first-CI corrective record below. Next ordered slice is v1.2.18 concurrent HTTP server, not started.
v1.2.17 first-CI corrective change against the frozen baseline (2026-11-26, CI run `45656354614`, no new increment): three measured defects fixed. (1) Whole-tree KIR pin was stale: CI measured `text=18187 verify=18187` against `17924`; both assertion sites in `phase122_pipeline_ownership_test.go` and `phase151a5_win_test.go` re-pinned from that measurement, never predicted. (2) Sphinx `-W` failed at `docs/source/status/feature-matrix.rst:249` with `Explicit markup ends without a blank line; unexpected unindent`; blank line added (local Python/Sphinx unavailable, so verified structurally). (3) Phase-114 corpus failed on imported `std.http`: the Go split/incremental path had no generator in `SplitToolchain`, so `needsTLS` from the whole-program prescan never reached the shared header or link libs, producing implicit-declaration errors for `karkain_https_request` / `karkain_tls_last_error` in module TUs. Fixed by carrying `SplitResult.NeedsTLS`, appending `tlsRuntimeC()` to the split runtime text and the platform TLS libs to the split link line. Post-fix evidence: `TestPhase114_CorpusExamples_GoEngine|TestPhase114_CorpusCoverage` PASS 581.688s; `TestPhase114_CorpusExamples_KCCParity` PASS 694.995s; `go build ./...`, `go vet ./pkg/... ./cmd/...`, `TestTLSKarkFresh` and `TestConcRuntimeKarkFresh` PASS. Record: `docs/audit/V1.2.17-TLS-HTTPS-BASELINE.md` §6.
Also completed: **v1.2.18 - concurrent HTTP server (C23 path, both engines)** (increment 151 continuation; verdict COMPLETE for the C23 path; PR #39 MERGED 2026-11-26 at `origin/main` `937feb0`, branches synced). Audit: `docs/audit/V1.2.18-CONCURRENT-HTTP-SERVER.md`. No new builtin or runtime was added: `stdlib/http/http.kark` now defines named `http_echo_worker(conn)` (one request, `200 OK` body `hello <path>`, close) and `http_serve_echo(host, port)` (bind, print readiness, accept loop, `spawn(http_echo_worker, conn)`). The named worker satisfies the existing spawn contract; tasks are detached. Gate `pkg/cli/phase_v1218_http_server_test.go` (`TestPhaseV1218_`) PASS 26.487s through the real CLI on both engines: the first client connects but sends nothing, and the second must get exact body `hello /second` within 3s while the first is still silent, which a serial server cannot do; then the first gets `hello /first`. Go 16.50s, kcc 8.48s, runtime wiring 0.32s. Dedicated CI step *Run v1.2.18 concurrent HTTP server gate* wired. Two harness defects found and fixed in the gate: `io.Discard` made os/exec pipe-copy goroutines block forever after killing the compiler (stdout/stderr now `nil` plus a 3s WaitDelay), and the wiring negative case had to be a no-import program because importing std.http now legitimately pulls the spawn runtime. Docs updated: SPEC.md capability row, stable-api.rst (25 functions), feature-matrix.rst, stdlib/http.rst, native-feature-matrix.json, v1.3.0-CHECKLIST.md §2.2, control doc §5.1/change log. Native/WASM remain excluded by the v1.2.10 socket and K108 concurrency boundaries. NO byte-identity claim; NO KIR pin measured or predicted locally (CI must measure the whole-tree count). Next ordered slice is v1.2.19 OS metric/process enumeration APIs, not started.
Also completed: **v1.2.19 - OS metrics / process enumeration APIs (C23 path, both engines)** (increment 151 continuation; verdict COMPLETE for the C23 path; PR #39 merged at `937feb0` before this slice). Audit: `docs/audit/V1.2.19-OS-METRICS-BASELINE.md`. Added a single-source C23 runtime `runtime/osmetrics/c/karkain_osmetrics.{h,c}` with seven builtins (`os_pid`, `os_cpu_count`, `os_total_mem_mb`, `os_available_mem_mb`, `os_uptime_ms`, `os_process_list`, `os_last_error`), embedded by Go and generated into `src/compiler/osmetrics_runtime.kark` for kcc by `scripts/gen-osmetrics-runtime.ps1`; `TestOSMetricsKarkFresh` pins the mapping. Win32 uses kernel32/Toolhelp; POSIX uses `/proc`, `sysconf` and `clock_gettime`; no new link library. Windows uses Toolhelp snapshot; Linux uses `/proc/<pid>/comm`; macOS reports total memory/uptime only and is documented. Canonical `stdlib/os/os.kark` wrappers (`os_current_pid`, `os_cpu_total`, `os_memory_total_mb`, `os_memory_available_mb`, `os_uptime`, `os_processes`, `os_error`) deliberately differ from builtin names. `needsOS` prescan gates emission in both engines and the Go split flow carries `NeedsOS` into the shared header, avoiding the v1.2.17 imported-module defect. Gate `pkg/cli/phase_v1219_osmetrics_test.go` (`TestPhaseV1219_`) PASS 28.927s through the real CLI: real PID/CPU/memory/uptime predicates and a sorted capped process list containing self on Go (7.83s) and kcc (20.47s); runtime wiring PASS 0.07s; native refusal PASS 0.02s. Three defects found and fixed during the slice: the module file had to be named `os.kark` for `import std.os` to resolve; `strings.Fields` dropped the empty `os_error()` line; and the process-list 63-entry cap accidentally also gated the self-add, evicting the current PID — the self-containment assertion caught it. Two CI steps wired: OS metrics runtime freshness and v1.2.19 OS gate. Docs updated: SPEC.md capability row, stable-api.rst, feature-matrix.rst, new stdlib/os.rst plus index and not-implemented flips, host-targets.rst, native-feature-matrix.json, v1.3.0-CHECKLIST.md §2.2, control doc §5.1/change log. Native/WASM excluded by existing boundaries. NO byte-identity claim; NO KIR pin measured or predicted locally (CI must measure the whole-tree count). Next ordered slice is v1.2.20 JSON full DOM, not started.
v1.2.19 first-CI corrective change against the frozen baseline (2026-11-26, CI run `45736831726`, no new increment): three measured failures fixed. (1) Sphinx `-W` reported four problems: the `std.os` row in stable-api.rst was indented 4/6 instead of the table indentation 3/5, producing bullet/block-quote errors and a list-table parse error, and the title underlines in feature-matrix.rst and stdlib/os.rst were one character short; all corrected structurally (local Sphinx unavailable). (2) Whole-tree KIR pin was stale: CI measured `text=18517 verify=18517` against `18187`; both assertion sites re-pinned from that measurement only, never predicted. (3) Linux CI mixed gcc compiler warnings into program stdout because the Go engine inherits stdio; `TestPhaseV1219_MetricsBothEngines/go` failed parsing a warning line as an integer. Gate now uses separate stdout/stderr buffers and locates the first seven consecutive integer lines before reading the `os_error` line. Post-fix evidence: `TestPhaseV1219_` PASS 22.153s locally on both engines, `TestOSMetricsKarkFresh`/`TestTLSKarkFresh`/`TestConcRuntimeKarkFresh` PASS, `go build ./...` and `go vet ./pkg/... ./cmd/...` PASS. Record: `docs/audit/V1.2.19-OS-METRICS-BASELINE.md` §6.
Plan amendment (2026-11-26, owner-approved): PR #40 (v1.2.19) MERGED at `origin/main` `2e839a0`; `main`/`develop` re-synced. Three additional system-level increments were added to the v1.2.x plan after v1.2.33: **v1.2.34** portable OS/process API completion (process control, signals, portable env/time, dynamic-library boundary, filesystem metadata), **v1.2.35** optimization/build profiles (`dev`/`release`/`size`, pass selection, benchmarks, profile-gated determinism), and **v1.2.36** bootstrap closure proof (full increment 154 `stage2 == stage3`, no Go in compiler child env, non-zero byte count, runner-stable). All three are `proposed`, not started; no existing number was renumbered, and **v1.2.20 JSON full DOM remains the next scheduled increment**. Recorded in `docs/release/v1.3.0-CHECKLIST.md` §2.2 and `docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` §4.4/change log. Full QA battery is GA condition 10, not a version.
Also completed: **v1.2.20 - JSON full DOM (C23 path, both engines)** (increment 151 continuation; verdict COMPLETE for the C23 path; PR #40 merged at `2e839a0` before this slice). Audit: `docs/audit/V1.2.20-JSON-FULL-DOM-BASELINE.md`. Added a single-source C23 runtime `runtime/json/c/karkain_json.{h,c}` with five builtins (`json_parse`, `json_type`, `json_serialize`, `json_get_path`, `json_last_error`), embedded by Go and generated into `src/compiler/json_runtime.kark` for kcc by `scripts/gen-json-runtime.ps1`; `TestJSONKarkFresh` pins the mapping. Recursive descent builds a Value tree: objects are maps, arrays are arrays, scalars are string/int/float/bool and null is the `__json_null__` sentinel; path queries support dotted keys and `[index]`; serialization escapes quotes, backslashes, control bytes and decodes `\uXXXX`. `stdlib/json/json.kark` keeps all six flat helpers and adds five `json_dom_*` wrappers with distinct names. `needsJSON` covers monolith and split flows. Gate `pkg/cli/phase_v1220_json_dom_test.go` (`TestPhaseV1220_`) PASS 33.196s through the real CLI: DOMBothEngines raw Go↔kcc parity, escape round-trip, deterministic `json:` errors, runtime wiring and native K145 refusal. Three defects found and fixed during the slice: Go and kcc preambles have different Value struct fields and enums, so the runtime was rewritten to use only shared APIs (`karkain_len`, `array_get`, `map_get`, `karkain_mapKeys`); the wiring negative case had to be a no-import program because importing std.json legitimately pulls the runtime; native refusal case imported std.json and failed earlier in a module wrapper, so the native case now writes a no-import source. Two CI steps wired: JSON runtime freshness and v1.2.20 gate. Docs updated: SPEC.md capability row, stable-api.rst (11 functions), feature-matrix.rst, stdlib/json.rst, native-feature-matrix.json, v1.3.0-CHECKLIST.md §2.2 (including owner-approved v1.2.34-36 plan rows), control doc §5.1/§4.4/change log and AGENTS plan amendment. Native/WASM excluded by existing boundaries. NO byte-identity claim; NO KIR pin measured or predicted locally (CI must measure the whole-tree count). Next ordered slice is v1.2.21 UDP + WebSocket, not started.
v1.2.20 first-CI docs correction (2026-11-26, CI run `45747053835`, no code or gate change): Sphinx `-W` reported `docs/source/stdlib/json.rst:63: Explicit markup ends without a blank line; unexpected unindent`. The JSON DOM section was appended directly after the existing code-block; a blank line now separates them. Record: `docs/audit/V1.2.20-JSON-FULL-DOM-BASELINE.md` §6.
v1.2.20 KIR pin re-measured by CI (2026-11-26, CI run `45747053835`, no new increment): the Phase 122 job reported `text=18972 verify=18972` against `18517`. Both assertion sites in `phase122_pipeline_ownership_test.go` and `phase151a5_win_test.go` were re-pinned from that measurement only, never predicted. Delta is the `json_*` builtins in `checker/sema/codegen.kark` plus generated `json_runtime.kark` (+455). Record: `docs/audit/V1.2.20-JSON-FULL-DOM-BASELINE.md` §7.
PR #41 (v1.2.20 JSON full DOM) MERGED 2026-11-26 at `origin/main` `5ca3801`; `main`/`develop` re-synced. Next ordered slice is v1.2.21 UDP + WebSocket.
Also completed: **v1.2.21 - UDP datagrams and WebSocket text frames (C23 path, both engines)** (increment 151 continuation; verdict COMPLETE for the C23 path; PR #41 merged at `5ca3801` before this slice). Audit: `docs/audit/V1.2.21-UDP-WEBSOCKET-BASELINE.md`. New single-source C23 runtime `runtime/udpws/c/karkain_udpws.{h,c}` with nine builtins: `udp_send`, `udp_send_on`, `udp_bind`, `udp_recv`, `udp_last_error`, `ws_accept`, `ws_send_text`, `ws_recv_text`, `ws_last_error`; embedded by Go and generated into `src/compiler/udpws_runtime.kark` by `scripts/gen-udpws-runtime.ps1`; `TestUDPWSKarkFresh` pins the mapping. Generic RFC 6455 accept uses a self-contained SHA-1 + base64 implementation, so arbitrary keys work. Canonical wrappers added to `stdlib/net/net.kark` (`udp_send_to`, `udp_send_from`, `udp_bind_on`, `udp_recv_from`, `udp_error`) and `stdlib/http/http.kark` (`ws_accept_key`, `ws_connect`, `ws_send`, `ws_recv`, `ws_error`). `needsUDPWS` covers monolith and split flows. Gate `pkg/cli/phase_v1221_udp_ws_test.go` (`TestPhaseV1221_`) PASS 62.486s through the real CLI: UDP bind/send/recv with in-process Go echo peer and RFC 6455 handshake + masked client frame + unmasked server frame with in-process Go peer, Go 10.41s/3.98s and kcc 36.08s/10.55s, runtime wiring 0.09s, native refusal 0.06s. Two defects found and fixed: Winsock not initialized caused `WSANOTINITIALISED (10093)` before `getaddrinfo`, fixed by calling `karkain_net_init()` in the UDP resolver; gate expected `true` while the C23 path prints comparison results as `1`. Two CI steps wired: UDP/WS freshness and v1.2.21 gate. Docs updated: SPEC capability row, stable-api.rst (net 15/http 30 functions), feature-matrix.rst, stdlib/net.rst, stdlib/http.rst, host-targets.rst, native-feature-matrix.json, v1.3.0-CHECKLIST.md §2.2, control doc §5.1/change log. Native/WASM excluded by existing boundaries; `wss://`, compression and server-side upgrade remain out of scope. NO byte-identity claim; NO KIR pin measured or predicted locally. Next ordered slice is v1.2.22 real database drivers, not started.
v1.2.21 first-CI split-flow duplicate-symbol correction (verified locally, CI re-run pending): CI run `45762070084` failed the Phase 114 GoEngine corpus with multiple definitions of `karkain_udp_last_error` and `karkain_ws_last_error`. Root cause: `HeaderForRuntime` static-ifies only top-level definitions whose signature line ends with `{`; the two one-line helpers ended with `}`. Both helpers were rewritten as multi-line definitions and `src/compiler/udpws_runtime.kark` was regenerated. Local verification green: TestUDPWSKarkFresh PASS 2.811s and TestPhase114_CorpusExamples_GoEngine|TestPhase114_CorpusCoverage PASS 743.032s; CI re-run still required. Record: `docs/audit/V1.2.21-UDP-WEBSOCKET-BASELINE.md` §8.
v1.2.21 KIR pin re-measured by CI (2026-11-26, CI run `45758961870`, no new increment): the Phase 122 job reported `text=19515 verify=19515` against `18972`. Both assertion sites in `phase122_pipeline_ownership_test.go` and `phase151a5_win_test.go` were re-pinned from that measurement only, never predicted. Delta is the `udp_*`/`ws_*` builtins in `checker/sema/codegen.kark` plus generated `udpws_runtime.kark` (+543). Record: `docs/audit/V1.2.21-UDP-WEBSOCKET-BASELINE.md` §9.
PR #42 (v1.2.21 UDP/WebSocket) MERGED 2026-11-26 at `origin/main` `1f0b8b9`; `main`/`develop` re-synced. Next ordered slice is v1.2.22 real database drivers.
CI hygiene (2026-11-26, corrective change against the v1.2.15 baseline, no code): `.github/workflows/ci.yml` native-macos job is now `workflow_dispatch`-only. The main-push-only condition still left a long Queued macOS check on PR boards; PRs, develop pushes and main pushes SKIP honestly. The gate file, macos-13 runner, 25-minute timeout and exact-byte assertions are unchanged, and structural Mach-O coverage remains in the required Test job. Record: `docs/audit/V1.2.15-MACOS-EXECUTION.md` §5.
Also completed: **v1.2.22 - real SQLite driver (C23 path, both engines)** (increment 151 continuation; verdict COMPLETE for the C23 path; PR #42 merged at `1f0b8b9` before this slice). Audit: `docs/audit/V1.2.22-SQLITE-DRIVER-BASELINE.md`. Vendored official SQLite 3.46.1 amalgamation under `runtime/sqlite/c/vendor` with pinned hashes in `README.md` and `TestSQLiteKarkFresh`; small generated binding `runtime/sqlite/c/karkain_sqlite.{h,c}` with five builtins (`sqlite_open`, `sqlite_exec`, `sqlite_query`, `sqlite_close`, `sqlite_last_error`). The CLI writes the amalgamation beside generated C and compiles/links it as an extra source when `sqlite_*` is used; POSIX adds `-ldl -lpthread`, Windows needs no new lib. Compile timeout becomes 20 minutes only for SQLite programs; split/incremental falls back to monolith C path because the object flow has no extra-source model. Canonical wrappers `db_sqlite_open/exec/query/close/error` added to `stdlib/db/db.kark`; SQL-text engine untouched. Gate `pkg/cli/phase_v1222_sqlite_test.go` (`TestPhaseV1222_`) PASS 111.075s: in-memory CRUD both engines (Go 31.06s, kcc 44.74s), temp-file reopen, deterministic `sqlite:` errors, runtime wiring, native K145 refusal. One harness defect fixed: each engine now uses its own temp DB file. Two CI steps wired. Docs updated: SPEC capability row, stable-api.rst (db 25 functions), feature-matrix.rst, stdlib/db.rst (stale surface corrected), host-targets.rst, native-feature-matrix.json, v1.3.0-CHECKLIST.md §2.2, control doc §5.1/change log. Native/WASM excluded; no byte-identity claim; KIR pin CI-measured only. Next ordered slice is v1.2.23 memory safety Phase 1.
v1.2.22 first-CI corrective change (2026-11-26, CI run `45769925067`, no new increment): whole-tree KIR pin re-measured as `text=19769 verify=19769` against `19515`; both assertion sites re-pinned from CI only, never predicted. Also fixed Phase 132 golden contamination: GCC emitted `-Wdiscarded-qualifiers` from vendored sqlite3.c and the captured stdout+stderr broke `01_db_crud` golden. SQLite programs now add `-Wno-discarded-qualifiers` on POSIX compile/link paths; golden output unchanged. Record: `docs/audit/V1.2.22-SQLITE-DRIVER-BASELINE.md` §6.
v1.2.22 stale native-net gate correction (2026-11-26, no new increment): `TestPhaseV1210_NativeNetRefused` expected the literal word `socket`; after `std.net` gained `udp_*` wrappers, kcc refused `udp_send_on` first. The gate now requires `error[K145]` naming any `socket`/`net_`/`udp_` symbol plus no image. Local `TestPhaseV1210_` PASS 12.667s. Record: `docs/audit/V1.2.22-SQLITE-DRIVER-BASELINE.md`.

Also completed: **unnamed corrective on the v1.2.x line — kcc C-style `for` scope leak** (verdict **COMPLETE**; record `docs/audit/FOR-SCOPE-CORRECTIVE.md`). Measured at `37c845e`: Go `check` rejected a `for`-init binding, a body `let` and a bare assignment read after the loop with `error[K002]`, while kcc accepted all four with `[ok]`/exit 0 — the earlier "init-only" premise was falsified by measurement. `pkg/sema/resolve.go:walkLocalDefs` has no ForStmt case; kcc's pass-1 `collectLocals` For branch registered loop names in the function's permanent locals and pass 2 never removed them. Fix in `src/compiler/checker.kark`: delete that pass-1 branch; in the pass-2 `For` arm snapshot with `tab[4] = []` plus a prefix copy, call `collectLocals(tab, forBody(s))` so forward references (`print(y); let y = 5`) stay accepted on both engines, then restore `tab[4] = saved`. An intermediate local-array restore produced a deterministic `0xC0000005` on every valid for-init program (the CLI surfaced it as exit 3 via `kccCheckPreflight`); bisection isolated it and the proven `ckCheckArmBody` discipline replaced it. Gate `pkg/cli/phase_for_scope_test.go` (`TestPhaseForScope_`): the unfixed tree failed all four leak cases with `[ok]`; the fixed tree was green in 59.248s (four code-and-name diagnostics, five exact-byte run goldens on both engines, three scope-boundary pins); mutating the restore reproduced all four pre-fix diagnostics, the file was restored to its pre-mutation bytes (SHA-256 `6B67E2513AE413224CC77B3BE5B2A0D64F40EE5CC4591C1D1A6951BFCDB78D86`); two explanatory comments were then reworded for accuracy with no behavior change (final SHA-256 `4FDD505C0B503BCCCB46FEF8187D462B23E246E7D6B96F1B0C07ED71E39EC9AD`) and the gate re-ran green in 67.789s. CI step *Run kcc for-scope corrective gate* wired in the same commit. Docs: SPEC.md §3.4, stable-api.rst, feature-matrix.rst plus this record. Explicit boundaries: not full `for` parity (kcc still checks the body, Go does not); `for-in`/`while`/`Block` scoping untouched. KIR pin re-pinned from CI measurement only (20474 -> 20475, `text=20475 verify=20475`, PR #63 Phase 122 job 2026-11-27), never predicted; both assertion sites updated and historical chains preserved.

Also completed: **Step M — read-only compile/run measurement baseline** (unnumbered v1.2.x slice; verdict **COMPLETE**; record `docs/audit/STEP-M-COMPILE-RUN-MEASUREMENT.md`). No code, gate or CI step — a measurement is not a capability. Five programs × five runs × five paths, direct invocation with a measured 25.5 ms harness floor and gcc/go PATH shims whose non-empty logs are the positive control. Warm medians: default C23 1975.2 ms, `--engine go` 2000.8 ms, native PE 191.0 ms, `go run` 296.3 ms, bare gcc compile 308.6 ms; all 125 program runs exited 0 with identical stdout on the four executing paths. Verdict: the ~10x gap is one gcc link plus staging/preflight, not code generation, so A1 and v1.2.35 are the right next slices and a compiler rewrite is not indicated. Six measurement defects were found and corrected (Start-Process ~1.02 s floor, PowerShell `$args` shadowing, UCRT64-before-MinGW gcc failure, generated `.c` overwriting the C baseline, raw newline in C string literals, and an untracked `src/compiler/sqlite3.c` contaminating stage-1 links — measurement used a clean `git archive` tree). WARM paths only: cold kcc rebuild was not measurable at 142–900 MB free. Control-doc §5.1 banner updated to mark Step M complete and A1 next.

Also completed: **A1 — kcc owns native build/run** (unnamed v1.2.x slice; verdict **COMPLETE**; baseline/evidence `docs/audit/A1-NATIVE-BUILD-RUN-BASELINE.md`). Added a byte-level `writeBytes(path, array)` builtin to BOTH engines (`pkg/sema/resolve.go` + `pkg/codegen/codegen.go` for stage-1 bootstrap; `src/compiler/{sema,checker,codegen}.kark` for kcc), because `writeToFile` uses `fputs` and truncates a native image at its first NUL. `src/compiler/main.kark` now parses `--output <path>` for `build`, writes the image with `writeBytes` while retaining the frozen provenance/hex path, and gained a `runNativeFile` arm for `--target native-*` that emits, writes, executes and removes a temporary PE with no gcc, C or Go launcher. Gate `pkg/cli/phase_a1_native_own_test.go` (`TestPhaseA1_`): unfixed tree failed both cases (no image file; `run` called gcc), fixed tree PASS 42.264s — real PE validated by `native.ParsePE` and executed for exact `hello\n`; both native shim logs empty while the legacy `--engine go` positive control logs gcc. Mutation of the `outPath` write reproduced the pre-fix failure; main.kark restored to SHA-256 `2ED8A6015B6354BD4F04A3BF5FAADDCBB5C6CA2345ABFBE0E808975C2CC39152` and re-ran green. Regressions `TestPhase151D_`/`TestPhase151A9C_`/`TestPhaseV126_`/`TestPhase151A9G_` PASS 296.921s; `go vet` and `go build ./...` clean. CI step *Run A1 native build/run ownership gate* wired. Docs: stable-api.rst, feature-matrix.rst, baseline note. Not claimed: full-language native parity, bootstrap closure, C-bootstrap removal, other OSes' execution beyond existing evidence, or a KIR pin value (CI must re-measure).

A1 first-CI corrective against the frozen baseline (2026-11-27, PR #65): the Phase 122 job failed compiling kcc-generated C with `'Value' has no member named 'arrVal'`. The kcc-side `writeBytes` preamble helper in `src/compiler/codegen.kark` copied the Go preamble's `arr.arrVal.length`/`arr.arrVal.items` field path, but kcc's own `Value` declares `length`/`items` directly (codegen.kark:792-806). The Windows A1 gate could not see this because it drives the native path and never emits C. Fixed to `arr.length`/`arr.items`; verified by rebuilding kcc and running a `writeBytes` program through `--engine kcc` (exit 0, output `1`, binary written). No Go source changed. Record: `docs/audit/A1-NATIVE-BUILD-RUN-BASELINE.md` §6.

A1 second CI corrective (2026-11-27, PR #65): the Linux leg of `TestPhaseA1_` failed with `permission denied` executing the kcc-written image and empty stdout from `kcc run`. The Go CLI used `os.WriteFile(..., 0o755)`; kcc's own `fopen(...,\"wb\")` produced mode 0644, which Linux will not execute. `writeBytes` now calls `chmod(path, 0755)` (decimal 493, since Karkain has no octal literals) after `fclose` in BOTH preambles, inside the existing emitted line so the KIR line count does not move again. KIR pin re-pinned from the CI-measured `text=20494 verify=20494` (20475 -> 20494) in both assertion sites; never predicted. Record: `docs/audit/A1-NATIVE-BUILD-RUN-BASELINE.md` §7.

A1 third CI corrective (2026-11-27, PR #65): the next Linux run failed `TestPhaseA1_` with `exec format error` and empty `kcc run` stdout. The gate, not the compiler, always requested `native-x86_64-windows`, so kcc correctly emitted a PE that Linux correctly refused to run; the gate also validated only with `ParsePE`. Fixed in `pkg/cli/phase_a1_native_own_test.go`: `a1HostTarget()` selects the host container from `runtime.GOOS` and `a1ValidateImage()` uses the matching oracle parser (`ParsePE`/`Parse`/`ParseMachO`), with `.exe` only on Windows. No compiler source changed, so the KIR pin stays 20494. Verified in a clean detached worktree at HEAD (40.597s) with the concurrent v1.2.34 WIP excluded. Record: `docs/audit/A1-NATIVE-BUILD-RUN-BASELINE.md` §8.

Also recorded: **v1.2.36 — bootstrap closure proof attempt** (owner-authorised verification slice; verdict **UNMET — blocked by host capacity**; baseline and measured outcome `docs/audit/V1.2.36-BOOTSTRAP-PROOF-BASELINE.md`). Ran in a clean detached worktree at `f8092da` so the concurrent v1.2.34 WIP was untouched. `TestPhase154_PinMechanism` PASS 0.19s (the fast pin-contract half). `TestPhase154_PinRetired` with `KARKAIN_SEED_CLOSURE=1`: stage 1 built `karkain-compiler1.exe` (4,939,719 bytes, SHA prefix `7d3d2ab2f67a7595`, 46.98s), then the Phase 127 guard refused stage 2 with `error[K127]: only 890 MiB available, 1536 MiB required`; result `--- SKIP ---` (47.00s), which is NOT a proof. A follow-up with `KARKAIN_BOOTSTRAP_MIN_MEM=0` was cancelled by a server restart before producing output, so no result is inferred. Conditions 5/6 stay UNMET; row 154 stays `implemented, unverified`; dated checklist tables untouched. Windows-only evidence — Linux CI and the dispatch-only macOS job produced no witness here, and BSD has no runner. A capable host with ~1.5 GiB free is required; do not weaken the guard.

Also completed: **v1.2.35 slice 1 — user-visible build profiles** (unnamed follow-up within v1.2.x; verdict **COMPLETE for this slice**; baseline/evidence `docs/audit/V1.2.35-BUILD-PROFILES-BASELINE.md`). Added `Config.Profile` (default `dev`, preserving historical `-O0`), a `--profile dev|release|size` flag on `karkain build`/`run` with usage-error rejection of unknown values, one central `ProfileOptFlag` used by all 16 hard-coded C23 `-O0` link sites in `cross_target.go`, and the same flag on both kcc-engine link paths. Gate `pkg/cli/phase_v1235_profiles_test.go` (`TestPhaseV1235_`): unfixed tree ignored an unknown profile and never invoked gcc with an optimization flag; fixed tree PASS 42.254s — a gcc PATH shim proves `-O0`/`-O2`/`-Os` actually reaches gcc for dev/release/size, all print identical stdout, and repeated runs agree; unknown profile exits as a usage error with no executable. Mutation (forcing `ProfileOptFlag` to always return `-O0`) failed exactly release and size with the observed gcc command; restored byte-identically. CI step *Run v1.2.35 build-profile gate* wired. No `src/compiler/*.kark` changed, so the KIR pin stays 20494. Deferred to their own slices: making native the default for supported programs and selecting SSA passes (documented in baseline §3/§7). Timings logged by the gate are not a speed claim (host at 595–644 MB free, first path includes CLI construction). Concurrent v1.2.34 WIP was not staged or modified.

v1.2.35 slice 1 first-CI corrective against the frozen slice (2026-11-27, PR #67): the Linux leg failed all three profile cases with a gcc shim log containing only the literal `gcc $*` — the program output was correct. The POSIX shim wrote `$*` inside single quotes, which `/bin/sh` does not expand; the Windows `.cmd` shim expanded `%*` correctly. Fixed to `echo "gcc $*" >> '<log>'`; verified by executing the script under Git's `sh` (log recorded the real flags) and by re-running the full gate green (52.469s). No compiler source changed; KIR pin stays 20494. Record: `docs/audit/V1.2.35-BUILD-PROFILES-BASELINE.md` §8.

Also completed: **v1.2.34 takeover — portable OS/process control** (unnamed follow-up within v1.2.x; verdict **COMPLETE for the builtin/stdlib slice**; baseline/evidence `docs/audit/V1.2.34-TAKEOVER-BASELINE.md`). Took over the other developer's uncommitted WIP (13 builtins in `runtime/osctl`, generated `src/compiler/osctl_runtime.kark`, four rewritten stdlib modules). Measured defect: `import std.env` failed on BOTH engines (`error[K002]` / `error[K101]`, undefined `env_args`) because the WIP never registered the builtins; additionally the public stdlib wrappers shared names with the builtins and would have recursed under the Phase 83 user-shadows-builtin rule. Integrated by giving the builtins internal `osctl_*` names (public stdlib API unchanged), registering all 13 with arities in both engines, adding a kcc codegen state slot 27 with gated `emitOSCtlRuntime` emission, and keeping Go emission gated by `needsOSCtl`. Gate `pkg/cli/phase_v1234_osctl_test.go` (`TestPhaseV1234_`): both engines print identical `0/alive/0/1/1/0/0`; native refusal PASS on both (K145/K108); `TestOSCtlKarkFresh` PASS; two CI steps wired. Docs: SPEC.md, stable-api.rst, feature-matrix.rst, native-feature-matrix.json, v1.3.0 checklist row, control-doc §5.1. Not claimed: signals, dynamic-library boundary, further filesystem metadata, native/WASM support (both refuse by name), or BSD execution evidence. KIR pin: re-pinned TWICE from CI measurements only — 20494 -> 20933 (the takeover wiring) -> 20938 (the five chmod-guard emitLine calls), with `text=20938 verify=20938` measured on the PR #68 Phase 122 job. Both assertion sites updated; no value predicted locally.

v1.2.34 takeover first-CI corrective (2026-11-27, PR #68): the Linux leg failed C compilation with `conflicting types for 'chmod'` — the A1 byte writer declared `extern int chmod(const char*, int)` unconditionally while glibc declares `int chmod(const char*, __mode_t)`. Fixed in BOTH preambles: declaration under `#ifdef _WIN32`, `#include <sys/stat.h>` on POSIX; verified in generated C from the Go front end and from kcc. Karkain strings do not expand `\n` in emitted C, so kcc uses separate emitLine calls. Also the native-refusal gate always requested native-x86_64-windows, which the Linux CLI cross-run guard refuses before the backend; it now uses a1HostTarget(). Record: `docs/audit/V1.2.34-TAKEOVER-BASELINE.md` §7.

v1.2.34 takeover second CI corrective (2026-11-27, PR #68): a later run failed the v1.2.19 metrics gate on Linux because `std.os` was edited by this slice. Three new wrappers used `func os_kill(int pid)` form, which the parser reads as one parameter named `int` (generated `Value karkain_user_os_kill(Value int);` and an undeclared `pid`); fixed to type-first `int os_kill(int pid)` for os_spawn/os_kill/os_wait. Also the Go prescan `isOSCtlBuiltin` still listed old public names, so the internal osctl_* calls never set needsOSCtl and the C preamble lacked `karkain_proc_spawn`; fixed to recognise all 13 osctl_* names. `TestPhaseV1219_` and `TestPhaseV1234_` both PASS locally (69.105s) with a fresh CLI. Record: `docs/audit/V1.2.34-TAKEOVER-BASELINE.md` §8.

Also completed: **v1.2.35 slice 2 — native as default for supported programs** (unnamed follow-up within v1.2.x; verdict **COMPLETE for this slice**; baseline/evidence `docs/audit/V1.2.35-NATIVE-DEFAULT-BASELINE.md`). Measured why a naive flip is unsound: hello defaults fine to native, but a stdlib-import program and an enum program are refused by the native driver with K145 (42 supported / 28 not_supported rows in the native matrix). Added `kcc native-check <file> --target <native-*>` — the same scan/plan as a real build but no emission, printing only `[ok] native supported` or the reason. `cmd/karkain/main.go` now tracks explicit `--target`; for `run` under kcc with no explicit target it calls `cli.KCCNativeSupported`, selects the host target on success (verbose line), and keeps the historical C23 path on refusal. Explicit targets are untouched. Gate `pkg/cli/phase_v1235b_native_default_test.go` (`TestPhaseV1235B_`): all four PASS 65.012s with a fresh CLI/kcc — native default has an empty gcc shim log, C23 fallback has a non-empty one, explicit c23/native unchanged, probe writes no `.exe`/`.c23`. CI step wired; stable-api and feature-matrix updated. SSA pass selection remains deferred. KIR pin not predicted: `src/compiler/main.kark` changed, so CI must re-measure. No guard was disabled; the gate ran when free RAM rose from 129 MB to 346 MB.

v1.2.35 slice 2 first-CI corrective (2026-11-27, PR #69): the pre-existing v1.2.26 trait gate failed with a 5-minute `kcc run timed out`, reproduced locally (316s). Bisection: explicit c23 returned 42; explicit native and the implicit default hung; raw trait syntax made kcc's parser hang in native-check, while the bridged source built and executed a PE printing 42. Root cause: the native CLI path (`pkg/cli/kcc_native.go`) staged with kccStageInput but never applied applyKCCBridge, unlike the C23 path. Fixed at both native staging sites and in KCCNativeSupported's probe staging; added `TestPhaseV1235B_TraitProgramUsesBridgeOnNativeDefault`. `TestPhaseV1226F_` and all `TestPhaseV1235B_` cases PASS together in 71.860s. No compiler source changed; KIR pin stays 20938. Record: `docs/audit/V1.2.35-NATIVE-DEFAULT-BASELINE.md` §8.

v1.2.35 slice 2 second CI corrective (2026-11-27, PR #69): TestPhaseForScope_AcceptedProgramsKeepTheirMeaning failed because the implicit native default made the kcc leg use native shadowing semantics (t_shadow 0/1/2 vs C23 0/1/99) while the Go leg stayed on C23. The gate pins CHECKER scoping parity, so its golden run cases now pass --target c23 explicitly for both engines; check-only cases unchanged. Re-run PASS 87.284s. No compiler source changed; KIR pin stays 20938. Frozen-gate correction, not a change of claim. Record: `docs/audit/V1.2.35-NATIVE-DEFAULT-BASELINE.md` §9.

Also recorded: **v1.2.32 — REL-001 sanitizer investigation** (owner-chosen next slice; verdict **verification blocked by toolchain**, no code changed; probe `docs/audit/V1.2.32-REL001-SANITIZER-PROBE.md`). Measured on this host: gcc 16.2.0 fails `-fsanitize=address` with `cannot find -lasan` and `-fsanitize=undefined` with `cannot find -lubsan`; no clang on PATH; `C:\msys64\clang64\bin` exists but has no clang or sanitizer runtime. The earlier decisive stack-reserve experiment (2 MiB vs 64 MiB, four clean runs) remains recorded in `REL-001-CRASH-INVESTIGATION.md`, so REL-001 stays **UNCLASSIFIED** — not fixed, not intentional, not a pass. The exact capable-host ASan command is recorded in the probe note. Control-doc row v1.2.32 updated to `verification blocked by toolchain`; no gate weakened and no finding turned into implementation authority.

Also completed: **v1.2.33 — security/capability model, partial** (unnamed follow-up within v1.2.x; verdict **PARTIAL for SEC-001**; baseline/evidence `docs/audit/V1.2.33-SECURITY-BASELINE.md`). Measured baseline: no tracked SBOM, SECURITY.md still called 1.1.0 current while VERSION is 1.2.0, only a 7-day acknowledgement aim, no `unsafe {}` in the parser, and `CAPABILITY_SECURITY_MODEL.md` explicitly says "do NOT implement". Delivered a deterministic `karkain-sbom-v1` generator (`pkg/cli/sbom.go`) exposed as `karkain sbom --release-dir <dir> [--version] [--output]`, with no timestamp and an empty external-module list (go.mod declares none). SECURITY.md gained the corrected version table, a 7/14/30/90-day CVE SLA, the SBOM command, and an explicit "Artifact signing: Not implemented" statement. Gate `pkg/cli/phase_v1233_security_test.go` (`TestPhaseV1233_`): 3 tests PASS 13.366s — hash-exact deterministic SBOM, CLI output equal to package output, policy text present; CI step wired; go vet/build clean; OM5 raised 2->3 for SBOM+SLA evidence only. NOT closed: artifact signing (cosign, increment 165) and `unsafe {}`/`requires` (capability model remains a feasibility study). Control-doc row v1.2.33 and v1.3.0 checklist row updated to PARTIAL.

Also completed: **v1.2.35 slice 3 — profile-selected SSA passes** (unnamed follow-up within v1.2.x; verdict **COMPLETE for this slice**; baseline/evidence `docs/audit/V1.2.35-SSA-PASSES-BASELINE.md`). Measured baseline: `pkg/ir/ssa/pipeline.go` had a full pipeline but NO production caller — codegen applied only `SimplifyCFGPass` directly, so `--profile` changed only gcc flags. Added `ssa.NewPipelineForProfile` + `Pipeline.PassNames`; wired codegen to run profile passes AFTER the historical FoldConstants -> SimplifyCFG -> DCE sequence, so dev (zero profile passes) is byte-identical. First attempt used NewPipeline() for release; the gate caught a real miscompile (empty stdout where dev printed 42) traced to mem2reg, which Phase 141 had recorded as unsound and unwired. Final sets: release = fold-const/cse/dce/licm/sroa/simplify-cfg; size adds a second DCE. Gate `pkg/cli/phase_v1235c_passes_test.go` (`TestPhaseV1235C_`) PASS 49.559s: explicit pass names incl. mem2reg==0, byte-deterministic generated C per profile, identical 42 output. CI step wired; go vet/build clean. No speed claim. v1.2.35 is now complete across its three slices; control-doc §5.1 and v1.3.0 checklist row updated.

v1.2.35 slice 3 first-CI corrective (2026-11-28, PR #71): the Linux leg failed with `'stdio.h' file not found` and a cross-run refusal because the gate hard-coded the x86_64-windows triple. Added v1235cHostTriple() and used it for both compile-only and run checks; re-run PASS 59.529s. Gate-only fix; KIR pin stays 20938. Record: `docs/audit/V1.2.35-SSA-PASSES-BASELINE.md` §6.

v1.2.35 slice 3 second CI corrective (2026-11-28, PR #71): a later Linux run saw release/size stdout containing a gcc `-Wunused-result` warning from the pre-existing generated-runtime fread followed by the correct `42`. Gate used CombinedOutput, so compiler diagnostics were treated as program output. Fixed by separate stdout/stderr buffers and asserting only stdout; re-run PASS 61.038s. Warning recorded as a known cleanup item, not fixed here (changing the helper would move byte-pinned output). Gate-only fix; KIR pin stays 20938. Record: `docs/audit/V1.2.35-SSA-PASSES-BASELINE.md` §7.

Also completed: **status reconciliation (2026-11-28, docs-only)**. Measured stale records against the actual merge history: v1.3.0 checklist rows for v1.2.25/27/29/30/32/36 and the GA row still showed `⬜` or `?` although those slices had merged (PRs #51, #53/#56, #58, #59, #66) or been attempted; control-doc §4.4 rows for v1.2.31/34/35/36 still said `proposed`, and the §5.1 banner still said v1.2.32/33 were "not authorised" and v1.2.31 was the last merge. Updated all of them from measured evidence with honest qualifiers: v1.2.30 COMPLETE for target models only (no ARM64 emitter), v1.2.27 no full DAP adapter (Phase 153 unauthorised), v1.2.32 blocked by toolchain, v1.2.33 PARTIAL, v1.2.36 attempted-UNMET, v1.3.0 NOT OPEN. No code or gate changed; historical dated paragraphs were left intact under the superseded-in-part banner rather than rewritten.

Also completed: **v1.2.34 follow-up — portable signal control** (unnamed slice within v1.2.x; verdict **COMPLETE for the three operations**; baseline/evidence `docs/audit/V1.2.34-SIGNALS-BASELINE.md`). Measured baseline: `runtime/osctl/c/karkain_osctl.h` included `<signal.h>` but declared no signal function, and `std.process` exposed no signal API. Added `karkain_sig_ignore/default/raise` (SIGINT 2 and SIGTERM 15 only) to the C runtime, regenerated `src/compiler/osctl_runtime.kark` from `scripts/gen-osctl-runtime.ps1`, registered the builtins in both engines (Go resolver/codegen tables, kcc checker/sema), and added `std.process.proc_ignore_signal/default_signal/raise_signal` wrappers. Two latent defects found by the gate and fixed: `std.process` called `str_contains` without importing `std.string` (both engines rejected it), and neither C preamble included `<signal.h>` (generated C failed with `implicit declaration of 'raise'`). Gate `pkg/cli/phase_v1234s_signals_test.go` (`TestPhaseV1234S_`): both engines print `0/0/0` for ignore→raise→default, unsupported signal 9 returns `-1`, native targets refuse K145/K108; `TestOSCtlKarkFresh` PASS; local run 69.521s; CI step wired. Regressions `TestPhase132_` + `TestPhaseV1219_` PASS 135.661s after clearing two stale kcc processes from an earlier hung probe; `TestPhaseNATQual_` PASS against the updated feature matrix. `TestSQLiteKarkFresh` fails on untracked `src/compiler/sqlite3.c` debris from earlier sessions, unrelated to this slice and left untouched. NOT claimed: a general signal model (no handler callbacks, masks or `sigaction`), dynamic-library boundary, or KIR byte-identity. KIR pin re-pinned 20938 -> 20989 (+51) from the PR #73 CI measurement only (`text=20989 verify=20989`, reported by both `TestPhase122_PipelineOwnership/KIRContinuity` and `TestPhase151A5_KIRPinHolds` on 2026-11-28); never predicted locally, historical comment chains kept.

Also completed: **v1.2.37 — persistent kcc/native artifact cache** (first of the owner-accepted ten v1.2.37–v1.2.46 continuation iterations; verdict COMPLETE for this slice; baseline `docs/audit/V1.2.37-KCC-CACHE-BASELINE.md`). Content-addressed cache for kcc-produced final artifacts only: linked C23 executable (`KCCBuildCommand`/`KCCRunCommand`) and native image (`KCCNativeBuildCommand`). Key = schema + target + exact source text + SHA-256 of the kcc binary + canonical flags (profile, Winsock/TLS, GCC identity, Go version, host, SQLite content where used, native regalloc). Metadata records `provenance: kcc`; native hits are validated with the ORACLE's container parser before being written; corrupt artifacts and missing provenance are misses. Controls `KARKAIN_KCC_CACHE=0` and `KARKAIN_KCC_CACHE_DIR` documented in `stable-api.rst` and `kcc.rst`. Gate `pkg/cli/phase_v1237_kcc_cache_test.go` (`TestPhaseV1237_`, 3 tests) PASS 67.244 s; CI step wired. Mutation (source hash constant) FAILED with `source change hit the cache`; restored SHA-256 `78A849D7…F22`. No `.kark` changed, KIR pin unaffected; no language/runtime/stdlib/public-surface change; no speed claim. PR #75 Winsock corrective MERGED to `main` at `b8bf065`. Control doc §4.4 and v1.3.0 checklist §2.2 record the agreed v1.2.37–46 plan. Not committed; PR/push require owner authorization.

v1.2.37 corrective (2026-11-28, against the frozen v1.2.37 baseline; NOT a new increment): CI PR #76 failed `TestPhaseD2_KccAndGoEmitIdenticalImages/array_index` with kcc 1102 bytes / sha `5fb4c575…abe7ba` vs Go 1096 bytes / sha `ba7d6ee2…36047b1`. Root cause: the native cache key omitted the source basename, which kcc embeds in the reporter's rodata; a cache entry stored under `array_index.kark` (16 chars) was reused by D2's `probe.kark` (10 chars), producing an exact 6-byte delta. Fix: `kccCacheMeta` gains `source_base`, included in the key and required by `kccCacheLoad`; callers pass `filepath.Base(staged)`/`filepath.Base(srcFile)`/`filepath.Base(copyPath)`. The gate gained a basename-change miss assertion. Mutation removing the field from key and load comparison reproduced the exact CI failure; source restored byte-identically (SHA-256 `9DB6B5B319061AC487F6B070BB8AEB2E32D4AC1B24A65CDDA46DDF2DCE302433`). Evidence: `TestPhaseV1237_` PASS 39.773 s, `TestPhaseD2_` PASS 8.644 s, build/vet/yaml exit 0. Record in `docs/audit/V1.2.37-KCC-CACHE-BASELINE.md` §9.

Also completed: **v1.2.34 follow-up — dynamic-library boundary** (unnamed decision slice within v1.2.x; verdict **COMPLETE for the decision**; baseline `docs/audit/V1.2.34-DYNLIB-BOUNDARY.md`). Measured: `pkg/jit/ffi.go` has an FFI registry but its platform layer is a stub — `dynamicLoad` returns handle 0, `dynamicSymbol` always errors with "dynamic symbol resolution not available", `nativeCall` always errors; only `RegisterSymbol` works. No `.kark`-reachable dynlib builtin exists on either engine. Decision: **no target supports dynamic loading from a Karkain program**; native images have no loader, C23 keeps only static interop syntax, WASM stays under K108. Gate `pkg/cli/phase_v1234d_dynlib_test.go` (`TestPhaseV1234D_`): JIT stub with a real positive control (a manually registered symbol resolves), both-engine check-mode rejection naming `dlopen` with K002/K101, native refusal with no image, and a parse-level static-interop control — **PASS 11.212s**; CI step wired. **Separate finding recorded, NOT fixed:** a typed `import "C"` call (`print(C.abs(-7))`) generates invalid C (leftover `print(C.abs(-7))` plus a `Value` passed to `int`), so static C FFI is NOT proven to link; the gate's positive control was narrowed to syntax only. No compiler source changed, so the KIR pin does not move (stays 20989). `go vet`/`go build` clean; JSON/YAML parse and `TestPhaseNATQual_` pass against the updated matrix.

Also completed: **corrective change — direct `kcc run` Winsock link on Windows** (2026-11-28; NOT a new increment, recorded per the Governance rule against the frozen v1.2.x baseline). Measured defect, not inferred: `kcc run 01_hello_world.kark` on Windows 11 failed at link with twenty `undefined reference to __imp_WSAGetLastError/WSAStartup/getaddrinfo/socket/connect/send/...` errors. Owning layer: `src/compiler/main.kark` `runFile` (line 872), which linked generated C without `-lws2_32`; the Go CLI path (`pkg/cli/kcc_engine.go` `winsockLibFlag()`) and `compileRunDriver` (Phase 125A retry) were already correct, so the failure was isolated to the self-hosted compiler's own `run` driver. Fix: on a failed plain C2X link, retry the same command with `-lws2_32`, mirroring `compileRunDriver`; POSIX never takes the branch, and the success-path command is byte-identical to the historical one. Gate `pkg/cli/phase_kcc_run_winsock_test.go` (`TestPhaseKCCRunWinsock_`) builds kcc fresh from the working tree via `phase95KCC`, runs `kcc run` in an isolated temp CWD, asserts exact program stdout and exit 0, and on Windows requires the `-lws2_32` retry line to be visible (an exit-code-only check would accept a first link that never failed). Mutation-verified: restoring the pre-fix link block reproduced the original `__imp_WSA*` errors and FAILED the gate; `main.kark` was restored byte-identically (SHA-256 `143865A2A6085961B76C82A256FEA603F377D51D603C3E887F99020E73835E0F`) and the gate re-ran PASS. Measured: gate PASS 31.59 s (package 33.081 s); `TestPhase95_` PASS 125.342 s; `TestPhaseFoundation_KCCSourceCompiles` PASS 25.868 s; `go build ./...`, `go vet ./pkg/cli/`, `npx js-yaml ci.yml` all exit 0; CLI default-engine run of `examples/01-fundamentals/01_hello_world.kark` printed `Hello, Karkain!` exit 0. CI step *Run direct kcc run Winsock link gate* wired, pattern collision checked (one Go test, one CI step). Record `docs/audit/KCC-RUN-WINSOCK-CORRECTIVE.md`. No emitted C or image byte changes, no public surface change, no `VERSION` change. KIR pin NOT predicted locally: whole-tree verification crashes on this host; CI must re-measure and re-pin only from its measurement if the added statements moved the count. Follow-up in the same corrective slice: the retry worked but emitted a wall of expected `undefined reference` diagnostics before succeeding. The driver now detects Windows with the existing `openFile("C:/Windows/System32/kernel32.dll")` idiom and puts `-lws2_32` on the FIRST link; the retry is only a fallback for an unrecognised host, and POSIX keeps the historical command byte-identical. The gate was strengthened to require the flag on the first `Compiling:` line and no `undefined reference` output; mutation (removing the first-attempt flag) reproduced the noisy failure and FAILED the gate, and `main.kark` was restored byte-identically (SHA-256 `7D1191A55510E9197FCB53D2439B2810AAF7250DBEF54BD492D844CDB0459C23`), gate PASS 43.29 s. User-requested stdout cleanup in the same corrective slice: all three driver prints (`Compiling:` on the first link, `Compiling:` on the fallback retry, `--- Output ---`) were removed from `runFile`, so `kcc run` now emits ONLY the program's stdout; the Windows first-link Winsock flag and fallback retry remain but are silent. The gate was rewritten to assert exact stdout (`42\n` after CRLF normalisation) and to reject `Compiling:`, `--- Output ---` and `undefined reference`; mutation (re-adding one `Compiling:` print) FAILED the gate, source restored byte-identically (SHA-256 `5C63DD5F5F82F812D527F5E3506D544B4534E830731276495050831E6A688109`), gate PASS 29.63 s. Commits: `cc64ab4` first fix, `42b3d32` clean first link, `e14b7b8` stdout cleanup; PR #75 MERGED to `main` at `b8bf065`).

Also completed: **v1.2.38 - native default for direct `kcc run`** (second of
the owner-accepted ten continuation iterations; verdict **COMPLETE for this
slice**; baseline/evidence `docs/audit/V1.2.38-NATIVE-RUN-BASELINE.md`).
Precondition satisfied: PR #76 merged at `9f9654f` and `develop` synced before
editing. Direct `kcc run <file.kark>` with no `--target` now selects the host's
`native-x86_64-*` target when kcc's own driver accepts the program and keeps
the historical C23/gcc path otherwise; an explicit `--target` is never
rewritten. `src/compiler/main.kark` gained `natHostOS`/`natHostTarget`/
`natTargetOSNum` (file-existence probes, no new builtin),
`natPrepare(path, wantTypes)` (the ONE assemble/parse/typecheck path shared by
`native-check`, explicit native run, implicit default and C23 run),
`natEmitAndRun`, `natRunC23` and `runNativeDefault`. The support probe IS the
single `natNativeProgramOS` call whose image is used on success, so the
fallback reuses the same AST and no source is assembled or diagnosed twice;
`native-check`'s no-target default now follows the host. Gate
`pkg/cli/phase_v1238_native_default_test.go` (`TestPhaseV1238_`, 4 tests)
measures exact program stdout with gcc/go PATH shims: native default ⇒ empty
log, C23 fallback on `print(1.5)` ⇒ non-empty log, explicit targets unchanged,
failed assembly ⇒ `error[K122]` exactly once. PASS 97.628 s. Mutation
(default rerouted to `runFile`) failed only the native-default case; `main.kark`
restored byte-identically (SHA-256
`0B827BCD906CAC8FC49C95A60EF1FE439AD565753F87D0CEEEBB0FAB97A28BB9`). Two
gate-found defects fixed: an `int()` cast on the structured AST handle (caused
"no `func main`" everywhere), and a stdlib-import fixture invalid for a direct
kcc run (replaced with a float literal, golden `1.5`). CI step *Run v1.2.38
direct kcc run native default gate* wired; stable-api, feature-matrix and
host-targets updated. No KIR pin predicted (`main.kark` changed, so CI must
measure and re-pin), no byte-identity claim, no commit/push/PR made. x86_64
host is an assumed boundary of the implicit default (no arch builtin exists).

Also completed: **Corrective change — `push()` in the kcc native driver's `main()`** (corrective against the frozen NAT-FORIN baseline; verdict **COMPLETE**). The frozen gate pinned a PE patch-guard refusal for every valid `push()` program, but the measured cause was NOT a bad patch position: the generic string-call arm in `src/compiler/native_value.kark` matched every `NODE_CALL()`, staged both push arguments as string units, and emitted a call to the unmarked label `fn_push` (`error[K117]: native encoder: undefined label 'fn_push'`), leaving the dedicated push lowering dead. Fix: exclude push from that arm (`callFunc(v) != "push"`), one condition plus an explanatory comment; no Go source, builtin, opcode or runtime change. Native push keeps its value model — a NEW arena array, source untouched — and the native/C23 divergence is pinned (`10/20/2/10/30/3` native vs `10/20/3/10/30/3` C23 for push_source_unchanged), with five other programs agreeing exactly. Gate `pkg/cli/phase_push_main_test.go` rewritten as six executed PE exact-byte goldens (Windows) + POSIX structural layer, pairwise image distinctness, C23 agreement/divergence pin, by-name refusals, and a gcc/go-shim provenance/no-fallback assertion with the C23 path as positive control. **Mutation-verified**: reverting the one-line exclusion reproduces the exact pre-fix `fn_push` signature on all six cases; restored byte-identically (SHA-256 `461BCDBF86EE75E5CED0677E6B0610B79ADC6027E4C859EC61BCBA8444F6AE91`) and re-ran green. Frozen rows corrected, never weakened: the for-in gate's `fn_push` refusal row was REPLACED with a wrong-arity push refusal; `phase151l_strstage_test.go`'s two push cases now take the normal frame/execution path and are byte-identical to the oracle on Linux ELF; `native-feature-matrix.json`'s push row is `supported`; `phase151h_qualification_test.go`'s positive control now passes an explicit `c23` target (an empty target is the native default since v1.2.35 slice 2, so the control could not reach gcc). Regressions green: `TestPushMain_` 25.6 s / 67.0 s, `TestPhase151A9I_RefusalsAreByName` 37.4 s, `TestPhaseNATStrStage_` 48.5 s, `TestPhaseV127ArenaScope_` 113.7 s, `TestPhaseNATQual_` 7.3 s, P0/V1239/W08/V1241/151A9I sweep 290.3 s, `pkg/native` 29.5 s, `go build ./...`, `go vet`. Record: `docs/audit/PUSH-IN-MAIN-CORRECTIVE.md`. **Not claimed:** PE byte-identity with the Go push lowering (contract is the executed value), any C23 semantic change, or a KIR pin value — `native_value.kark` changed so CI must re-measure and re-pin both assertion sites; no value predicted locally. No commit/push/PR state is claimed here.

Also completed: **v1.2.41 second slice — KOBJ v1 static linker** (increment continuation; verdict **COMPLETE for the slice**; baseline `docs/audit/V1.2.41-LINKER-BASELINE.md`). `src/compiler/native_link.kark` consumes two KOBJ v1 objects, concatenates their text, builds the global symbol table, applies ADDR64 (`symbolAddr + addend`, LE64) and PCREL32 (`symbolAddr - (base + patchOffset + 4) + addend`, LE32) using the formulas from `pkg/codegen/relocation.go`, and returns named `error[K142]` refusals for bad magic, bad version, short object, truncated symbol, duplicate global, undefined symbol, addend out of range, relocation offset past text and unknown relocation type. Exposed as `kcc native-link <hexA> <hexB>` and `karkain native-link <hexA> <hexB>`; the objects come from the caller so the gate builds arbitrary inputs including corrupt ones. **No Go linker in the production path** — the Go side only transports arguments and computes the test oracle. Gate `pkg/cli/phase_v1241_link_test.go` (`TestPhaseV1241L_`, own CI step *Run v1.2.41 KOBJ static linker gate*; the `L` keeps it distinct from the object-writer step): 4 positive cases with exact bytes from an independent Go oracle, 9 named refusals, determinism plus a different-input-different-link control, CI wiring. First run hit the known `addr` reserved-word trap (3 `error[K001]` parse errors); renamed to `symAddr`. **Two mutations, restored SHA-identically** (`E8DE95F276F384A1CE5931FC963C6F6B745FD482579B30E856D731ECC53B105B`): changing PCREL32 to `symAddr - dest` failed only the two PCREL32 cases while ADDR64 stayed green; disabling the duplicate-global guard failed only `duplicate_global` (it returned `c3c3`). PASS 42.913 s; regression sweep 88.857 s; `pkg/native`, build/vet, YAML green. Control doc §4.4 v1.2.41 moved to `in-progress`; native feature matrix gained object-writer and linker rows. **Not claimed:** wiring the linker into the `build` path, changed-unit rebuild or unchanged-object reuse (the third part of the v1.2.41 row), incremental cache, or ARM64. The whole-tree KIR pin was re-measured by the PR #97 CI Phase 122 job as **22178** (`text=22178 verify=22178`, from 22005, +173) and both assertion sites were re-pinned from that measurement only; no value was predicted locally.

Also completed: **v1.2.41 third slice — N-object KOBJ link** (increment continuation; verdict **COMPLETE for this slice**; baseline `docs/audit/V1.2.41-MULTI-OBJECT-LINK.md`). `natLinkMany` in `src/compiler/native_link.kark` generalises the just-merged two-object linker to N objects: every object is validated and parsed BEFORE any text is concatenated (a malformed later object cannot leave a partial image), bases are prefix sums of text lengths in argument order, one global table is built, and relocations in ANY object resolve against globals in ANY other. The two-object `natLinkObjects` is now a wrapper over the same function, so the two paths cannot disagree. New `kcc native-link-many <hex1> <hex2> [more]` and CLI dispatch; no Go linker in production. Gate `pkg/cli/phase_v1241m_link_test.go` (`TestPhaseV1241M_`, own CI step *Run v1.2.41 multi-object link gate*): 3- and 4-object exact-byte cases with ADDR64 in the second object and PCREL32 in the last both naming a symbol defined in the first, agreement with the two-object path, a malformed third object refused without a partial image, duplicate global across non-adjacent objects, determinism and a non-vacuity control. **Two gate defects found and fixed:** the CLI rejected a two-object list so the agreement control could not run (usage guard relaxed to two in both Go and Karkain); the anti-vacuity control renamed an unreferenced symbol, which cannot change linked bytes because only resolved ADDRESSES are written — it now changes the last object's relocation addend. **Mutation-verified**: changing the base stride from `base + len(text)` to `base + 1` failed both multi-object cases with corrupted displacements; restored SHA-identically (`D62FA22E9CADD82F13D81F8B8801C5A608CA294BF8C9C3B7D3FA788FA0024A64`). PASS 62.251 s; full V1241 + NAT-QUAL + PushMain sweep 95.800 s; `pkg/native`, build/vet, YAML green. **Not claimed:** changed-unit rebuild, unchanged-object reuse, a content cache, or wiring the linker into the `build` path — the last part of the v1.2.41 row remains open. The whole-tree KIR pin was re-measured by the PR #98 CI Phase 122 job as **22194** (`text=22194 verify=22194`, from 22178, +16) and both assertion sites were re-pinned from that measurement only; no value was predicted locally.

Also completed: **v1.2.39 / v1.2.40 KIR backend status reconciliation** (verdict **RECONCILED**; record `docs/audit/V1.2.39-40-KIR-RECONCILIATION.md`). The implementation was already in the working tree with green gates while the authoritative status registers still said `proposed`. Measured: `TestPhaseV1239_` (4 tests — KIR is the native backend input, full-corpus byte differential vs the AST path, oracle PE validation, exact-byte execution, named refusals, determinism) and the three `TestPhaseV1242_` KIR-production tests (`natKIRLower` makes KIR the production input of `kcc build`/`run`; `--ast` byte-compared escape hatch; loud `error[K139]` decode refusal with no image) — **all PASS in 116.076 s**. The v1.2.39 gate was already CI-wired in both jobs; a dedicated v1.2.40 CI step with the three explicit test names was added to both jobs so it no longer hides under the broad `TestPhaseV1242_` pattern. Gate prefix `V1242` was retained to avoid renaming the user's WIP; the collision with the v1.2.42 KOBJ gate is recorded rather than silently changed. Control-doc §4.4 and the v1.3.0 checklist rows were corrected from `proposed` to implemented with gates green locally and PR pending owner review. **Not claimed:** merged status, any compiler behaviour change by the reconciliation itself, or a KIR pin value — `native_kir.kark` changed in the WIP so CI must re-measure, and no value was predicted locally.

Also completed: **v1.2.43 B1 — compile-time evaluation of `const` bindings** (increment continuation; verdict **COMPLETE**; baseline `docs/audit/V1.2.43-CONST-TYPESYSTEM-BASELINE.md`). Both engines fold integer const expressions at compile time: the Go front end through `Generator.constVals`/`foldConstInt` collected before SSA lowering with `globalDeclInit` emitting folded static initializers; the self-hosted kcc through codegen state slot 28, `codegenConstFold` and `emitC11Expr` substitution to `make_int(N)`. Division/modulo deliberately stay with the checked helpers so a zero divisor still reports a runtime diagnostic. Gate `pkg/cli/phase_v1243_const_test.go` (`TestPhaseV1243Const_*`, 4 subtests) with a dedicated CI step in both jobs; exact folded values on both engines, kcc C23 inspection of folded initializers, division-by-zero still checked, CI wiring. Existing `TestPhaseV1226C_` 3/3 PASS; build and vet clean. Merged via PRs #104 (into develop) and #105 (develop -> main, merge `272cc4c`). The whole-tree KIR pin moved from 22746 and was measured by CI (run `47274104516`, Phase 122 job) as **text=22800 verify=22800** (+54), never predicted; both assertion sites re-pinned from that measurement with the historical comment chains preserved.

Also completed: **v1.2.43 B2 — `let mut` syntax + `var` deprecated alias** (increment continuation; verdict **COMPLETE**; baseline `docs/audit/V1.2.43-CONST-TYPESYSTEM-BASELINE.md` §B2). Measured BEFORE coding with a fresh CLI and fresh kcc: `let mut`, `var`, `var mut` and plain `let` are ALREADY accepted by both engines with identical output (`2`), and `const` reassignment is refused by both (Go K002 / kcc K113, both naming "cannot reassign constant"). No parser or checker change was therefore warranted — B2 pins the contract and documents the owner's D-1..D-6 resolutions instead of claiming new syntax. Deprecation *warnings* and plain-`let` immutability enforcement are explicitly deferred, with the reason recorded: kcc's `NODE_VAR_DECL` is also produced by every type-first declaration (`parser.kark:1205`), so a node-type warning would fire on the whole corpus, and a parser-time warning needs a new diagnostic surface on both engines. Gate `pkg/cli/phase_v1243b2_letmut_test.go` (`TestPhaseV1243B2_*`) — exact stdout for all four forms on both engines, the `var` <-> `let mut` alias equivalence, the `const` contrast, the documented policy, and CI wiring; **5 tests PASS 36.426 s**. Dedicated CI step *Run v1.2.43 B2 let-mut/var gate* in both jobs. Docs: new `docs/source/language/mutability.rst` (toctree-wired), `stable-api.rst` declarations row, `feature-matrix.rst` mutable-binding matrix, `SPEC.md` capability row, control-doc §4.4. No `.kark` source changed, so the KIR pin remains **22800**. D-4 (real `Type` values) is the next slice.

Also completed: **v1.2.43 D4 — structured type values in kcc** (increment continuation; verdict **COMPLETE**; baseline `docs/audit/V1.2.43-CONST-TYPESYSTEM-BASELINE.md` §D4). **Measured defect, not inferred:** Go's `check` rejects `float64 x = "hi"` while kcc accepted it (exit 0), because `atypes.kark`'s `primitiveTag` listed `float`/`double`/`f64`/`f32` but omitted the canonical `float64` spelling that Go's `sema.ParseTypeString` recognises. Fixed by adding a structured `[kind, name, elem]` type-value layer to `src/compiler/atypes.kark` (`makeTypeValue`, `typeValueFromSpelling`, `typeValueFromNode`, `typeValuesEqual`, `isTypeValuePrimitive`) and deriving `primitiveTag` from it, so the canonical and alias spellings cannot drift apart again; `annotationMismatch` now uses the structured values directly. `inferType`/`typeDescription` are unchanged (frozen gates depend on their exact tags). **Evidence:** the measured mismatch now exits 3 with `error[K112] line 1: variable 'x' declared as type 'float' but initialized with a string`; gate `pkg/cli/phase_v1243d4_typevalues_test.go` (`TestPhaseV1243D4_*`) pins both-engine accept/reject parity over 11 canonical/alias spellings, kcc's exact diagnostic (both streams — the kcc CLI renders diagnostics on stdout, unlike the Go front end's stderr), the compiler's own source check, determinism and CI wiring. Cheap cases **PASS 141.731s**; the whole-tree self-check case could not complete on this ~4 GB host (both `kcc check src/compiler/main.kark` and a single-file check hung and were terminated — documented host capacity class, not a measured failure), but a direct grep proved no `float64` declarations exist in `src/compiler/*.kark`, so the widened tag recognition cannot newly reject compiler sources; CI owns that case. Docs: `docs/source/language/types.rst`, `feature-matrix.rst`, `SPEC.md`, control doc §4.4, baseline §D4. `atypes.kark` changed, so the whole-tree KIR pin will move — **CI must measure and re-pin; no value predicted locally**. Next: full inference / generics / user-visible `Type` expressions are separate increments.

Also completed: **v1.2.44 slice 1 — `move(x)` in the self-hosted kcc C23 path** (increment continuation; verdict **COMPLETE for this slice**; baseline `docs/audit/V1.2.44-MEMORY-SAFETY-BASELINE.md`). Owner authorized "next work" on 2026-12-04; control doc §4.4 v1.2.44 flipped from `proposed` to `in-progress` for slice 1 only — the rest of the memory/safety theme (Option/Result, `?`, aliasing, deallocation) remains proposed and unauthorized. **Measured defect, not inferred:** with fresh binaries from `main` (`c10aada`), Go ran `let y = move(x); print(y)` → `1` while kcc exited 6 at `gcc link failed`; the generated C contained `Value y = ;x  ;`. `src/compiler/lexer.kark` lexed `move` as `TK_MOVE` and `parser.kark` named the token, but no parser/codegen arm handled it. Fix: `parsePrimary` now consumes `move ( expr )` and returns the operand node itself — the same transparent lowering Go uses at `pkg/codegen/codegen.go:4475` (a compile-time ownership fact, zero runtime cost); no new AST node, builtin or runtime helper. **Verified:** four measured shapes (`1/1/3/9`) now produce exact identical stdout on both engines; kcc's generated C no longer contains an empty initializer or stray `;x` statement; use-after-move and double-move remain Go-rejected / kcc-accepted and are **pinned as a known gap** rather than claimed as parity. Gate `pkg/cli/phase_v1244_move_test.go` (`TestPhaseV1244_*`, 4 tests) with its own CI step in both jobs. Docs: `docs/source/language/memory-model.rst` explicit-move section, `feature-matrix.rst` move matrix, `SPEC.md` capability row, control doc §4.4, baseline. `src/compiler/parser.kark` changed, so the whole-tree KIR pin will move from **22852** — CI must measure and re-pin both assertion sites; no value predicted locally.
Also completed: **v1.3.0 GA Slice 1 - canonical public `kark` command (temporary adapter)** (verdict **COMPLETE for this slice**; baseline `docs/audit/V1.3.0-GA-SLICE1-BASELINE.md`; consolidated workstream baseline `docs/audit/V1.3.0-GA-IMPLEMENTATION-BASELINE.md`). Owner approved the sequenced v1.3.0 GA workstream on 2026-12-06 with REQ-058 reconciled (`kark` canonical; `karkain`/`kcc` aliases preserved) and REQ-059 recorded as local-only WIP outside the clean baseline. S1 builds the public `kark` binary from `cmd/karkain` and installs it beside `karkain` in `scripts/install.ps1`/`install.sh`, with `scripts/verify-install.ps1` checking `kark --version`. Gate `pkg/cli/phase_v130_ga_s1_test.go` (`TestPhaseV130GA_S1_`) with a dedicated CI step in both jobs asserts version identity, exact `check`/`run`/`build`/`test` parity, `karkain` alias, `--engine go`, `KARKAIN_ENGINE` and `KARKAIN_KCC` selection, and a named exit-2 refusal for an unknown engine (no silent fallback). Docs: `stable-api.rst`, `compatibility.rst`, `installation.rst` and the v1.3.0 checklist row. No `.kark` source changed, so the whole-tree KIR pin stays **24799**. S1 does NOT claim toolchain ownership: S2 migrates orchestration into native `.kark` and S3 removes permanent Go/GCC dependencies. PR pending owner review; no merge, tag or release.

Also completed: **v1.3.0 GA S2-A - native `.kark` orchestration for `kark check`** (verdict **COMPLETE for this slice**; baseline `docs/audit/V1.3.0-GA-S2-A-BASELINE.md`). New `src/compiler/kark_cli.kark` implements `karkCheckFile` entirely in Karkain (assembleProject -> tokenize -> parseWithState -> typeCheckProgram -> kirEmit/kirVerify -> diagnostics or `[ok]`), exposed as `kcc kark-check <file>`. `KCCCheckCommand` now invokes that native driver; the Go preflight/staging/trait bridge remain TEMPORARY launcher steps and there is no Go fallback. Gate `pkg/cli/phase_v130_ga_s2_check_test.go` (`TestPhaseV130GA_S2_Check_`) PASS 48.474s: direct native driver on valid, stdlib-import, semantic-error and missing-file inputs; public `kark check` parity with the Go oracle; dedicated CI step in both jobs. A demonstrated pre-existing blocker is recorded: dangling-operator source (`let x = }`) hangs the self-hosted parser (kcc consumed >1500s CPU), so the negative case uses `print(nope)` and direct calls have a 5-minute timeout. Docs: stable-api, compatibility, installation, v1.3.0 checklist. Two gate defects were corrected from measurement (path in `[ok]` line; helper invoked `run` instead of `check`). `src/compiler/*.kark` changed, so CI must measure and re-pin the whole-tree KIR pin; no value predicted locally. S2-B/C/D (run/build/test) remain pending; no merge, tag or release by the assistant.

Also completed: **CI/CD stabilisation - stop unnecessary full workflow runs** (verdict **COMPLETE for this slice**; evidence `docs/audit/CI-CD-STABILISATION.md`). Measured runs #1143 (`47744069300`, branch `v1.3.0-ga-s2b-fix`, commit `b52eaa6`) and #1145 (`47750699641`, branch `v1.3.0-ga-s2b-partial`, commit `1d190d8`) were `workflow_dispatch` events triggered by the assistant's `gh workflow run ci.yml --ref ...` commands, not by an owner click. Root cause: `ci.yml` accepted PRs only on base `main`, so develop-targeted PRs had no checks. Fix: `pull_request` now covers `[main, develop]`; workflow-level `concurrency` supersedes duplicate PR/push validation runs while never cancelling `main` pushes, tags, schedule or intentional dispatch; workflow_dispatch remains. Single measured KIR pin constant `wholeTreeKIRPin = 24833` (CI run `47749054825`) shared by both assertion sites, replacing divergent literals. Gate `TestPhaseCICD_` (`pkg/cli/phase_cicd_workflow_test.go`) with a step in both required jobs: PASS 2.495 s; YAML parses, vet clean. Superseded runs #1143/#1145 cancelled only after their purpose was established; current S2-B verification #1146 left running. No `.kark`, language, KIR, VERSION or release change.

Also completed: **v1.3.0 GA S2-C — native `.kark` build orchestration** (verdict **COMPLETE for the native C-free driver**; baseline `docs/audit/V1.3.0-GA-S2-C-BASELINE.md`). `src/compiler/kark_cli.kark` gained `karkBuildFile(path, target, outPath)` and `src/compiler/main.kark` gained the `kcc kark-build <file> [--target ...] [--output ...]` driver: C-free targets only, named `error[K145]` refusal for `--target c23`, image creation delegated to the existing `buildNativeFile` (no duplication). Gate `pkg/cli/phase_v130_ga_s2c_test.go` (`TestPhaseV130GA_S2C_`) PASS 45.136s: direct native driver selection, Windows PE creation + oracle validation + live execution, Linux ELF validation, target selection, output-path honouring, invalid/missing source refusals, unsupported-target refusal, no Go fallback text, and public build regression. Dedicated CI step *Run v1.3.0 GA S2-C native build gate* in both required jobs. Public default stays on the temporary Go adapter; C23/SQLite/TLS/artifact caching remain Go-owned (S3). KIR pin expected to move — CI must measure, never predicted. No VERSION/SPEC/KAMA change; no tag. `.kark` modified: 2 (`kark_cli.kark`, `main.kark`).

Also completed: **v1.3.0 GA S2-D — native `.kark` test orchestration** (verdict **COMPLETE for the native test driver**; baseline `docs/audit/V1.3.0-GA-S2-D-BASELINE.md`). `src/compiler/kark_cli.kark` gained `karkTestDir(path, filter)` and `src/compiler/main.kark` gained the `kcc kark-test <path> [filter]` driver; `runTests` now returns the failure count (additive, `kcc test` unchanged). Provenance makes native selection observable; `[kark-exit] 4/0` maps the verdict for the temporary launcher; a missing `.kark` file is refused by name with `error[K145]`. Gate `pkg/cli/phase_v130_ga_s2d_test.go` (`TestPhaseV130GA_S2D_`) PASS 88.354s with a dedicated CI step in both jobs. Public `kark test` stays on the temporary Go adapter; gcc C23 compilation inside `compileRunDriver` and launcher exit mapping remain (S3). KIR pin expected to move — CI must measure, never predicted. No VERSION/SPEC/KAMA change, no tag. `.kark` modified: 2 (`kark_cli.kark`, `main.kark`).

Also completed: **v1.3.0 GA S3 step 1 — baseline and blocker inventory** (verdict **BASELINE ONLY, no code change**; evidence `docs/audit/V1.3.0-GA-S3-BASELINE.md`). Measured with failing `go`/`gcc` shims prepended to PATH (MinGW retained after shims for DLL loading) and full argument logging: `kark check`, supported `kark run` and `kark build --target native-*` already need neither tool; `kark test` needs gcc (4 invocations), stdlib `run` needs gcc + TLS flags (exit 6), stale-kcc rebuild needs gcc, and a missing root `karkain.exe` needs `go build`. 13 blockers catalogued; root cause of the build/test gaps is that the `.kark` driver has no extra-source/link-flag model. Seven minimal ordered slices S3a-S3g proposed, NOT authorized; S3e (TYPE-FOUNDATION D-1..D-6) is an owner decision. No code, gate, CI, KIR pin, VERSION or release change; source timestamps restored after measurement.

Also completed: **v1.3.0 GA S3b — native extra-source and link-flag model** (verdict **COMPLETE for the model**; baseline `docs/audit/V1.3.0-GA-S3B-BASELINE.md`). `src/compiler/kark_cli.kark` gained `natLinkCommand` plus platform/TLS/SQLite-source helpers; `src/compiler/main.kark` uses it in both C23 link paths (`natRunC23`, `compileRunDriver`), removing the hard-coded flag branches and blind retry. Missing extra source is a named `error[K145]` refusal with no image. Gate `TestPhaseV130GA_S3B_` PASS 50.277s: failing go/gcc shims with a C23 positive control prove the native build invokes neither tool; link lines verified for plain/TLS/SQLite; forwarding shim proves real links still work. Regressions: S2 gates 105.221s, Phase96 224.219s, TLS 51.159s, SQLite 136.193s, all PASS. KIR pin expected to move — CI must measure. No VERSION/SPEC/KAMA change, no tag, no S3c. `.kark` modified: 2.

Also completed: **v1.3.0 GA S3c — stdout byte fidelity + full stdlib corpus parity** (verdict **COMPLETE**; baseline `docs/audit/V1.3.0-GA-S3C-BASELINE.md`). Measured raw bytes: the native `.kark` driver is byte-identical to the Go engine on all 9 frozen stdlib examples; the historical missing-blank-line defect (CI 47744069300) lived in the CLI adapter, which S2-B reverted, so no source fix was manufactured. Gate `pkg/cli/phase_v130_ga_s3c_test.go` (`TestPhaseV130GA_S3C_`) PASS 174.429s: raw-byte comparison with the `[kark-exit] 0` protocol asserted explicitly (line endings preserved), `beta\n\n1` blank-line pin, public check/run regression, CI wiring. No `.kark` change: KIR pin stays 24904. No VERSION/SPEC/KAMA change, no tag, no S3d.

Also completed: **CI corrective — Phase 146 outer timeout budget** (against the frozen S3/CI baseline; evidence `docs/audit/CI-CD-STABILISATION.md` §6). Develop push run #1166 (tip `a05afbf`) failed `Run Phase 146 generics gate`: Go's default 10m package timeout fired while `TestPhase146D_Closeout/SelfCheck` was inside its own 600s `karkain check src/compiler/main.kark` child — identical budgets, so the outer alarm wins on a slower runner. The same source passed PR CI #1165 24 minutes earlier; harness budget defect, not a compiler regression. Fix: `-timeout 30m` on that one step; the gate's own 600s child timeout is unchanged and a genuinely slow self-check still fails. `TestPhaseCICD_HeavySelfCheckHasOuterBudget` pins the budget; `TestPhaseCICD_` PASS 1.327s; YAML parses. No gate skipped, removed or weakened; no KIR pin, VERSION or release change.

Also completed: **v1.3.0 GA S3d-1 — NAT-STDLIB branch retirement and gap measurement** (verdict **BASELINE ONLY**; evidence `docs/audit/V1.3.0-GA-S3D-BASELINE.md`). Measured: both branches diverged at `b5dcd7f`, 469 commits behind develop, with 8/14 merge conflicts including the core `src/compiler/native_value.kark` (10602 lines now vs 8483/9811 then); their NAT-CALL/string-slice/index/trim features are already gated on develop. Retirement is the evidence-based choice; branches retained for audit. A fresh probe showed a genuine `import std.string` program via direct `kcc kark-run` uses the C23 gcc path, while the C-free native CLI path refuses all but six shimmed wrappers by name with empty go/gcc shim log. Full no-C `stdlib_v2` is a multi-slice effort and is NOT claimed. No `.kark` change, KIR pin stays 24904, no VERSION/SPEC/KAMA change, no tag.

Also recorded: **v1.3.0 GA S3d-2 — native string helpers (PARTIAL, owner review; evidence `docs/audit/V1.3.0-GA-S3D2-BASELINE.md`)**. Measured: concat works C-free through the public native target with an empty go/gcc/clang/cl shim log; C23 positive control fires the shims and exits 6. `str_to_upper` is refused by name; public-CLI string equality produced no image. Added gate `TestPhaseV130GA_S3D2_` (PASS 73.538s, mutation FAIL then restored PASS 64.027s) and CI step in both jobs. No .kark change, KIR pin stays 24904. Condition 2 remains UNMET; uppercase needs its own authorized helper slice with arena-size proof, helper emission, call lowering and kind inference.

Also recorded: **v1.3.0 GA S3d-2C — CLI-level string equality** (verdict COMPLETE locally, uncommitted; evidence `docs/audit/V1.3.0-GA-S3D2C-BASELINE.md`). Measured: equality works through the public native CLI with the accepted integer-print source form and an empty go/gcc/clang/cl shim log; the earlier failure was `print("yes")` inside a branch, a separate boundary pinned by name. Added `TestPhaseV130GA_S3D2C_` (8 equality cases with reference parity, C-free proof, positive control; PASS 122.210s; mutation FAIL then restored PASS 74.543s) and CI step in both jobs. No `.kark` change; KIR pin stays 25052. Condition 2 remains UNMET: genuine C-free stdlib_v2 acceptance is still open. No commit, push, PR, tag or VERSION change.

Also completed: **v1.3.0 GA S3d-2D — genuine C-free stdlib_v2 acceptance** (verdict IMPLEMENTED; evidence `docs/audit/V1.3.0-GA-S3D2D-BASELINE.md`). Added `examples/stdlib_v2_native/main.kark` (also fixes the stale v1.2.9 gate path), `TestPhaseV130GA_S3D2D_` and CI step in both jobs. Multi-module program executes natively with empty go/gcc/clang/cl shim log and matches the Go reference byte-for-byte; C23 positive control fires the shims. Gate PASS 37.208s before and 79.343s after example realignment; mutation verified; combined S3D2D_|V129_ PASS 79.343s. No .kark change, KIR pin stays 25052. Condition 2 remains PARTIAL: full stdlib_v2 corpus is not native yet. No VERSION/tag/release change.
Also completed: **v1.3.0 item 9 - Deque[T] / Set[T]** (verdict IMPLEMENTED locally, PR pending; evidence docs/audit/V1.3.0-GENERICS-COLLECTIONS-BASELINE.md). Added persistent Deque/Set to stdlib/generics/generics.kark and examples/generics/06_deque_set.kark; gate TestPhaseV130_GenericCollections_ proves both-engine exact output (2/1/1/2/2/true/false/1) and the explicit-type-argument refusal, PASS 89.170s, mutation FAIL then restored PASS 48.340s; existing generics gates PASS 64.009s. Grammar correction: generic functions require func name[T](...); missing type args refused K002/K115. KIR pin expected to move, CI must measure; VERSION/tag/release unchanged.

Also corrected: **v1.3.0 generics collections KIR pin** — PR #168 CI run 48092914626 proved the whole-tree KIR pin remains 25052 because it covers src/compiler/*.kark, not stdlib/generics.kark. No re-pin was needed.
Also completed: **v1.2.x NAT-NET native networking qualification** (verdict IMPLEMENTED locally, PR pending; evidence docs/audit/V1.2-NATNET-BASELINE.md). Added pure .kark stdlib/netaddr/netaddr.kark (int port validator C-free on both engines; string IPv4/host validators C23 on kcc and Go-native), examples/netaddr/01_validate.kark, gate TestPhaseNATNetAddr_ (exact C23/native goldens, kcc-native by-name refusal, frozen socket refusal re-proven, PATH-shim independence) PASS 94.942s with TestPhaseV1245E_|TestPhaseV1210_, NAT-QUAL gate PASS 83.870s. Four grammar defects found and fixed in the module: generic funcs require func name[T](...); kcc || does not short-circuit; Go native rejects || in conditions; final IPv4 octet needed <=255 validation. Frozen v1.2.10 socket-refusal decision NOT weakened; no new Go/C dependency; VERSION 1.2.0; no tag/release; KIR unchanged (no src/compiler/*.kark change).

Also completed: **v1.2.x KAMA runtime verification** (verdict PARTIAL — real RC/arena runtime on C23 both engines, analysis-only planners, native refuses by name; evidence docs/audit/V1.2-KAMA-RUNTIME-BASELINE.md). Added stdlib/kama/kama.kark (11 pure-.kark wrappers) and examples/kama/01_runtime.kark; gate TestPhaseKAMARuntime_ PASS 51.688s with exact 16-line C23 stdout on both engines, native K145 refusal/no image, alloc(int,n) 42 regression, wrong-arity rejection and planner-emits-no-artifact; mutation failed both goldens and restored byte-identically. Corrected stale `alloc int[n]` claims with explicit correction sections, not by rewriting history. No src/compiler change, KIR pin unaffected; VERSION 1.2.0, no tag/release.

Also completed: **v1.2.x NAT-KAMA native memory foundation** (verdict IMPLEMENTED locally with bounded native surface; evidence docs/audit/V1.2-NATIVE-KAMA-BASELINE.md). Added native RC/arena lowering in src/compiler/native_value.kark (.kark policy over the loader-mapped writable image segment), examples/kama/02_native_runtime.kark, TestPhaseNativeKAMA_ (native exact bytes with empty go/gcc shim logs, C23 parity on both engines, repeated lifecycle, five K145 refusal cases, Go-native boundary) PASS 47.468s; mutation rc_retain inc->dec failed the exact-byte gate and was restored byte-identically; combined with existing KAMA/NAT-QUAL/Runtime gates PASS 88.836s. std.kama parameterised wrappers remain C23-only on native; Go native refuses rc_*; no OS free, tracing GC or cycle collector. src/compiler changed so CI must measure the KIR pin; VERSION 1.2.0, no tag/release.

Also completed: **v1.2.x native std.kama wrappers** (verdict IMPLEMENTED locally; evidence docs/audit/V1.2-NATIVE-STDKAMA-BASELINE.md). Runtime arena size validation, runtime 16-byte alignment, int-user-call dispatch in let/print position and null RC guards in src/compiler/native_value.kark make the shipped std.kama wrappers execute on the C-free native target with exact C23 parity and empty tool shims (TestPhaseKAMARuntime_NativeBoundary). Gates PASS 78.516s and the full KAMA/native family PASS 249.748s; rc_get null-guard mutation failed the native gate and was restored byte-identically. Go native still refuses; no cycle collector or tracing GC. CI must measure KIR pin; VERSION 1.2.0, no tag/release.

Also completed: **v1.2.x native stdlib_v2 foundation** (verdict PARTIAL - feasible collection subset implemented, full corpus blocked; evidence docs/audit/V1.2-NATIVE-STDLIB-V2-BASELINE.md). Inline native lowering of array_max/array_sum/array_contains over frame arrays, bool literals and reachability filtering make examples/stdlib_v2_native/collections.kark execute C-free with exact stdout 9/26/1/0 and empty tool shims. TestPhaseV12StdlibV2_ PASS 57.849s; accumulator mutation failed the gate and was restored byte-identically. Full stdlib_v2 corpus blocked by nested string transforms faulting the native string emitter; no image written. CI must measure KIR pin; VERSION 1.2.0, no tag/release.


**SUPERSEDED-IN-PART (governance migration, authoritative policy `docs/audit/KARKAIN-GIT-CICD-GOVERNANCE.md`):** automatic promotion is retired; promotion from `develop` to `main` is now strictly owner-controlled by promotion PR. Historical record retained for audit continuity: Also recorded: **automatic develop-to-main promotion rule** (owner instruction 2026-12-09; evidence docs/audit/AUTO-PROMOTION-RULE.md). Ajit Kumar merges into develop; a successful CI/CD run on that develop commit now fast-forwards main automatically via .github/workflows/promotion.yml, with no new commit/tag/release and a hard non-fast-forward guard. The former manual/PR-only rule is superseded; dated text remains for audit continuity. Gate TestPhasePromotion_ wired in both CI jobs. No version or release change.

Also completed: **v1.2.x nested string transforms** (verdict IMPLEMENTED locally, PR pending; evidence docs/audit/V1.2-NESTED-STRING-XFORM-BASELINE.md). str_to_upper(str_trim(x)) now lowers on the C-free native target with exact C23 parity and empty tool shims; TestPhaseV12NestedXform_ PASS 53.164s, mutation disabling the nested CALL arm reproduced the original compiler crash and was restored byte-identically. Full stdlib_v2 corpus remains refused by str_split (K145), pinned by a boundary test. CI must measure the KIR pin; VERSION 1.2.0, no tag/release.

Also completed: **v1.2.x native string arrays from str_split** (verdict PARTIAL - literal-input subset; evidence docs/audit/V1.2-NATIVE-STRING-ARRAY-BASELINE.md). Native-only KindStringArray plus compile-time segment table gives exact C-free execution of string_split.kark with empty tool shims and C23 parity; TestPhaseV12StringArray_ PASS 57.402s, emitter-count mutation failed and was restored byte-identically. Full stdlib_v2 still refused because str_split input is a runtime hex_decode call; pinned by a boundary test. CI must measure the KIR pin; VERSION 1.2.0, no tag/release.

Also completed: **NAT-DIV-RUNTIME - checked runtime-divisor integer `/` and `%` on kcc native targets** (increment continuation; number unassigned by the owner; verdict **COMPLETE for the covered subset**; record `docs/audit/NAT-DIV-RUNTIME-BASELINE.md`). Before this slice the self-hosted native driver refused every non-literal divisor by name ("division by a non-literal is not lowered ... the runtime diagnostic is unavailable", `native_value.kark`). The reason was real -- `idiv` faults on a zero divisor with no source location -- but since NAT-RODATA/D5/D8 the Phase-100 native reporter exists, so a guarded division can report the same diagnostic the C23 backend does. Design: the dividend stays in RAX and the divisor in RCX; `test rcx,rcx; jz zero`; `cmp rcx,-1` then either `neg rax` + `jo overflow` (for `/`) or `xor rax,rax` (for `%`, because `x % -1` is 0 for every x), else `cqo; idiv rcx` (with `mov rax,rdx` for `%`). The zero and overflow blocks call `karkain_runtime_error` with the same argument convention as the array-bounds path (`natDivReporter`), so no new helper or error code exists. `INT64_MIN / -1` is REPORTED as `integer division overflow` rather than silently wrapped (overflow policy is owner decision E-07); the C23 route is C undefined behaviour and traps on x86, so the native route is the defined one -- the single deliberate deviation, documented. `INT64_MIN % -1` is 0. A LITERAL divisor keeps the exact frozen sequence, so no previously shipped byte moved. Three diagnostics are interned at the END of the rodata section only when the program has a runtime divisor, and their offsets are read back OUT of `natRodataSection`'s offset array (the NAT-RODATA rule). The detector (`natExprHasDynDiv`/`natStmtHasDynDiv`/`natNativeProgramUsesDynDiv`) deliberately over-approximates: over-detection appends unused strings, under-detection would call an unmarked reporter label. Emitter state grew additively 21 -> 24 slots; `natJo` is new (mask selector 76, appended). Evidence: gate `TestPhaseNATDivRuntime_` PASS (`ok karkain/pkg/cli 75.436s`, 8 tests) with EXECUTED host-native goldens measured from real runs (never hand-computed), a behavioural differential against the C23 backend (native == C23 on all 17 defined rows), zero-divisor faults (exit 1, no value), minimum-integer handling, literal-divisor regression, all three containers validated by the ORACLE's own parsers (PE executed on Windows; ELF and Mach-O structural only on this host), determinism and non-vacuity; the CI native arithmetic check still prints `3 2 -2 1 0 1`; `TestPhaseD2_` byte identity and the frozen 151A corpora PASS (20.6 s); `pkg/native` 43.5 s, `pkg/parser`, `pkg/lexer` and `pkg/sema` green; `go vet` and `gofmt` clean; `ci.yml` parses and carries the new step. The KCC whole-tree self-check produced NO VERDICT on this host (terminated after 55+ min at 100% CPU with 165 MiB free -- the documented slow/unreliable whole-tree class), and the whole-tree KIR pin is therefore NOT predicted: CI must measure it and it is re-pinned only from that measurement. Not claimed: Windows stderr diagnostic text (the `GetStdHandle` limitation leaves it empty; exit status is the observable there), ELF/Mach-O EXECUTION from this host, or any change to the open overflow policy.
Also completed: **KPack v1.3.0 GA architecture baseline** (owner directive 2026-12-12; verdict **BASELINE COMPLETE - nothing implemented**; record `docs/audit/KPACK-GA-BASELINE.md`). Audited at `origin/develop` `44ce2ee` (PR #198 merged): the package manager is `pkg/pm` in Go (19 files; resolver, semver, lockfile, flow, registry client, local registry, integrity, git, workspace, cache, auth, audit) surfaced by `cmd/karkain/main.go:186-1174`; kcc owns only the READ-ONLY slices -- `pkg deps [--tree|--outdated]`, `pkg list`, `tree` and dependency ASSEMBLY -- and every command that mutates state, fetches, publishes or authenticates is Go-only. There is **no kpack anywhere in the tree** (zero repository matches). Honest gaps recorded rather than assumed: `login` is a local stub that never contacts a registry (`auth.go:70-86`); `audit` and `verify --signatures` are explicit exit-5 refusals; the `||` constraint alternative is split and then AND-ed so it can never match (`semver.go:284-322`); two different package-name rules exist; the manifest parser is a line-oriented TOML subset. **The hard blocker for a native .kark KPack is measured**: the C-free native driver refuses `getArgs`, `readFile`, `openFile`, `listFiles`, `system`, env and process builtins by name, and lowers only `os_file_write` (Linux/macOS; refused on Windows), so a native .kark program can neither read its arguments, a manifest, a lockfile or a directory listing nor spawn a process. The baseline therefore orders **KP-0 (native OS surface)** before KP-1 (standalone executable), KP-2/KP-3 (manifest/lock and resolver in .kark against the Go oracle), KP-4 (cache/integrity/offline), KP-5 (install/update/remove), KP-6 (registry client protocol, separate from a registry service), KP-7 (`kpack install karkain` + clean-machine gates), KP-8 (self-distribution), KP-9 (PM ownership transfer, oracle demoted not deleted), KP-10 (docs/GA), and defines twelve executable acceptance gates. The architecture keeps `kark` and `kpack` as independent standalone executables; the registry PROTOCOL is in scope while operating a registry SERVICE stays a separate owner decision. **Mandatory Go/C production dependency: YES today** -- stage-1 is the Go front end, gcc links every bootstrap stage, and the C23 path needs a C compiler; the proposed END-USER architecture is Go/C-free (prebuilt native binaries), but the project's own seed-production chain (condition 9 / increment 154) remains open and is not declared closed here. The v1.3.0 checklist records the directive as a scope amendment (§2.5) and marks the contradictory scope-freeze rows superseded-in-part rather than rewriting them; the control document gains a KPACK track (§4.5). `VERSION` stays 1.2.0, no tag or release.
Also completed: **KP-0 first implementation slice - native file write (Group C)** (owner directive 2026-12-13; increment number unassigned; verdict **COMPLETE for the slice**; record `docs/audit/KP0-FSWRITE-BASELINE.md`). `writeFile(path, data)` is now lowered by the kcc native driver on all three targets and `os_file_write` gained its Windows lowering. Windows goes through kernel32 `CreateFileA` -> `WriteFile` -> `CloseHandle`, POSIX through `openat` -> `write` -> `close`; the Win64 call sites use 56/40-byte stack adjustments because a Karkain body sits at rsp%16==8. The PE import set is CONDITIONAL on a program-wide file-write flag (emitter slot 24, detected with the existing deep `natAstStmtsHasCall` walk over main and every callee), so every existing Windows image keeps the exact three-import layout: `TestPhase151C3_` (PE container differential) and `TestPhase151A5_RegressionOraclePEUnchanged` (zero drift) both PASS. Two real defects were found by the gate and fixed: native strings are NOT NUL-terminated (`natRodataSection` concatenates bytes), so `openat`/`CreateFileA` read past the path -- measured as a file literally named `pppppppp` -- fixed with a bounded NUL-terminated copy (`natCopyPathZ`); and `natStoreMem8` emits no REX prefix, so storing from R8 silently wrote AL -- fixed by staging in RAX. The pre-existing POSIX `os_file_write` had the same latent path defect and no gate at all. KD-08 was followed as recommended (known imports only, no `LoadLibraryA`/`GetProcAddress`); KD-01..07 were untouched by the slice. Evidence: `TestPhaseKP0_` PASS 30.688 s (executed host PE goldens with exact file bytes, C23 differential, failure path, all three containers validated by the oracle parsers, determinism/non-vacuity, gcc/go shim independence with a firing positive control, CI wiring), native arithmetic exact `3 2 -2 1 0 1`, `pkg/native` PASS 44.242 s, gofmt/vet clean. KIR pin NOT predicted: CI must measure it. Not claimed: NUL parity with C23's `fputs`, write-failure reporting after a successful open, paths over 240 bytes, ELF/Mach-O execution from this host.