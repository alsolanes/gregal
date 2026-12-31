# Releasing Gregal

There is one way to release. Everything that knows about versions lives in
`scripts/release.cjs` (rules in `scripts/release-lib.cjs`). The release
assets are built **locally** on the signing server with `node scripts/release.cjs
local`; pushing a tag only runs `.github/workflows/release.yml` to verify the
tag, versions and changelog.

## Automatic backend updates

The Linux amd64 user-service deployment checks the public GitHub release
every five minutes. Publishing a newer stable release as **latest** triggers
the update on the next check. A tag or draft alone leaves the server running.
No SSH key or server password is needed in GitHub Actions.

This option assumes user services `gregal-web` and `gregal-telegram` running
`~/.local/bin/gregal`, the `gregal-rutines` timer and service, a working
directory at `~/gregal-live`, and the web process's `GREGAL_API_TOKEN` on
port 8097. Keep user lingering enabled for unattended checks. The system-wide
`gregal.service` installer uses a different layout.

Install on that host as the service owner with Python 3, curl and rsync:

```sh
cd deploy/linux
python3 test_backend_update.py
install -Dm644 gregal-backend-update.py ~/.local/lib/gregal-backend-update/gregal-backend-update.py
install -Dm644 -t ~/.config/systemd/user gregal-backend-update.service gregal-backend-update.timer
systemctl --user daemon-reload
systemctl --user enable --now gregal-backend-update.timer
systemctl --user start gregal-backend-update.service
journalctl --user -u gregal-backend-update.service -n 20
```

The updater verifies the GitHub asset digest, SHA256SUMS.txt, version and
configuration. It defers during an active routine. It briefly stops both
services to finish the snapshot and replace the binary, then verifies both
processes and the local authenticated health endpoint. The three most recent
successful deployments retain private snapshots of the previous executable,
configuration, shared data and workspace metadata in
`~/.local/state/gregal-backend-update/`. Keep separate backups of projects.

On failed startup the updater restores the old executable and restarts the
services. It leaves data intact and skips the rejected version after a
healthy rollback. Inspect the journal and the pending snapshot before
clearing the `rejected` file to retry. To pause future updates, run
`systemctl --user disable --now gregal-backend-update.timer`.

## Steps

1. **Write the changes** under `## Unreleased` in `CHANGELOG.md` as you go.
2. **Bump** on a branch:

   ```
   node scripts/release.cjs bump 1.9.1 --title "Short release title"
   ```

   This sets the version in `main.go`, `desktop/package.json` and its lock
   file, turns `## Unreleased` into `## v1.9.1 - <date> - <title>` (a fresh
   empty `## Unreleased` stays on top). If `android/` changed, bump the
   Vents version by hand in the same PR (step 4). Open a PR; the Quality workflow
   runs `node scripts/release.cjs check`, which fails if any of these drift.
   The required **Gregal checks** job verifies the source audit, release
   metadata and Android Vents build and tests. When a PR changes only Android,
   the changelog and version fields, it skips the server and desktop matrices.
   Other changes require both matrices. The tag workflow only checks the version,
   changelog and source audit without repeating the PR test suites.
3. **Merge, then tag** `main`:

   ```
   git tag -a v1.9.1 -m "Gregal v1.9.1" && git push origin v1.9.1
   ```

   The Release workflow only checks that the tag, the versions and the
   changelog agree (and runs the public audit). It does not build or create
   the release.

