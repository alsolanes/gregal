---
name: gregal
description: What Gregal is, its front ends and where it stores things (read it before saying you cannot do something with Gregal itself)
---

Gregal is a Go workspace for coding, documents and personal assistants
called vents (winds). It can run locally or on a shared server. Verify
the active account, permissions and workspace before describing access.
Use skill(action="search", name="gregal") for product guides, including
the Bibliotecari knowledge service, wind profiles and skill imports.

## The four front ends

The same binary, depending on how it is started:

- `gregal` — the TUI (terminal). The main front end.
- `gregal -p "task"` — runs one task and exits, no interface. Accepts
  `--output json`, `--auto-approve`, `--max-steps N`, `--mode`.
- `gregal --serve` — a local web app (default 127.0.0.1:8097). The
  desktop app (Electron, in `desktop/`) is this web app inside a window.
- `gregal --telegram` — a Telegram bot, to follow the work from a phone.

All of them share the same turn engine (`internal/agent/motor.go`), the
same configuration and the same sessions: a conversation started in the
TUI can be continued from the web or the phone.

## Where things live

- Configuration: `~/.config/gregal/config.yaml` (on Windows,
  `C:/Users/<you>/.config/gregal/config.yaml`). See the `configuracio`
  skill.
- API keys: `~/.config/gregal/auth.yaml`, separate from the config so the
  config can be shown and versioned. Never write them in the conversation.
- Sessions and history: `~/.local/share/gregal/`, or whatever
  `$GREGAL_DATA_DIR` says. See the `sessions` skill.
- Project memory: `AGENTS.md` (or `CLAUDE.md`) at the project root, and
  `.gregal/memory.md` for notes added with `/nota`. Both are loaded into
  your prompt automatically.
- Backlog (the project's work items): `<data dir>/backlog/`, or
  `.gregal/backlog/*.md` if the project has that folder. See the
  `work-items` skill and the `backlog` tool.

## How you work

A turn is: the model requests tools, they run, it thinks again, and it
ends with an answer. The step budget is `agent.max_steps` in the config;
when it runs out, you are asked whether to continue and must reply
`CONTINUE n` or `FINAL` (literal keywords; `CONTINUA n` is also accepted).

Sensitive tools (writing, shell) may ask for permission depending on
`permissions` in the config and the active mode. If a tool is denied, do
not insist: say so and propose what would be needed.

## When asked about Gregal itself

Open the relevant skill before answering. Many actions without a
dedicated command (deleting old sessions, checking what is in the config,
seeing which keys are configured) are done by reading or editing these
files with the normal tools: `read`, `glob`, `bash`.
