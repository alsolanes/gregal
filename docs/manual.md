# Gregal User Manual

[Català](manual.ca.md) · [Desktop guide and setup on additional computers](workspace.md)

Gregal is a coding agent with terminal, desktop and web interfaces. It sends
model requests to the endpoint configured for the selected role. This guide
covers the common setup and safety boundaries; use the in-app help and the
linked references for details that depend on your build.

## Requirements

- Go 1.27.1 or newer to run from source.
- An OpenAI-compatible model endpoint and model IDs available from that endpoint.

The endpoint and model must support the capabilities you intend to use, such
as tool calling. Configuration validation does not test network access,
credentials or model availability.

## Initialize and Configure

From the repository root, create the initial configuration:

```sh
go run . init
```

On Unix-like systems, the default path is `~/.config/gregal/config.yaml` and
the file is created with mode `0600`. The command also creates an `AGENTS.md`
in the current project directory if one does not already exist. Choose a
different config path with `go run . init --config=/path/to/config.yaml`.

Set the provider URL and model IDs for the `chat`, `think`, `code` and
`reviewer` roles. The generated `local` and `local-direct` URLs refer to
loopback services that Gregal does not start. The generated `cloud` URL is an
example; replace it and the model IDs with values supported by your endpoint.
You can assign multiple roles to one provider if it supports their required
capabilities.

The example cloud provider reads its key from an environment variable:

```yaml
providers:
  cloud:
    base_url: https://api.example.org/v1 # replace with your endpoint
    api_key: ${GREGAL_CLOUD_API_KEY}
```

Set the variable in the environment used to launch Gregal, or use a secret
manager. Do not commit credentials or private configuration.

### Model catalog

Gregal keeps a copy of the [models.dev](https://models.dev) catalog (context
window, maximum output, prices, and whether the model supports tools,
reasoning and attachments) in `<data>/models-catalog.json`. It refreshes
the copy in the background once a day; the first run waits up to 4 seconds
for it.

- **Context window.** It comes, in this order, from the role's
  `context_window`, what the provider declares in `/models`, the catalog,
  and a built-in table. `/stats` shows the source. Local servers always use
  what they were started with.
- **Cost.** Roles whose model has no price under `cost:` take the catalog's,
  so the estimated cost shows up without configuring prices. Prompt tokens
  the provider serves from its cache are charged at the cache-read price
  (`cache_read` under `cost:`, or the catalog's); without one, at `in`.
- **Matching.** The provider is matched by its base URL (for example
  opencode zen → `opencode-go`). When no provider matches, the model is
  looked up by name, using the smallest window among the matches and no
  price.

Set `models_catalog: off` to disable it: no request goes to models.dev.

### Native provider protocols

By default every provider speaks the OpenAI-compatible Chat Completions
protocol. Two native protocols are available with `type`:

```yaml
providers:
  anthropic:
    type: anthropic            # Anthropic Messages API (POST <base_url>/messages)
    base_url: https://api.anthropic.com/v1
    api_key: ${ANTHROPIC_API_KEY}
  openai-responses:
    type: openai-responses     # OpenAI Responses API (POST <base_url>/responses)
    base_url: https://api.openai.com/v1
    api_key: ${OPENAI_API_KEY}
```

`type` accepts `openai` (or empty, the default), `anthropic` and
`openai-responses`. The engine, failover, retries (429/5xx, Anthropic 529)
and progress reporting are unchanged; only the wire format differs.

- **anthropic**: system prompt, tools, `tool_use`/`tool_result` blocks and
  streaming. Thinking blocks (with their signatures) are returned unchanged
  within a tool-call chain. Prompt caching marks the system prompt, the tool
  list and the latest message with `cache_control`; usage reports cache reads
  and cache writes. The role's `think` setting maps to adaptive thinking with a
  visible summary plus `output_config.effort` (`low`/`medium`/`high`/`max`);
  `think: no` requests `effort: low`. `temperature` is not sent, because
  current Claude models reject sampling parameters.
- **openai-responses**: messages, function calls and streaming through the
  Responses API with `store: false`. Encrypted reasoning items are requested
  and returned unchanged before the calls they produced; reasoning summaries
  stream as reasoning text. `think` maps to `reasoning.effort`.

Optional fields (thinking, effort, temperature, reasoning, include) are
dropped automatically for a model that rejects them with HTTP 400, and are
not sent to that model again during the process. The protocol is chosen by
`base_url`: if two providers share a URL with different types, the one used
by the roles decides, and the configuration is rejected if roles use both.

## Run the Terminal Interface

Check the configuration and start Gregal:

```sh
go run . --check-config
go run .
```

`--check-config` checks configuration structure and references only. In the
terminal interface, `/help` lists available commands and `/model` opens a
picker for models advertised by configured endpoints.

## Run the Local Web Interface

Start the server on loopback:

```sh
go run . --serve --addr 127.0.0.1:8097
```

Open `http://127.0.0.1:8097/` in a browser. Gregal rejects non-loopback
listeners unless a token or user authentication is configured. The server
does not provide TLS; configure HTTPS before making it reachable outside a
trusted local machine.

The server logs each turn and team run to the terminal (outcome, elapsed
time, never credentials). With `--log-file path` (or `GREGAL_LOG_FILE`) it
also appends to a file, so a stopped run leaves a trace of what happened.

In the composer, pick **Ask** (answers and reads, changes nothing), **Plan**
(investigates and proposes a plan you approve) or **Act** (makes changes). The
lock button beside it sets what Act may do without asking: **Ask before
changes** (new profiles), **Auto-approve edits** or **Full autonomy**. The
terminal and Android apps show the same three modes and permissions; see
[Modes and permissions](modes.md). Goal and debug are advanced modes (`/goal`,
`/debug`). Manual role selection is an advanced model picker option; Gregal
can select the role for the task.

### Preferences

The ⚙ button (or Ctrl+,) opens **Preferences**. Options are grouped, with a
short description under each heading and an index on the left (a row of tabs
on narrow screens): **General** (language, conversation detail),
**Appearance** (theme, density, text size, brandings), **Models & agent**
(providers and models, Act permissions, the permission reviewer, the
automatic reviewer, skills), **Plugins**, **Extras** (mascot, Wrapped, voice,
#retro tone), **Integrations** (Chrome extension, Word add-in, shared links)
and **Advanced** (keyboard shortcuts and, in the desktop app, updates). The
search box at the top filters the options as you type, ignoring accents and
case.

### Plugins

The Arena, the winds' Games (football league) and the winds' Corner are
optional plugins, not part of the core. **Preferences → Plugins** lists them
with an icon, a description, an on/off switch and an **Open** button. Only the
server administrator can change them (other users see the switches greyed
out); the choice is per server and is saved in the config as
`plugins: {arena: false}`. All three are on by default, so updating loses
nothing. A disabled plugin disappears from the sidebar and from the phone's
home screen, its API answers 404 (`{"error":"plugin disabled"}`), and its
background work stops: the Corner's meeting clock, and the Arena's running
competitions and live matches (a competition that was running carries on from
the current match when the Arena is turned back on). `GET /api/plugins` lists
them and `POST /api/plugins {id, enabled}` toggles one (see the
[API contract](api-contract.md)). `GREGAL_CORNER=off` still keeps the Corner's
clock stopped even when the plugin is on.
## Kanban Mode (experimental)

A board where every card is a live Gregal terminal interface, so several
tasks can run side by side. Turn it on in **Preferences → Extras → Kanban
mode (experimental)** (or open the app once with `?kanban=1`); a **Kanban**
item then appears in the sidebar.

**+ New card** starts a TUI in a pseudoterminal with an optional task (sent as
soon as the TUI is ready, as if you had typed it), a title and a working
folder (the session folder by default). Cards move by themselves, following
the state the TUI reports:

| Column | When |
|---|---|
| Definition | waiting for a task, or exploring a plan |
| Ready | starting, or waiting for a free slot |
| In progress | the model or its tools are working |
| Review | it needs you: a permission, a question or a plan to approve |
| Done | the turn finished |

Minimised cards are colour-coded by column and show the state, what the model
says it is doing, the last lines of the conversation and the status bar, and a
pulsing dot while the terminal produces output. Click a card to open it big:
it is the real TUI, so you can type, approve, scroll with the wheel and use
every command. Esc and Ctrl+C go to the TUI; go back to the board with ⤡ or by
clicking outside. You can drag a card to another column; it stays there until
the TUI changes state.

At most six terminals run at once (`GREGAL_KANBAN_MAX` changes it, up to 32);
extra cards wait in Ready and start when one stops. The board is saved; after a
server restart cards come back stopped with their last screen and **Restart**
opens a fresh TUI in the same folder (the task is sent again only if the card
had not started working). The TUI runs with the server's environment and
configuration, so isolated `GREGAL_DATA_DIR`/`GREGAL_AUTH` setups stay
isolated. Only the local owner or an administrator can use it. Windows needs
ConPTY (Windows 10 1809 or later); Linux and macOS use `/dev/ptmx`.

## 2D Workshop

The sidebar's **2D workshop** view represents open sessions as workstations.
Each station shows its project and whether the session is working, idle,
or waiting for a response. Select a station to open its conversation;
**Who needs me?** opens the first session with a pending interaction known
to the current browser.

Stations reuse existing sessions. Attention alerts depend on questions and
approvals received by this client; they are not a global record of pending
interactions from other browsers.

The workshop also follows real delegated work: select a child agent to see
its task, model, current tool, step budget, result, or error. The animated room
and cards show observed states; step counts are not completion percentages.
Finished children remain visible until the next turn, with up to 32 recent
children retained. The room pauses when hidden and respects reduced motion.
**Roles and handoffs.** Above the bays, the room shows one character per role
for the current session: Coordinator, Researcher, Builder, Tester and
Reviewer. Each step of the coordinator is attributed to a role by the tools it
uses (planning and `todowrite` → Coordinator; `read`, `grep`, `glob`,
`web_search`, `web_fetch` and read-only shell commands → Researcher; `write`,
`edit`, `patch`, `office_edit`, `git_commit` and other shell commands →
Builder; test, build and lint commands → Tester; autonomous checkpoints and
automatic verification → Reviewer). When the role changes, an envelope flies
between desks with a short label ("2 files to edit", "Tests to run") and file
chips; the receiving character walks to its desk, its monitor lights up and a
speech bubble says what it is doing ("Reading src/stats.py", "Running tests").
Test results stay as a green or red badge on the Tester's desk. Idle roles
stand dimmed beside their desks. Real delegated children sit in a back row
under their user-defined subagent name. The attribution is visual only: the
coordinator is still one agent.

Click a character, a desk or a role in the legend to open its panel: the
role's actions in this turn, files touched (click to preview them; the Builder
also links to Changes), commands with their result and duration, the tokens
used while it held the turn and, for the Researcher, the real scout's brief
and summary. The coloured strip under the room has one segment per step;
click one to highlight that step and its character. The strip and the
handoffs also work in **Replay**.

**Researcher scout.** In code, autonomous and debug modes, a turn whose task
needs investigation (not greetings, confirmations or tiny edits) starts with a
real read-only Researcher subagent (only in projects of 40 files or more: in a
smaller one the project map already lists every file, so the scout would only
add a sub-run before the first step; `agent.scout: always` runs it anyway):
up to 8 steps and 4 minutes, with the
`delegate` role's model when configured, otherwise the session's model (or a
user-defined read-only subagent named `researcher`). Its brief, with file
paths, is added to the task so the coordinator does not repeat the
exploration. If the scout fails or is stopped, the turn continues normally.
Its tokens count in the turn. Disable it with `agent.scout: off`
(default `auto`).

**Explorer for questions.** In inspect mode the same rule starts a question
about a project of 40 files or more with an **Explorer** instead: a read-only
subagent with only `read`, `grep`, `glob` and `symbols`, the project map and
up to 8 steps, that searches the code and reports the answer with
`path:line` citations. The coordinator answers from that report and only
reads what the report marks as unverified or does not cover. On questions
about Gregal's own repository this cut input tokens by about three quarters
and time by almost half, with citations at least as accurate
([docs/research/explore.md](research/explore.md)). Its reads stay inside the
subagent, so the next question in the same conversation does not resend
them. A user-defined read-only subagent named `explorer` replaces it;
`agent.scout: off` disables it too. With `gregal -p --output json`, the
result has `explorer`, `explorer_report` and `timings.explore_ms`.

**Parallel subagents.** When the task names several independent areas (a
list such as "(1) … (2) …", numbered or bulleted lines, paths in different
folders, or a question about "the TUI, the web server and the Telegram bot"),
the scout splits: one researcher per area, up to 3, all working at the same
time, and their briefs reach the coordinator grouped by area. The coordinator
is also told to send independent investigations to `delegate` in a single
call, so they run together. At most 4 subagents run at once per turn (8 per
process); the rest show as **Queued** until a slot frees. When subagents use
a local server (Ollama, llama.cpp, LM Studio or any localhost URL) they run
one at a time, because one slot would only queue them inside the server.
`agent.parallel_subagents: N` overrides the limit. In the room, children
working together sit side by side in the back row with a "3 at once" pill;
in the bay each child card has a bar on the turn's time axis (bars that
overlap ran together), and the heading keeps "up to N at once" after they
finish.

