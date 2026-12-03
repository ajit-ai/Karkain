# CI anomaly — dynamic build matrix rejected as a sequence

**Status: FIXED in this slice.** This is a CI-configuration correction, not a
compiler change and not a new language or release behaviour.

## 1. Symptom

Every CI/CD run since 2026-11-29 concluded `failure` although every recorded
job was `success` or `skipped`, with zero failed steps and an empty
`--log-failed`. The run UI showed a permanent
`Matrix: build — Waiting for pending jobs` entry, no `Build (goos/goarch)`
jobs, and no release archives.

The PR #99 run (`47046487245`) and the post-merge `main` run
(`47046939122`) both carried this annotation:

> `Error when evaluating 'strategy' for job 'build'. .github/workflows/ci.yml (Line: 2015, Col: 15): A sequence was not expected`

## 2. Root cause

Commit `d6d3375` changed `build.strategy.matrix` from a literal `include:`
block to a value produced by a previous job:

```yaml
matrix: ${{ fromJSON(needs.changes.outputs.build_matrix) }}
```

The `changes` job emits a JSON **array** of objects
(`[{"goos":"windows",...},{"goos":"linux",...}]`). GitHub's
`strategy.matrix` requires a **mapping** (dimension vectors, or an `include`
key holding an array). A bare array is "a sequence", so evaluation failed, the
`build` job was never created, and the workflow concluded failure without any
check-run being marked failed. Follow-up `9d64540` wrapped the expression in
`${{ }}`, which was necessary but did not address the type mismatch.

Evidence: last healthy run `46251313027` (2026-11-29T10:14Z) had **23 jobs**,
including all 13 `Build (goos/goarch)` jobs, and concluded `success`. Every run
afterwards has **12 jobs**, zero build jobs, and the annotation above.

## 3. Fix

One structural change in `.github/workflows/ci.yml`:

```yaml
strategy:
  matrix:
    include: ${{ fromJSON(needs.changes.outputs.build_matrix) }}
```

`include:` accepts the array of objects as matrix entries; `matrix.goos`,
`matrix.goarch`, `matrix.ext` and `matrix.format` remain available in the job
name, packaging steps and artifact names. The producer is unchanged, so PRs
still get two host-relevant archives and main/schedule/dispatch/tags keep the
13-target release matrix.

## 4. Gate

`pkg/cli/phase_ci_matrix_test.go` (`TestCIMatrix_DynamicBuildMatrixUsesInclude`)
is a static guard over the workflow text. It asserts the canonical `include:`
form is present, the bare-sequence form is absent, the `changes` job still
declares and emits both matrices, and the guard itself is wired into at least
two CI steps. Both steps were added: the PR fast gate (`Test`) and full
regression. A gate is a test file plus CI steps, so both are required.

## 5. Non-claims and boundaries

* No compiler, `.kark`, KIR, KOBJ, linker or incremental-build behaviour was
  changed. No release version, tag or policy was changed.
* This does not broaden native support; it restores the release build matrix
  that had silently disappeared.
* The NAT-CALL fixture fix (PR #99) is unrelated: its gate passed on `main`.
  The red conclusion was solely this matrix defect.
* Other CI annotations (Node.js 20 deprecation warnings, `go.sum` cache-miss
  warnings, intentionally skipped discovery jobs) are pre-existing and out of
  scope.
