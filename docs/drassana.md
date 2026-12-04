# Drassana: long-running autonomous work on a forge

Drassana ("shipyard") works through a software project piece by piece on GitHub or Gitea, for hours or days, with no one watching. A strong model writes the plan once. A worker model, which can be a small local one, implements one small piece at a time. A reviewer model checks each piece and also looks for new problems to fix. Deterministic code does everything else: the state machine, git, the forge, the merge rules, the limits and the log.

```
plan ─▶ issues ─▶ branch ─▶ implement ─▶ checks ─▶ review ─▶ PR ─▶ CI ─▶ merge into the integration branch
                         ▲      └── fix ◀──┴──────────┴─────────────┘        │
                         └────────────── scout opens new issues ◀───────────┘ (when the queue is empty)
```

PRs go into an **integration branch** (`drassana` by default, created from `main`). Merging that branch into `main` is up to you, once you have validated the work.

## What runs where

| Step | Who | What |
|---|---|---|
| pick | code | The first queued piece whose dependencies are done. Open issues labelled `drassana:ready` are synced into the queue every few minutes. |
| start | code | Creates the backlog item (ready → in_progress) and the issue, or relabels an existing one `drassana:in-progress`. |
| branch | code | Fetches `origin/<base>` and creates the worktree `.gregal/worktrees/drassana-<key>-<run>` on branch `gregal/drassana-<key>-<run>` (`<run>` tells this run's branches from an earlier plan's with the same keys). |
| implement | **worker** | Code mode in the worktree, with no git, no `gh` and no backlog tools. Hard step limit (60) and time limit (45 min). A watchdog stops the run if it has changed no file after 25 steps. |
| check | code | The piece's `check` command, then `drassana.checks` (default `agent.autonomous.verify`). A red check goes to **fix**, at most 4 fixes per piece across all sources. |
| review | **reviewer** | The backlog's independent review (`agent/backlog_review.go`): criterion by criterion against the diff, with the checks that already passed. NOT MET goes to fix, at most twice. |
| pr | code | Commits, pushes the branch (never force, only `gregal/drassana-*`) and opens or reuses the PR into the base. |
| ci | code | Waits until the PR head is the commit that was checked, then polls its checks. Red goes to fix, with the failing job logs. With no CI on the repository, the local checks are the gate. Timeout 60 min. |
| merge | code | Merges only when the PR head is **exactly the commit that was checked and reviewed**, using `--match-head-commit` on GitHub and `head_commit_id` on Gitea. If the branch is behind or conflicts, merges the base into it (never rebases), then runs check, review and CI again. |
| done | code | Backlog item done with evidence, issue labelled `drassana:done` and closed, worktree removed. |
| scout | **reviewer** | When nothing is left in the queue, a read-only run on a detached worktree of the base looks for concrete, confirmed problems. It writes them in the plan format. Valid, new ones become issues `drassana:ready` + `drassana:scout`, at most `scout.per_day` (default 5) per day and one look every `scout.every_hours` (default 6). |

### When it stops or asks

Drassana never waits on a question. A piece that cannot go on becomes **blocked**: attempts are used up, a path is protected, the diff is too big, there is a conflict, the PR was changed by someone else, CI times out, or the worker answers `BLOCKED: <question>`. The reason goes on the issue as a comment with the label `drassana:blocked`, into the backlog item, and into the log. Then Drassana **moves on to the next independent piece**. It only waits, and notifies, when everything left is blocked.

To unblock a piece:
- answer it in the panel, which sends your note to the worker on the next attempt, or
- label the issue `drassana:ready` again on the forge.

The whole run **pauses** in these cases:
- after a release,
- after 3 pieces blocked in a row, which points to a setup problem: the model, the checks or the forge,
- after 8 errors in a row, such as the network or the forge being down.

## Safety rules (enforced in code)

- Never merges red, and never merges a head commit other than the one that was checked.
- Never force-pushes, never pushes the base, and only pushes `gregal/drassana-*` branches.
- Never uses `--admin` (GitHub) or `force_merge` (Gitea) unless `drassana.merge_admin: true`.
- The worker cannot run `git push/commit/reset/rebase/checkout/switch/branch/merge/stash/worktree/tag/clean`, anything with `--force`, or `gh`. It can only use the file, shell and read tools (read, write, edit, patch, grep, glob, symbols, bash, web search and fetch…): every other tool is denied, `git_commit`, `gh_pr_create`, `gh_issue`, `gh_pr`, `backlog`, `question`, `delegate` and MCP tools included.
- Protected paths are `config.yaml` and `.github/workflows/*` by default. A change that touches one blocks the piece.
- A piece changing more than `max_diff_lines` lines (800) is blocked so it can be split.
- Known red checks are tolerated only if listed in `drassana.tolerate`. A red check passes only when every failure it reports is a listed test, and nothing else fails (build, format, lint, panic). A check that timed out, could not run, or whose output was too long to read whole is never tolerated. Otherwise it is a real failure.
- A **dry run** (`dry_run`) creates local branches and commits only: no push, no issue, no PR, no merge.
- Only one process drives a project at a time. The driver keeps a heartbeat file, and a second server or `gregal drassana run` is refused.

