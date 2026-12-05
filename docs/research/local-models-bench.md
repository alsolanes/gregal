# Local models: what makes Gregal fast and good (benchmark, 2026-12)

Question: with a local model, which Gregal settings finish coding tasks
fastest without losing quality? The answer became the local profile in
[local-models.md](../local-models.md#fast-and-good-the-local-profile-measured).

## Setup

- **Local model:** Qwen3.8-Flash-Next on a home server with a
  llama.cpp-compatible API, one slot, a 122,880-token context and about
  70 output tokens/s. One run at a time: the server never had two tasks.
- **Reference:** `deepseek-v4.1-flash` (hosted), same Gregal build.
- **Gregal:** `-p … --mode autonomous --output stream-json`, a fresh copy of
  the task and a fresh data folder per run, 40-minute limit.
- **Base config (H0):** the provider, `code` with `max_tokens: 8192` and
  `long_run: true`, `reviewer` and `chat` with 1,024, `verify.mode: both`,
  autonomous checkpoints every 10 steps and a review every 2 checkpoints.
  Every variant changes one thing from it.

## Tasks

Nine short tasks, each with an automatic check that the agent never sees
(hidden tests or a script):

| Task | What it asks | Check |
|---|---|---|
| bugfix | Three bugs in a Python module with failing tests | visible tests, tests untouched, hidden tests |
| readcode | Four questions about an LLM client package (sampling, local detection, Ollama `num_ctx`) | answers in `ANSWER.md`, code untouched |
| gocli | A Go CLI that summarises an access log, with `--json` | build, vet, tests, exact JSON on a hidden log (file and stdin) |
| webapp | A notes app in Node with no dependencies: page + REST API + persistence | every endpoint, status codes, survives a restart |
| refactor | Rename a function everywhere and extract duplicated money formatting | tests, hidden tests, no old name, one copy of the code |
| uichart | A bar chart page from `data.json`, then a screenshot and a look at it | headless browser DOM: bar count, order, proportional widths, labels; PNG present |
| rusttoc | A Rust CLI that prints a Markdown table of contents (GitHub slugs, code fences, `--max-depth`) | build, tests, exact output on a hidden file |
| feature | Due dates and priorities in an existing to-do CLI, old files still load | own tests, hidden CLI tests |
| mdhtml | A Markdown to HTML converter (lists, nesting, tables, fences, inline) | own tests, 15 hidden cases (at most 2 may fail) |

The hosted reference takes 20 s to 2.7 min per task.

## Variants

| Name | Change from H0 |
|---|---|
| H0 | none (sampling as it was: only the temperature reached the server) |
| Hsamp | the model card's sampling reaches the server (top_p 0.95, top_k 20, min_p 0 with reasoning; 0.8 / 20 / presence 1.5 without) |
| Hno | Hsamp + `think: "no"` on `code` |
| Hauto | Hsamp + `think: auto` on `code` |
| Hcompact | Hsamp + `prompt: compact` on `code` |
| Hfinal | the release build (main with the max_tokens fix) + Hsamp, as a last check |

## Results

Pass is the hidden check. Times are wall-clock minutes per task, `p` is steps.
Two lines in a cell are two runs.

| variant | bugfix | feature | gocli | mdhtml | readcode | refactor | rusttoc | uichart | webapp | pass |
|---|---|---|---|---|---|---|---|---|---|---|
| hosted | ✅ 0.3m/4p | ✅ 1.6m/11p | ✅ 2.1m/15p | ✅ 2.7m/13p | ✅ 1.6m/19p | ✅ 0.6m/7p | ✅ 2.0m/10p | ✅ 1.1m/14p | ✅ 1.7m/26p | 9/9 |
| H0 | ✅ 0.5m/5p | ✅ 4.3m/18p<br>✅ 4.1m/16p | ✅ 4.4m/11p<br>✅ 4.2m/11p | ✅ 6.7m/9p<br>✅ 6.6m/14p | ✅ 5.4m/28p<br>✅ 6.9m/25p | ✅ 1.2m/12p | ✅ 8.9m/40p<br>✅ 4.3m/22p | ✅ 2.3m/15p | ✅ 6.6m/51p<br>✅ 2.0m/17p | 15/15 |
| Hsamp | ✅ 0.4m/5p | ✅ 2.7m/11p<br>✅ 3.7m/11p | ✅ 2.7m/11p<br>✅ 2.4m/8p | ✅ 15.6m/59p<br>✅ 4.8m/6p | ✅ 3.5m/15p<br>✅ 8.3m/35p | ✅ 1.0m/8p | ✅ 5.7m/21p<br>✅ 3.9m/15p | ✅ 1.8m/13p | ✅ 2.4m/21p<br>✅ 6.5m/48p | 15/15 |
| Hno | ✅ 0.3m/5p | ✅ 1.7m/13p | ✅ 2.2m/12p | ❌ 8.6m/40p | ❌ 8.5m/94p | ✅ 0.8m/11p | ✅ 1.1m/7p | ✅ 1.1m/14p | ✅ 3.0m/29p | 7/9 |
| Hauto | ✅ 0.6m/5p | ✅ 7.3m/19p<br>✅ 2.8m/14p | ✅ 3.7m/18p<br>✅ 3.9m/10p | ✅ 8.8m/8p<br>✅ 8.0m/7p | ✅ 5.0m/24p<br>✅ 4.4m/17p | ✅ 1.6m/19p | ✅ 3.1m/16p<br>✅ 5.0m/14p | ✅ 1.7m/13p | ✅ 5.0m/43p<br>✅ 6.8m/57p | 15/15 |
| Hcompact | ✅ 0.5m/5p | ✅ 7.3m/22p | ✅ 4.7m/13p | ✅ 8.1m/16p | ✅ 7.5m/40p | ✅ 1.2m/8p | ✅ 4.7m/15p | ✅ 10.2m/31p | ✅ 15.2m/50p | 9/9 |
| Hfinal | ✅ 0.5m/5p | ✅ 5.8m/13p | ✅ 4.0m/15p | ✅ 7.9m/14p | ✅ 6.5m/37p | ✅ 1.1m/11p | ✅ 5.8m/16p | ✅ 2.6m/18p | ✅ 5.6m/40p | 9/9 |

Summary. "Minutes" adds up the per-task medians, so one slow run weighs less.

| variant | runs | pass | minutes (9 tasks) | output tokens/run | model calls/run | prompt cache |
|---|---|---|---|---|---|---|
| hosted | 9 | 9/9 | 13.8 | 8,299 | 16.2 | 88% |
| H0 | 15 | 15/15 | 36.2 | 15,024 | 21.1 | 92% |
| **Hsamp** | 15 | 15/15 | **34.3** | 13,008 | 20.8 | 92% |
| Hno | 9 | 7/9 | 27.4 | 6,317 | 27.4 | 90% |
| Hauto | 15 | 15/15 | 35.6 | 13,662 | 20.9 | 88% |
| Hcompact | 9 | 9/9 | 59.3 | 20,062 | 24.2 | 88% |
| Hfinal | 9 | 9/9 | 39.9 | 14,856 | 20.1 | 95% |

## What it says

- **The same run varies a lot.** One task with the same config took 2.0 and
  6.6 minutes, another 4.8 and 15.6. Differences under ~10% in total time
  are noise at this sample size; pass rates and the reasons behind long
  runs say more.
- **Sending the model card's sampling is right and helps a little.** With
  the sampling fix (Hsamp and Hfinal, 24 runs) output tokens per run fell
  about 10% against H0 (13,700 against 15,000) with the same 100% pass rate.
  Time moved within the noise. It is also a bug fix: Gregal computed
  top_p/top_k/min_p/penalties for local servers and then dropped them when
  writing the request.
- **Reasoning on is the safe default.** `think: no` halves the output tokens
  and is the fastest when it works (the Rust CLI in 1.1 minutes against 4-6),
  but it lost two of nine tasks: on the reading question it read the same
  three files 94 times and never wrote the answer, and on the converter it
  ran out of steps with its own tests failing. Not worth it for code.
- **`think: auto` brings nothing here.** Same pass rate and time as Hsamp,
  and the prompt cache fell from 92-95% to 88%: switching reasoning on and
  off changes the template and the sampling from step to step, and on a
  one-slot server every break re-reads the prompt.
- **The compact prompt is the worst for a model of this size.** It drops
  tools such as `bash_background`: the web app took 15 minutes because
  starting the server blocked until the command timed out, and the chart
  page 10 minutes against 2. Keep it for small models (≤ 14B), as Gregal
  already does on its own.
- **What did not matter.** The design decision step answered NONE on every
  task here (it only fires on new projects with an open choice; on the
  two-hour Rust IDE task it took 133 s). Checkpoint reviews took about a
  second each. No task came near the context window (the longest run averaged
  38k prompt tokens per call and nothing was compacted) or cut a call at
  `max_tokens: 8192`. `delegate` was never called.
- **Where the time goes.** On the server, about 95% of a run is the model,
  and almost all of it is generation (~70 tokens/s) with 92-95% of the
  prompt already cached. Fewer output tokens is the lever: correct sampling,
  no wandering, no wasted retries.

## The long task

The two-hour Rust IDE task (`cargo build --release`, `cargo test` with tests
for a notebook parser, a plugin loader and an agent client, README and
DECISIONS) does not fit in two hours on this server, with the old build or
the new one:

| Run | Build | Steps | Calls cut by `max_tokens` | Minutes inside cut calls | End state |
|---|---|---|---|---|---|
| earlier run | v1.124.0 | 150 | 21 | ~20 lost to retries | compiles, no tests running |
| rerun | release build + Hsamp | 167 | 22 (1 write, 21 answers) | 39 of 120 | cut mid-edit, does not compile |
| `max_tokens: 16384` | release build + Hsamp | 144 | 1 (an answer) + 27 subagent handoff notes | 4.6 + 35 in handoff notes | does not compile (15 errors) |

The reference model finished the same task by itself in 82 minutes with 32
tests. The release build no longer doubles the limit on a slow cut call, but
the cuts themselves remain: one call in eight ends at 8,192 tokens, and at
~70 tokens/s each one is two minutes. The reasoning is not what fills them
(the server returns it apart, as `reasoning_content`, and closes it to leave
room for the answer): it is the answer itself.

With `max_tokens: 16384` the main agent's cuts went from 22 to one. The time
then went somewhere else: the agent delegated the Databricks module to a
subagent, and the subagent compacted its history every few steps, each
handoff note a 4,096-token call cut at the limit (about 75 seconds, 27 of
them, 35 minutes). That was a bug: `delegate` computed the subagent's budget
before Gregal had read the server's window, so a LAN server got the 32k
default instead of 122,880. It is fixed in the same change (the window is
resolved on every `delegate` call). The task still did not finish in two
hours: on this server it needs both fixes and more time, not a setting.

## Reproduce

The harness is a set of small scripts outside the repository: per run, copy
the task's seed to a fresh folder, `git init`, run
`gregal -p "$(cat prompt.md)" --mode autonomous --config VARIANT.yml --model PROVIDER/MODEL --output stream-json`
with `GREGAL_DATA_DIR` pointing to a fresh folder, then run the task's
`check.py` in that folder. The final `stream-json` line has steps, calls,
tokens and timings.
