# Models locals: Ollama, llama.cpp i LM Studio

*[English](local-models.md)* · [Guia de l’escriptori i desplegament en altres equips](workspace.ca.md)

En un servidor local, el **prefill** (llegir el prompt) és el que més temps
triga. Un agent torna a enviar tota la conversa a cada pas. Si la caché de
KV del servidor conserva el prefix, cada pas només processa els tokens nous.
Si no hi encerta, una conversa de 30k tokens pot trigar desenes de segons en
un portàtil abans del primer token. Per això la taxa d'encerts de la caché
pesa més que gairebé qualsevol altra cosa. Hi ha dues fallades silencioses:

- **Ollama trunca el context.** El seu `num_ctx` per defecte és de 2048-4096
  tokens. Un prompt més llarg en perd el principi, és a dir, el system prompt
  i les definicions d'eina, i Ollama no dona cap error.
- **llama.cpp desplaça el context** si té `--context-shift` actiu. Quan la
  finestra s'omple, descarta tokens vells, també sense cap error.

Gregal s'ocupa de la banda del client en tots dos casos. La del servidor es
pot comprovar amb `gregal doctor`.

## Ràpid i bé: el perfil local (mesurat)

El que fa Gregal amb un servidor local, i el que és millor no tocar. Surt
d'un banc de nou tasques curtes (arreglar una prova que falla, un CLI en Go,
una app web en Node, un refactor, una pregunta de lectura de codi, una
pàgina amb una gràfica que cal mirar, un CLI en Rust, una funcionalitat en
un repo existent i un conversor de Markdown), cadascuna amb una comprovació
automàtica, fetes una a una contra Qwen3.8-Flash-Next en un servidor
compatible amb llama.cpp d'un sol slot, i contra un model allotjat com a
referència. Resultats i mètode: [research/local-models-bench.md](research/local-models-bench.md).

Un servidor és local quan la seva adreça és d'aquesta màquina o de la LAN
(`localhost`, `127.x`, `10.x`, `192.168.x`, `172.16-31.x`, `*.local`), quan
el proveïdor té `type: llamacpp` o `type: ollama`, o quan el proveïdor diu
`local: true`. `local: false` l'apaga, per a un proxy remot que té una
adreça de la LAN:

```yaml
providers:
  casa:
    base_url: https://llm.exemple.cat/v1   # el teu servidor darrere d'un domini
    api_key: ""
    local: true
```

Amb un servidor local, Gregal:

- **Envia el mostreig de la model card** (temperature, top_p, top_k, min_p i
  les penalitzacions de presència o repetició) de les famílies que coneix
  (Qwen, DeepSeek, GLM, Gemma, Llama, Mistral, gpt-oss…). Fins ara només hi
  arribava la temperatura: la resta es perdia pel camí i manaven els valors
  del servidor. Amb els de la model card, el banc va necessitar un 10% menys
  de tokens de sortida, amb els mateixos resultats (24 de 24 tirades). Als proveïdors
  allotjats no s'hi envia res: ja serveixen el model amb els seus valors.
- **Manté el raonament.** Deixa `think` sense posar al rol `code`.
  `think: no` va ser el més ràpid (27 min per a les nou tasques, contra 34)
  però en va fallar dues: sense raonar, el model va llegir els mateixos
  fitxers 94 vegades sense escriure la resposta, i un conversor es va quedar
  sense passos amb les proves fallant. `think: auto` no va ser més ràpid
  (36 min) i va rellegir més prompt: en un servidor d'un sol slot, encendre i
  apagar el raonament d'un pas a l'altre trenca el prefix a la caché (del
  95% al 88%).
- **Fa servir el prompt i les eines complets**, llevat que el model sigui
  petit (14B o menys) o la finestra no arribi a 32k. `prompt: compact` va ser
  el més lent (59 min): treu `bash_background`, i engegar un servidor web
  bloquejava fins que l'ordre esgotava el temps; una pàgina amb una gràfica
  va trigar 10 minuts en lloc de 2.
- **Fa córrer un subagent cada vegada** (`agent.parallel_subagents: 0` =
  automàtic): amb un sol slot, les crides en paral·lel només fan cua i es
  trepitgen la caché.