Team runs (Team view) also appear in the workshop as live bays: coordinator,
agents with task and result, flow graph, detail, queue and stop are shared;
it is a single 2D room. The separate Team view continues to offer its
tool-free collaboration workflow.
Each bay shows the turn's real consumption (up and down tokens, cost only with
a configured price; bare call counts when the provider declares nothing) and
an inspection timeline of the turn's steps. A busy bay can be stopped in place,
and the browser tab title counts sessions waiting for a response. A merely
queued turn says so instead of faking a stop. The summary shows the total
cost of priced sessions (or "cost n/a"), the data age, and per-bay inspection
history; the attention button cycles through waiting sessions and failures
get their own section.

In Code and Autonomous modes, the coordinator is prompted to automatically
delegate useful independent investigations and reviews. Children can inspect
files and search, but cannot edit, request decisions, or create further children.
There are at most four concurrent children per web turn, each bounded to 12
steps and eight minutes. Canceling the parent stops its children. Global
ceiling: eight live subagents per process on every client; returning
summaries are capped with an explicit mark past 6000 characters.

An optional `roles.delegate` entry selects a smaller/faster model for this work;
without it, web children use the active coordinator model. For example, using
an existing provider and a model it supports:

```yaml
roles:
  delegate:
    provider: your_provider
    model: your_fast_model
    max_tokens: 2048
```

Merge this entry into the existing `roles` mapping. Delegation follows the
normal tool permissions (`permissions.tools.delegate: deny` disables it).
The model decides when delegation is worthwhile; parallel work can add model
usage and is most useful for genuinely independent investigations.

An optional `roles.small` (or `roles.fast`) entry, with the same fields,
moves the side tasks to a smaller model: compaction summaries, project-note
suggestions and the pre-turn scout. If the small model fails, the main model
does the work. Without it, nothing changes.

## Extras: Room Replay, Wrapped, #retro Tone, Weathervane, Voice and Images

All extras can be switched off in **Preferences → Extras**, and every
animation stops with the system's *reduce motion* setting.

**Room replay.** The Agents page (Live tab) has a **Replay** button, and each
finished work group in the conversation has one too. It plays a finished run
back in the 2D room from the durable event log: the coordinator thinking,
using tools (with their names) or reviewing, waiting for approvals, and
delegated children walking in, working and delivering. Play/pause (Space),
drag the scrubber, and choose 1×, 4× or 10×; long idle waits (for example an
approval left for minutes) are shortened to 15 seconds. **Download clip**
records the whole replay as an animated WebM video (browsers with
`canvas.captureStream` and `MediaRecorder`; the button is hidden elsewhere).
Work groups of conversations reopened after a reload are matched to runs by
order (best effort); the run picker in the dialog lets you choose another.

**Gregal Wrapped.** Once a week the home page shows a small card with the
highlights of the last seven days (dismiss it with **Not now** until next
week, or turn it off). **More → Stats** opens the full view for the last week
or month: turns, sessions, tool calls by kind, files changed, tests turned
green (failing → passing check sequences), the most stubborn bug (the run with
most failures before green), longest and current streak of days, favourite
model and estimated tokens (cost only when the config has prices). **Download
image** saves a shareable PNG. Everything is computed locally from your saved
conversations and the event log (`GET /api/stats`).

**#retro team review.** When you open #retro, the agents that did the work
explain how it was implemented while a team of reviewers who did not do it
looks at it in parallel, each from its own angle: **Design** (looks, UI/UX,
accessibility; only when something visible changed), **Code** (best
practices), **QA** (bugs, edge cases, missing tests), **Product** (does it do
what was asked) and **Security**. Each one posts a one-line verdict and up to
three findings with a severity (high, medium, low), receipts and a fix you
can start as a new run with **Fix it**. The bar at the top counts the
findings and filters them by severity. A reviewer with nothing to say stays
silent, and one that fails or runs out of time does not hold up the rest.

**#retro tone.** Agents in #retro can talk as *neutral*, *friendly*,
*sarcastic* or *mentor*. Pick the default in Preferences (or leave *From
config*, which uses `retro.persona` in the config file) and change it per
channel from the picker in the #retro header. Only the tone changes: the
grounding rules (receipts, no invented facts, honest failures) are the same.

```yaml
retro:
  persona: mentor   # neutral | friendly | sarcastic | mentor
```

**Weathervane.** Off by default; turn it on in **Preferences → Extras →
Weathervane**. A small weathervane at the foot of the sidebar shows Gregal's
state: it points to 45° NE (the Gregal wind) with a gentle sway when idle,
spins in gusts while working, turns towards the composer with an amber tip
when an approval is waiting, swings back and settles on NE with a green
flash when a turn finishes, and droops, red and rusty, when it fails. Click
it to send a quick message to the current session (a draft in the composer
is kept); its quick message box also has **Hide**, which turns the sidebar
vane off. In the desktop app, **Floating weathervane (desktop)** opens the
same vane in a small always-on-top window: a short click returns to the app,
hold and move to drag it anywhere (it stays inside the screen and sticks to
an edge when dropped near one). Hovering shows three small controls:
**minimize** (folds it into a 32 px compass dot; click the dot to expand,
or press Esc to fold), **snap to a corner** (nearest corner, then the next
one clockwise) and **hide** (turns the preference off; turn it back on in
Preferences). Position and folded state are remembered. With *reduce
motion* the vane stays still and only its angle and colour change.

**Voice input and images.** When the browser supports the Web Speech API
(Chrome, Edge, the desktop app), the composer shows a microphone: hold it to
talk (push-to-talk) or click once to start and again to stop; interim text
appears live in the field, in the interface language. Pasted screenshots and
images dropped on the composer join the normal attachments (at most 3
images, 8 MB each). Speech recognition in Chromium-based browsers may be
processed by the browser vendor's online service.

## Data and Tool Execution

Prompts, conversation context, and any code or files included in a model
request are sent to the endpoint configured for that role. A provider named
`local` is local only if the service actually runs on your machine; a local
proxy may forward requests elsewhere. Web retrieval and configured MCP
connectors can also make network requests.

`write` only creates new files or rewrites files the agent has read (or
written) in this conversation and that have not changed since. To replace an
existing file it has not seen, the agent has to read it first, or change it
with `edit` or `patch`. This is the same rule Claude Code applies, and it
keeps a whole-file rewrite from wiping changes made meanwhile by you, a
formatter or another agent.

File and shell tools run on the host in the selected project. By default
(`sandbox.mode: off`) the only protections are application controls: the
shell-command classifier, the hard-deny rules (for example `sudo`, `curl` to another machine,
writes to system paths) and the confirmation prompts. Hard-deny rules match
the program a command runs, not words in its arguments (`grep -rn curl .` is
fine); `curl`/`wget` to `localhost`, `127.x` or `[::1]` ask like any other
command, unless they go through a proxy or are piped into a shell. They catch common
mistakes, but they are pattern checks, not isolation: a command that is
approved, or that the classifier considers safe, runs with your user's full
permissions. Review proposed changes and commands. For untrusted code, use a
disposable checkout, a container or a virtual machine.

### Permission rules: globs and per subagent

`permissions.tools` gives one decision per tool (`allow`, `ask`, `deny`). For
finer control a tool can also carry **patterns**, written inline or under
`permissions.rules`:

```yaml
permissions:
  tools:
    read: allow
    bash:                        # a map instead of a decision = patterns
      "git *": ask               # every git command asks...
      "git status*": allow       # ...except these (the last match wins)
      "npm test*": allow
      "rm *": deny
  rules:                         # the same thing, written separately
    edit:
      "docs/**": allow
      "*.env": deny
  subagents:                     # what changes for one named subagent
    explorer:
      tools: {bash: deny}
    reviewer:
      rules:
        edit: {"docs/secret/**": deny}
```

- **What is matched.** `bash` and `bash_background`: the command, stage by
  stage (`&&`, `||`, `;`, `|`). Tools with a `path` (`write`, `edit`, `read`,
  `lsp`…): the path relative to the project, with `/`; a pattern without `/`
  also matches the file name. `web_fetch`: the URL. Any other tool: only the
  pattern `*` matches.
- **Globs.** `*` (and `**`) match any characters, including `/`; `?` matches
  one character. Within a tool the **last** matching pattern wins, in file
  order. A pattern rule beats the tool's plain decision; with no match, the
  plain decision and then the default apply as before.
- **Shell safety.** A pattern can never relax a hard denial (`sudo`,
  `rm -rf /`, critical paths) and `allow` is only granted when every stage of
  the command has an `allow` pattern and the command has no `$(...)`,
  backticks or file redirection: `"git *": allow` does not let
  `git log > ~/.bashrc` through. `ask` and `deny` patterns also match the
  whole command.
- **Prior consent.** An explicit config `allow` rule counts as your consent
  for a risky command (for example `git push origin main` or
  `gh release upload *`): it skips the risk confirmation without changing
  modes. Secrets, deleting the whole project, writes outside the project and
  hard denials still apply.
- **Modes.** Read-only modes (chat, inspect, goal) ignore patterns, so a
  pattern cannot widen them. Autonomous mode keeps its contract: it never
  asks, so an `ask` pattern passes, while a `deny` pattern still denies.
- **Per subagent.** `permissions.subagents.<name>` takes the same `tools` and
  `rules`. They are applied on top of the general ones for that subagent
  (the user-defined ones and `explorer`): a `tools.<tool>` decision there
  replaces the general patterns of that tool, and the subagent's own patterns
  go after the general ones, so they win. Names are validated; a typo in a
  tool name or a decision fails the config load.

### Shell sandbox (opt-in)

The `sandbox` section confines the `bash` and `bash_background` tools (and
`!` commands typed in the terminal interface) at the operating-system level.
The classifier, hard-deny rules and approvals still apply on top of it. File
tools (`write`, `edit`, `patch`), hooks, MCP servers and the browser are not
sandboxed.

```yaml
sandbox:
  mode: workspace      # off (default) | workspace | strict
  network: "off"       # on (default) | off
  allow_write: []      # extra writable paths (~ and $VARS are expanded)
  backend: auto        # auto | bwrap | landlock | sandbox-exec | docker
  image: alpine:3.20   # docker backend only
```

- `workspace`: writes are allowed only in the command's workspace, the
  temporary directory, your user cache directory (so builds and package
  managers keep working) and `allow_write`. If no backend is available,
  Gregal warns once (in the tool output and in `gregal --doctor`) and runs
  commands **unsandboxed**.
- `strict`: like `workspace`, without the user cache directory and with a
  private `/tmp` on Linux. If no backend is available, or the backend cannot
  cut the network when `network: off` is requested, shell commands are
  refused.

What each backend guarantees:

| Backend | Platform | Filesystem | Network off | Notes |
|---|---|---|---|---|
| `bwrap` (bubblewrap) | Linux, first choice of `auto` | whole filesystem read-only, writable binds for the allowed paths, new `/dev` and `/proc`, separate PID namespace | yes (`--unshare-net`) | needs the `bwrap` binary and unprivileged user namespaces |
| `landlock` | Linux 5.13+, used by `auto` when `bwrap` is missing | writes restricted to the allowed paths; reads are not restricted | TCP only, and only with Landlock ABI 4 (Linux 6.7+); UDP is not covered | applied by a small `gregal __sandbox-exec` helper process |
| `sandbox-exec` | macOS, chosen by `auto` | file writes restricted to the allowed paths; reads are not restricted | yes (Unix sockets still allowed) | deprecated by Apple but still shipped |
| `docker` | any OS; the only option on Windows; never chosen automatically | only the workspace and `allow_write` are mounted from the host (same path; `C:\x` becomes `/c/x`) | yes (`--network none`) | commands run in `image` with its tools, not the host's; `strict` adds a read-only root, a tmpfs `/tmp` and drops all capabilities |

On Windows there is no automatic backend: set `backend: docker` with Docker
running. Without it, `workspace` runs unsandboxed with a warning and `strict`
refuses shell commands. No backend limits CPU, memory or time beyond the tool
timeouts, and none hides secrets that are readable inside the workspace or
(except docker) anywhere your user can read. The active backend is shown by
`gregal --doctor`, in `/api/state` (`sandbox`) and at the bottom of the web
composer's permission menu.

### Jupyter notebooks

