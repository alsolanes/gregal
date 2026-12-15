# Local models: Ollama, llama.cpp and LM Studio

*[Català](local-models.ca.md)* · [Desktop guide and setup on additional computers](workspace.md)

On a local server, **prefill** (reading the prompt) takes most of the time.
An agent resends the whole conversation on every step. When the server's KV
cache keeps the prefix, each step only processes the new tokens. When the
cache misses, a 30k-token conversation can take tens of seconds on a laptop
before the first token. So the cache hit rate matters more than almost
anything else. Two failure modes are silent:

- **Ollama truncates the context.** Its default `num_ctx` is 2048-4096
  tokens. A longer prompt loses its beginning, which is the system prompt and
  the tool definitions, and Ollama gives no error.
- **llama.cpp shifts the context** when `--context-shift` is on. It drops old
  tokens when the window fills, also without an error.

Gregal handles the client side of both. You can check the server side with
`gregal doctor`.

## Fast and good: the local profile (measured)

What Gregal does with a local server, and what to leave alone. It comes from
a benchmark of nine short tasks (fix a failing test, a Go CLI, a Node web
app, a refactor, a code-reading question, a chart page that has to be looked
at, a Rust CLI, a feature in an existing repo, a Markdown converter), each
with an automatic check, run one at a time against Qwen3.8-Flash-Next on a
llama.cpp-compatible server with one slot, and against a hosted model as the
reference. Results and method: [research/local-models-bench.md](research/local-models-bench.md).

A server counts as local when its address is on this machine or the LAN
(`localhost`, `127.x`, `10.x`, `192.168.x`, `172.16-31.x`, `*.local`), when
the provider has `type: llamacpp` or `type: ollama`, or when the provider
says `local: true`. `local: false` turns it off, for a remote proxy that
happens to have a LAN address:

```yaml
providers:
  home:
    base_url: https://llm.example.org/v1   # your own server behind a domain
    api_key: ""
    local: true
```

With a local server Gregal:

- **Sends the model card's sampling** (temperature, top_p, top_k, min_p,
  presence/repetition penalty) for the families it knows (Qwen, DeepSeek,
  GLM, Gemma, Llama, Mistral, gpt-oss…). Until this release only the
  temperature reached the server: the rest was dropped on the wire, so the
  server's own defaults applied. With the model card's values the benchmark
  needed about 10% fewer output tokens for the same results (24/24 runs). Hosted
  providers get nothing: they already serve the model with its values.
- **Keeps reasoning on.** Leave `think` unset on the `code` role. `think: no`
  was the fastest (27 min for the nine tasks against 34) but failed two:
  without reasoning the model read the same files 94 times without writing
  the answer, and a converter ran out of steps with its tests failing.
  `think: auto` was not faster (36 min) and re-read more of the prompt: on a
  one-slot server, switching reasoning on and off from step to step breaks
  the cached prefix (cache 95% → 88%).
- **Uses the full prompt and tool set** unless the model is small (14B or
  less) or the window is under 32k. `prompt: compact` was the slowest
  (59 min): it drops `bash_background`, so starting a web server blocked
  until the command timed out, and a chart page took 10 minutes instead of 2.
- **Runs one subagent at a time** (`agent.parallel_subagents: 0` = automatic):
  on one slot, parallel calls only queue and evict each other's cache.

Things that did not matter on short tasks and that you can leave at their
defaults: the design decision step (it answers NONE on small tasks; on a
two-hour task it cost about two minutes), the autonomous checkpoints and
reviews (about a second each) and the context window (read from `/props` or
`/v1/models`). No short task hit `max_tokens: 8192` on `code`.

**For long tasks, give `code` `max_tokens: 16384`** if the window is large
(64k or more). On a two-hour task with 8,192, one call in eight ended at the
limit: 21 answers and a write cut, 39 of the 120 minutes spent inside cut
calls (about two minutes each at ~70 tokens/s). With 16,384 the same task had
one cut call in 144 steps. The limit is a ceiling, not a cost: a short answer
still stops when it is done. With a small window keep 8,192, or the answer
room eats the context.

`gregal doctor` prints the sampling each local role gets and warns about
`think: no`, `think: auto` and `prompt: compact` on the `code` role.

## Ollama: `type: ollama`

```yaml
providers:
  ollama:
    type: ollama
    base_url: http://localhost:11434/v1   # /v1 or the bare root both work
    api_key: ""
    # num_ctx: 65536     # optional; see below
    # keep_alive: 30m    # optional; "-1" keeps the model loaded forever
```

With `type: ollama` Gregal uses the native `/api/chat` API, with streaming,
tools, images and thinking. It also does the following:

