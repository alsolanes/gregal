# AGENTS.md — gregal

AI workspace and coding agent: one Go backend with terminal (Bubble Tea), web
(`internal/web`), desktop (`desktop/`), Android (`android/`), Chrome and Telegram
clients. The HTTP contract the clients share is `docs/api-contract.md`. Read this
before making changes.

## Commands

- `go build -o gregal .` — build
- `go test ./internal/<pkg>` — tests of one package (`go test ./...` takes about
  8 minutes; it must pass before a release)
- `uv run scripts/check.py` — gofmt, vet, lint and the tests of what changed
- `./gregal --check-config` — validate the config

## Conventions

- Reply in the user's chosen language (English by default; Catalan supported).
- Tools that write ask for confirmation; the hard denylist blocks on its own.
- `/verify` calls the reviewer model with the diff included; without an
  explicit verdict there is no approval.
- Do not commit `config.yaml` (it holds keys), binaries, session history or
  personal identifiers.

- Every new or changed user-facing feature must ship with wind-readable
  documentation in `internal/skills/integrades/gregal-<topic>.md`. Include
  Catalan and English discovery terms in the description, purpose, entry
  points, permissions and limits in the body. Add a retrieval test with a
  natural user question. Keep the guide in sync when renaming or removing features.
