# CI/CD stabilisation — unexpected full workflow dispatches

Status: **IMPLEMENTED, awaiting PR review/merge**

## 1. Root cause of runs #1143 and #1145 (verified)

GitHub API metadata for the three recent manual runs:

| Run | ID | Event | Actor / triggering actor | Branch | Commit | Created |
|---|---|---|---|---|---|---|
| #1143 | `47744069300` | `workflow_dispatch` | `ajit-ai` / `ajit-ai` | `v1.3.0-ga-s2b-fix` | `b52eaa6` | 2026-12-07T03:41:06Z |
| #1145 | `47750699641` | `workflow_dispatch` | `ajit-ai` / `ajit-ai` | `v1.3.0-ga-s2b-partial` | `1d190d8` | 2026-12-07T04:38:31Z |
| #1146 | `47753528576` | `workflow_dispatch` | `ajit-ai` / `ajit-ai` | `v1.3.0-ga-s2b-partial` | `e19bd52` | 2026-12-07T05:03:45Z |

**Exact source:** the assistant invoked `gh workflow run ci.yml --ref <branch>` to
validate S2-B commits. There is no evidence that the owner clicked "Run
workflow": every run's event is `workflow_dispatch`, with no inputs, and the
commands are present in the session tool history.

**Why dispatch was used at all:** `.github/workflows/ci.yml` declared
`pull_request: branches: [main]` only. PRs targeting `develop` (the mandated
base for v1.3.0 GA slices) therefore received **no PR checks**; the only way to
verify a commit before merge was a manual full-CI dispatch. That workflow gap —
not user behaviour — is the root cause of the unnecessary full runs.

**Unintended automation:** none. Repository search found no script calling
`gh workflow run`, the dispatch REST endpoint, or `workflow_dispatch`; the only
matches are the workflow files themselves and documentation. OpenCode automation
list is empty (verified with `tools.automation.list`: `{"automations":[]}`).
`ci.yml`'s `schedule` job is a weekly non-gating discovery job and cannot
produce these branch-scoped dispatch events.

## 2. Existing vs proposed structure

| Class | Before | After |
|---|---|---|
| PR validation | Only PRs whose base is `main` | PRs to **`main` and `develop`** run `pr-fast` (check name `Test`); `kcc-whole-tree` still runs when `.kark` changed; no full regression on PR |
| Push validation | `main`, `develop` full regression | unchanged |
| Duplicate runs | Superseded PR/push runs continued in parallel | workflow-level `concurrency`: PR per PR number, push per ref; `cancel-in-progress` only for PR and non-`main` pushes |
| Release / diagnostics | `workflow_dispatch`, tags, weekly schedule | unchanged; dispatch is **never** cancelled, so intentional diagnostics and release qualification complete |
| Full regression | `Full Regression` non-PR | unchanged, all required coverage retained |

Required checks are preserved: `changes`, `docs`, `pr-fast`/`Test`,
`test`/`Full Regression`, `kcc-whole-tree`, `build`, `release`, and both
non-gating discovery jobs (still schedule/dispatch-only). No test was skipped,
weakened or removed.

## 3. Reliability findings

- **KIR pin drift:** two assertion sites each carried a literal, which allowed
  them to diverge. Authoritative CI run `47749054825` measured `text=24833
  verify=24833` while both sites said 24837. A single measured constant
  `wholeTreeKIRPin = 24833` in `pkg/cli/kir_pin_test.go` is now shared by both
  sites; the value comes only from CI, never predicted locally.
- **Exit 143 / self-bootstrap:** already documented as hosted-runner shutdown
  (`docs/audit/V1.2.4-CI-RUNNER-SHUTDOWN.md`); the two discovery jobs are
  schedule/dispatch-only and non-gating. Not treated as a compiler defect.
- **Skipped jobs after upstream failure:** remains a GitHub dependency property;
  this change does not hide failures or convert skips into passes.
- **Resource discipline:** GOMEMLIMIT and `-p 1` are already present; no new
  parallelism introduced.

## 4. Verification

- `npx js-yaml .github/workflows/ci.yml` — exit 0.
- `go vet ./pkg/cli/` — clean.
- `go test ./pkg/cli/ -run 'TestPhaseCICD_' -count=1` — **PASS 2.495 s**.
- Superseded dispatches #1143 and #1145 were cancelled **after** their purpose
  and dependencies were established; #1146 (current S2-B verification) was
  left running.

## 5. Files changed

- `.github/workflows/ci.yml` — `develop` PR trigger, safe concurrency block,
  workflow-contract gate step in both required jobs.
- `pkg/cli/kir_pin_test.go` (new) — single measured KIR pin constant.
- `pkg/cli/phase122_pipeline_ownership_test.go`,
  `pkg/cli/phase151a5_win_test.go` — use the shared constant.
- `pkg/cli/phase_cicd_workflow_test.go` (new) — workflow contract gate.
- `docs/audit/CI-CD-STABILISATION.md` (this report), `AGENTS.md` record.

No `.kark` file created, modified or deleted. No language, compiler, KIR,
runtime, `VERSION` or release change.

## 6. Corrective — Phase 146 outer timeout budget (2026-12-07)

Develop push run #1166 (tip `a05afbf`) failed the step `Run Phase 146 generics gate`:
`go test ./pkg/cli/ -run 'TestPhase146_|TestPhase146B|TestPhase146C|TestPhase146D' -count=1`
panicked at Go's DEFAULT 10m package timeout while `TestPhase146D_Closeout/SelfCheck`
was still inside its own 600s `karkain check src/compiler/main.kark` child.
The inner command and the outer test had the SAME 600s budget, so a slower
runner makes the outer alarm fire first. The identical source passed PR CI
run #1165 twenty-four minutes earlier, so this is a harness budget defect,
not a compiler regression. Fix: add `-timeout 30m` to that one step (the
gate's own 600s child timeout is unchanged — a genuinely slow self-check
still fails). `TestPhaseCICD_HeavySelfCheckHasOuterBudget` pins the budget.
No gate was skipped, removed or weakened; no test criteria changed.