- **It sends a fixed `options.num_ctx`.** The value is chosen once per model
  and process, and never changes between requests, because a different
  `num_ctx` makes Ollama reload the model. Gregal picks the first of these
  that applies:
  1. `num_ctx` from the provider config;
  2. the context the model is already loaded with (`/api/ps`), if it is at
     least 16k, so the first call does not reload it;
  3. 32k, or the model's maximum (`/api/show`) if that is smaller.
  
  Ollama recommends 64k or more for agents. Set `num_ctx: 65536` if the
  model and your memory allow it.
- **It sends `keep_alive: 30m`.** With Ollama's default of 5 minutes, the
  model unloads between turns and the cache is lost.
- **It checks capabilities with `/api/show`.** A model without `tools` gives
  a clear error instead of a failed request. `think` is only sent to models
  with `thinking`. gpt-oss gets `low`/`medium`/`high`.
- **It uses that `num_ctx` as the context window**, so compaction starts
  before Ollama would truncate.

Ollama does not report cached tokens. When `prompt_eval_count` is well below
the prompt size, the difference is counted as cached (an estimate).
`load_duration` should be close to 0 from the second turn on. If it is not,
the model is being reloaded.

Server environment (for `ollama serve`):

| Variable | Value | Why |
|---|---|---|
| `OLLAMA_FLASH_ATTENTION` | `1` | Required for a quantized KV cache; faster prefill |
| `OLLAMA_KV_CACHE_TYPE` | `q8_0` | Half the KV memory, negligible quality loss |
| `OLLAMA_CONTEXT_LENGTH` | `32768` or more | Default for clients that do not send `num_ctx` |
| `OLLAMA_KEEP_ALIVE` | `30m` or `-1` | Default for clients that do not send `keep_alive` |

