# <img src="internal/web/app/ventet.svg" width="44" alt=""> Gregal

[English](README.md) · [Català](README.ca.md) · [Releases](https://github.com/alsolanes/gregal/releases/latest) · [Manual](docs/manual.md) · [Contributing](CONTRIBUTING.md)

Gregal is a self-hostable AI assistant and coding agent. Run it from a terminal, open a workspace in the desktop app, or connect a browser, Android device or Telegram bot to your own server. Choose a local model or an OpenAI-compatible provider.

- **Code** reads and edits projects, runs commands and tests, and shows tool activity. Review changes with checkpoints and configure approvals for actions.
- **Vents** brings conversations, tasks, reminders and shared documents into one workspace. Edit text, spreadsheets and slides in Gregal Docs and exchange files in Microsoft Office and OpenDocument formats.
- **Persistent** alternates work and review against verifiable criteria. Use local models for each step, send guidance and resume long tasks.
- **[Studio](docs/workspace.md)** turns a brief, style or visual reference into editable templates with AI. Customize individual layers and generate a series from a spreadsheet. **News** follows topics you choose and turns selected headlines into press reviews in Docs.
- **Integrations** include MCP tools, an HTTP API and a [Python client](python). For an embedded Go example, see [company chat](examples/company-chat).

The [desktop guide](docs/workspace.md) covers connecting a model server, taking a connection to another computer and using the six workspaces.

## First run on Android

[Download the Gregal APK](https://github.com/alsolanes/gregal/releases/latest). It includes Vents and Code. Choose where to work.

- **On this phone** — Pick a provider and paste your API key. Gregal runs on the phone and sends messages to the provider. No PC required.
- **On my server** — To keep work running after you close the app, [connect a trusted computer](docs/server.md). Each device has its own history.

With both devices on the same trusted Wi-Fi network, open **Gregal Server** on the PC. When the QR code appears, scan it with your phone camera. Approve the connection on the PC only if all six digits match. Local HTTP traffic is unencrypted.

## Start from source

Install the Go version in [go.mod](go.mod). Run these commands from a checkout.

```sh
go run . init
```

Set your provider, endpoint and model IDs in the generated configuration. The sample values are placeholders. Keep credentials outside version control. Follow [Getting started](docs/getting-started.md) or [Local models](docs/local-models.md).

Launch the terminal with `go run .` or the web interface with `go run . --serve`. Open the URL printed in the terminal. Start in a disposable project and check the approval settings before allowing file changes or shell commands.

## Download a build

Choose an asset from the [latest stable release](https://github.com/alsolanes/gregal/releases/latest).

| Platform | Asset |
| --- | --- |
| Windows x64 | `Gregal-Setup-<version>-x64.exe` for automatic updates, or `Gregal-Portable-<version>-x64.exe` |
| Android | `Gregal-<version>.apk` for new installs. Download the local engine in Gregal when needed. For existing Vents installs, use the in-app updater or `Gregal-Vents-<version>.apk` to keep the engine. |
| Linux, macOS and Windows | Choose the CLI binary for your OS and architecture (amd64 or arm64). |

The Windows installer is unsigned. Verify downloaded files against the release checksums. Android builds have separate hashes in `gregal-vents-version.json`.

## Run your own server

See the [server guide](docs/server.md) for authentication, remote access and backups. Read the [security policy](SECURITY.md) before connecting tools to private data or exposing a service. Check the [API contract](docs/api-contract.md) and [compatibility notes](docs/compatibility.md) to build a client.

## Community

[Report a bug or suggest a feature](https://github.com/alsolanes/gregal/issues/new/choose), [contribute a change](CONTRIBUTING.md) or [report a vulnerability privately](SECURITY.md). Maintainers can follow the [release guide](docs/release.md).

Gregal is licensed under the [MIT License](LICENSE). Bundled dependencies retain their own [notices](internal/web/app/vendor/THIRD_PARTY_NOTICES.md), [font license](internal/web/app/fonts/OFL.txt) and [asset licenses](internal/web/app/assets/pixel-office/README.md).
