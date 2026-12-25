# Karkain — Official Git & CI/CD Governance Policy

**Status:** Authoritative engineering policy
**Applies to:** All Karkain repositories and contributors
**Release target:** v1.3.0 GA
**Effective:** Immediately upon implementation (supersedes automatic promotion)

## 1. Core principles

1. `main` is the stable, release-ready branch.
2. `develop` is the integration branch.
3. All development work must use isolated feature or fix branches.
4. Every change must be submitted through a Pull Request.
5. CI validates code; it does not authorize merges.
6. Only the repository owner explicitly authorizes promotion from `develop` to `main`.
7. No automatic merge or promotion is permitted.
8. No release or version bump without explicit owner approval.

## 2. Branch strategy

| Branch | Purpose | Direct commits |
|---|---|---|
| `main` | Stable, production/release-ready code | Prohibited |
| `develop` | Integration of approved development work | Prohibited |
| `feature/*` | New functionality | Allowed |
| `fix/*` | Defect corrections | Allowed |
| `hotfix/*` | Critical production corrections | Allowed |
| `release/*` | Release preparation and qualification | Allowed |

Feature, fix and hotfix branches must be based on the appropriate current integration branch. Normal development targets `develop`. Hotfixes targeting `main` require explicit owner authorization and must subsequently be integrated back into `develop`.

## 3. Pull Request policy

Every change must follow:

`Feature branch → Pull Request → CI validation → Review → Owner-authorized merge`

Requirements: PRs must have a clear scope and description; each PR should address one logical task; tests must accompany implementation changes; documentation and examples must be updated when relevant; no unrelated refactoring or feature expansion; no self-declared completion without test evidence; obsolete or superseded PRs must be closed rather than merged; PRs must be rebased or updated safely when their base branch changes, never restoring obsolete source or stale compiler pins.

## 4. CI requirements

### 4.1 Pull Request CI
Every PR targeting `develop` or `main` must pass all applicable required checks: formatting and static validation; Go/bootstrap build checks where applicable; native compiler self-check; compiler and language regression tests; native CLI tests (`kark check`, `kark run`, `kark build`, `kark test`); native executable generation and execution; standard-library tests; cross-platform build compatibility; documentation validation; existing regression and governance tests.

### 4.2 Develop push CI
Every merge into `develop` must trigger the full integration workflow: full regression suite; required architecture build matrix; native executable validation; native compiler whole-tree self-check; standard-library and portability gates; documentation checks; relevant bootstrap and toolchain checks. Informational and non-gating jobs must be clearly identified and never presented as mandatory passing checks.

### 4.3 Cross-platform qualification
Build and runtime support must be reported separately. A successful cross-platform build does not establish native runtime support. Report Windows, Linux and macOS execution evidence independently. A skipped platform test is not a passed platform test.

## 5. GitHub branch protection

Configure GitHub rulesets or branch protection for both `main` and `develop`.

### `main`
Require Pull Requests; require all designated mandatory CI checks; require at least one approval by the repository owner; dismiss stale approvals after new commits; require conversation resolution; block force pushes; block branch deletion; restrict bypass privileges to the repository owner; no direct pushes by normal contributors or automation.

### `develop`
Require Pull Requests; require all designated mandatory PR checks; block force pushes; block branch deletion; require conversation resolution; no direct pushes by normal contributors or automation.

The repository owner retains administrative authority, but must follow the same review and validation process for ordinary changes.

## 6. Promotion from develop to main

Promotion is strictly owner-controlled. The mandatory process is:

1. Complete implementation on feature branches.
2. Merge approved PRs into `develop`.
3. Wait for the full CI/CD push workflow to finish successfully.
4. Verify the exact `develop` commit SHA and CI run.
5. Prepare a promotion PR from `develop` to `main`.
6. Review the complete promotion diff.
7. Verify that no unrelated or unapproved changes are included.
8. Obtain explicit repository-owner approval.
9. Merge the promotion PR.
10. Verify the resulting `main` SHA and CI status.

**CI success is necessary but never sufficient authorization to promote.**

No workflow, GitHub Action, bot, token or OpenCode agent may independently merge `develop` into `main`.

## 7. Release policy