Sources: [context length](https://github.com/ollama/ollama/blob/main/docs/context-length.mdx),
[FAQ](https://github.com/ollama/ollama/blob/main/docs/faq.mdx),
[API](https://github.com/ollama/ollama/blob/main/docs/api.md),
[reload when num_ctx changes](https://github.com/ollama/ollama/issues/9749).

## llama.cpp: `type: llamacpp`

```yaml
providers:
  llamacpp:
    type: llamacpp
    base_url: http://localhost:8080/v1
    api_key: ""
    # slot: 0          # id_slot of the session (-1 = let the server choose)
    # side_slot: 3     # id_slot of side calls (default: the last slot)
```

With `type: llamacpp` Gregal keeps Chat Completions and adds the following:

- **`cache_prompt: true`** on every request.
- **A fixed `id_slot`** when the server has more than one slot
  (`--parallel N`, read from `/props`). The session uses slot 0. Side calls
  (plan critic, automatic review, commit messages) use the last slot, so they
  do not evict the session prefix. If the slot already has a request in
  flight from this process (parallel subagents), the request goes without
  `id_slot` and the server picks a free slot. Otherwise it would wait in a
  queue.
- **It reads `timings`.** `cache_n` becomes `cached_tokens` in the usage
  meter. `prompt_n` and `prompt_per_second` give the real prefill speed.
- **It reads the context window from `/props`** (`n_ctx` per slot). The
  `/v1/models` endpoint only declares the training context, which is usually
  much larger than what the server allocated.

Recommended `llama-server` flags:

| Flag | Why |
|---|---|
| `--jinja` (default in current builds) | Native tool calls with the model's template. Without it, or with a template llama.cpp does not recognise, tools fall back to the **Generic** format: less reliable and more tokens |
| `--cache-reuse 256` | Reuses cached chunks after a change in the middle of the prompt ([PR #9866](https://github.com/ggml-org/llama.cpp/pull/9866)) |
| `-ctk q8_0 -ctv q8_0` | Half the KV memory. q8_0 on K changes perplexity by ~0.03%; **q4_0 on K by ~3.3%** and hurts tool calls ([PR #7412](https://github.com/ggml-org/llama.cpp/pull/7412)) |
| `-fa on` | Flash attention, needed for a quantized V cache |
| `-ub 1024` (to 2048) | Larger physical batch, faster prefill |
| `--spec-type ngram-mod` | Speculative decoding from n-grams in the prompt (prompt lookup), with no draft model. Edits copy a lot of their input: 2-4x faster ([prompt lookup](https://github.com/apoorvumang/prompt-lookup-decoding)) |
| `-md draft.gguf --spec-draft-n-max 16` | Draft-model speculation (the old `--draft-max`/`--draft-min` flags are gone) |
| `--no-context-shift` | Never drop old tokens silently; Gregal compacts before the window fills |
| `--parallel 2` (or more) | One slot for the session and one for side calls |
| `--slot-save-path DIR` | Lets you save and restore a warm prefix |

Hybrid and sliding-window models (Gemma 3/4, Qwen3-Next) reuse the cache
less well. See [issue #19794](https://github.com/ggml-org/llama.cpp/issues/19794).

Sources: [server README](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md),
[function calling](https://github.com/ggml-org/llama.cpp/blob/master/docs/function-calling.md).

## LM Studio

LM Studio uses Chat Completions (no `type`). At startup Gregal reads
`/api/v0/models`. If the model is loaded, the context window is
`loaded_context_length`. Otherwise it is `max_context_length`. Raise the
idle TTL in LM Studio so the model stays loaded between turns.

## vLLM and others

vLLM declares `max_model_len` in `/v1/models`, and Gregal already reads it.
Prefix caching is on by default. Tool calls need
`--enable-auto-tool-choice --tool-call-parser <family>`.

## Subagents on a slow server

`delegate` runs subagents on the same server as the parent. With one slot
(Ollama, llama.cpp, LM Studio) they run one at a time and only add a round
trip, so for a local server Gregal declines a lone generic `delegate` task,
stops each subagent at 240 s and warns the parent when one took over 90 s.
To use a second, smaller local model for reading work, define a type in
`agent.subagents` with its own `model` (see the manual, "Subagent types in
`config.yaml`"); `agent.subagent_timeout_s`, `agent.subagent_warn_s` and
`agent.subagent_single` tune the limits.

## Pictures and voice with your own models

Gregal can draw pictures, take dictation and read answers aloud with any
OpenAI-compatible server: one that answers `/images/generations`,
`/audio/transcriptions` and `/audio/speech`. Each is a role, and only the ones
you configure are used:

```yaml
providers:
  local:
    base_url: http://localhost:8080/v1   # your server's address

roles:
  image:        # the winds' image tool
    provider: local
    model: flux2-klein-4b
  transcribe:   # dictation and voice conversation: speech to text
    provider: local
    model: qwen3-asr-0.6b
  speech:       # voice conversation: the answer read aloud
    provider: local
    model: qwen3-tts-1.7b-customvoice
    voice: ryan
```

The models in the example are the ones
[Halogen](https://peonist.ai/halogen/docs/NPU/) serves; put the ones your
server has. The server can run on another machine: only Gregal's server talks
to it, never the browser, so its address and its key stay in `config.yaml`. A
model the server has not loaded answers with the server's own error; Gregal
shows it and does not switch to another service.

- **Pictures.** The three shapes of the tool are asked as `1024x1024`,
  `1024x1536` and `1536x1024`. `flux2-klein-4b` accepts a fixed list of sizes,
  so with it they are `1024x1024`, `576x1024` and `1024x576`.
- **Speech to text.** The browser records the microphone and Gregal's server
  sends a WAV (16 kHz, mono) as multipart, with `model` and `file`: at most 20
  minutes or 25 MiB. The text lands in the message field so you can correct
  it before sending; a dictation left open stops by itself after two minutes
  or when the tab is hidden. `roles.transcribe.language` (a name or a
  two-letter code) fixes the language; without it the model detects it.
- **Text to speech.** Only in voice conversation, never on its own. Gregal
  sends `model`, `input`, `voice` and `response_format: wav`, and never
  `speed`. `roles.speech.voice` is the voice (`alloy`, say) and is required,
  except with `qwen3-tts-*-customvoice`: its nine voices (`aiden`, `dylan`,
  `eric`, `ono_anna`, `ryan`, `serena`, `sohee`, `uncle_fu`, `vivian`) can be
  picked in the app. `roles.speech.language` is sent only if you set it;
  `qwen3-tts` gets `auto` by default, and Catalan is not on its language
  list, so how it sounds has to be judged by ear. `roles.speech.instructions`
  (reading style) is sent to the models that accept it.

Without `roles.transcribe` and `roles.speech` the web keeps using the
browser's own speech recognition and voice, and says so on the buttons. The
microphone needs HTTPS or `localhost`.

## `gregal doctor`

For every local provider used by a role, `gregal doctor` prints:

- **llama.cpp**: `n_ctx` and slots, plus a warning if `--context-shift` is
  on, if the template cannot render tools (Generic format), if the context is
  below 16k, or if the provider lacks `type: llamacpp`. Then a tip line with
  the flags it cannot confirm (`--cache-reuse 256`, `-ctk q8_0 -ctv q8_0`,
  `-fa on`, `-ub 1024`, `--spec-type ngram-mod`).
- **Ollama**: the `num_ctx` Gregal will send and where it comes from, plus a
  warning if it is below 16k, if the model has no `tools` capability, or if
  the provider still uses `/v1` without `type: ollama`.
- **LM Studio**: the context of each role's model and whether it is loaded.

Warnings (`WARN`) and tips (`INFO`) do not make `doctor` fail.
