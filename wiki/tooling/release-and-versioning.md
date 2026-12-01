# Release and Versioning

- Sources: owner rule 2026-07-08 (changelog); #30 and its workflows (2026-07-22 to 2026-07-30); commit 807a2aa; owner answer 2026-12-01 (build matrix)
- Updated: 2026-12-01

## CHANGELOG and SemVer

- `CHANGELOG.md`, Keep a Changelog style. SemVer pre-1.0: MINOR per feature or feature batch, PATCH
  for fix-only work. Baseline `0.1.0` on 2026-07-08.
- Every finished feature or fix gets an entry under `[Unreleased]` first, with a Verify list (test
  names plus one manual step). In-flight state never goes into the changelog; it is in the issues.
- Cutting a version moves `[Unreleased]` into a dated `[x.y.z]` section. Date it with the day the tag
  is published.

## Cutting a release

Only when the owner asks. Run the GitHub Actions workflow **Cut Release** (`workflow_dispatch`,
inputs `tag`, `target`, optional `title`/`notes`). It creates the release idempotently and then
calls `release.yml` as a reusable workflow, which builds and attaches the archives.

- **Trap:** a release created with the default `GITHUB_TOKEN` does not fire other workflows, so the
  `release: published` trigger never runs for it. That is why Cut Release calls `release.yml`
  directly. A release published by a human in the web UI still triggers it normally. v0.2.0 shipped
  without binaries because of this.
- **Cut Milestone** creates a milestone idempotently and can attach a comma-separated list of
  issues. After a release, move still-open issues off its milestone and close it.

## Build matrix

`release.yml` cross-compiles with `CGO_ENABLED=0` (pure Go, `modernc.org/sqlite`) for
linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64, as `pkm_<tag>_<goos>_<goarch>.tar.gz`. No
Windows. The matrix was cut to linux/amd64 on 2026-07-30 and restored on 2026-12-01 because the
owner runs pkm on macOS and Linux.

## See Also
- [Issue Workflow](../project/issue-workflow.md)
- [Owner Decision Log](../project/owner-decision-log.md)
