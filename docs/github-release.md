# Public source checklist

Gregal publishes its source under the [MIT License](../LICENSE). The [release guide](release.md) covers version numbers, builds and update manifests. This checklist covers preparing a separate source snapshot for review.

## Prepare a snapshot

1. Review the intended source revision and `git status --short`. The exporter reads working files at paths tracked in the index. Review local edits and stage any new source files that belong in the snapshot.
2. Check the [privacy audit](open-source-audit.md), asset provenance and third-party notices. Run the tests listed in [CONTRIBUTING.md](../CONTRIBUTING.md).
3. From the repository root, run `node scripts/prepare-public.cjs`. The exporter refuses to overwrite an existing `public-release/`. It omits Git history, local agent state, planning notes and design captures.
4. Inspect the exported tree, including binary assets. Run `node scripts/audit-public.cjs public-release`. Optionally supply additional private markers through `GREGAL_PRIVATE_MARKERS`, a JSON array in the environment. Never add real secrets to tests.
5. Check the exported tree from a clean environment. Run `node scripts/release.cjs check`, `node scripts/verify-vendor.cjs` and the [contribution checks](../CONTRIBUTING.md). Keep generated artifacts out of the source snapshot.

## Publish from a clean history

Initialize a new repository only in the reviewed export. Check the author identity, staged diff and executable bits for `android/gradlew`, `build.sh` and `examples/mcp-eco.py`. Use a separate public remote for the new history unless a coordinated migration has been approved. Do not copy the existing Git metadata.

Check the repository URLs used by clients, update manifests, badges, scripts and CI. Enable private vulnerability reporting, review the [security policy](../SECURITY.md) and protect the default branch. Confirm both Windows and Linux builds before publishing binaries. Keep existing update endpoints available for installed clients.
