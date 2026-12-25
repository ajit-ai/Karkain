> **SUPERSEDED (2026-12-25).** Automatic promotion is retired under the
> authoritative `docs/audit/KARKAIN-GIT-CICD-GOVERNANCE.md`. Promotion from
> `develop` to `main` is strictly owner-controlled by promotion PR; CI success
> never authorizes a merge. Historical record retained for audit continuity.

# Automatic `develop -> main` promotion (owner rule, 2026-12-09)

Status: **IMPLEMENTED locally** (PR pending). Supersedes the earlier
owner-controlled manual-promotion rule and PR #165, which removed the old
PR-only promotion workflow.

## Rule
Ajit Kumar merges feature PRs into `develop`. When the `CI/CD` run for that
`develop` commit completes successfully, `.github/workflows/promotion.yml`
merges the green `develop` commit into `main`. Promotion creates **no new
commit, tag, release or version change**. It never runs on a red CI, on a
feature PR, or on a `main` push.

## Safety properties
- Trigger is `workflow_run` on the `CI/CD` workflow, filtered to
  `conclusion == success`, `head_branch == develop` and `event == push`.
- `git merge-base --is-ancestor main develop` is required; a non-fast-forward
  situation is a hard error, never a history rewrite.
- If `main == develop`, the job exits successfully without pushing.
- `contents: write` only; no promotion-PR creation dependency.
- Git author on the promotion merge is set to Ajit Kumar <ajitjava2@gmail.com>, matching the owner's real PR merge commits.

If branch protection on `main` forbids direct pushes, the owner must provide
`PROMOTION_TOKEN` (App/PAT with contents write and bypass) or relax that
protection for this dedicated workflow. A green CI alone cannot override
GitHub branch protection.

## Evidence
`TestPhasePromotion_` (3 tests) checks the workflow trigger, guards, push
command and governance text; CI step wired in both required jobs.

## File accounting
Created: `.github/workflows/promotion.yml`,
`pkg/cli/phase_promotion_test.go`, this baseline. Modified: `AGENTS.md`,
`.github/workflows/ci.yml`, `docs/audit/KARKAIN-IMPLEMENTATION-CONTROL.md`.

## Correction after first live run (2026-12-10)

Run #5 of `Automatic Promotion` failed because `main` contained the PR #175
merge commit, which is not an ancestor of `develop`; the strict fast-forward
guard refused. Promotion now performs `git merge --no-edit <develop>` on
`main` and pushes the result, with the merge commit attributed to Ajit Kumar.
No history is rewritten and no source is dropped.

## Author attribution correction (2026-12-10)

The first workflow used `ajit@example.com`, which does not match the owner's
real commit author (`ajitjava2@gmail.com`). It is corrected so promotion merge
commits are attributed identically to owner-merged PRs. Merge-based history is
unchanged.

## P0 policy enforcement (2026-12-10)

Automatic promotion is the only normal process. OpenCode must, after each
owner merge into develop, wait for that commit's green CI/CD push run, verify
Automatic Promotion succeeded for the exact same commit, verify main contains
it, record both SHAs and the workflow URL, and classify any missing/failed
promotion as a P0 repository workflow blocker. At every new task start it must
check for successful-but-unpromoted develop commits. See
`docs/audit/P0-PROMOTION-POLICY.md` for the live measured blocker and owner
steps. The workflow now pins `workflow_run.head_sha` instead of blindly taking
`origin/develop`, preserves history by merging, never force-pushes, and fails
loudly on conflict or if the promoted commit is absent from the merge result.
