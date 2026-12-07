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