Coses que en tasques curtes no van canviar res i que pots deixar com són: el
pas de decisió de disseny (en tasques petites respon NONE; en una de dues
hores va costar uns dos minuts), els checkpoints i les revisions del mode
autònom (un segon cadascun) i la finestra de context (es llegeix de `/props`
o de `/v1/models`). Cap tasca curta no va arribar a `max_tokens: 8192` a
`code`.

**Per a tasques llargues, dona a `code` `max_tokens: 16384`** si la finestra
és gran (64k o més). En una tasca de dues hores amb 8.192, una crida de cada
vuit acabava al límit: 21 respostes i una escriptura tallades, 39 dels 120
minuts dins de crides tallades (uns dos minuts cadascuna a ~70 tokens/s).
Amb 16.384 la mateixa tasca va tenir una sola crida tallada en 144 passos.
El límit és un sostre, no un cost: una resposta curta s'atura igual quan
acaba. Amb una finestra petita deixa'l a 8.192, o el lloc per a la resposta
es menja el context.

`gregal doctor` diu quin mostreig rep cada rol local i avisa de `think: no`,
`think: auto` i `prompt: compact` al rol `code`.

## Ollama: `type: ollama`

```yaml
providers:
  ollama:
    type: ollama
    base_url: http://localhost:11434/v1   # amb /v1 o sense, tots dos van bé
    api_key: ""
    # num_ctx: 65536     # opcional; vegeu més avall
    # keep_alive: 30m    # opcional; "-1" el deixa carregat per sempre
```

Amb `type: ollama`, Gregal fa servir l'API nativa `/api/chat`, amb
streaming, eines, imatges i pensament. A més:

- **Envia un `options.num_ctx` fix.** El valor es tria una sola vegada per
  model i procés, i no canvia mai d'una petició a l'altra, perquè un
  `num_ctx` diferent fa que Ollama torni a carregar el model. Gregal agafa el
  primer d'aquests que s'apliqui:
  1. el `num_ctx` del config del provider;
  2. el context amb què el model ja està carregat (`/api/ps`), si és de 16k
     o més, perquè la primera crida no el torni a carregar;
  3. 32k, o el màxim del model (`/api/show`) si és més petit.
  
  Ollama recomana 64k o més per a agents. Posa `num_ctx: 65536` si el model
  i la memòria t'ho permeten.
- **Envia `keep_alive: 30m`.** Amb els 5 minuts per defecte d'Ollama, el
  model es descarrega entre torns i es perd la caché.
- **Comprova les capacitats amb `/api/show`.** Un model sense `tools` dona
  un error clar en lloc d'una petició fallida. `think` només s'envia als
  models amb `thinking`. gpt-oss rep `low`/`medium`/`high`.
- **Fa servir aquest `num_ctx` com a finestra de context**, perquè la
  compactació comenci abans que Ollama truncaria.

Ollama no declara els tokens de la caché. Quan `prompt_eval_count` queda
clarament per sota de la mida del prompt, la diferència compta com a caché
(és una estimació). `load_duration` ha de ser gairebé 0 a partir del segon
torn. Si no ho és, el model s'està tornant a carregar.

Entorn del servidor (per a `ollama serve`):

| Variable | Valor | Per què |
|---|---|---|
| `OLLAMA_FLASH_ATTENTION` | `1` | Cal per quantitzar la caché de KV; prefill més ràpid |
| `OLLAMA_KV_CACHE_TYPE` | `q8_0` | La meitat de memòria de KV, sense pèrdua de qualitat apreciable |
| `OLLAMA_CONTEXT_LENGTH` | `32768` o més | Per defecte per als clients que no envien `num_ctx` |
| `OLLAMA_KEEP_ALIVE` | `30m` o `-1` | Per defecte per als clients que no envien `keep_alive` |