A release is a separate owner-authorized operation. Before v1.3.0 GA: all mandatory GA checklist items must be complete; required tests must pass; supported-platform claims must have evidence; bootstrap independence claims must have evidence; release artifacts must be reproducible and validated; known release-blocking defects must be resolved; documentation and examples must reflect actual functionality.

Only after explicit owner approval may OpenCode prepare the release PR, update the version, create the release tag, or publish release artifacts. Never bump versions merely to indicate progress.

## 8. OpenCode operational restrictions

OpenCode must: inspect `AGENTS.md` and repository governance instructions at the beginning of every task; check branch status, current HEAD, open PRs and CI status before making changes; preserve existing work and uncommitted changes; use isolated feature branches; never work directly on `main` or `develop`; never use destructive commands such as `git reset --hard`, `git clean`, force-push, or unrequested stash/overwrite operations; never merge a PR without explicit owner authorization; never close a PR without verifying that it is superseded, abandoned or explicitly authorized for closure; never claim CI success without inspecting the actual workflow result; never claim full cross-platform support from build-only evidence; report blockers honestly and distinguish verified facts from assumptions.

OpenCode may create branches, implement changes, run tests, push feature branches and open PRs. It must stop before merging.

## 9. Mandatory task completion report

Every completed task must report: repository and branch; starting and ending commit SHA; files changed; implementation summary; tests executed and their actual results; CI workflow URL and conclusions; PR number and status; remaining failures, limitations and risks; whether owner approval is required for the next action.

## 10. Migration record (2026-12-25)

Completed in this PR (governance-only; no compiler source changed):
1. Inspected `.github/workflows/promotion.yml` — it implemented automatic `workflow_run` merge of green `develop` commits into `main`.
2. Deleted `.github/workflows/promotion.yml` on this branch, disabling automatic promotion in the branch tree.
3. Retired the contradictory `TestPhasePromotion_*` governance assertions and CI step name (`Run automatic promotion governance gate` → `Run owner-controlled promotion governance gate` in both jobs); added inverse governance tests forbidding automatic promotion workflows, pinning owner-controlled PR policy in `AGENTS.md`, owner-tag release gating (`refs/tags/v`), and this record.
4. Updated `AGENTS.md` with the authoritative policy and a superseded-in-part banner on the dated automatic-promotion completion note; marked `docs/audit/AUTO-PROMOTION-RULE.md`, `docs/audit/AUTO-PROMOTION-DIVERGENCE-FIX.md`, `docs/audit/P0-PROMOTION-POLICY.md` and the §5.1 dated entries of `docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md` as superseded (dated text retained for audit continuity).
5. Verified `.github/workflows/ci.yml` release job publishes only on `refs/tags/v` (tag creation is owner-only under §7/§8); tightened its condition from `refs/tags/` to `refs/tags/v`.
6. Added this governance record with the owner-intervention checklist below.
7. Governance tests + YAML validation + targeted Go build/vet/test executed locally; CI validation on the PR required.

### GitHub settings requiring owner intervention

Measured via GitHub API at migration time (`gh api repos/ajit-ai/Karkain/...`):

- `branches/main/protection` → **HTTP 404 "Branch not protected"**
- `branches/develop/protection` → **HTTP 404 "Branch not protected"**
- `rulesets` → **`[]` (none)**

Therefore the owner must configure §5 branch protection/rulesets for `main` and `develop` (PR requirement, mandatory status checks, owner approval on `main`, dismiss stale approvals, conversation resolution, no force-push/branch deletion, restricted bypass) and designate required CI check names genuinely mandatory. GitHub settings cannot be changed from a feature branch or by OpenCode.

**Immediate owner action on `main`**: `.github/workflows/promotion.yml` still exists on `main` until the owner-controlled promotion PR (this change, after CI and owner approval) reaches `main`. To stop automatic promotion on `main` immediately, the owner must disable or delete that workflow on `main` (Actions → Workflows → Automatic Promotion → Disable workflow, or owner-authored removal on `main`). `main` currently has no tag protection reported by this migration; owner should also verify tag-creation permissions for `v*` tags so only the owner can trigger the release job.

**Final authority:** The repository owner has the final decision on merges into `main`, releases, version changes and GA declarations.
