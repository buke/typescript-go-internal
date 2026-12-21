# Sync patches

Patches in this directory are re-applied by `scripts/post-sync.sh` after every
`scripts/sync-internal.sh` run (unless `SYNC_POST=0`).

They encode local harness fixes that would otherwise be wiped when upstream
`tsc/internal` is copied into `pkg/`. Keep patches against a clean upstream-
synced tree (no local edits already applied). Refresh the patch context when
upstream help/test harness sources change, as they did in TypeScript 7.1.

- `0001-ts-test-version-stable-help-padding.patch` keeps CLI help baselines
  stable across version string length changes.
- `0002-jstest-skip-missing-typescript-js.patch` skips Node comparison tests
  when the classic `typescript.js` library is not installed in this repo.