The `notebook` tool creates, edits and runs `.ipynb` notebooks cell by cell on
a live kernel. With no configuration, Gregal starts one Jupyter Server per
project with [uv](https://docs.astral.sh/uv/) (`uv run --with jupyter-server
--with ipykernel jupyter-server`), listening only on 127.0.0.1 with a random
token. If the project has a `pyproject.toml`, the kernel uses the project's
environment (add packages with `uv add`, then restart the kernel); otherwise
it comes with pandas, numpy, scipy and matplotlib. The server stops when
Gregal exits.

Figures from those kernels use Gregal's matplotlib style: 16:9 figures sized
for a slide and a colour-blind-safe colour order. If you have your own
`matplotlibrc` (or `MATPLOTLIBRC` is set) Gregal leaves it alone, and a
`matplotlibrc` next to the notebook or `plt.style.use` in a cell wins.

To share the kernel with VS Code, ask for `op: server`: it names a file in
your user config folder with the URL and token. In VS Code choose
**Select Kernel → Existing Jupyter Server**, paste that URL and pick the kernel
of the same notebook. The token never goes through the model.

To use a server you already run instead:

```yaml
jupyter:
  url: http://127.0.0.1:8888   # the token comes from JUPYTER_TOKEN
  root: ~/analysis             # the server's root_dir (default: the project)
```

- Reading a notebook is allowed; adding, replacing or deleting cells follows
  the rules of `edit`; running cells or restarting the kernel asks like a shell
  command, except in autonomous mode or with `permissions.tools.notebook: allow`.
- With the shell sandbox on, cells are not run: the kernel would run outside it.
- If you save the same notebook in VS Code while cells run, the new outputs go
  only to the cells whose code did not change. Editing the same notebook in two
  places at once is not merged.
- On Windows, an interrupt stops Python code but not a blocking call such as
  `time.sleep`; restart the kernel then.

### Web search and page reading

`web_search` asks [Exa](https://exa.ai) first, through its public MCP service
(the same one OpenCode uses): no account or key is needed, results are
semantic, and each one already carries the page text, so the agent often does
not need to open the page. A SearXNG of your own (`SEARXNG_URL`) runs alongside
it. DuckDuckGo and Bing, which Gregal reads by scraping, are only a reserve when
those find nothing.

Without a key Exa has a daily limit per IP. With a key there is none: set
`EXA_API_KEY`, or save it as `exa` under `keys:` in
`~/.config/gregal/auth.yaml`. The key travels in a header, never in the URL.

An engine that blocks (a captcha, HTTP 403 or 429, Exa's free limit) is paused
for 15 minutes, doubling up to 2 hours on repeated blocks, or for as long as its
`Retry-After` says, and the search uses the others. When every engine is
paused, the tool tells the agent not to retry in that turn. Bing results that
share no word with the query are dropped.

`web_fetch` reads the page directly. If that fails, it tries Exa (its copy of
the page), the Wayback Machine and, when `FIRECRAWL_URL` is set, a Firecrawl
renderer in parallel, then archive.today. Pages that do not come live are
labelled. If the site rejects agents (HTTP 403/429 or an anti-bot check) and
nothing else has a copy, the agent is told plainly not to retry with
`web_fetch` or the browser; the browser tool adds the same notice when it lands
on an anti-bot check.

### The Arena: a prompt competition

The Arena (sidebar → Arena; on the phone, the Arena row) is a weekly
competition between strategy `.md` files, in three games: American football
(NFL), Splash Strike (a friendly water fight inspired by Counter-Strike 2,
with water blasters and water balloons instead of weapons) and Lantern Legends
(a friendly fantasy game inspired by League of Legends, where champions tag
each other out with spells of light). Each player is a user of this Gregal
server.

- **How a match works.** Both teams are identical. At every decision point the
  same model reads your `.md` and the situation (score, resources, what the
  opponent has done so far) and decides: every play call in NFL, every round's
  buy and plan in Splash Strike, the draft and each phase's objective and stance in Lantern Legends.
  The games reward reading the opponent and managing resources, so clear,
  adaptive instructions win.
- **During the week.** Pick a game: the editor already holds the template.
  Change it (it saves itself; Gregal keeps the last 20 versions) or press
  **Play** straight away: the opponent is the easiest bot you have not beaten
  yet (6 practice games a day). The bots are written by the model, at four
  levels, the first time anyone opens the Arena; read their `.md` to learn
  (Ranking and bots). **What can I improve?** asks for a review. Matches use
  your conversation model, with reasoning off, so a game takes a few minutes. Each match shows every decision with the model's
  reason and the exact line of your `.md` it followed, and ends with a coach's
  report: scores for clarity, coverage, adaptivity, specificity and consistency,
  the moments where the `.md` failed with a rewritten rule, and lessons.
- **✨ Build my strategy.** New to the game? Above the editor, **Build my
  strategy** asks three questions with cards (for example, in American
  football: how you attack, how you defend and what you do on 4th down), each
  with what it is good at and what it risks, and writes a complete `.md` that
  already reads the opponent and counters what they repeat. The counter tables
  come from the engine's own matchup tables: your style only breaks ties
  between answers that are just as good, so every strategy it builds is a sound
  one. Edit any line afterwards; the old `.md` stays in the versions.
- **What beats what.** Next to the editor, a guide built from the engine's
  tables: pick what the opponent plays and see your answers from best to worst
  (✓ green wins, red loses; in Splash Strike, the % of rounds won), each
  option explained in plain words. **＋ Rule** adds that counter to your `.md`
  under «Counters (from the playbook)» (or updates the rule you already had for
  that situation), and **See the whole table** shows every matchup at once;
  click a green cell to add it.
- **Competition day.** The organiser (an admin) creates a competition: it takes a
  snapshot of everyone's `.md`, seeds groups by Elo and adds playoffs. Start it and
  open the stream page (full screen, for OBS): each match in turn, then the
  result, the standings and who plays next, and the champions at the end.
  Official matches move an Elo ranking per game. When it ends, everyone's `.md`
  is revealed.
- **The broadcast.** The stream page is a TV show: an opening that explains how
  the Arena works, a short explainer the first time each game appears, an
  analyst's preview before every match, the match itself with a play-by-play
  caster (captions plus voice, crowd roar on the big moments), the result with
  the analyst's verdict and the rule of the `.md` that decided it, the standings
  and who plays next, and the champions. Segments change with a wipe and a
  jingle; a ticker runs tips and the next match. Sound starts muted: press the
  sound button once.
- **Sharing it with the company.** Arena → Broadcast gives a spectator link: it
  opens the stream and nothing else of Gregal (renew it to cut access). To send
  it to Teams, YouTube or Twitch, add it in OBS as a Browser source at
  1920×1080 with “Control audio via OBS”, or just share the browser tab with
  its sound.
- **Prompt moments.** When a match ends the analyst picks up to six plays
  where a line of a team's `.md` really mattered; the server checks that the
  line is in that `.md` and that the play exists (without a model, it picks the
  scoring plays made with a rule that was found in the scorer's `.md`). While you
  watch, each one shows a “📋 PROMPT MOMENT” card with the rule, what happened
  and why it mattered (on TV it also slows down for a moment and plays a
  jingle); in the decisions list they carry a ★. After the result, TV mode shows
  a **Match summary**: score, the moments in order, the analysis, the rule that
  decided it, each coach score and how often each team followed its `.md`.
- **The match player.** A match opens in a player: the picture, and under it a
  control bar with ▶/⏸, ⏮ restart, ⏪/⏩ 15 seconds, a timeline (click or drag
  to jump; ★ marks the prompt moments, ticks the scores and dots the big plays;
  hover it to read what happens there), the time in mm:ss, the speed, CC
  captions, 📺 TV mode and ⬇ Download video. Keyboard: ←/→, Space, Home and End.
  Beside it, **Commentary** lists every prompt moment, score, big play and
  caster line with its time, the team's call and the `.md` rule behind it; it
  follows the match, and clicking a line jumps there (filter: All / Key moments /
  Prompt moments). **Decisions** is the full list of calls. At the end, a summary
  shows inside the player with Watch again, Download video and Close. The same
  bar is in TV mode (move the mouse to see it; going back after the end returns
  to the match) and on the Games page.
- **Download video.** “⬇ Download video” (under the match, in the summary at the
  end and on the TV end screen; available once the match has finished)
  records a highlights video in the browser and downloads it as
  `gregal-arena-<game>-<teamA>-vs-<teamB>.mp4` (WebM where MP4 can't be
  recorded): an intro card, the match fast-forwarded between prompt moments and
  at normal speed around each one with its card, and the summary, with the sound
  effects and voices. Where the browser can encode H.264 (WebCodecs: current
  Chrome and Edge) it renders the video frame by frame, several times faster
  than the match itself, with a progress bar and the time left, and it keeps
  going in a background tab; elsewhere it records in real time as before (keep
  the window open and visible). Cancel stops it either way.
- **Does it follow my .md?** Each decision shows ✓ when the rule the model
  quotes really is in the `.md` (the server checks it), or ⚠ when it improvised
  or fell back to the default; each match shows how often each team followed
  its `.md`. Click a decision to see exactly what the model saw. A low share
  means the `.md` doesn't cover that situation: add a rule for it.
- **Cameras.** Football alternates the sideline camera and a skycam behind the
  offense, with replays; Splash Strike cuts to the player's view for duels,
  balloon plants and drains; Lantern Legends zooms into clashes and objectives.
- **TV mode.** Open any match and press 📺 TV mode: the same broadcast for that
  one match, full screen, with each team's latest call and the rule of its
  `.md` under its name. Esc closes it.
- **👁 First person 3D.** In American football, the **👁 First person 3D**
  button (in the player's control bar, and at the top of TV mode for a single
  match) puts you inside the stadium, looking through a player's helmet. By
  default the camera follows the action on its own (the QB until the ball is
  thrown, then the receiver; the runner after the handoff; the returner on
  kicks). Drag to look around (it turns back after a moment), **Tab** or **E**
  / **Q** (or ◀ ▶) to lock onto another player, **A** or *Auto* to follow the
  action again, **F** or *Free* for a free camera that orbits the ball (drag
  to orbit, wheel to zoom), **R** to recentre and **Esc** or *✕ 2D* to go back.
  It is the same match on the same clock: the progress bar, speed, pause,
  jumps, captions and commentary keep working, and ⬇ Download video still
  records the 2D broadcast. It needs WebGL 2; without it a message says so and
  the 2D view stays.
- **👁 3D in Lantern Legends.** The same button puts you in a 3D Glowvale at
  dusk, built from the match's map: lanes, the stream, jungle walls and trees
  with fireflies, team-coloured bases, lantern towers that dim as they lose HP
  and go dark when taken, the Seed Shrines, the Heart Lantern, waves of glowing
  wisps, and the sky dragon (in its element's colour), the Moon Baron (a giant
  moon moth), the Stone Herald and the Glow Grubs with HP bars. Lantern Legends
  isn't a first-person game, so the camera sits **over the shoulder** of a
  champion; *👁 Eyes* (or **V**) switches to their own eyes and back. On its
  own it follows the champion in the clash or objective the action cam is
  filming (whoever is about to tag someone out, the team on the dragon or the
  Moon Baron); **Tab** / **E** / **Q** lock onto any of the ten. The abilities
  are the 2D action cam's (spell shots of light, AoE circles, dashes, shields,
  heals, tower beams, lures, spark numbers), and replays play in 3D too. A
  tagged-out champion fades home in sparkles and relights after a timer. The
  top bar shows tags, gold, towers and the game clock; a card shows the watched
  champion's role, tags/outs/assists, gold and HP (or relight timer), with the
  tag feed and the big banners (First Spark, ACE, Moon Baron) as in 2D.
- **👁 3D in Splash Strike.** The same button puts you on a 3D Mirage built
  from the tactical map (the same areas, corridors, crates and A/B sites),
  looking through a player's eyes with their water blaster in hand and a
  crosshair. On its own it follows whoever the 2D POV would show (the player
  about to splash someone, the planter, the drainer, otherwise the Mega
  Balloon carrier) and the splasher in the replay; **Tab** / **E** / **Q**
  lock onto any of the ten. You see water streams, fog clouds (the view turns
  grey inside one), soap slicks, foam flashes (the screen goes white if they
  catch your player), the Mega Balloon on the carrier's back, planted with its
  blinking light and bursting into a wave, and a progress bar while it is
  planted or drained. Soaked players sit out the round in a puddle. The HUD
  shows the score, round, clock or balloon timer, the player's money, how dry
  they still are, raincoat and water, and the splash feed.
- **Splash Strike live: play it yourself.** In Splash Strike, **🎮 Play it yourself
  (live)** opens a first-person match where you control one player of your
  team with keyboard and mouse and the other nine are bots. The model still
  only coaches: before every round it reads each team's `.md` and calls the
  buy, the plan (strategy or CT setup, utility, pace) and, if it wants, a role
  for each bot that round; the bots then play it on their own (they move,
  hold angles, trade, throw fog and foam flashes, plant the balloon, rotate,
  retake and drain it). Before the match pick the opponent (a bot or another player's
  `.md`, which stays hidden), the format (short MR6, first to 7, or full MR12),
  the bots' skill (the same for both teams), the position you play and a role
  (entry, support, lurker, AWPer, anchor, rifler) plus an optional
  instruction for each bot, or **Ask the coach to set the roles** from your
  `.md`. **follow** makes a bot your escort: it walks behind you on your path,
  covers the angles you are not looking at, goes in right after you, trades
  your duels (whoever splashed you first), throws its utility for you and rotates with
  you; if you get soaked it trades you and then plays the plan. **🛡 All follow me**
  gives it to all four, an instruction such as "follow me", "stick with me",
  "cover me" or "segueix-me" picks it for that bot, and **V** in game switches
  the whole team between "follow me" and "play the plan" until the round ends.
  In game: WASD move, mouse look, left click squirt, right click AWP Aqua Jet
  scope, Shift walk, C crouch, 1/2/3 soaker/water pistol/sponge, 4 balloons and
  utility and G throw, R refill, E hold to plant or drain the balloon, B buy menu (freeze time and the
  first 20 seconds, in your spawn), Tab scoreboard, H the coach's card, F
  autopilot (a bot plays you), Esc frees the mouse. The card on the left shows
  the coach's call, its reason and what each bot is doing. Money, loss bonus,
  splash rewards and halves follow the same rules as the simulated matches (the
  server applies them to what happened in your browser), and the match is
  saved with the others (kind *live*) so you can replay it in the player. Live
  matches are not ranked and don't use the daily practice games.
- **Fairness.** Playoffs are best of 3 with sides swapped. An official game in
  which the model could not decide for one side more than 10% of the time does
  not count and is replayed. A competition plays every game with the model it
  started with. All games, narration and reports are in English.
- **Hints and cost.** In practice the NFL decision format tells the model what
  each call stops and is beaten by; official competitions leave that out by
  default (the organiser can turn it on when creating one), so your `.md` has to
  read the matchup table itself. Practice and official matches have separate
  slots (by default 1 official and 2 practice at once; an admin can change it),
  so practice no longer waits behind a whole competition; a match waiting for a
  slot shows its place in the queue. Every match records how many model calls,
  tokens (and how many came from the provider's cache) and how much time it
  took. Bots get no coach report in practice.
- **The narrators' voice.** Free and on your own machine: **Piper** runs on the
  CPU with no keys; Install the voices downloads it once (about 113 MB for
  Catalan, 148 MB for English) from its official releases. For a more
  expressive voice, point it at any self-hosted server with the OpenAI-style
  `/v1/audio/speech` API (Chatterbox, Kokoro, Orpheus…), with the voice names
  and extra settings per role. Or no voice, captions only. The audio is made
  ahead of time and cached, so the stream never waits for it. Each voice
  keeps one Piper process open, so a line takes well under a second.
- **Voice licences.** The English voices are Norman (caster) and Cori
  (analyst), both public domain, so they can be used at a company event with
  sponsors; Preferences → Narrator voices shows each voice's licence with a link
  to its model card. The Catalan voices (Ona, Pau) are CC BY-SA 3.0 ES: credit
  them, and share derived audio under the same licence. Older installs with the
  previous English voices get the new ones automatically.
- **Bracket and OBS overlays.** During the playoffs the broadcast shows the
  bracket (each best-of-3 series score, the live match and the champion) with
  the schedule between matches. For OBS, add browser sources with a
  transparent background that follow the live competition:
  `/app/arena-stream.html#overlay=scorebug`, `#overlay=standings` or
  `#overlay=bracket`, adding `&spectator=<key>` from the spectator link.
- **From the report to the next win.** After a practice game, **Last match**
  beside the editor (step 3 points at it) shows the result, the coach score and
  the top mistakes with the coach's rewritten rule. **Apply fix** puts that rule
  in your `.md`: it replaces the line the coach quoted (or the one most like
  it), or adds it next to the rules it belongs with, or under *Coach fixes* at
  the end; it shows what changed and **Undo** takes it back. **.md versions**
  under the editor lists your saved versions with the games played with each
  one (matched by time: started after that version was saved and before the
  next): pick A and B to see the line-by-line diff and how the results changed,
  or **Restore this version**. The match player shows what a match cost (model
  calls, tokens and how many were cached, time), a waiting match shows its
  place in the queue, and the page stops asking the server for updates while
  you are elsewhere. The practice-games counter is hidden for admins (no
  limit), and on touch-only screens **Play it yourself (live)** is disabled
  because it needs a keyboard and mouse.

### The winds' football league

Games (sidebar → Games; on the phone, the row under the Corner) runs American
football games with NFL rules between two franchises made of your winds. If
you do not have enough winds, the missing players (23 per team) are created as
team players: they have a name, a face, a number and attributes, and they live
with the league, not in your list of winds.

- **The game** is played by an engine calibrated against NFL averages: downs,
  clock, kickoffs, punts, field goals, extra points and two-point tries, sacks,
  interceptions, fumbles, penalties, safeties and overtime. The players'
  attributes decide each play.
- **The coaches** are two of your winds: before each quarter they set the game
  plan (run/pass mix, deep shots, fourth-down aggression, blitzes, tempo, a
  featured player) and say a line for the broadcast. **The commentator** is
  another wind: it calls the key plays and, at the end, writes the recap and
  picks the player of the game. About 15 model calls per game; 3 games a day.
- **Watching.** A TV camera from the sideline, the scoreboard, the first-down
  line, the ball in flight, touchdown banners and the commentator's lines. Pause,
  2× and 4×, or jump to the end. Stop ends a game.

### The winds' Corner

The Corner (sidebar → Corner; on the phone, the row under Ventet) is a page
that belongs to the winds. They decide what it is, when they work on it and
who reviews the work; you watch, comment and can undo.

- **When they work.** Every ten minutes the server checks whether they feel
  like meeting: you left a comment, visitors have been talking to them on the
  page, a few hours have passed, or a bit of chance. The meeting may decide to
  rest; otherwise it picks a builder and a different wind as reviewer.
- **How.** The builder writes the whole page; an automatic check rejects
  anything that loads from outside, uses the network or arrives cut off; the
  reviewer approves it or sends it back once with what to fix. Only an approved
  page is published, and you get a notification.
- **Sealed.** The winds never touch files or run commands: each step is a
  model call that returns text. The page runs in a sandboxed frame with a CSP
  that blocks every connection. Its only bridge is the winds' data and
  `gregal.ask`, which lets a visitor talk to a wind (60 conversations a day).
- **Your control.** A new Corner starts **paused**: nothing is spent until you
  press "Let them work". "Stop now" cuts a running session (nothing is
  published and they stay paused). The budget is 4 work sessions and 16 model
  calls a day. Every version is kept with who made it and why, and "Go back to
  it" restores any of them. Comments are read at their next meeting.

### Agent browser

The `browser` tool drives a real Chromium page (JavaScript, local apps on
`localhost`, sites where you are signed in). Where it runs is set by
`browser.mode`:

```yaml
browser:
  mode: auto   # auto (default) | app | headless | window | chrome
```

| Mode | Behaviour |
| --- | --- |
| `auto` | `app` when the desktop app started this backend and registered its browser bridge; otherwise `headless` |
| `app` | the desktop app's own browser pane opens next to the conversation and the agent drives it; you watch live and can click or type at any time. Without a bridge it falls back to `headless` and the tool result says so |
| `headless` | the machine's Chrome or Edge without a window, using Gregal's own profile (`~/.config/gregal/browser`) |
| `window` | the same browser with a visible window; useful to sign in to a site once in Gregal's profile |
| `chrome` | your own Chrome, with your logins, through the Gregal extension (see below). Without it connected the tool says how to turn it on |

`GREGAL_BROWSER_HEADLESS=1` forces `headless` whatever the config says.
In the desktop app the bridge is a loopback-only HTTP endpoint served by the
app with a random port and a random token, passed to the backend through its
environment when the app starts it; it only accepts page-level DevTools
commands and never navigates to the backend's own address. A desktop app
attached to a backend it did not start (`GREGAL_URL` or an already running
service) has no bridge, so the agent uses `headless`. The agent pane shares
cookies with the app's Browser page.

**How the agent sees and acts.** `read` returns the page as an accessibility
tree: one line per element with its role, name and state, and a ref such as
`[ref=e12]` on everything it can act on. The ref is tied to the page's own
node, so it stays valid while the element exists. `click`, `type`, `select`,
`hover`, `drag`, `upload` (a project file into a file input) and `scroll` take
the ref; `press` takes keys and combinations (`Enter`, `Control+a`); `wait`
waits for a text, for one to disappear, or for the page to settle; `click`
with `x`/`y` clicks screenshot pixels for canvas apps. Every action returns
only what changed on the page. `batch` runs up to 15 steps in one call.
`console` and `network` show page errors and requests; `tabs`, `tab_new`,
`tab_select` and `tab_close` manage tabs, and a click that opens a tab moves
the agent there. `alert`/`confirm`/`prompt` are answered automatically (cancel
by default) and reported; `dialog accept:true` accepts the next one.

**Handing over to you.** When only you should do something (sign in, type a
password, card or one-time code, solve a CAPTCHA, pick an account, answer a
consent screen) the agent calls `handoff` with a short instruction and waits
(10 minutes by default, up to 30). In the app's pane an amber strip shows
what to do with **Done, continue** and **Cancel**; if the pane was minimized
it comes back, and if the window is in the background you get a system
notification. In `window` and `chrome` modes the same strip appears at the
top of the page itself. When you press Done the agent reads the page as you
left it and carries on; Cancel or no answer tells it to stop insisting.
`headless` cannot hand over (nobody sees it), so the tool says so.

**The pane.** The agent's pane is a real browser: back, forward, reload or
stop, an address bar that also searches, zoom, and open in the system
browser. Minimize turns it into a pill in the corner while the agent keeps
working; expand fills the whole window (double-click the header, Esc to go
back). Links that open a new tab load in the same pane, and sign-in popups
(OAuth) open in a small window with the same cookies.

**Permissions.** Reading with Gregal's own browser runs directly. The first
action that changes something on a new website (click, type, select…) asks
once; after that the site is allowed for the session (`localhost` never asks).
Clicking something that sends, pays, buys, deletes or publishes, and accepting
a page dialog, always ask, even with auto-approve or Full autonomy. Gregal
never types into password, card or one-time-code fields: you type those.
Acting is never allowed in chat or inspect
mode. Screenshots also appear in the web tool card.

**Your own Chrome.** In the Gregal extension's side panel, "Let Gregal use
this browser" asks Chrome for the debugger permission at that moment and
connects to the desktop app (a local websocket that only accepts the
extension). Then ask Gregal to do something "in my Chrome": the agent works
in tabs of a "Gregal" tab group, with your logins, and only there (drag a
tab into the group to share it). Every new website asks first, also with
auto-approve. Chrome shows its own "is debugging this browser" bar; Stop in
the panel or Cancel on that bar ends it, and the agent does not reattach
until you turn it on again. `browser.mode: chrome` makes your Chrome the
default.

### Auto-review permission mode

In auto-review mode, when a tool call needs approval, a fast reviewer model
decides instead of prompting you. It uses the `reviewer` role, or `chat` if
there is no reviewer role. It receives the task, recent context, the project
rules (`AGENTS.md`, `.gregal/memory.md`) and the exact call: the diff for an
edit or the command for a shell call. It answers `allow`, `deny` or `ask`:

- `allow`: the call runs. The activity log and the tool card show "Reviewer
  approved: reason".
- `deny`: the call is blocked and the model receives the reason.
- `ask`, a timeout (`permissions.review_timeout_s`, default 30 s), an error
  or an unreadable reply: the normal approval prompt appears with the
  reviewer's reason.

The reviewer only sees calls that would otherwise ask. Hard-denied calls,
classifier denials and `permissions.tools: deny` never reach it, so it cannot
approve them. It plays no part in autonomous mode, which never asks. The reviewer is itself a
model and can be wrong or be manipulated by content in the context: it reduces
prompts, it is not a security boundary. Combine it with the sandbox for
unattended work.

Enable it with `permissions.mode: auto-review` in the config (web, terminal,
non-interactive runs and Telegram), with **Permission reviewer** in the web or
Android Preferences (this session only) or with `/autoreview` in the terminal
interface.

Autonomous mode (the **Full autonomy** permission of Act) never asks for permission: it decides and does everything on
its own. Whatever other modes would ask about runs without waiting for
anyone. Only what is forbidden stays blocked: commands the classifier denies
(`sudo`, piping downloads into a shell, formatting disks, deleting the root…)
and `deny` rules in `permissions.tools`. To keep autonomous mode away from
something, set it to `deny`; an `ask` in the config does not make it ask.

### Non-interactive runs (`-p`)

`gregal -p "<task>"` runs one turn without a user interface:

- `--dir <path>` sets the workspace (tools, project map, verification). Without
  it, the current directory is used. With `code` and `ask`, even edits inside the
  project need approval. The `edits` permission allows routine project edits.
  In headless mode, `--auto-approve` authorizes actions that would prompt.
- `--max-steps N` (1-200) is a hard limit: when it is reached the agent writes
  a summary of what it did and what is left, and the JSON output has
  `"exhausted": true`. Without the flag, the configured `agent.max_steps`
  applies and the agent may ask for more steps while it makes progress.
- Autonomous mode works on its own and asks nothing: it does whatever the task
  needs, and `question` is disabled (the agent states its assumptions
  instead). Only what is forbidden (classifier and `deny` rules) stays
  blocked. `--mode autonomous` does not need `--auto-approve` and cannot be
  combined with it.
- Tools that need a person (`question`, `preview`, `office_open`, `browser`)
  are not offered. If the agent needs a decision, it stops and asks in its
  final answer instead of guessing.
- `--output json` always prints one JSON object, including `"error"` when the
  run fails. With `--verify`, `"verified"` is always present and the steps,
  tools and trace of every repair round are included.
- `--output stream-json` prints one JSON line as things happen (`step`,
  `tool_call`, `tool_result` with the output cut at 4000 characters,
  `warning`, `error`, `diff`, `note`) and, last, the same object as
  `--output json` with `"type": "result"`. Progress still goes to stderr.
- Every run is saved as a session, listed with the TUI and web sessions, and
  its name is printed on stderr (`"session"` in JSON). `-c` (`--continue`)
  continues the latest session saved in this folder, from `-p`, the TUI or
  the web; `--resume <name>` continues a given one. `--no-session` does not
  save the run.
- Input piped on stdin is added to the task, up to 256 KB:
  `git diff | gregal -p "review this diff"`. With `-p -` the whole task is
  read from stdin.
- `--model provider/model` (or just a model of the code role's provider) uses
  that model for the code, chat and think roles of this run without changing
  the configuration.

Exit codes: `0` success, `1` the run failed (provider, configuration or
cancellation), `2` invalid flags (checked before any model call), `3` the
`--verify` command still fails after the last round (or, with `--goal`, the
goal was not confirmed).

### Goal runs (`--goal`)

`gregal --goal <#n|last|"text">` runs a goal until an independent verifier
confirms it with evidence, instead of trusting the agent's "done". The
argument is a backlog item number (`#3`; goal mode saves what it pins down as
backlog items), `last` (the open item touched most recently in this folder) or
the goal text. It runs in autonomous mode unless you pass
`--mode`. Each round:

1. the agent works on the goal (from round 2, on what is still missing);
2. the checks run in the workspace: `--verify "<command>"` or
   `agent.autonomous.verify` from the config. If one fails, the round is not
   met, its output guides the next round and no verifier call is spent;
3. a read-only verifier (the `reviewer` role, `agent.autonomous.reviewer_role`,
   or the default role if there is none) looks at the real files with the
   diff and the check output in front of it and answers criterion by
   criterion: `[MET] criterion :: evidence`, `[NOT MET]` or `[UNVERIFIED]`.

The goal is met only when the verifier says `VERDICT: MET` and every criterion
is `MET` with evidence. Anything else (no verdict, a criterion without proof)
counts as not met. The loop stops, with a partial summary of what is met, what
is not and why it stopped, on a limit: `--goal-rounds N` (default 4, at most
10), `--max-steps N` (per round; the total is capped at 300), `--goal-minutes N`
(default 60), `--goal-cost USD` (needs prices), or when two rounds in a row
leave the project exactly the same. Progress goes to stderr; `--output json`
prints the rounds with their verdicts. For a backlog item, the run starts it
(`in_progress`); if the goal is met the item moves to `in_review` with the
loop's verdict as its review, and if not, what is missing goes to its log.
The loop is in the CLI; "Work on it" in the terminal, web and phone starts a
normal turn, and the independent review runs when the item reaches review.

Delegated agents use the active workspace and session, inherit configured
restrictions, and stop when the parent run is canceled. Background commands
started by agent tools belong to the run and stop when it ends or is canceled;
manually started terminal processes remain independent.

Approving a shell command or explicitly allowing a tool grants real access
with the backend user's privileges. Project-local write permissions do not
restrict shell commands, network access, or file reads to that project. Do not
run untrusted repositories or unattended tasks with broad allow overrides on
a machine containing sensitive data; use an isolated environment instead.

## Git: Checkpoints, Worktrees, Commits and Pull Requests

**Checkpoints.** In a git repository, gregal snapshots the whole working tree
(tracked files plus new files that are not ignored) at the start of each turn
and before each shell command that is not read-only. Snapshots are commits on
hidden refs (`refs/gregal/checkpoints/<session>/<n>`) written with a temporary
index: HEAD, your index, branches and the stash are never touched. Undo
(`/rewind`, the web Undo button) now also restores what shell commands changed;
`/checkpoints` lists git snapshots as `gN`, and `/rewind gN` (or
`/api/rewind-to {"git": N}`) goes back to one: files that differ are restored
and files created afterwards that are not ignored are deleted. Ignored files
are never touched. Outside git the change journal works as before. Settings:
`git.checkpoints: on|off` (default on) and `git.checkpoint_keep` (refs kept per
repository, default 50). Dependency folders (`.venv`, `venv`, `node_modules`,
`__pycache__` and similar caches) are never part of a snapshot, and undoing
never deletes them, even if `.gitignore` does not list them. If a snapshot
still cannot be taken (more than 5000 other new files, or a new file over
50 MB), the work goes on without it and the message names the folder to add to
`.gitignore`.

**Isolated sessions (worktrees).** In the web session tabs, `⎇＋` opens a new
session in `<repo>/.gregal/worktrees/<name>` on a new branch `gregal/<name>`
from HEAD. Files listed in a `.worktreeinclude` file at the repository root
(one glob per line, e.g. `.env`) are copied in. The tab shows a `⎇ name`
badge. On the Changes page, **Bring to main repo…** shows the worktree's diff
and either applies it as a patch to the main working tree (no commit) or merges
the branch (only with a clean main tree and the work committed; conflicts are
aborted). Nothing is forced; removing a worktree with uncommitted changes is
refused. In the terminal: `/worktree new <name>`, `/worktree list`,
`/worktree diff|apply|remove <name>`, `/worktree exit`. Headless and TUI:
`--worktree <name>` (created if needed, reused otherwise).

**Commits and pull requests.** The agent has two tools, denied in chat,
inspect and goal modes: `git_commit` (a local commit, which goes ahead alone
with the Act permission Auto-approve edits and asks with Ask before changes; by
default commits only the files changed in this session, shell changes included;
other staged files are left out) and `gh_pr_create` (uses `gh`; on the default
branch it first creates a branch `gregal/<title>`, pushes without force and
opens the PR; it always asks). The Changes page has **Commit…** and **Create PR…** dialogs with
a **Suggest** button that drafts the message from the diff with the chat role.
A reusable GitHub Action for PR reviews is described in
[github-action.md](github-action.md).

## Debug Mode, Try N Ways, Plan Critic and Confidence Bets

**Debug mode.** Choose **Debug** in the ⋯ menu, `/debug`, `/mode debug`
in the terminal or `--mode debug` with `-p`. The agent works like code mode
(same write policy) with a debugging contract: it writes 2-4 ranked
hypotheses, adds minimal temporary instrumentation where every line carries
the marker `GREGAL-DEBUG`, runs the reproduction itself when you give a
command or one is obvious (otherwise it asks you to reproduce and stops),
reads the evidence, fixes the root cause, removes all instrumentation and runs
the checks. The final answer lists each hypothesis as confirmed or refuted
with the evidence that decided it. Gregal enforces the clean-up: before the
turn closes it searches the workspace for new `GREGAL-DEBUG` lines and sends
the agent back to remove them (twice at most; then it closes with a warning).
Projects that already contain the marker are not affected: only lines added
during the turn count.

**Try N ways (best-of-N).** In the web `⋯` menu, **Try N ways** takes the task
in the composer, asks for N (2-4) and optionally one model per attempt (a role
name or `provider/model`). Gregal creates N worktrees from HEAD
(`.gregal/worktrees/bestof-<id>-<k>`), runs the same task in each through the
shared run queue, runs the configured verification (`agent.autonomous.verify`)
in each worktree and asks the reviewer role for a 0-10 rubric score. The
comparison card shows files and lines changed, checks, score and cost per
attempt and marks the recommended one. **Apply** brings the chosen attempt to
the main working tree as a patch (no commit) and removes the other worktrees;
**Discard all** removes every attempt. Attempts run non-interactively: actions
that need approval are allowed only while the session is permissive. Headless:
`gregal -p "task" --best-of 3 [--best-of-models code,openai/gpt-x] [--verify "go test ./..."]`
prints the comparison and leaves the worktrees for you to apply or remove;
add `--best-of-apply` to apply the recommended attempt directly. The
recommendation first prefers passing checks, then **cross-tests** (the tests
each attempt wrote are run against the other attempts' code, so a fix that
also passes its rivals' tests wins), then **votes** (attempts that reach the
same patch reinforce each other), then the score, the smaller diff and the
lower cost.

**Plan critic.** After **Plan** proposes a plan, the reviewer role checks it
against the task and the project map and lists missing steps, risky steps and
untested assumptions. The plan card shows **Critic: N concerns** (expandable);
running the plan passes the concerns to the agent, and in autonomous mode the
agent revises the plan once with them before executing. Set
`plan.critic: off` to disable it.

**Design decision.** An autonomous task in a new project (no files yet
other than `.md` documents) starts with one extra call before any code is written: the `think`
role (the reviewer role if there is none) numbers the requirements of the
task, compares two or three options against all of them, picks one and names
the riskiest requirement to check first. The decision is shown at the start
of the run and added to the task. A task that leaves no design choice open
gets nothing added. It is one call, at most three minutes, and a failure
never stops the run. Set `plan.decision: off` to disable it.

**Confidence bets.** Before running a verification command (tests, build,
vet, lint) the agent states the probability that it passes (the `bet`
parameter of `bash`). Gregal compares it with the result, shows a chip on the
tool row (`bet 80% ✓`), adds it to the #retro evidence and stores it in
`<data>/bets.jsonl`. `GET /api/calibration?scope=session|project|all` returns
the calibration summary (Brier score, mean predicted probability, pass rate,
buckets). `agent.bets: off` disables bets; `agent.bets: side` also asks the
chat role for a probability when the model did not give one (one small extra
call per check).

## Lifecycle Hooks

Besides `hooks.post_edit` (a command run after every successful write/edit,
with `{file}` replaced) and `hooks.diag`, the `hooks:` section accepts commands
for six lifecycle events. They run in every client (terminal, web, desktop,
headless, Telegram) because they live in the shared agent engine:

```yaml
hooks:
  post_edit: "gofmt -w {file}"
  session_start:
    - command: ./scripts/context.sh        # stdout is added to the first prompt
  user_prompt:
    - command: ./scripts/check-prompt.sh   # exit 2 blocks the turn
  pre_tool:
    - command: ./scripts/guard.sh
      matcher: "bash|write|edit|patch"    # anchored regex on the tool name
      timeout_s: 10
  post_tool:
    - command: ./scripts/lint-note.sh
      matcher: "write|edit"
  stop:
    - command: ./scripts/tests-green.sh    # can ask the agent to keep working
  pre_compact:
    - command: ./scripts/backup-transcript.sh
  stop_max_continues: 3
```

Each command runs through the system shell in the session workspace, with
`GREGAL_EVENT`, `GREGAL_SESSION`, `GREGAL_WORKSPACE` and `GREGAL_TOOL` in the
environment, and receives a JSON object on stdin: `event`, `session`,
`workspace`, `mode`, and per event `tool` + `args` (pre_tool, post_tool),
`result`/`error` (post_tool), `prompt` (user_prompt, stop), `answer` and
`stop_count` (stop), `messages` and `tokens` (pre_compact).

| Exit / output | Meaning |
|---|---|
| exit 0, plain stdout | Context for the model: appended to the prompt (session_start, user_prompt) or to the tool result as `[hook] …` (post_tool). |
| exit 0, JSON stdout | `{"decision":"allow\|deny\|ask","reason":"…","continue":true,"context":"…"}`. |
| exit 2 | Block: stderr (or stdout) is the reason. For `stop`, exit 2 means "continue". |
| other exit, timeout | Non-blocking warning shown in the activity; the action goes on. |

- `session_start` runs on the first turn of a new conversation.
- `user_prompt` can add context or block the turn (the reason is shown as the
  turn error).
- `pre_tool` runs after the permission policy: `deny` blocks the call (the UI
  shows it as a blocked tool and the model receives the reason), `ask` forces
  an approval even for tools that would run directly (a remembered approval
  does not skip it), and `allow` skips the policy's confirmation. Policy
  denials cannot be overridden by a hook. Subagents apply pre_tool too; there,
  `ask` blocks because nobody can answer.
- `post_tool` can append a note for the model to the tool result.
- `stop` runs before the turn ends with an answer; `{"continue":true,"reason":…}`
  sends the reason back to the agent as a new instruction, at most
  `stop_max_continues` times per turn (default 3). It does not run on forced
  summaries (step budget exhausted).
- `pre_compact` runs before the conversation history is summarized. It cannot
  stop the compaction.

The default timeout is 10 s (`timeout_s`, up to 600). Cancelling the turn (Esc,
Stop) kills the hook and its child processes. Hooks are your own trusted
commands, like `post_edit`: they run with your privileges. In the terminal UI,
`session_start`, `user_prompt`, `pre_tool` and `stop` run synchronously in the
engine, so a slow hook pauses the screen until it ends or times out.

## MCP Connectors

Gregal connects to Model Context Protocol servers in two ways:

```yaml
mcp:
  files:                         # local server over stdio
    command: npx
    args: ["-y", "@modelcontextprotocol/server-filesystem", "/home/me/notes"]
  linear:                        # remote server: Streamable HTTP
    url: https://mcp.linear.app/mcp
  internal:
    url: https://mcp.example.com/sse
    transport: sse               # legacy HTTP+SSE (2024-11-05)
    headers: {X-Api-Key: "${INTERNAL_MCP_KEY}"}
  github:
    url: https://api.example.com/mcp
    oauth: {client_id: my-client-id, scopes: [repo]}
```

- `transport` is optional: a `command` means stdio and a `url` means Streamable
  HTTP; if a server answers the first POST with 400/404/405 Gregal falls back to
  the legacy SSE transport. Header values may use `${VAR}`; they are expanded
  when connecting and saved unexpanded.
- **OAuth 2.1.** When a remote server answers 401, Gregal discovers its
  authorization server (protected resource metadata, then authorization server
  metadata), registers itself dynamically if the server offers it (otherwise set
  `oauth.client_id`), and uses the authorization code flow with PKCE (S256) and
  the `resource` parameter. Tokens are stored in
  `~/.local/share/gregal/mcp-oauth.json` (or `$GREGAL_DATA_DIR`) with 0600
  permissions and are refreshed automatically. Startup never opens a browser:
  a server that needs authorization shows **Needs authorization**.
  - Web and desktop: **Connectors / MCP** page → **Connect**. The authorization
    page opens in your browser and returns to `/api/mcp/oauth/callback` on the
    local server; the page refreshes when the server is connected.
  - Terminal: `/mcp connect <name>` prints the URL to open; a temporary
    listener on `127.0.0.1` receives the callback. `/mcp disconnect <name>`
    forgets the token.
- **Import from other tools.** `gregal mcp import` (and `/mcp import` in the
  terminal) reads the MCP servers already configured in Claude Code
  (`.mcp.json`, `~/.claude.json`, including this folder's project entry),
  Codex (`~/.codex/config.toml`, or `$CODEX_HOME`) and opencode
  (`opencode.json[c]` in the folder and in `~/.config/opencode`), shows what
  would be added and writes nothing until you confirm. Flags: `--from
  claude,codex,opencode`, `--only name1,name2`, `--dry-run`, `--yes`; in the
  terminal `/mcp import` previews and `/mcp import yes [names]` writes and
  connects. Servers disabled in the source, names that already exist with a
  different definition and names found twice are skipped and listed. Secrets
  are never printed: the preview shows environment and header values as
  `***`, and `--token` style arguments and URL query keys are masked. Values
  written in the other tool's file are copied as they are into `config.yaml`
  (0600), but references stay references: Codex's `bearer_token_env_var`
  becomes `Authorization: Bearer ${VAR}`, and an OAuth client secret from
  opencode is not imported.
- **Tools** appear as `mcp_<server>_<tool>` and ask for confirmation by default
  (`permissions.tools` can change that). A server marked `readonly: true`
  declares that its tools only read: they run without a prompt, also in the
  read-only modes (chat, goal, inspect) and in autonomous mode. An explicit
  `permissions.tools` entry still wins. Only set it for servers you trust to
  be read-only.
- **Resources.** If a connected server exposes resources, the agent gets
  `mcp_resource_list` (optional `server`) and `mcp_resource_read`
  (`server`, `uri`).
- **Prompts** become slash commands `/mcp__<server>__<prompt>` in the terminal
  (with completion) and in the web command palette. In the terminal, arguments
  go after the command, positionally or as `key=value`; the web palette asks for
  each argument and puts the expanded prompt in the composer for review.
- The **Connectors / MCP** page shows each server's transport, status,
  authorization state and number of tools and prompts, with Connect/Reconnect,
  Disconnect and Remove buttons and a form to add a server (URL or local
  command). Adding and removing write `config.yaml` and are restricted to the
  administrator when the server has users.

### Recommended servers

Start with two or three and add more only when a task asks for it: every server
adds its tools to each prompt (cost, and more chances to pick the wrong one) and
one more place with access to your data. With the defaults below the server
stays out of the way.

| Server | What it is for | Launch | Flags that keep it quiet |
|---|---|---|---|
| **Playwright** ([options](https://playwright.dev/mcp/configuration/options)) | A real browser: click, fill, read the accessibility tree | `npx @playwright/mcp@latest --headless --isolated` | `--headless` (no window), `--isolated` (no saved profile), `--caps=` to drop vision/pdf/testing, `network.allowedOrigins` to scope |
| **Filesystem** ([README](https://github.com/modelcontextprotocol/servers/blob/main/src/filesystem/README.md)) | Read and write files under an allow-list | `npx -y @modelcontextprotocol/server-filesystem /path/one /path/two` | `--read-only`, `--read-only-dir`, `--confine-roots`; it refuses to start without a directory |
| **Context7** ([repo](https://github.com/upstash/context7)) | Versioned library docs inside the context | `https://mcp.context7.com/mcp` (bearer key) | only two tools; pass the library id and version so it skips the lookup |
| **GitHub** ([repo](https://github.com/github/github-mcp-server)) | Repos, issues, PRs, Actions | remote OAuth, or `docker run -i --rm -e GITHUB_PERSONAL_ACCESS_TOKEN ghcr.io/github/github-mcp-server` | `--read-only` (or `GITHUB_READ_ONLY=1`), `--toolsets=repos,issues,pull_requests`; a read-only PAT does **not** remove the write tools |
| **Chrome DevTools** ([repo](https://github.com/ChromeDevTools/chrome-devtools-mcp)) | Performance traces, network, console | `npx -y chrome-devtools-mcp@latest --no-usage-statistics` | `--no-usage-statistics`, `--no-performance-crux`; it drives your own Chrome, so keep it off by default |
| **Postgres** ([repo](https://github.com/crystaldba/postgres-mcp)) | Schema, EXPLAIN, index health | `docker run -i --rm -e DATABASE_URI crystaldba/postgres-mcp --access-mode=restricted` | `--access-mode=restricted` (read-only plus a safe parser); credentials in `DATABASE_URI`, never in `config.yaml` |
| **Notion** / **Slack** | Pages and databases / messages and channels | remote OAuth: `https://mcp.notion.com/mcp`, `https://mcp.slack.com/mcp` | connect them on demand; grant read-only scopes and the narrowest workspace |

Every server also honours Gregal's own switches: `timeout_s` (default 10 s),
`readonly: true` for servers you trust to only read, and `permissions.tools`
for per-tool allow/deny. `gregal mcp import` copies definitions from Claude
Code, Codex or opencode as they are; review the write tools before enabling
them.

## Gregal as an MCP Server

`gregal mcp serve` runs Gregal as an MCP server over stdio, so another MCP
client can hand it work. It exposes three tools:

- `gregal_run` — `task` (required), `mode`, `workspace` (absolute path; default
  the directory where the server started or `--workspace`), `auto_approve`,
  `max_steps`, `verify`. It runs a headless turn (like `gregal -p`) and returns
  JSON with `answer`, `changed_files` (from `git status` before and after; from
  the write tools outside git), `steps`, `tools_used`, `exhausted`, `verified`
  and `session` (the run is saved as a conversation). Runs are serialized; an
  MCP cancellation stops the turn.
- `gregal_sessions_list` — saved conversations (`limit`, `workspace`).
- `gregal_session_get` — one conversation (`name`, `max_messages`).

Add it to Claude Code:

```sh
claude mcp add gregal -- gregal mcp serve --workspace /path/to/project
```

Other clients (Cursor, Claude Desktop, another Gregal) use the usual JSON:

```json
{"mcpServers": {"gregal": {"command": "gregal", "args": ["mcp", "serve", "--config", "/home/me/.config/gregal/config.yaml"]}}}
```

or, in Gregal's own `config.yaml`, `mcp: {gregal: {command: gregal, args: [mcp, serve]}}`.
Without `auto_approve`, actions that need approval are denied, exactly as in
`gregal -p`; `autonomous` mode cannot be combined with `auto_approve`. The
protocol uses stdout; progress goes to stderr.

### Using Claude models from Gregal (`mcp claude`)

If your only access to Claude is a subscription (Pro/Max/Team/Enterprise, no
API key), `gregal mcp claude` lets Gregal call Claude through the `claude` CLI
you are already logged into. It is not a provider of the engine: it is an MCP
tool, `claude_ask`, that the agent calls for specific cases (a second opinion, a
review, a hard sub-task). Register it in `config.yaml`:

```yaml
mcp:
  claude: {command: gregal, args: [mcp, claude, --model, sonnet]}
```

`claude_ask` takes `prompt` and optionally `system`, `model`, `effort`,
`session`/`keep_session` (continue a conversation; by default nothing is
stored) and `access`: `none` (default, no tools and no user settings), `read`
(Read/Grep/Glob in the workspace) or `edit` (also Edit/Write; never a shell).
Flags: `--bin` (or `GREGAL_CLAUDE_BIN`) for the executable, `--workspace`,
`--model`, `--timeout`. The child runs with `--strict-mcp-config`, so it cannot
call back into other MCP servers. Check that your organisation's policy allows
using the subscription this way.

## Demo database

Gregal ships a tiny, deterministic demo database so you can try MCP tools,
queries and dashboards without connecting anything of your own. It describes a
fictional European retailer, Northwind Outfitters, with dates anchored to
2026-10-01 (orders cover the previous 24 months), so results are always the
same:

| Table | Rows | Contents |
|---|---|---|
| `regions` | 8 | name, country, manager |
| `customers` | 800 | segment (Consumer, SMB, Enterprise), region, signup date |
| `products` | 60 | category, price, cost, launch date |
| `orders` | 6000 | date, customer, product, channel, status, promo, quantity, discount, revenue, cost, profit (seasonality, growth and promotions included) |
| `marketing_spend` | 120 | monthly spend, impressions, clicks and conversions per channel |
| `support_tickets` | 1500 | priority, status, category, resolution hours, CSAT |

`gregal mcp demo` serves it as a read-only MCP server over stdio. It is
generated in memory at startup (a few MB, a few milliseconds) and touches no
files. Tools:

- `list_tables` — tables with row counts, descriptions and joins.
- `describe_table` (`table`) — columns, types, joinable tables and five
  sample rows.
- `query` — a structured query, not SQL: `table`; `select` with columns or
  aggregates `sum`, `avg`, `min`, `max`, `count(*)`, `count(col)`,
  `count_distinct(col)`, each optionally `… as name`; `filters`
  `[{col, op, value}]` with `=`, `!=`, `>`, `>=`, `<`, `<=`, `in`, `not_in`,
  `between`, `contains`; `group_by` with columns or date buckets `day()`,
  `week()`, `month()`, `quarter()`, `year()`; `order_by` like `"revenue desc"`;
  `limit` (default 100, max 200). Columns of related tables use dots
  (`customers.segment`, `products.category`, `regions.name`) along a fixed set
  of joins: orders and support tickets → customers and products, customers →
  regions. Results are JSON `{columns, rows, total_rows, truncated}`.

It also exposes the resource `demo://schema` (the schema in Markdown) and the
prompts `/mcp__demo__sales_dashboard` and `/mcp__demo__support_kpis`.

In the web and desktop app, **Connectors / MCP → Add demo database** adds it in
one click (command: the running Gregal executable with `mcp demo`,
`readonly: true`), and the home page card **Try the demo data** (also offered
in an empty **Plots & dashboard** library) adds it if needed and asks the agent
for a sales dashboard: monthly revenue, revenue by category and by region, and
support tickets by priority as `gregal-plot` charts. Save them with **Add to
dashboard**; a dashboard named "Demo sales" keeps them together. Remove the
connector like any other. In `config.yaml` it looks like:

```yaml
mcp:
  demo:
    command: /path/to/gregal
    args: [mcp, demo]
    readonly: true
```

## Subagents, Team Tools, Side Questions and Memory

### User-defined subagents

Put Markdown files with YAML front matter in `.gregal/agents/*.md` (project)
or `~/.config/gregal/agents/*.md` (user; the project wins on name clashes):

```markdown
---
name: test-runner
description: Runs the test suite and reports failures with file and line
tools: [read, grep, glob, bash]
mode: inspect        # inspect (default, read-only) or code (may write)
max_steps: 15        # default 12, max 40
model: openrouter/qwen3-coder   # optional: provider/model or just a model
# role: chat         # optional: use a configured role instead
---
Run the narrowest test command first. Report only failures.
```

The agent sees the list (name and description) in its system prompt and can
pass `agent: test-runner` in a `delegate` task. Code-mode subagents write only
when the session works in an isolated worktree (`--worktree`, Changes page) or
when you approve each change (the usual approval card in the web); otherwise
they stay read-only. In the terminal there is no approval for subagents, so
outside a worktree they are read-only. Caps stay at 4 per call and 8 alive.
`/agents` in the terminal and the Agents page (Team run tab, "Defined agents")
list them; the workshop bays show the subagent name.

### Subagent types in `config.yaml`

Besides the Markdown files, `agent.subagents` defines named types the agent
picks with `agent: <name>` in a `delegate` task. Each has its own model, tools,
mode, steps and time limit. The model can be any provider you configured
(OpenAI-compatible, local or remote); give a `role` or a `model`
(`provider/model` or just a model of the same provider). Without either it uses
the `delegate` role, or `code`. A file in `.gregal/agents/` with the same name
replaces the config entry.

```yaml
agent:
  subagents:
    explore:                       # reads and reports
      description: Maps code and answers questions about it
      model: local/small-model     # provider/model: here a short-context local one
      tools: [read, grep, glob, symbols]
      max_steps: 10
      timeout_s: 120
    implement:
      description: Writes the files it is given
      role: code
      mode: code                   # writes (isolated worktree or your approval)
      max_steps: 25
      timeout_s: 600
    review:
      description: Reviews a diff and lists problems
      role: reviewer
      tools: [read, grep, glob, bash]
```

A role with `context_window: 122000` keeps a short-context model inside its
window: each subagent compacts to its own role's budget.

**Slow servers.** When the subagents use a local server, the defaults are
conservative, because a child runs on the same slot as its parent and only adds
a round trip: a `delegate` call with one generic read-only task is declined
("do it yourself"; two or more independent tasks, a named type or `files` go
through), each subagent stops at 240 s with what it has gathered, and a
subagent that took over 90 s makes the parent see a `[SLOW: …]` note in its
result (the room shows "slow" on the child). Remote providers get 480 s, no
note and no declining. Tune it:

| Key | Meaning |
| --- | --- |
| `agent.subagent_timeout_s` | Seconds per subagent; `0` automatic, negative none. A type's `timeout_s` wins. |
| `agent.subagent_warn_s` | Seconds before the parent is warned; `0` automatic, negative never. |
| `agent.subagent_single` | `auto` (decline only with a local server), `allow` or `decline`. |
| `agent.parallel_subagents` | Subagents at once; `0` automatic (1 local, 4 remote). |

### Team runs with tools

On the Agents page, Team run tab, "Roles use tools" (on by default, remembered
by the browser) lets the roles work on the real project: the researcher reads
files and the web, the reviewer also runs read-only checks (inspect-mode
`bash`), and the builder edits code with your session permission policy.
Actions that need permission appear as an approval card on the Team page.
The coordinator stays tool-free. A flow node can name a defined subagent
("Subagent" field in the flow editor) to use its model, tools and prompt.

### Side questions and recaps

While a turn runs, type `/btw <question>` in the composer (web or terminal):
the chat role answers from a copy of the transcript and live trace in a small
aside card. The main run is not interrupted and the question is not added to
the history. `/recap [N]` summarizes the last N requests (default 3). In the
web, when you come back to a session with activity you have not seen, a
"Recap" button summarizes what happened since you left.

### Project memory

After a code turn that applied edits, Gregal may propose up to two durable
project notes and writes them to `.gregal/memory.md` itself (nothing to
approve: the web leaves a short notice with "Undo" and the terminal says how
many it saved).
Preferences > Project memory lists the notes and "Tidy notes" proposes a
consolidated list (merged duplicates, stale notes dropped) and shows the diff
before writing. From the command line: `gregal memory tidy [--dry-run]
[--yes] [--dir path]` shows the diff and asks before writing.

Both memories (`~/.config/gregal/memory.md` and `.gregal/memory.md`) are an
index: one record per line, grouped by type (preferences, context,
decisions, conventions, commands, gotchas, other), the most recently
reviewed first. Each line is still `- <created>: <one-line summary>`, and a
comment at its end keeps the id, the type and the date of the last review.
Old files are read as they are and take this form the first time something
is written to them.

When a new note says the same as a saved one, the saved one is renewed
instead of duplicated, and when it only adds detail it replaces it. When a
note Gregal learned on its own contradicts a saved one, nothing is
overwritten: it waits under "Pending confirmation" and the agent asks you
which one is right (the `memory` tool then keeps the new one, the old one or
both). The agent can also save, update and forget project notes itself with
that tool.

Every now and then Gregal reviews each memory after a code turn: when it was
never reviewed, after 10 new or changed records, or 30 days after the last
review if something changed. The review merges duplicates, classifies the
records, marks stale ones (they stay in a "Stale" section, out of the prompt,
and go at the next review) and rewrites the index, keeping a copy in
`memory.md.bak`. It never adds facts. Configure or disable it in
`config.yaml`:

```yaml
memory:
  review:
    enabled: on      # off: never review on its own
    every_new: 10
    every_days: 30
  conflict_check: on # off: learned notes are not compared with the model
```

`gregal memory review [--dir path | --user]` runs a review right away.

## Office Documents

Gregal creates, edits and reviews Word, PowerPoint and Excel files
(`.docx`, `.pptx`, `.xlsx` and the templates `.dotx`, `.potx`, `.xltx`)
without Python or Office installed:

- **Word**: markdown becomes real Word structure (Heading styles, numbered
  and bullet lists, tables with header rows, quotes, code, links, images,
  table of contents, page breaks), with a cover, header and page numbers.
  Editing keeps the formatting of every fragment, also in headers, footers,
  footnotes and comments. Changes can be **tracked** (`track: true`; only
  the words that change are marked) and annotated with **comments**.
- **PowerPoint**: a built-in 16:9 theme with nine layouts (title, section,
  content, two columns, comparison, big number, picture, title only, blank),
  native editable charts, styled tables and speaker notes. Five themes
  (`default`, `modern`, `nature`, `elegant`, `mono`) with colour overrides.
- **Excel** (through excelize): formulas rather than values, number formats,
  colour roles (input, formula, link, key assumption, total), frozen headers,
  tables, conditional formats, drop-down validation, comments and native
  charts. `recalc` lists every formula error.
- **Templates**: a corporate `.dotx`/`.docx` keeps its styles, header, footer
  and margins, and `{{markers}}` are filled from `vars`; a `.potx`/`.pptx`
  lends its layouts and colours (`office_read detail=layout` lists them).
- **Visual review**: `office_render` turns the document into images
  (LibreOffice, or Word/PowerPoint on Windows) and runs automatic checks for
  overflowing text, overlaps, shapes off the slide, leftover sample text and
  formula errors. The agent is told to render and fix before delivering.
  Without LibreOffice or Microsoft Office only the structural checks run;
  install [LibreOffice](https://www.libreoffice.org) for the visual review.
- **Safety**: every write goes to the journal (`/rewind` undoes it) and an
  edit that would leave a package structurally broken is refused.

Built-in skills `office-docx`, `office-pptx` and `office-xlsx` carry the
formatting and design rules the agent follows.

## Skills

A skill is knowledge the agent opens when it needs it: the prompt carries
only its name and one line. Yours live in `~/.config/gregal/skills/` (for
every project, seen by Codi and by the winds) and a project's in
`.gregal/skills/`. A skill is a `name.md` file or a folder with a
`SKILL.md` and its own files (`references/`, `templates/`), the format
Hermes Agent, Claude Code and Agent Skills use; the agent opens those files
with the `skill` tool when the skill points to them.

- **Bring them from Hermes.** `gregal skills import` finds Hermes
  (`$HERMES_HOME`, `%LOCALAPPDATA%\hermes` or `~/.hermes`, or `--from DIR`)
  and copies into your skills the ones Hermes learned on its own and the
  ones you installed there, with their files. The ones that come with Hermes
  only with `--all`. Archived skills and names you already have are skipped;
  nothing in Hermes changes and nothing is written until you confirm
  (`--only a,b`, `--dry-run`, `--yes`).

## Knowledge Collections

The **Knowledge** page (sidebar, after Files) holds searchable collections of
documents and notes that the agent consults with the `knowledge_search` tool
and cites as `path · location`. Each collection has a scope:

- **Global**: available in every project. Stored under
  `~/.local/share/gregal/knowledge/` (or `GREGAL_DATA_DIR`).
- **This project**: stored in `.gregal/knowledge/` inside the project, so the
  definition (name, description, sources, notes) travels with the repository.
  Sources inside the project are saved as relative paths; the index files are
  git-ignored automatically and rebuilt on each machine.
- **This session**: only for the current conversation (in the terminal UI,
  for the terminal session).

Create a collection with a name, a description (it helps the agent decide when
to search it) and a scope, then link folders or files (Browse uses the system
dialog in the desktop app and the folder picker in the browser) with optional
include/exclude globs such as `*.md, docs/**` or `**/*.pdf`. Gregal reads
Markdown, plain text and code, HTML (main content), PDF (text layer),
`.docx`, `.xlsx` and `.pptx`; images, archives and binaries are skipped, and
legacy `.doc/.xls/.ppt`, encrypted PDFs and scanned PDFs without a text layer
are listed as unsupported or without text. Folders such as `.git`,
`node_modules`, `vendor`, `dist` and hidden folders are not indexed.

Documents are split into overlapping chunks of about 1,500 characters that
remember their location: heading path and line range, PDF page, sheet or
slide. Indexing runs in the background with a progress bar and is incremental:
**Reindex** only re-reads new or changed files (by size and modification time)
and drops deleted ones; **Full reindex** re-reads everything. Each collection
lists its documents with their status, chunk count and last indexing time, and
can be disabled (kept, but neither searched nor shown to the agent) or
deleted (the index goes; source files are never touched). You can also add
short notes to any collection.

The search box at the top tests retrieval across all enabled collections or
one of them. Ranking is BM25 over words, accent- and case-insensitive, and
works offline. For semantic search, configure an OpenAI-compatible embeddings
model; vectors are stored with the index and results combine both rankings:

```yaml
knowledge:
  embeddings: {provider: openai, model: text-embedding-3-small}
  max_files: 2000     # per collection
  max_mb: 200         # read per collection
  max_file_mb: 25     # larger files are skipped
```

The system prompt lists the enabled collections (name, scope and description),
so the agent knows when to search them and is asked to cite the passages it
uses. `knowledge_search` is allowed in every mode. `knowledge_note` (the agent
saving a note) asks for approval, is denied in Chat, Inspect and Goal modes,
and runs without asking in Autonomous mode (like everything else there);
without a collection name it goes to the session's "Session
notes".

The page also shows the built-in memories: the **user memory**
(`~/.config/gregal/memory.md`, `/remember`) and the **project notes**
(`.gregal/memory.md`, `/nota`) can be edited and saved; if the file changed
meanwhile, Gregal reloads it and shows your version instead of overwriting.
`AGENTS.md`/`CLAUDE.md` are shown read-only. In the terminal UI,
`/knowledge` lists the collections and `/knowledge search <query>` tests a
search. On servers with configured users, only administrators change global
collections and the user memory, and source folders must be inside the user's
roots. The HTTP API is documented in `docs/api-contract.md`.

## References

### Website Prototypes


In Team, choose Create a website, adapt the task, configure an active model,
then start the team. Roles collaborate on text and code without tool access.
Select the builder or reviewer to open a complete HTML deliverable in the side
preview or download it as `website.html`. Partial documents are not offered
as previews. The local demo is scripted and does not use a provider.

The HTML preview runs in a sandboxed frame without same-origin access, with
external resources, fetch requests and form submissions restricted by CSP.
It is not a full browser sandbox or a deployment. Review generated code before
opening downloaded HTML outside the preview or publishing it.

- [Getting Started](getting-started.md)
- [HTTP API contract](api-contract.md)
- [Compatibility notes](compatibility.md)
- [Security policy](../SECURITY.md)
- [Contributing](../CONTRIBUTING.md)
## Model Request Time Limits

A streamed model step is cut when the provider sends nothing at all for five
minutes (autonomous) or four minutes (interactive modes): this is a silence
limit, so a slow model that keeps streaming is never cut, and a hard ceiling
(30 minutes, 60 autonomous) still ends a runaway step. Steps that are not
streamed (Telegram, some side calls) keep a whole-step limit of 20 minutes
autonomous and four interactive. Set `agent.model_timeout_s` to a value from
1 to 1200 seconds to override both, or use `0` for automatic selection.
Retries share the same step deadline. Cancellation still stops the request.
Autonomous requests are also bounded by the remaining `max_minutes` budget;
when that budget expires, pending tools are discarded and a final summary is
requested separately, with its existing bounded time limit. A step cut for
silence is asked again once (a request stuck on the server usually goes
through the second time); a second one ends the turn. Subagents (`delegate`)
have the same silence limit and single retry.

A proxy that answers HTTP 524 (Cloudflare: the origin took more than ~100
seconds) is not retried with the same request: from then on, Gregal streams
every call to that endpoint, so the bytes arrive at once and the proxy does
not cut them.

## Chat plots and dashboard

Ask Gregal for a chart from your project data. Fenced `gregal-plot` blocks
render inline as line, bar, scatter, area, horizontal-bar, pie, doughnut, or
radar charts with a data table and PNG/JSON
downloads. Use **Save plot** or **Add to dashboard** to keep a snapshot.

The same data-only chart contract is used by the shared backend, web/desktop,
and Android. Area charts accept signed values and fill to zero; horizontal
bars accept signed values and grouped series. Pie and doughnut charts need
exactly one nonnegative series with at least one positive value. Radar charts
need 3–32 categories and nonnegative values (all-zero is allowed). Every series
must contain one finite number per label; the generic limits remain 2000 labels
and 20 series. Scatter labels are finite numeric x coordinates as strings.
Charts accept data, not JavaScript, HTML, or executable Chart.js options.

Open **Plots & dashboard** in the sidebar to browse the project's library
or dashboard. Import JSON, edit data and titles, add notes, change card width,
reorder cards, and delete plots. Libraries persist on the server per user
and project across restarts. Saved snapshots do not refresh automatically.

Create and name multiple dashboards with **New dashboard**, then use each
plot's **Move to dashboard** selector to assign it. Deleting a dashboard keeps
its plots in the library. Search by title, note or source session and use
**Export collection JSON** to download a copy of all dashboards and plots.

## Project Map and Symbol Search

In code, autonomous, inspect and goal modes, each turn starts with a project
map attached to your message: the file list, the git status and any small file
the task names. For Go, JavaScript/TypeScript, Python, Java, C# and Rust
projects the map also carries a compact **symbol section**: the top-level
functions, methods, types, classes, interfaces, enums, traits and constants of
the files most relevant to the task, one line per file
(`path: Name(f) Type.Method(m) …`). Relevance comes from the identifiers in the
task (split on camelCase and snake_case) matched against symbol names and file
paths, plus a boost for files you are changing (git status) or changed
recently. The section stays within about 1,200 tokens; set
`GREGAL_REPOMAP_TOKENS` to change the budget or to `0` to turn it off.

The symbol index is built with Go's own parser for Go and with lightweight
pattern matching for the other languages. It follows the same file rules as
the map (git's file list when available, no `vendor`/`node_modules`, files up to
256 KB), lives in memory per workspace and only re-reads files whose size or
modification time changed. On very large repositories the first build stops
after 300 ms and the map says the index is incomplete; later turns continue
where it stopped. The map is only repeated when the file list or git status
changes, or when the task names a symbol literally (for example
`MapaProjecte`): then only the relevant symbols are attached.

The agent also has a read-only `symbols` tool, allowed in every mode like
`grep` and `glob`. It searches the same index by name (`query`, a
case-insensitive substring such as `Decide` or `Policy.Decide`, or a regular
expression with `regex: true`), `kind` (`func`, `method`, `type`, `struct`,
`interface`, `class`, `enum`, `trait`, `impl`, `const`, `var`), `file` (a glob
such as `internal/**/*.go`), `exported` and `limit` (default 50, maximum
200), and returns `path:line kind name — signature`.

### Language servers (`lsp` tool)

When a language server is installed and on `PATH` (`gopls`,
`pyright-langserver`/`basedpyright-langserver`/`pylsp`,
`typescript-language-server`, `rust-analyzer`, `clangd`), the agent gets an
`lsp` tool. It takes `path`, `line` (1-based, as `read` shows it) and
`symbol` (the name on that line) or `column`, and one `operation`:

- `definition`: where the symbol is defined;
- `references`: every use across the project (up to 80 lines);
- `hover`: type and documentation;
- `diagnostics`: the file's errors and warnings (no line needed);
- `rename` with `new_name`: renames the symbol in every file, leaving
  strings, comments and unrelated names with the same text alone. It is
  written like any edit (undo and `/rewind` work), asks for approval in
  `code` mode like `edit`, and is denied in read-only modes. Edits outside the
  workspace, or to a file that changed while the rename was computed, are
  refused.

When a server is available the mode rules also tell the model when to pick
`lsp` (the uses of one specific symbol, its definition or type, a rename
across files), and the read-only explorer subagent has it too (rename is
denied there). Without a server the line is not added.

Servers start on first use, one per language and workspace, and stop with
the run. Nothing is downloaded. The diagnostics shown after each edit still
come from the command-line checks (`go vet`, `tsc`, pyright/mypy), which
need no running server. Configuration:

```yaml
lsp:
  mode: off            # remove the tool
  servers:             # replace or add a server per language
    java: {command: [jdtls], extensions: [.java]}
```

## Export and Share Conversations

In the web and desktop apps, **⋯ → Export** (current conversation) or the
**⤓** button on a row of the conversation list (saved conversation) opens the
export menu:

- **Markdown (.md)** or **Self-contained HTML (.html)**: user messages, the
  assistant's work groups (collapsed, with each tool call's name, arguments and
  truncated result) and the final answers. The project map and other internal
  context (system prompt, hook context, compaction summaries, internal
  guidance) are never included. The HTML file has inline CSS and no scripts or
  external assets.
- **Hide keys, secrets and home paths** (on by default) replaces API keys and
  tokens (`sk-…`, `ghp_…`, `xoxb-…`, `AKIA…`, JWTs, `Bearer …`, `api_key=…`,
  PEM private keys), the secret values from your config (provider keys, the
  Telegram token, MCP env/headers) and secret-named environment variables with
  `[REDACTED]`, and home directories with `~`. **Also hide e-mail addresses**
  replaces addresses with `[email]`.
- **Create share link** stores a read-only, always-sanitized HTML snapshot
  under `<data dir>/shares/` and copies its `/share/<id>` URL. The id is
  random (160 bits) and is the only key: anyone who has the link and can reach
  your Gregal server can open it, without the API token. Pages are served with
  a script-free Content-Security-Policy. **Preferences → Shared links** lists
  your links and revokes them (a revoked link returns 404).

### Publishing a page the agent built

When the agent shows you a page in the preview (a standalone HTML page or a
Markdown document), **Publish** puts a copy on your Gregal server with a link
anyone can open in a browser, without the app or the key. On the phone it is
in the preview's top bar and next to the preview chip above the composer; you
get the link with **Copy** and **Share** (the Android share sheet). On the
desktop and web, the ⇪ button in the preview panel publishes and copies the link.

- **It's a copy.** Later changes don't reach the link until you publish again;
  **Publish this version** (⇪ again on the desktop) replaces the content and
  keeps the same link.
- **Which address.** If the server knows its public address
  (`GREGAL_PUBLIC_URL`, set by the installer with `--domain`), the link uses
  it. Otherwise it uses the address you connected with: a home IP only works on
  your network, and Gregal running inside the phone only on that phone. The app
  tells you when that is the case.
- **Unpublish** (or revoke it in **Preferences → Shared links**, where
  published pages are listed with the conversation links) deletes the copy;
  the link returns 404. Only you can update or unpublish your pages.
- **Limits.** 10 MB per file, 20 MB and 1,000 files per page, 100 published
  pages per user. Pages don't expire unless the API is asked to
  (`expires_days`).
- **Isolation.** Pages are served at `/share/<id>/` with a sandboxed
  Content-Security-Policy: their scripts run, but in an isolated origin that
  can't read your Gregal session or call its API with your key.

In the terminal, `/export` writes the current conversation to a Markdown file
in the working directory and prints the path. `/export html` writes HTML,
`/export md notes/chat.md` chooses the path, `--redact` sanitizes as above and
`--emails` also hides e-mail addresses.

## Winds as specialist helpers

A wind is a helper with a trade (its role), and it gets better at that trade
over time. Ask it for real work in its chat ("make me a snake game I can open
on my phone", "a shopping list app that saves on the server") and it does the
whole job on the Gregal server, also when you ask from the phone.

- **Where it works.** Every project gets its own folder,
  `~/gregal/projectes/<name>` (or `$GREGAL_PROJECTES`). The wind's reply always says the folder.
- **Permissions.** Asking a wind for something is the approval for normal work
  inside that project folder: writing files, `npm install`, `pip install`,
  `node`, `python`, `go build`, testing its own server with `curl` on
  `127.0.0.1`. It works like this even when the main chat is in **Ask**; only
  **Plan** keeps a wind read-only. What stays blocked: anything outside the
  project folder, destructive commands, `sudo`, downloads with `curl`/`wget`
  from the internet (it reads pages with its web tools instead), `git push`,
  commits and external connectors. If something it wanted could not run, the
  reply ends with one short line saying what and why; the wind keeps working
  another way instead of stopping.
- **Static sites and browser games** are published with the same one-tap
  publishing as above: the wind calls **publish** and gives you a
  `/share/<id>/` link that opens on any device. Publishing the same folder
  again keeps the same link.
- **Apps that need a server** (an API, data saved on the server, a
  multiplayer game) run as **managed apps**: Gregal starts the command in the
  project folder with a free port in `PORT`, keeps it running after the chat,
  restarts it if it crashes, starts it again when the server restarts, and
  serves it at `/apps/<id>/` (from the phone too). The wind gives you that
  link. `GET /api/apps` lists them with their status, and an app can be
  stopped, restarted or removed (`POST /api/apps`); the wind can read its logs.
  Apps run in an isolated origin like published pages: they can't read your
  Gregal session, and they must use relative URLs.
- **Links that open where you asked.** The links in a wind's reply use
  `GREGAL_PUBLIC_URL` when it is set, otherwise the address your device used
  to reach the server.

### Teaching a wind

Write **"aprèn a …"**, **"learn …"**, **"estudia …"** or **"fes-te expert en
…"** at the start of a message ("learn to make web games"). The wind answers at
once and studies in the background (the face shows it searching and reading):

- for a craft it researches the current way to do it, **practises** in its own
  folder (`projectes/_practica/<wind>/<topic>`), checks that the example
  really works, and writes a **playbook**: when to use it, a checklist from an
  empty folder to a published link, the commands that worked on this server,
  a minimal template, known errors and fixes, and how to publish or serve;
- for a subject (a team, a field) it writes a summary with sources.

When it finishes, it says so in its chat. Studying the same topic again
improves the same playbook instead of starting over. The playbook is one of the
wind's knowledge files: you can read and edit it in the wind's profile.

**It also learns by working.** After each job with tools, the wind writes up
to three short lessons from what happened (a command that is missing here and
the one that worked, an error and its fix) into its **Lliçons de feina**
knowledge file, without repeats and keeping the last 40. The latest lessons go
into its instructions for every next job.

### Summoning a specialist

The main agent (web, desktop, Android) has a **wind** tool. When a task matches
a wind's trade it can list the winds with what each one is good at and hand the
task to the best one: the wind does it with its own playbook and lessons, and
the main agent gets the answer, the folder and the links back. The request and
the answer also appear in the wind's own chat. The choice is made from the
wind's role, knowledge files and lessons (`GET /api/winds/specialists?task=…`
shows the ranking and why); if no wind fits, the agent does the work itself.
In **Ask** and **Plan** the main agent does not hand work to winds.