## The plan

A strong model writes it in Plan mode, or anywhere else. The format is strict on purpose: a broken plan is refused before anything starts.

```markdown
# Plan: Make the backlog stricter
base: drassana        # optional: where PRs go (default drassana)
from: main            # optional: what the integration branch starts from (default main)

## P1 — Refuse size L items when they start
why: An L item can be started today; it should be split first.
type: bug             # feature | bug | task (default task)
size: S               # S | M  (L is refused: split it)
hints: internal/backlog/backlog.go, internal/backlog/store.go
check: go test ./internal/backlog
release: v1.122.0 "Stricter backlog"   # optional: release PR after this piece
criteria:
- `go test ./internal/backlog -run TestStartRefusesL` passes
- CheckMove to in_progress refuses an item of size L with a message that says to split it

## P2 — …
depends_on: P1
…
```

Rules for whoever writes the plan:
- One piece is one small, verifiable change of one or two files, size S or M.
- Each criterion is checkable by a test or a command. Name the test when you can.
- `hints` are where you **think** the change goes. The worker is told to verify them first and search if they are wrong. Wrong hints cost attempts, not hours.
- `check` is the fastest command that proves the piece.
- Dependencies only where one piece needs another's code.

A prompt that works for the planner:

> Read the repository and write a plan in the Drassana format (docs/drassana.md) for: <goal>. Split it into pieces of size S or M that a small model can do one at a time. Each piece has a why, 1–4 criteria that a test or command can check, hints with the files to change, and a `check` command. Use depends_on only when a piece needs another's code. Answer only with the plan.

Issues written by people work too. A body in the plan format is read as is. Otherwise the text is the why and the checklist items (`- [ ] …`) are the criteria. An issue with no criteria is refused, with a comment.

## Releases

A piece with `release: vX.Y.Z "Title"` adds a release piece right after it. That piece:
- runs `drassana.release.bump` in its own worktree (`{version}` and `{title}` are replaced),
- opens the PR `chore(release): vX.Y.Z — Title`, waits for checks and CI, and merges it,
- runs `drassana.release.after` (tag, build, publish), if you set it, on a detached worktree of the merged base,
- **pauses** the run, so you decide when to go on.

## Configuration

```yaml
drassana:
  worker_role: local          # role that implements and fixes (e.g. a local qwen flash)
  reviewer_role: reviewer     # role that reviews and scouts (default agent.autonomous.reviewer_role)
  checks: ["uv run scripts/check.py"]   # default agent.autonomous.verify
  tolerate: ["transcript-ui", "indicators"]  # tests (or whole commands) already red on the base
  issues: true                # pieces live as issues (default true)
  merge: rebase               # rebase | squash | merge
  merge_admin: false          # --admin / force_merge
  max_diff_lines: 800
  protected: ["config.yaml", ".github/workflows/*"]
  worker_steps: 60
  worker_minutes: 45
  no_progress_steps: 25
  ci_minutes: 60
  release:
    bump: node scripts/release.cjs bump {version} --title "{title}"
    after: []                 # e.g. ["git tag v{version}", "git push origin v{version}"]
  scout:
    enabled: true
    per_day: 5
    every_hours: 6
  forge: auto                 # auto | github | gitea
  gitea_url: https://gitea.example.org
  gitea_token_env: GITEA_TOKEN  # the token is read from this environment variable
```

`forge: auto` uses Gitea when the `origin` remote is on the `gitea_url` host, and GitHub otherwise. GitHub goes through `gh`, which must be logged in. Gitea goes through its REST API with the token from `gitea_token_env`. On Gitea:
- CI is read from the commit statuses of the PR head, which is where Gitea Actions and external CI report.
- Failed CI logs are not available through the API, so the worker only gets the names and links of the failing checks.

## Following and stopping it

- **Web and desktop:** **Drassana** in the sidebar. It has these tabs:
  - **Pieces**: phase, attempts, issue and PR of each piece, plus the answer box for blocked ones.
  - **Issues**: the selector. It lists every open issue of the repository: **Attack** adds `drassana:ready`, **Dismiss** removes it.
  - **Log**.
  - **New plan**: paste, validate and start, with an optional dry run.

  The panel also has Pause (after the current step), Resume and Stop (now; the step is cut short and the state is kept). API: `/api/drassana` (see `api-contract.md`).
- **Terminal:**
  - `gregal drassana validate plan.md`
  - `gregal drassana run plan.md [--dry-run]` runs in the foreground. Ctrl+C stops it, and `gregal drassana run` with no plan resumes it.
  - `gregal drassana status`
- **Files:** the state is at `<data>/drassana/<project>-<hash>/`:
  - `state.json` is written atomically on every transition, which is how it survives restarts. The server resumes runs that were running when it starts.
  - `LOG.md` is the readable log.
  - `log.jsonl` is the same log, machine-readable.
  - `heartbeat` marks the process driving the run.

  Every block, wait, pause and release is also a durable event of kind `drassana` in `/api/v2/events`.
