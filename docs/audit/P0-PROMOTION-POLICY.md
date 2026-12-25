> **SUPERSEDED (2026-12-25).** Automatic promotion is retired under
> `docs/audit/KARKAIN-GIT-CICD-GOVERNANCE.md`; historical record retained.

# P0 — mandatory develop-to-main promotion policy

Status: **IMPLEMENTED locally; P0 workflow blocker remains until owner merges
the two PRs and a real promotion succeeds**. 2026-12-10.

## 1. Start-of-task check (mandatory)
At task start the live state was:
- `develop` = `a6c0ee1` (10 commits ahead of `main`)
- `main` = `7a1e5b0`
- `VERSION` = `1.2.0`

Successful develop CI commits not contained in `main`:
- CI #1242, develop `a6c0ee1`, `success`:
  https://github.com/ajit-ai/Karkain/actions/runs/48504683819
- CI #1235, develop `263de4c`, `success`:
  https://github.com/ajit-ai/Karkain/actions/runs/48488112949
- CI #1230, develop `49584f2`, `success`:
  https://github.com/ajit-ai/Karkain/actions/runs/48465619669
- CI #1228, develop `0a1a6ea`, `success`:
  https://github.com/ajit-ai/Karkain/actions/runs/48329395956

Automatic Promotion run #9 for the successful develop CI above completed
`failure` with job `Fast-forward main to the green develop commit`:
https://github.com/ajit-ai/Karkain/actions/runs/48511071604

This is a **P0 repository workflow blocker**, not a deferred item.

## 2. Root cause
`.github/workflows/promotion.yml` on `main` is the original fast-forward
implementation. `main` contains the PR #175 promotion merge commit, which is
not an ancestor of `develop`, so the old guard refuses. `develop` already has
the history-preserving merge implementation, but GitHub resolves
`workflow_run` workflows from the default branch, so the corrected workflow
cannot run until it is installed on `main`.

## 3. Implementation in this PR
- `AGENTS.md`: removed the contradictory "separate, owner-controlled manual
  PR" instruction; automatic promotion after successful post-merge develop CI
  is the only normal process. Added the mandatory OpenCode post-merge
  verification procedure (wait for develop CI, verify Automatic Promotion for
  the exact commit, verify main contains it, record both SHAs and workflow
  URL, classify P0 on failure, start-of-task unpromoted-commit check).
- `.github/workflows/promotion.yml`: success-only trigger; exact
  `github.event.workflow_run.head_sha` targeting; history-preserving merge
  into `main`; explicit no-force-push; hard failure on merge conflict or when
  the promoted commit is not contained in the merge result; owner email
  `ajitjava2@gmail.com`.
- `pkg/cli/phase_promotion_test.go`: 6 tests pinning trigger, exact commit,
  history-safe/no-force, failure handling, AGENTS procedure, and CI wiring.
- `docs/audit/AUTO-PROMOTION-RULE.md`: reconciled.

## 4. Owner steps still required for completion
1. Merge the companion one-time bootstrap PR from this feature branch into
   `main` (installs the corrected workflow on the default branch).
2. Merge the feature PR into `develop`.
3. Wait for the green `CI/CD` push run on the merged develop commit and verify
   `Automatic Promotion` succeeds for that same commit and that `main`
   contains it.
4. Record both SHAs and the promotion workflow URL in the increment evidence.

No PR is merged by OpenCode. No `VERSION`, tag, release or GA declaration.

## 5. Accounting
- `.kark` created/modified/deleted: **0**.
- Tests modified: `pkg/cli/phase_promotion_test.go` (**1**).
- Docs: `AGENTS.md`, this baseline, `AUTO-PROMOTION-RULE.md`,
  `KARKAIN-IMPLEMENTATION-CONTROL.md` (**4**).
- CI workflow modified: `.github/workflows/promotion.yml` (**1**); gate already
  wired in `ci.yml` (unchanged).