Fonts: [context length](https://github.com/ollama/ollama/blob/main/docs/context-length.mdx),
[FAQ](https://github.com/ollama/ollama/blob/main/docs/faq.mdx),
[API](https://github.com/ollama/ollama/blob/main/docs/api.md),
[recàrrega si canvia num_ctx](https://github.com/ollama/ollama/issues/9749).

## llama.cpp: `type: llamacpp`

```yaml
providers:
  llamacpp:
    type: llamacpp
    base_url: http://localhost:8080/v1
    api_key: ""
    # slot: 0          # id_slot de la sessió (-1 = que triï el servidor)
    # side_slot: 3     # id_slot de les crides laterals (per defecte, l'últim)
```

Amb `type: llamacpp`, Gregal continua amb Chat Completions i hi afegeix:

- **`cache_prompt: true`** a cada petició.
- **Un `id_slot` fix** quan el servidor té més d'un slot (`--parallel N`,
  llegit de `/props`). La sessió fa servir el slot 0. Les crides laterals
  (crític del pla, revisió automàtica, missatges de commit) fan servir
  l'últim, perquè no expulsin el prefix de la sessió. Si el slot ja té una
  petició en vol d'aquest mateix procés (subagents en paral·lel), la petició
  va sense `id_slot` i el servidor tria un slot lliure. Si no, faria cua.
- **Llegeix els `timings`.** `cache_n` passa a `cached_tokens` al comptador
  de consum. `prompt_n` i `prompt_per_second` donen la velocitat real de
  prefill.
- **Llegeix la finestra de `/props`** (`n_ctx` per slot). L'endpoint
  `/v1/models` només declara el context d'entrenament, que sol ser molt més
  gran que el que el servidor ha reservat.

Flags recomanats de `llama-server`:

| Flag | Per què |
|---|---|
| `--jinja` (per defecte a les versions actuals) | Crides d'eina natives amb la plantilla del model. Sense, o amb una plantilla que llama.cpp no reconeix, les eines cauen al format **Generic**: menys fiable i més tokens |
| `--cache-reuse 256` | Reaprofita trossos de la caché després d'un canvi enmig del prompt ([PR #9866](https://github.com/ggml-org/llama.cpp/pull/9866)) |
| `-ctk q8_0 -ctv q8_0` | La meitat de memòria de KV. q8_0 a la K fa variar la perplexitat un ~0,03%; **q4_0 a la K, un ~3,3%**, i empitjora les crides d'eina ([PR #7412](https://github.com/ggml-org/llama.cpp/pull/7412)) |
| `-fa on` | Flash attention, cal per quantitzar la V |
| `-ub 1024` (fins a 2048) | Lot físic més gran, prefill més ràpid |
| `--spec-type ngram-mod` | Descodificació especulativa amb n-grames del prompt (*prompt lookup*), sense model esborrany. Les edicions copien molt de l'entrada: entre 2 i 4 vegades més ràpid ([prompt lookup](https://github.com/apoorvumang/prompt-lookup-decoding)) |
| `-md esborrany.gguf --spec-draft-n-max 16` | Especulació amb model esborrany (els flags antics `--draft-max`/`--draft-min` ja no existeixen) |
| `--no-context-shift` | Que no descarti mai tokens vells en silenci; Gregal compacta abans que la finestra s'ompli |
| `--parallel 2` (o més) | Un slot per a la sessió i un per a les crides laterals |
| `--slot-save-path DIR` | Permet desar i restaurar un prefix escalfat |

Els models híbrids o amb finestra lliscant (Gemma 3/4, Qwen3-Next)
reaprofiten pitjor la caché. Vegeu l'[issue #19794](https://github.com/ggml-org/llama.cpp/issues/19794).

Fonts: [README del servidor](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md),
[function calling](https://github.com/ggml-org/llama.cpp/blob/master/docs/function-calling.md).

## LM Studio

LM Studio fa servir Chat Completions (sense `type`). A l'arrencada, Gregal
llegeix `/api/v0/models`. Si el model està carregat, la finestra és
`loaded_context_length`. Si no, és `max_context_length`. Puja el TTL
d'inactivitat de LM Studio perquè el model no es descarregui entre torns.

## vLLM i altres

vLLM declara `max_model_len` a `/v1/models`, i Gregal ja el llegeix. La
caché de prefix és activa per defecte. Per a les crides d'eina cal
`--enable-auto-tool-choice --tool-call-parser <família>`.

## Subagents en un servidor lent

`delegate` executa els subagents al mateix servidor que el pare. Amb un sol
slot (Ollama, llama.cpp, LM Studio) van d'un en un i només hi afegeixen una
volta, així que amb un servidor local Gregal rebutja una tasca genèrica sola de
`delegate`, atura cada subagent als 240 s i avisa el pare quan un ha trigat més
de 90 s. Per fer servir un segon model local, més petit, en feines de lectura,
defineix un tipus a `agent.subagents` amb el seu `model` (vegeu el manual,
«Tipus de subagent a `config.yaml`»); `agent.subagent_timeout_s`,
`agent.subagent_warn_s` i `agent.subagent_single` en ajusten els límits.

## Imatges i veu amb els teus models

Gregal pot dibuixar, prendre dictat i llegir les respostes en veu alta amb
qualsevol servidor compatible amb OpenAI: un que respongui a
`/images/generations`, `/audio/transcriptions` i `/audio/speech`. Cada cosa és
un rol, i només es fan servir els que configuris:

```yaml
providers:
  local:
    base_url: http://localhost:8080/v1   # l'adreça del teu servidor

roles:
  image:        # l'eina image dels vents
    provider: local
    model: flux2-klein-4b
  transcribe:   # dictat i conversa per veu: de veu a text
    provider: local
    model: qwen3-asr-0.6b
  speech:       # conversa per veu: la resposta llegida en veu alta
    provider: local
    model: qwen3-tts-1.7b-customvoice
    voice: ryan
```

Els models de l'exemple són els que serveix
[Halogen](https://peonist.ai/halogen/docs/NPU/); posa-hi els que tingui el teu
servidor. El servidor pot córrer en una altra màquina: només hi parla el
servidor de Gregal, mai el navegador, o sigui que l'adreça i la clau es queden
al `config.yaml`. Un model que el servidor no té carregat respon amb l'error
del servidor; Gregal el mostra i no canvia a cap altre servei.

- **Imatges.** Les tres formes de l'eina es demanen com a `1024x1024`,
  `1024x1536` i `1536x1024`. `flux2-klein-4b` accepta una llista fixa de
  mides, i amb ell són `1024x1024`, `576x1024` i `1024x576`.
- **De veu a text.** El navegador grava el micròfon i el servidor de Gregal
  envia un WAV (16 kHz, mono) en multipart, amb `model` i `file`: com a màxim
  20 minuts o 25 MiB. El text arriba al camp del missatge i el pots corregir
  abans d'enviar-lo; un dictat que es deixa obert s'atura sol als dos minuts
  o quan s'amaga la pestanya. `roles.transcribe.language` (un nom o un codi
  de dues lletres) fixa l'idioma; sense, el model el detecta.
- **De text a veu.** Només a la conversa per veu, mai sol. Gregal envia
  `model`, `input`, `voice` i `response_format: wav`, i mai `speed`.
  `roles.speech.voice` és la veu (`alloy`, per exemple) i cal posar-la, tret
  de `qwen3-tts-*-customvoice`: les seves nou veus (`aiden`, `dylan`, `eric`,
  `ono_anna`, `ryan`, `serena`, `sohee`, `uncle_fu`, `vivian`) es poden triar
  a l'app. `roles.speech.language` només s'envia si el poses; `qwen3-tts` rep
  `auto` per defecte, i el català no és a la seva llista d'idiomes, o sigui
  que com sona s'ha de jutjar d'orella. `roles.speech.instructions` (l'estil
  de lectura) s'envia als models que l'admeten.

Sense `roles.transcribe` ni `roles.speech` la web continua fent servir el
reconeixement i la veu del navegador, i els botons ho diuen. El micròfon
demana HTTPS o `localhost`.

## `gregal doctor`

Per a cada provider local que fa servir algun rol, `gregal doctor` mostra:

- **llama.cpp**: `n_ctx` i slots, amb un avís si `--context-shift` és
  actiu, si la plantilla no sap pintar eines (format Generic), si el context
  és de menys de 16k o si al provider li falta `type: llamacpp`. Després, una
  línia de suggeriments amb els flags que no pot confirmar
  (`--cache-reuse 256`, `-ctk q8_0 -ctv q8_0`, `-fa on`, `-ub 1024`,
  `--spec-type ngram-mod`).
- **Ollama**: el `num_ctx` que Gregal enviarà i d'on surt, amb un avís si és
  de menys de 16k, si el model no té la capacitat `tools` o si el provider
  encara fa servir `/v1` sense `type: ollama`.
- **LM Studio**: el context del model de cada rol i si està carregat.

Els avisos (`AVÍS`) i els suggeriments (`INFO`) no fan fallar el `doctor`.
