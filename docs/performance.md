# Agent performance

Measure time to a correct, verified result, rather than only the first token.
Gregal already executes independent read tools concurrently, adds a project map
at the start of a code turn, and supports prompt caching for compatible providers.

## Startup discovery

Web/desktop and headless turns now discover context windows only for the active
role and its fallback. Explicit or already-known windows skip unnecessary
requests. An unrelated slow provider no longer holds up a turn. Global discovery
remains available to the TUI at startup.

The following benchmark isolates discovery with a synthetic 25 ms delay on an
unrelated provider; it makes no generation requests:

```sh
go test ./internal/agent -run '^$' -bench BenchmarkWindowDiscoveryScope -benchtime=5x -count=3
```

On the development Windows machine, all-role discovery took 25.5–25.9 ms and
active-role discovery took 0.15–0.21 ms. This demonstrates removal of that wait,
not a speedup factor for completing real coding tasks. Savings are negligible
when all configured providers are fast or discovery is already cached.

## Reasoning and output budgets

`think: auto` retains the model's default reasoning for decisions and requests
less reasoning after successful mechanical work and for the final synthesis.
For GLM-5.3, GLM-5.3-Flash and GLM-5.3-FlashX, which require reasoning, Gregal
translates that request to `reasoning_effort: low` instead of disabling thinking.
Other models keep the existing `think: no` behavior.

