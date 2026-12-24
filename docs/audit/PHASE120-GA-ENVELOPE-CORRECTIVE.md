# Corrective change — Phase 120 GA Envelope pinning test (frozen baseline)

Recorded under the Governance rule. Owning layer:
`pkg/cli/phase120_ga_envelope_test.go`.

## Demonstrated failure

On `origin/develop` after the 1.1.0 / 1.2.0 version identity flips,
`TestPhase120_GaEnvelope` failed two subtests with no corresponding defect in
the release pipeline:

- `CIWorkflow`: expected legacy YAML matrix lines (`goarch: arm`,
  `goarch: "386"`, `- goos: netbsd`, `- goos: openbsd`) removed when the build
  matrix moved to the dynamic `ALL_MATRIX` JSON in v1.2.x CI stabilisation.
- `InstallDocsMatchCertifiedArchives`: `certifiedArchives()` hardcoded the 13
  `karkain-v1.0.0-*` names while `VersionIdentity` in the **same test** pinned
  `VERSION` = `1.2.0` and `installation.rst` listed the 13 `v1.2.0` archives.

This was a stale pinning test, not a release defect. The gate had been red on
develop CI independently of the canonical-`kark` work (PR #222 local sweep).

## Change

- Introduced `gaMatrix()` as the single source of truth for the 13 certified
  `(goos, goarch, ext, format)` targets.
- `certifiedArchives(t)` derives the version from `VERSION`, so future version
  identity flips move this pin with the rest of the pinning tests.
- `CIWorkflow` now asserts all 13 `ALL_MATRIX` JSON objects from `gaMatrix()`,
  preserving the manual `workflow_dispatch` trigger, `-p 1` sequential unit
  tests, no legacy `armv7`/`goarch: i386`, and NetBSD/OpenBSD release-body
  entries.

No weakening: all 13 targets, the manual trigger, sequential unit tests and
install-docs agreement are still asserted, now against the current CI and
version identity. No compiler source, `ci.yml`, `installation.rst`, KIR pin,
K127, version or tag change.

## Evidence

`TestPhase120_GaEnvelope` 5/5 subtests PASS (14.73 s); `go build ./...` clean.
