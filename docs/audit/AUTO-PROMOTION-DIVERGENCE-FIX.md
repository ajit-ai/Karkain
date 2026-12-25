> **SUPERSEDED (2026-12-25).** Automatic promotion is retired under
> `docs/audit/KARKAIN-GIT-CICD-GOVERNANCE.md`; historical record retained.

# Automatic Promotion — one-time divergence fix

## Measured cause

Three consecutive `Automatic Promotion` runs (`51127909662`, `51246700529`,
`51257694716`) failed with the same conflict:

```
CONFLICT (add/add): Merge conflict in .github/workflows/bootstrap-diag.yml
```

`git merge-tree --write-tree --name-only origin/main origin/develop` showed that
was the **only** conflicting file. At the branches' merge-base `3d13f578` the
file did not exist: `develop` added it via `9beeefb` (PR #202) and `main` added
it independently via cherry-pick `9a7fa7d` (PR #204). Each branch then gained
different commits:

- `develop`: `9beeefb` → `6da4bc6` (#205) → `0c5e2fd` (#207), no `target_ref`.
- `main`: `9a7fa7d` → `70b5b54` (#206) → `f801068` (#208) → `29d7813` (#212), with `target_ref`.

`.github/workflows/promotion.yml` intentionally performs a plain
`git merge --no-edit "$dev_sha"` with no conflict resolution and hard-fails on
any conflict (preserving shared history, no force-push or reset). A divergent
add/add on the same path therefore blocks **every** promotion of a green
`develop` commit, leaving `main` stuck at `837d982`.

## Fix

Adopt `main`'s exact blob (`1defaa41cff833f40e042541b1f27c35d66adf10`) for
`.github/workflows/bootstrap-diag.yml` on `develop`, so both branches hold the
identical file (including `target_ref` defaulting to `develop`). Git resolves
an add/add cleanly when both sides have the same blob, so the next green
`develop` CI run auto-promotes into `main` without conflict.

`promotion.yml` is unchanged — its conflict hard-fail is correct behaviour.

## Prevention

Never edit `.github/workflows/bootstrap-diag.yml` directly on `main` again.
All changes to that workflow land on `develop` first and reach `main` only
through `Automatic Promotion`. No tag, version change or compiler source change
is part of this fix.