Explicit `think: low`, `medium`, `high` or `max` forwards the corresponding
reasoning effort; the provider must support the selected level. GLM-5.3 supports
`low`, `high` and `max`, not `medium`. Unknown optional fields still use the
existing compatibility negotiation. No effort is added when `think` is unset.
See [Z.ai's model documentation](https://docs.z.ai/guides/llm/glm-5.3) and
[GLM-5.3-Flash parameters](https://docs.z.ai/guides/vlm/glm-5.3-flash).

Too small an output budget can force truncation retries that regenerate the
same work. A larger `max_tokens` cap allows a longer answer; it does not require
the model to generate that many tokens. Choose a cap that fits the task and the
model's context. Keep full diagnostics and verification when comparing speed.

For a trial with an existing coding role, retain its provider/model and adjust
only these fields in a separate private benchmark configuration:

```yaml
roles:
  code:
    # Keep the existing provider, model and other role fields.
    max_tokens: 8192
    think: auto
```

Use a build containing the reasoning compatibility changes for GLM-5.3.
Compare this profile against the original; lower effort is not a guarantee
of the same reasoning quality, and a larger cap does not guarantee no retries.

## Measuring harness changes

Changes to the prompt, history, compaction, edit tools or provider handling
should be measured before and after with the bench suite, repeated:

```sh
./gregal --config my-bench.yaml --eval bench --repeat 10 --eval-baseline   # before
./gregal --config my-bench.yaml --eval bench --repeat 10                   # after
```

`--repeat N` reports, per task, the success rate, `pass@k`, and the median and
interquartile range of steps, seconds, prompt tokens and model calls. Compare
medians, not single runs: with N=3 the interquartile range is still wide, and
10 or more runs per task are needed to detect small differences. Each run also
records the counters that the proposals in
`docs/research/harness-techniques.md` target:

| Change | Watch |
| --- | --- |
| Stable prefix, append-only history | `cache_hit_rate`, prompt tokens per run |
| Native local providers | `cache_hit_rate` from turn 2, seconds, success rate |
| Tolerant edits | `edit_fail_rate`, steps |
| Block-wise masking, head-and-tail truncation | prompt tokens, `compactions`, success rate on t9 |
| Model-family profiles, smaller tool sets | `tool_call_invalid`, first-turn prompt tokens |

All counters are summed into `results/summary.json` per task and for the whole
suite; see [evaluation instructions](../evals/README.md#metrics) for the exact
definitions. Keep the same provider, model, reasoning and output settings
between the two runs, and note that provider-side cache state is not
controlled: alternate the order or discard a warm-up run when comparing
`cache_hit_rate`.

## Turn log (real use)

Every agent turn, wind chat turn, task handed to a wind, and each voice of a
group conversation (rotllana) appends one JSON line to `turns.jsonl` in the data
folder (`~/.local/share/gregal/`, or `GREGAL_DATA_DIR`). The file is private
(0600). When it exceeds 5 MB it moves to `turns.jsonl.1`, and only that previous
file is kept.

```json
{"ts":"2026-11-02T15:25:08Z","kind":"wind","id":"prova","model":"zen/deepseek-v4.1-flash","first_token_ms":2721,"total_ms":3080,"steps":1,"model_ms":3079,"outcome":"ok"}
```

| Field | Meaning |
| --- | --- |
| `kind` | `agent`, `wind`, `wind-task` or `rotllana` |
| `id` | Mode for the agent, wind id, or `rotllana:wind` |
| `first_token_ms`, `total_ms` | Time to the first visible word, and to the end of the turn |
| `steps` | Model calls in the turn |
| `model_ms`, `tools_ms` | Time inside the model calls of the turn's steps, and time running tools. For the agent, automatic review, bets, the final summary, compaction and hooks are in neither: they are what is left of `total_ms` |
| `wait_ms` | Agent only: time stopped waiting for the person to answer an approval or a question |
| `prompt_tokens`, `completion_tokens` | Agent only, when the provider reports usage |
| `outcome` | `ok`, `partial`, `stopped`, `waiting` (parked at a safe point until the person decides; it resumes, so it is not a failure and has no `error`) or `error` (with a short redacted `error`) |

The log records only times, counts and the model name. It never records
conversation text or tool arguments. To compare days, take the median per day
and kind; single turns vary a lot with the provider (a cold first call to the
same model took 16.5 s, and the next two took 2.7 s and 2.9 s):

```sh
node -e "const L=require('fs').readFileSync(process.argv[1],'utf8').trim().split('\n').map(JSON.parse),g={};for(const r of L){const k=r.ts.slice(0,10)+' '+r.kind;(g[k]=g[k]||[]).push(r)}for(const[k,v]of Object.entries(g)){const m=a=>{a=a.filter(x=>x>0).sort((x,y)=>x-y);return a.length?a[a.length>>1]:'-'};console.log(k,'n='+v.length,'first',m(v.map(r=>r.first_token_ms)),'total',m(v.map(r=>r.total_ms)),'steps',m(v.map(r=>r.steps)))}" ~/.local/share/gregal/turns.jsonl
```

## Comparison with OpenCode

OpenCode documents [parallel subagents and specialized exploration agents](https://opencode.ai/docs/agents/).
Those are useful design references, but documentation alone does not establish
which implementation completes a task faster.

For an A/B comparison, use separate clean workspaces, identical task text,
provider endpoint, model, reasoning effort, output budget, tool permissions and
verification commands. Alternate run order, distinguish cold and warm caches,
and repeat each task at least three times. Report median total time, success
rate, model requests, tool requests and tokens. Do not count an incomplete or
unverified result as a faster success.

Gregal's existing `--eval` runner records correctness, elapsed time, steps,
tokens, tools, cache, edit and tool-call counters, with `--repeat N` for
medians and success rates; see [evaluation instructions](../evals/README.md).
`GREGAL_PERFIL=1` adds per-model-call timings to headless runs. Live model runs
consume the configured provider's quota; the startup benchmark above does not.

### Local CLI Observations (2026-10-05)

Both executables were run against the same configured local OpenAI-compatible
model through a loopback validation proxy. The proxy fixed temperature to zero,
the output cap to 4096 tokens and thinking to disabled for both clients. Routing
and fallback were disabled. OpenCode was version 1.2.27; Gregal used the 1.7.9
release candidate. Process startup is included for both executables; compilation,
model discovery and the independent post-run test invocation are excluded.

Each trial used a new disposable Go module, identical prompt and initial files.
Run order alternated Gregal/OpenCode, OpenCode/Gregal, Gregal/OpenCode. Each task
was repeated three times per client. Acceptance tests were restored from the
immutable original fixture and independently executed after each run, preventing
a changed test from making an incorrect implementation pass. All twelve runs
passed without an execution error.

| Task | Gregal Median | OpenCode Median | Median Model Requests | Median Input Tokens |
| --- | --- | --- | --- | --- |
| Repair a function returning the wrong constant | 9.01 s | 19.59 s | 4 / 7 | 21,482 / 44,494 |
| Implement total, average and bounds with edge cases | 13.84 s | 22.14 s | 4 / 7 | 23,120 / 45,660 |

Request/token columns list Gregal first, OpenCode second. The proxy counted
actual upstream requests and provider-reported usage, not an estimate from final
conversation length. Both configurations approved fixture edits and the test
command, without blanket auto-approval. All observed writes occurred inside the
disposable workspaces; neither client was OS-sandboxed. Permission semantics
between the clients are not identical, and these tasks do not test permission
parity. Neither client used delegation or external research.
The first OpenCode constant-repair trial made eight requests; the other trials
made seven. Gregal made four in every trial.

These are small functional smoke tasks, not a general quality benchmark. Provider
cache state and other server load were not controlled, and cold versus warm
inference was not independently measured. Three trials are insufficient for a
statistical performance guarantee. The observations favor Gregal on these two
tasks only; they do not establish parity on large repositories, long reasoning,
tool integrations, UI workflows or complex parallel work. An earlier in-process
Gregal comparison excluded its CLI startup and is not used in this table.

### DeepSeek V4.1 Flash through OpenCode Zen (2026-12-08)

Question: does `deepseek-v4.1-flash` work better in OpenCode than in Gregal and,
if it does, which Gregal factor explains it?

Short answer: overall it does not work better in OpenCode.
- **Success:** 16/18 verified successes for Gregal, 15/18 for OpenCode.
- **Medians:** similar time and token use.
- **Total list cost:** about the same.

OpenCode did win on some tasks. Where Gregal trailed, the clearest cause was Gregal's own per-step trimming of old tool outputs. That trimming broke the provider's prefix cache at almost every step and made the model call tools again. Removing it ([#155](https://github.com/alsolanes/gregal/pull/155)) is the recommended change.

**Setup**

- **Clients and versions:**
  - OpenCode 2.2.7, run as `opencode run --standalone --auto --format json -m opencode-go/deepseek-v4.1-flash`.
  - Gregal v1.117.0-8 (`a193809e`) for the main comparison, and v1.133.0 for the confirmation below.
  - Gregal ran headless: `gregal -p … --output json --auto-approve --no-session --mode code`.
- **Model and endpoint:** both clients used the same model on the same OpenAI-compatible endpoint, OpenCode Zen's Go plan.
  - Gregal speaks chat completions. OpenCode speaks the Responses API on the same endpoint.
  - Neither client sent a temperature or a reasoning effort, so both used the endpoint defaults. Both received reasoning on every step.
- **Measuring proxy:** a loopback proxy sat between each client and the endpoint. It counted:
  - upstream requests;
  - provider-reported input, cached and output tokens;
  - the list cost the endpoint reports per request;
  - tool calls, malformed tool arguments and tool calls written as text (DSML, `<tool_call>`, JSON in content);
  - whether `reasoning_content` was sent back.
- **How Gregal reached the proxy:** through `HTTP_PROXY`, with an `http://` base URL. Gregal therefore still treated the endpoint as remote. A loopback base URL would have switched on local-server behaviour such as sampling profiles.
- **Tasks:** six realistic tasks on two pinned medium repositories, gorilla/mux v1.8.1 (Go) and tinydb v4.9.0 (Python). Each task had an independent check that runs the original tests, restored from the fixture, plus hidden tests the agent never saw:
  - `mux-bug`: an injected regression. A request answers 405 instead of 404 when another route's method matched but this route's query did not. The hidden test also covers the same failure with a header matcher. That is the root cause, though the prompt does not name it.
  - `mux-feat`: an `Allow` header on 405 responses, including subrouters and a custom handler. The agent had to add tests.
  - `mux-explore`: a read-only question about `StrictSlash` and path-cleaning redirects. The answer had to name the status code, functions and files.
  - `tdb-bug`: a real upstream bug. The query cache ignores the `flags` of `matches` and `search`.
  - `tdb-feat`: `Table.search(cond, limit=None)`, with validation and a correct cache. The agent had to add tests.
  - `tdb-refactor`: move `utils.py` to `helpers.py` across the package, the mypy plugin and the docs, and leave a deprecated re-export shim.
- **Runs:**
  - Each run used a fresh git workspace outside the harness directory and the same prompt, written in Catalan.
  - Run order alternated per task and repetition, with three repetitions.
  - Smoke runs served as warm-up and were discarded.

**Results** (Gregal / OpenCode; medians over three runs; list cost is the total of the three runs)

| Task | Verified | Time | Model requests | Input tokens | Tool calls | List cost |
| --- | --- | --- | --- | --- | --- | --- |
| mux-bug | 1/3 / 0/3 | 109 s / 65 s | 17 / 13 | 356k / 379k | 20 / 14 | $0.050 / $0.030 |
| mux-feat | 3/3 / 3/3 | 204 s / 357 s | 18 / 34 | 428k / 1,679k | 23 / 42 | $0.079 / $0.125 |
| mux-explore | 3/3 / 3/3 | 49 s / 52 s | 10 / 8 | 188k / 104k | 15 / 14 | $0.030 / $0.017 |
| tdb-bug | 3/3 / 3/3 | 32 s / 35 s | 9 / 8 | 151k / 162k | 11 / 12 | $0.016 / $0.016 |
| tdb-feat | 3/3 / 3/3 | 75 s / 64 s | 18 / 14 | 358k / 331k | 20 / 20 | $0.028 / $0.027 |
| tdb-refactor | 3/3 / 3/3 | 69 s / 76 s | 13 / 14 | 267k / 239k | 24 / 36 | $0.022 / $0.030 |
| All 18 runs | 16/18 / 15/18 | 70 s / 64 s | 16 / 13 | 281k / 292k | 20 / 18 | $0.225 / $0.245 |

Notes on the results:
- **mux-bug:** every run of both clients fixed the reported symptom without regressions. The failures are the header-matcher case: the fix was limited to query matchers.
- **Request counts:** these count only `deepseek-v4.1-flash` requests. OpenCode also made one title request per run to a small model.
- **Cached input:** 75–93% of Gregal's input tokens and 80–97% of OpenCode's were cached. At this endpoint's prices that makes input a small part of the cost.

**What was checked factor by factor**

- **Tool-call format:** neither client had a malformed tool argument or a tool call written as text in any run. Gregal's `tool_call_invalid` and `tool_call_recovered` stayed at zero.
- **Reasoning round trip:** in every Gregal request, each assistant message whose response carried `reasoning_content` was sent back with it, with no exceptions. Assistant messages without it came from responses that had none.
  - Loops that rebuild assistant messages themselves are covered by the client's per-call-id reasoning memory: web plan, winds and the Telegram plan. That memory is in `internal/llm/reasoning.go`, applied in `client.go`.
- **Temperature:** the 0.3 DeepSeek sampling profile in `internal/llm/perfils.go` applies only to local or self-hosted base URLs. It was never sent to this hosted endpoint, so it cannot explain a difference there.
- **Mid-turn interventions:** in 18 Gregal runs there were two "the last tool failed" nudges and one forced final synthesis. The start-of-turn scout never ran. These are too rare to matter here.
- **Prompt size:** the first Gregal request was about 11.3k tokens, with 37 tool schemas (31k characters) and a 9.8k-character system prompt. OpenCode's was about 6k tokens, with 13 tools (15k characters) and 8.8k characters of instructions. Almost all of it is cached after the first step.
- **Prefix cache breaks:** Gregal broke the provider's prefix cache 4 to 10 times per run on the Go tasks and 0 to 6 times on the Python tasks. OpenCode never did.
  - The cause is `MaskOldToolOutputs` (v1.103.1). Before every step it archived old tool outputs larger than 3,000 bytes, keeping only the four most recent. That moved the trimming boundary on every call.
  - The archived outputs also made the model call tools again. `read` could then answer "unchanged" for a read that had already been archived, because the re-read window assumes six intact outputs.
  - Gregal's block masking with hysteresis in `histcompact.go` already covers long turns without moving the boundary on every step.

**One factor at a time** (Gregal only)

These runs covered the three tasks where Gregal trailed (`mux-bug`, `mux-explore`, `tdb-feat`), with three runs each and alternating order. `nomask` removes the per-step trimming. `compact` uses `prompt: compact` on the code role: a short prompt and seven core tools.

| Variant | Verified | Median time | Median requests | Median input tokens | List cost (9 runs) |
| --- | --- | --- | --- | --- | --- |
| Gregal v1.117.0-8 | 7/9 | 72 s | 17 | 284k | $0.108 |
| + no per-step trimming | 8/9 | 51 s | 9 | 219k | $0.062 |
| + compact prompt and tools | 9/9 | 53 s | 15 | 152k | $0.089 |
| OpenCode 2.2.7 (same runs as above) | 6/9 | 63 s | 13 | 331k | $0.074 |

Confirmation on the current release, with the same three tasks and three runs each:

| Variant | Verified | Median time | Median requests | Median input tokens | List cost (9 runs) | Cache breaks per run |
| --- | --- | --- | --- | --- | --- | --- |
| Gregal v1.133.0 | 6/9 | 51 s | 14 | 291k | $0.099 | 1–10 |
| v1.133.0 without per-step trimming (#155) | 8/9 | 46 s | 11 | 258k | $0.080 | 0 |

**Recommendation**
- **Recommended change:** remove the per-step trimming ([#155](https://github.com/alsolanes/gregal/pull/155)). It removes the cache breaks completely and, on both versions, reduced the median number of requests on every one of the three tasks. Cost fell on every task except `tdb-feat` on v1.133.0, where it stayed flat.
  - v1.133.0 already improved caching by other means, so the gain there is smaller than on v1.117.0-8.
  - The time gain is not uniform: on `mux-bug` the median rose from 111 s to 130 s.
- **Compact prompt:** it cut input tokens further. However, on `mux-bug` it took more requests (median 24) and more time (162 s), so it is not recommended as the default for this model.

**Limits**
- **Scope:** one model, one hosted endpoint and one Windows 11 machine. Three runs per cell are too few for a statistical claim about time.
- **Provider factors:** provider load and cache state were not controlled. Costs are the list prices the endpoint reports per request, not billed amounts.
- **Prompts:** the prompts are in Catalan, and Gregal ran with `lang: ca`.
- **Checker change:**
  - After the first run, the `tdb-refactor` check was relaxed. It now accepts a mypy plugin that recognizes both the new `tinydb.helpers.with_typehint` and the deprecated alias, and a docs note that mentions the deprecated module.
  - All runs were re-scored with the final checks, and one Gregal run changed from fail to pass.
- **Versions differ between tables:** the main comparison and the factor runs used v1.117.0-8, and the confirmation used v1.133.0.