4. **Build and publish the release locally** on the signing server:

   ```
   node scripts/release.cjs local 1.9.1
   ```

   This builds, in parallel:

   - the six CLI/backend binaries with `build.sh` (Linux, macOS and Windows,
     amd64 and arm64);
   - the Windows installer, portable app, `latest.yml` and `.blockmap` with
     `npm run dist-win`, verified by `desktop/verify-release.js`;
   - the three signed Gregal Vents APKs and `gregal-vents-version.json` with
     Gradle (`testDebugUnitTest assembleRelease -Pgregal.plotsPreview`).

   It checks the APK certificate (`EXPECTED_CERT_SHA256`), stages everything
   in `output/release-X.Y.Z/`, writes one `SHA256SUMS.txt`, creates the
   **draft** GitHub release with the changelog notes and uploads all assets.
   Review the draft, then publish it either in GitHub or by rerunning with
   **`--publish`** (or run `local` with `--publish` from the start; it marks
   the release `latest`):

   ```
   node scripts/release.cjs local 1.9.1 --publish
   ```

   The tag must exist on the remote (`--verify-tag`); push it in step 3
   first. If the release already exists the command refuses to replace its
   assets.

   Requirements on the signing machine: Go 1.27, Node 24 with `desktop/`
   dependencies (`npm ci` is run when missing/stale), the Android SDK with
   `android/local.properties` and the production signing keystore
   (`GREGAL_KEYSTORE` or `~/.config/keystores/debug-android-DC79C210.keystore`),
   plus Wine 10 for electron-builder's NSIS uninstaller step on Linux. In this
   server Wine is installed under `~/.local/opt/wine10` with its wrapper at
   `~/.local/bin/wine` and its prefix at `~/.local/share/gregal/wineprefix`.

   The APK details:
   Vents (the `-Pgregal.plotsPreview` build) has its own version line, the
   first branch of the `if` in `build.gradle.kts`; bump its `versionCode`
   and `versionName` by hand in the release PR whenever `android/` changed.
   Since v1.136.0 only Vents is published. The plain Gregal Android app
   (`release.cjs apk` without `--vents`, `Gregal-Android-*.apk`,
   `gregal-android-version.json`) is no longer built for releases;
   `bump --android` is no longer needed either.

   The APKs include the Go backend for the "This device" mode, so this
   machine needs Go and, preferably, an Android NDK in the SDK (with an
   NDK the backend uses the system DNS resolver). See `docs/mobile.md`.
   Gradle builds one APK per ABI plus a universal one, and stages all three
   with `gregal-vents-version.json`, the in-app updater's manifest, which the
   Vents app reads from the latest published release. Its top-level
   `downloadUrl`, `sha256` and `sizeBytes` describe the universal APK (older
   apps read only those), and `apks` has one entry per ABI; the app downloads
   the first of its `Build.SUPPORTED_ABIS` listed there. All APKs share the
   `versionCode` and signing key, so any of them installs over any other. The
   build checks Gradle's release metadata against the production package,
   version and all three outputs.

   That key must stay the same forever: Android refuses to install an update
   signed with a different key (`INSTALL_FAILED_UPDATE_INCOMPATIBLE`), so an
   APK built with another key breaks updates for everyone who already has
   the app, including the in-app updater. `release.cjs` checks each APK's
   certificate before uploading and stops if it is not the usual one (the
   fingerprint lives in `EXPECTED_CERT_SHA256`); `node scripts/release.cjs
   cert <apk>` prints which key an APK carries. It finds `apksigner` through
   `ANDROID_HOME`, `ANDROID_SDK_ROOT` or `sdk.dir` in
   `android/local.properties`. Keep a copy of the keystore outside the
   machine: if it is regenerated, every installed app has to be uninstalled
   once before it can be replaced.

   **Every release must carry `gregal-vents-version.json`**, because the app
   asks `releases/latest`: when Android does not change, the local command
   still builds the APKs and creates a fresh manifest; if only reusing a
   previous release without changes, upload its manifest with `gh release
   upload vX.Y.Z output/release-<previous>/gregal-vents-version.json` before
   anyone requests the URL.

   The separate `node scripts/release.cjs apk X.Y.Z --vents` command remains
   available for attaching APKs to an already existing draft; it waits for
   the draft if it is not there yet (up to 20 minutes;
   `GREGAL_DRAFT_WAIT_S` changes the limit).

5. **Review the draft on GitHub and publish it** (or use `--publish` in step
   4). The desktop app's automatic updates only see published releases.

## Gregal Jocs lives in its own repository

The games (the Arena and the winds' league) are a separate project:
[alsolanes/gregal-jocs](https://github.com/alsolanes/gregal-jocs), with its
own code, desktop app, Docker deployment, versions and releases. Nothing
here builds or ships them: `go list -deps . | grep jocs` must print nothing,
and the Gregal binary answers `/jocs/` with a page saying the games are a
separate app.

Gregal Jocs reuses Gregal's server through `host/` (`gregal/host/web`,
`/cli`, `/config`, `/llm`, `/session`, `/profile`): type aliases and
function values over `internal/`, and nothing else. It is the only public
door into Gregal. If Gregal Jocs needs something more, add an alias there
(never a copy) and build both repositories, checked out side by side
(`C:\dev\gregal` and `C:\dev\gregal-jocs`; its `go.mod` has
`replace gregal => ../gregal`). Renaming or removing something in `host/`
breaks Gregal Jocs.

The product machinery stays here because it is generic: `internal/profile`
and `internal/service` give each product its own profile, service files
and port, and `web.RegisterProduct` lets a binary add a product's pages and
routes.

## Assets

| File | What it is |
| --- | --- |
| `Gregal-Setup-X.Y.Z-x64.exe` | Windows installer with automatic updates (`latest.yml` + `.blockmap`) |
| `Gregal-Portable-X.Y.Z-x64.exe` | Portable Windows app |
| `gregal-<os>-<arch>[.exe]` | Standalone backend/CLI (linux, darwin, windows × amd64, arm64) |
| `Gregal-Vents-A.B.C-arm64-v8a.apk` | Gregal Vents for Android phones, attached by step 4 |
| `Gregal-Vents-A.B.C-x86_64.apk` | Gregal Vents for x86_64 emulators |
| `Gregal-Vents-A.B.C.apk` | Universal Gregal Vents APK, both backends |
| `gregal-vents-version.json` | In-app updater manifest for the APKs above (every release carries one) |
| `SHA256SUMS.txt` | Checksums for every release asset (made locally) |

Windows packages are unsigned.

## Version lines

- **Gregal** (CLI, server, desktop): `main.go` and `desktop/package.json`
  — always equal, checked by `node scripts/release.cjs check`.
- **Gregal Vents (Android)**: its own `versionCode` and `versionName`
  (`A.B.C-vents`) in the first branch of the `if` in
  `android/app/build.gradle.kts`, bumped by hand when the app changes.

## Local files

All gitignored:

- `dist/` — output of `./build.sh` (same names as the release assets). It
  is wiped and rebuilt on every run.
- `desktop/dist/` — local Electron builds (`npm run dist-win`).
- `desktop/backend/` — the backend `build-backend.js` compiles (`gregal.exe`).
- `output/` — scratch space: `output/release-X.Y.Z/` holds all staged release
  assets and `SHA256SUMS.txt`, `output/desktop-X.Y.Z/` the electron-builder
  output, and `output/notes-X.Y.Z.md` the release notes passed to `gh`.
  Nothing here is part of the git repository or a release by itself.
