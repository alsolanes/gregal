# HTTP Backend Contract

All clients (web, desktop and Android) use `gregal serve`. Responses
are JSON unless marked **SSE** (`event:` plus `data:` containing JSON). When a
server token is configured, API routes require
`Authorization: Bearer <token>`, except `/api/login`; `/` and `/app/*` (the UI)
do not require it.

This document is executable: `TestContracteAPIDocumentat`
(`internal/web/contract_test.go`) fails if a registered `/api/*` route is not
documented here.

## Conversation copy across instances

`GET /api/winds/transfer?kind=wind|rot&id=<id>&memory=true&knowledge=true&skills=true`
exports one version-1 conversation bundle. Optional independent consent flags default
false. Only profiles, consented text memory/knowledge/skills and committed visible
chat history are copied, never a workspace, files, credentials, providers, jobs,
tool calls or running work. Local absolute paths in prose are redacted. Import
never executes content, calls a model, deletes the source or changes running jobs.

`POST /api/winds/transfer` accepts `{transferId,bundle}`. Save the exact request for
retries; the same transferId (8–100 ASCII letters/digits/underscore/hyphen) and
same bundle always resolve to the same fresh destination, even after restart.
A changed bundle for an existing transferId is 409. Namesakes are not overwritten.
Response `{transferId,kind,id,idMap,counts,verifyPath,replayed}` identifies the
clone; GET verifyPath on the destination before switching conversation. Group
member and speaker IDs are remapped, timestamps preserved. Group workspace and
member direct-chat histories are excluded. See [exact transfer JSON examples and
limits](winds-transfer.md). Optional `into:<wind id>` (kind `wind` only) joins
instead of cloning: the history is appended to that existing wind's chat,
consented memory/knowledge lines are added without duplicates, and skills are
added only when the name is new; the destination profile is never changed. The
response `id` is `into`; a retry with the same transferId does not append again;
an unknown `into` is 409. Authentication and user-scoped stores are the same as
other wind endpoints; the request cannot choose another user or destination path.

## Team Collaboration

`GET /api/providers` includes a `catalog` of public provider presets with
`name`, `label`, `url`, `env_var`, `default_model`, `local`, `note` and,
for native protocols, `type` (`anthropic` or `openai-responses`).
`POST /api/providers` with `{action:"preset",name}` selects that hosted
provider/model for all role defaults without changing existing custom URLs
or exposing API keys. Literal keys remain memory-only; environment references
are persisted. See [provider presets](provider-presets.md).

`POST /api/v2/team/run` accepts `{task,lang?,flow?,tools?}` (`en` by default, or `ca`).
It uses the selected session and active model, with four roles. Without
`tools` (or `tools:false`) the roles are tool-free, as before.
The coordinator plans first; researcher analysis and an independent builder
draft run in parallel from that plan. The reviewer receives both deliverables
in deterministic order. A structured rejection can request one builder revision
and one final review, never an unbounded debate. Roles share public
deliverables, not hidden reasoning. This implementation cannot browse,
read files, execute code or create plots unless `tools:true`. With
`tools:true` each role runs on the shared agent engine in the session
workspace: the coordinator stays tool-free; the researcher gets read tools
(read, grep, glob, read_image, web_search, web_fetch, office_read, skill);
the reviewer gets the same plus `bash` limited to read-only commands
(inspect mode); the builder gets code tools under the session permission
policy (writes inside the project pass, anything that asks emits an
`approve_request` event on the same stream, answered with `POST /api/approve`;
permissive mode and remembered approvals apply). Tool use streams as team
events of type `tool` (`activity` = tool name, `message` = argument preview)
and `approval` (just before the matching `approve_request`). It shares the
session busy guard.
The response is SSE: `event: team`, JSON
`{type,agent?,to?,output?,activity?,message?,model?}`. Before the first response,
`model` names the configured model; completed events identify the model used,
including fallback routing. This is not an intelligence score.
Types: `started`, `working`, `completed`, `handoff`, `discussion`, `done`, `failed`, `cancelled`,
and with tools also `tool` and `approval`.
Only `completed` and `done` include deliverables. Closing/aborting the HTTP
request cancels work; there is a ten-minute timeout. Tasks are limited to 16 KB
and request bodies to 64 KB. Runs are not persisted or resumable yet.
While running, the pipeline also appears as a live bay in the workshop
2D room (same states, agents, flow graph and detail as sessions).
An optional `flow` object replaces the default pipeline with a custom one:
`{name?,nodes:[{id,role,mode?,label?,instruction?,agent?}],edges:[{from,to,kind}],
output,max_rounds?}`. `agent` names a user-defined subagent (see below): that
node runs with the subagent's model, tools, mode and prompt even without
`tools:true`; an unknown name is a 400. Roles are coordinator|researcher|builder|reviewer;
modes are task (default) or review (strict approved/feedback/deliverable
verdict); kinds are data or revision. Validation rejects unknown roles,
dangling edges, self loops, data cycles, orphan nodes, revision edges from
non-review nodes or to work that never reaches the review, an unknown output,
and negative rounds (400, before any model call). Classic role/mode pairs
may omit the instruction; other combinations must spell it out. Every node
must reach the output, which feeds nothing further. MaxRounds bounds each
revision edge (0 = review as gate). The same SSE vocabulary streams back,
with node IDs as agents.

The browser's local demo uses scripted events, including simulated tools and
delegated characters. It makes no model or web-search requests.

### Calls, budget and the branch team

Calls ("the team needs you") are one server registry shared by every client.
`GET /api/v2/calls?state=open|answered|dismissed|all&to=<person>` lists them
(`open` by default); `POST /api/v2/calls` raises
`{from,to,kind,why,options?:[{label,tradeoff?}],link?,source?,ref?,urgent?}`
(kinds `decision|review|question|mention`; an open call with the same
`ref` and `to` is reused). `POST /api/v2/calls/answer` takes
`{id,answer,reason?,dismiss?}`: a decision needs a `reason` (400 without),
and a closed call answers 409. `POST /api/v2/calls/scan` raises a mention
call for each `@person` in a code comment of the workspace (`team.people`
or a user's `github`). New calls also go to the inbox and push.

`GET /api/v2/team/stop` returns `{stopped,why,spent_today_usd,budget}`;
`POST {on,why}` stops or resumes all team work. `team.budget`
(`daily_usd`, `per_role_usd`, `per_goal_usd`) stops work when reached.

The branch team (`internal/equip`, also `gregal equip` in the CLI) works a
goal in the session's git repository. `POST /api/v2/equip/start`
`{goal,rounds?}` answers 202 and works in the background: a contract
(criteria, checks, one lot per role with its zone), one branch and worktree
per lot (`gregal/eq-<id>-<role>`) integrated into `gregal/eq-<id>`. It
never touches the current branch. `GET /api/v2/equip/status` lists
`{goals,running}`; `?id=` returns `{goal,running}` with the persisted state
(`status`: `planning|working|waiting|done|failed|stopped`, `contract`,
`lots`, `checks`, `met`, `log`). `POST /api/v2/equip/resume {id}` continues
a goal (409 if it is running or done); `POST /api/v2/equip/stop {id}`
cancels a running one. A lot that needs a person raises a call and waits;
the others continue.
Started from the web, an action a lead needs permission for (a shell
command, for example) raises an urgent `question` call with the options
`Permet` and `Denega`; the lead waits up to 30 minutes, and an unanswered
call is dismissed and the action denied. Each lead's conversation carries
over to its next round. With `team.ownership.level: full`, a finished goal
raises a call with defence questions about its diff, and once a day a
call reminds the person of questions due for review. The web view `equip`
(`/equip`) shows the open calls, the team goals and ownership.

`POST /api/v2/equip/maintain` starts one maintenance pass (`{started}` is
false if one is running); `GET` returns the pass state. A pass resumes
waiting goals, then, if fewer than `team.maintenance.max_open_prs` team PRs
are open, works one open issue labelled `team.maintenance.label` (default
`gregal`) into a draft PR and raises a review call. It only pushes
`gregal/eq-*` branches and never merges. With `propose: true` each role
may open one unlabelled proposal issue a week. Passes also run every
`interval_minutes` (0 = never on their own) and when
`POST /api/v2/github/webhook` receives a signed `issues` `labeled` event
with that label. The webhook needs no Gregal token but requires
`X-Hub-Signature-256` with `team.maintenance.webhook_secret` (404 when no
secret is set, 401 on a bad signature); `@person` mentions in issue
comments and PR reviews become calls.

## User-defined subagents

Markdown files with YAML front matter in `.gregal/agents/*.md` (project) and
`~/.config/gregal/agents/*.md` (user; a project file with the same name wins).
Front matter: `name` (lowercase, `[a-z0-9_-]`), `description` (when to use
it), optional `model` (`provider/model` or a model of the role's provider),
`role` (a configured role), `tools` (allowlist of native tools; `delegate`,
`question`, `todowrite` and `preview` are never available), `mode`
(`inspect`, default, or `code`) and `max_steps` (default 12, max 40). The body
is the subagent's prompt. The agent's system prompt lists name and
description; the `delegate` tool accepts `{tasks:[{prompt,agent?}]}`.
Code-mode subagents write only inside an isolated gregal worktree
(`.gregal/worktrees/<name>`) or with user approval through the same
`approve_request` flow as the parent turn; without either they stay
read-only. Limits stay at 4 per call and 8 alive per process. Delegate SSE
events carry `agent` with the subagent name.

`GET /api/agents/defined` returns `{agents:[{name,description,model?,role?,
tools?,mode,max_steps,source,path,warnings?}],dirs,isolated}` for the session
workspace (`isolated` = it is a gregal worktree).

## Side questions and recaps

`POST /api/btw` `{question}` answers a side question with the chat role from a
copy of the session transcript plus the live trace of the running turn. It
never waits for, interrupts or alters the main run, and nothing is added to
the history. Response `{answer,model,busy}`; 400 without a question or model,
502 when the model call fails.

`POST /api/recap` `{since?,turns?,conversation?}` summarizes session activity
with the chat role: `since` (RFC 3339) reads the durable event log of the
session (last 5000 events of the process at most), `turns` (0-50, default 3)
uses the last N user requests of the transcript, and `conversation` names a
saved conversation to summarize instead. Response
`{summary,empty,source,count,model?}` (`source` = `events`, `turns` or
`conversation`; `empty:true` when there is nothing to summarize).

## Ownership

Helps the user stay the owner of the session workspace (`cwd`): explanations
anchored to the diff, spaced defence questions and a theory map. Model calls
use the session's model (as `/api/recap`); 400 without a model, 502 when the
model call fails or returns unreadable output. Design decisions are taken
before the code with the agent tool `decide` (a selectable question in the
turn; the answer and its one-line reason become an ADR in
`.gregal/decisions/NNNN-slug.md`; with nobody to answer, a `decision` call is
raised and the ADR is marked provisional).

`POST /api/v2/ownership/explain` `{base?}` (body optional) explains the diff
against the git ref `base`, or the uncommitted changes against `HEAD` by
default. Response `{notes:[{file,line,why,concept}],empty,base}`: one short
"why" per meaningful hunk, at most 20; notes for files outside the diff are
dropped. 400 for an unsafe ref or when git fails.

`GET /api/v2/ownership/questions` `?due=1` → `{questions:[{id,text,kind,file,adr,module,box,due,created,right,wrong,last_right,last_at,last_answer,last_feedback}]}`
(`kind` = `why`, `break` or `predict`; the expected answer is never listed).
`due=1` returns only the questions due now, most overdue first.
`POST /api/v2/ownership/questions` `{base?}` generates 3-5 new questions from the
same diff and the recorded decisions, stores them in
`.gregal/ownership/questions.json` (box 1, due now; duplicates skipped) and
returns them.

`POST /api/v2/ownership/answer` `{id, answer}` grades the answer with the model
against the cited file or ADR and reschedules it (Leitner boxes of 1, 3, 7,
16 and 35 days: right → next box, wrong → box 1). Response
`{correct,feedback,expected,box,due}`; 404 for an unknown id.

`GET /api/v2/ownership/map` → `{map:{root,git,user,note?,modules:[{name,adrs,files,sampled,lines,user_lines,agent_lines,other_lines,uncommitted_lines,user_share,agent_share,questions,due_questions,last_defended?}]},decisions:[{num,path,title,chosen,reason,by,date,files,provisional,pending_call?}]}`.
A module is a top-level directory (`.` for root files). Lines come from
`git blame` on up to 25 files per module: commits with a `Co-Authored-By`
trailer naming Claude or Gregal count as the agent's, commits by the git
`user.email` as the user's. Without git, `git:false` and only decisions and
questions are filled. Before answering, provisional ADRs whose call has been
answered are updated with the person's choice and reason.

## Project memory hygiene

After a successful code/autonomous turn with at least three tool executions
and one applied edit, the server asks the chat role in the background for at
most two durable project notes and writes the ones it returns to
`.gregal/memory.md` (with the usual date prefix); the model decides, nobody
approves.
`GET /api/memory/suggest` returns `{state,notes,at}` (`state` = `pending`,
`saved` or `none`; `notes` are the ones already written). `POST
/api/memory/suggest` `{action:"undo"}` removes the notes of that decision.
`accept` and `dismiss` remain for older clients: `accept` appends a note
without duplicating it and `dismiss` clears the state.

`GET /api/memory/tidy` returns the current notes `{notes,hash,path}`.
`POST /api/memory/tidy` asks the chat role for a consolidated list (merge
duplicates, drop stale notes, never add) and returns
`{before,after,diff,hash,changed}` without writing. `POST /api/memory/tidy/apply`
`{after,hash}` writes that list only if the file still has `hash` (409
otherwise) and `after` has no more lines than the current notes.

Memory files (user and project) are an index in markdown: one record per
line `- <created>: <one-line summary> <!-- id=… tipus=… revisat=… -->`,
grouped under `## <type>` sections. Every endpoint that returns memory lines
(`notes`, `facts`, `before`, `after`, `/api/companion/memory` `notes`) keeps
returning the plain `- <created>: <text>` lines, without the comment; lines
written back by tidy apply keep each record's id, type and created date when
the text matches. The knowledge memory editor reads and writes the raw file,
comments included; a line without its comment is read as an untyped record. A learned note
that contradicts a saved one is not written as a fact: it is kept under
`## Pending confirmation` until the agent asks the user, so it is not in
`/api/memory/suggest` `notes`. The server also reviews each memory on its
own after a code turn (config `memory.review`), merging duplicates and
marking stale records; nothing in the API changes.

## Companion (personal memory + check-ins)

These routes use the verified authenticated identity, not a client-supplied
user name. Personal memory for named users lives at `users/<name>/memory.md`
beside the config, shared across that user's sessions only. No fallback to or
migration from another user's/global memory occurs. This applies consistently
to memory read/accept/forget/extraction, check-ins, pet/wind/group chats and wind
heartbeats. Legacy no-user and `Tothom` single-token mode keep the global
`GREGAL_MEMORY`/default memory behavior. Wind profiles/knowledge and catalogs
remain in their existing authenticated scope. Existing conversations stay in
their current locations; this change does not migrate chat files.

| Route | Method | Request and response |
|---|---|---|
| `/api/companion/memory` | GET | `{state,facts,notes}`: `facts` are the currently proposed personal facts (`state` = `pending`, `ready` or `none`), `notes` is the full user memory (the audit view: "what do you know about me"). |
| `/api/companion/memory` | POST | `{action:"accept",fact}` appends an accepted fact to the authenticated user's memory (date-prefixed) and removes it from the proposal → `{ok,total,notes}`; a fact not in the current proposal is 404. `{action:"dismiss"}` clears the proposal → `{ok}`. `{action:"forget",term}` deletes that user's notes containing `term` → `{ok,forgotten,notes}`. |
| `/api/companion/checkin` | POST | Generates a proactive check-in (1-2 sentences) grounded in the user memory and the last session digest → `{checkin,at}`. Read-only side call; nothing is written. With `{pet}` (one of the pet ids below) the check-in is written in that pet's voice and the response adds `pet`. |
| `/api/companion/pets` | GET | The companion pet catalog → `{pets:[{id,name,role}]}`. Four specialized pets (music, news, code, system); each has its own voice server-side. |
| `/api/companion/chat` | GET | `?pet=<id>` → `{pet,history:[{from,text}]}`; returns the authenticated user's durable conversation for that pet. |
| `/api/companion/chat` | POST | Chat with one pet in its voice → `{reply,pet,history:[{from,text}]}`. Body: `{pet,message}`. Histories are separate per pet, persisted in the authenticated user's saved-conversation directory, and the model context is capped at the last 16 turns. The user memory is injected as what the pet knows. The pet has no access to external data and says so instead of inventing. |
| `/api/winds` | GET | → `{avatarTheme,winds:[{id,name,color,role,style,squad,specialty,kit,followups,avatar}]}` (`followups` is `"on"`/`"off"`). `avatarTheme` is the account's avatar theme: a pack (`cares`, `esperit`, `cap`, `rosa`, `mapa`, `minairo`, `pelut`) that draws every wind, or `free`, where each wind is drawn with its own `avatar` (empty = `cares`). When never chosen: `minairo` if the collective name (`/api/winds/collective`) is minairons (or one of its aliases), otherwise `cares`. The wind catalog omits persona; use the authorized profile endpoint to read/edit it. |
| `/api/winds` | POST | Create/update a wind → `{wind}` (full object, including persona). Body: `{id?,name,color,role,persona?,style?,followups?,avatar?}`. `followups:"off"` stops the wind from offering follow-ups on its own; omitted keeps the current value. `avatar` is the wind's own pack (`cares`, `esperit`, `cap`, `rosa`, `mapa`, `minairo`, `pelut`); omitted keeps the current one, an unknown pack is 400. Explicit `id` edits only that existing wind and stays stable on rename; unknown explicit id is 400. Without id, the name slug creates/updates the legacy same-name entry. Blank/omitted persona preserves the existing voice, or fills a default for a new wind. Invalid color falls back to `#FF9F00`. The server sets `created` (RFC 3339) when the wind is created and keeps it on every edit, whatever the body says; winds saved before it existed have none. |
| `/api/winds/avatar-theme` | POST | `{theme}` → `{theme}`: saves the account's avatar theme (`cares`, `esperit`, `cap`, `rosa`, `mapa`, `minairo`, `pelut` or `free`); anything else is 400. Changing it never touches each wind's own `avatar`, so going back to `free` brings every wind's choice back. Per account, stored next to the winds. |
| `/api/winds` | DELETE | Archive a wind, preserving identity, memory, knowledge and documents in the user library. Body: `{id}`. |
| `/api/winds/library` | GET, POST | GET returns `{items}` with active, archived, recovered and pre-transfer versions, including per-wind memory, knowledge and full skills. `?export=<item-id>` exports one JSON snapshot. POST `{action:"restore",source}` restores an archived identity; `{action:"assign",source,target,memory,knowledge}` merges selected information into an active wind, saving a previous version and rejecting conflicting documents or size overflow. |
| `/api/winds/squads` | GET, POST | GET `{squads}` lists predefined everyday, data and software/security specialists. POST `{id,lang:"ca"\|"en"}` activates missing specialists without changing existing winds. Stable independent identities, idempotent activation. |
| `/api/winds/crew/propose` | POST | `{task,lang}` → `{plan,reuse:[{id,name,role,why}],create:[{name,role,kit,persona,why,color,style}]}`. Reuses existing winds that fit first (they keep memory and knowledge) and proposes up to 3 new specialists only for missing expertise, each with an unused colour, name and face. Falls back to word matching without a model. |
| `/api/winds/crew/start` | POST | `{task,lang,reuse:[id],create:[…]}` → `{rotllana,created}`. Creates the new winds permanently, opens a rotllana in the current project and runs a server-side job: a design discussion round, then a **coordinator** that decides each next step: `work` (1-4 members build their parts at the same time, each with its own files, and another member reviews it all; another round only if the review leaves something open, 3 rounds at most), `ask` (one question to the user: the job waits, its state is saved, and the user's next message in that rotllana resumes it instead of going to the normal chat; 2 questions at most), `finish` (a result message with the conclusion, the files, what was checked and what was not) or `giveup`. Thread messages carry `kind`: `debate` (discussion and progress, which apps fold), `question` and `result`. |
| `/api/winds/crew/status` | GET | `?rotllana=<id>` → `{running,step}` with step `discussing`, `working`, `waiting` (the crew asked the user and waits for the answer; kept across restarts), `done` or `failed`. While the job is live in memory and running it also carries its progress, so a client that polls sees what the SSE `tempesta` event shows: `round` (current work round, 0 before the first), `max_rounds` (the crew's round limit), `elapsed_s` (seconds since the run started; a crew resumed after the user's answer counts from the resume), `idle_s` (seconds since the last progress signal: model output, tool start or result, pipeline event), `agents` (the `tempesta` agent objects, only members that have started, never `waiting`) and `files` (project-relative paths with `/` the crew has written in this run, at most 30, most recent last; omitted when none). A finished job, or one known only from disk after a restart, returns just `{running,step}`; clients must treat every extra field as optional. |
| `/api/winds/gabinet` | GET | **Chief of staff** threads: a rotllana with Gregal as its only member where Gregal leads role workers picked per task (researcher, writer, developer, analyst, reviewer…). Without query → `{gabinets:[rotllanaID]}`, the threads that are gabinets (clients use it to draw them as such). `?rotllana=<id>` → `{gabinet,history,busy}` (404 if the thread is not a gabinet); `history` is the rotllana history; `gabinet` is `{lang,run,round,question?,updated,workers:[{id,role,name,color,style,kit?,wind?,acts?,task?,after:[id],state,step?,note?}]}`. `run`: `idle`, `planning`, `working`, `merging`, `waiting` (the chief asked the user), `done`, `failed`, `cancelled` or `interrupted` (the server restarted mid-run). A worker `id` is `gab-<n>`, stable in the thread and used as `speaker_id` of its messages; `wind` is set when one of the user's winds does that role with its own memory; `state` is `idle`, `waiting` (queued behind `after`), `working`, `done` or `failed`; `step` is the tool it is using now. |
| `/api/winds/gabinet` | POST | `{message?,name?,workspace?,rotllana?,chief?}` → `{rotllana,gabinet}`. `{rotllana,chief:true}` (no message) gives any rotllana a chief: Gregal joins its members, the thread's winds stay, and from then on its messages go to the chief; `{rotllana,chief:false}` turns it back into a plain rotllana (`gabinet` left out; the history stays). 404 for an unknown rotllana, 409 while it is working. Without `rotllana`, creates a chief-of-staff thread (named after `name` or `message`, in `workspace` if given); with only `name` nothing runs yet and the client sends the first message through `/api/winds/rotllana/stream`, which streams it. With `message` the work starts at once on the server (409 while that thread is already working; 404 for an unknown thread or a `rotllana` without `message`). A message to a gabinet thread through `/api/winds/rotllana` or `/api/winds/rotllana/stream` (`wind` may be a worker id: it becomes `@<name>`) runs the same work: the chief plans (one model call: answer itself, ask one question, or pick 1-5 role workers with `after` dependencies, reusing workers of the same role in the thread and the user's own winds when one covers a role), the workers run in waves (in parallel except those waiting for a result they need; read-only unless the chief lets them act; up to 24 tool steps each), each result is saved as a thread message `{kind:"worker",speaker_id:"gab-<n>"}` (clients fold it), and the chief merges them in one reply. If the merge leaves important work open the chief starts another round by itself (3 rounds per message at most); if a decision needs the user it ends with a `kind:"question"` message with a `choices` block and `run:"waiting"`, and the next message goes on from there. A message that starts with `@<worker name or role>` (case and accents ignored) goes only to that worker. The chief's announcement has `kind:"gabinet-plan"`. The stream sends `tempesta` events with the workers of the round (`angle` = worker id, `label`/`ca`/`en` = name, `desc_ca`/`desc_en` = role and current tool, `state` `waiting`, `working`, `done` or `failed`), `phase speaker:<chief>` + `token` for the chief's messages only (worker results arrive with the history), and `done` with `{history,gabinet}`. The work runs as the thread's turn: `/api/winds/cancel {rotllana}` stops it and the rotllana GET reports `busy`. `{shared:<chat id>,chief:true|false}` gives a shared chat a chief or takes it away (owner only: 403 for other participants, 404 for anyone else, 409 while the chat is busy) → `{chat,gabinet?}`; see `/api/winds/shared/chat`. |
| `/api/winds/doc` | GET | `?name=<file>` → the document a wind created in its chat (`pdf_create`, `office_create`), as an attachment. Winds write documents only in their own folder (per user) or edit documents the user attached; replies carry a `[name](/api/winds/doc?name=…)` link (or `/api/office/download?id=…` for an edited attachment), which the apps download with their own authentication. |
| `/api/winds/image` | GET | `?id=<24 hex>.jpg, png or webp` → a picture a wind created with the `image` tool, served inline (`Cache-Control: private, immutable`). Pictures are saved per user under `wind-images/` and never expire. Replies carry `![title](/api/winds/image?id=…)`; the apps fetch it with their own authentication (web: `data-gregal-img` + blob; Android: `isWindImageUrl`). The tool uses `roles.image` (an OpenAI-compatible `/images/generations`, falling back to chat with `modalities:["image"]`), otherwise the free keyless pollinations.ai; `roles.image.model: off` disables it. With Halogen's `flux2-klein-4b` the tool asks only for sizes on Halogen's list (`1024x1024`, `576x1024`, `1024x576`), sends no `steps` and does not retry through chat; a failure is reported and never falls back to pollinations.ai. A picture the wind made but left out of its reply is appended at the end. |
| `/api/voice` | GET | → `{transcribe,speech,transcribe_model,speech_model,voices,voice,max_wav_bytes,max_wav_seconds,max_speech_chars}`. What this server can do with voice through its own models: `roles.transcribe` and `roles.speech` (provider + model, like `roles.image`), served by any OpenAI-compatible server. `voices` are the names the client may ask for and `voice` the default: the nine of `qwen3-tts-*-customvoice` with that model, with any other only `roles.speech.voice`. Without the roles both flags are `false` and the web keeps using the browser's own recognition and voice, labelled as such. |
| `/api/voice/transcribe` | POST | Body: one WAV file (PCM or float, any sample rate), at most 25 MiB and 20 minutes (`413` beyond either, `415` if it is not a WAV) → `{text,model,seconds}`. The server forwards it as multipart to the provider's `/audio/transcriptions` with the configured model (and `language` only when `roles.transcribe.language` sets one). `501` without `roles.transcribe`; `502` (or `503` with `Retry-After`, as the model server sent it) with the model server's own message when it fails; when the model server cannot be reached the answer says so without its address (the detail goes to the server log). Nothing is sent to any other service. |
| `/api/voice/speech` | POST | `{text,voice}` → `audio/wav`. `text` up to 4,096 characters (`413` beyond; clients split longer text), `voice` optional and one of `voices` (`400` otherwise). The server calls the provider's `/audio/speech` with the configured model, `input`, `voice` and `response_format: wav`, and never `speed`. `language` is sent only when `roles.speech.language` sets one (`qwen3-tts` gets `auto` by default), and `roles.speech.instructions` only to models that accept it. `501` without `roles.speech`; other errors as `/api/voice/transcribe`. |
| `/api/winds/cap` | GET | `?lang=ca` → `{name,color,style,history:[{from,text,action,winds}],brief:{done,failed,running,news,titles,text}}`. The mascot (chief of staff) of the user: its look, the short thread with it, and a summary of what happened since the last visit (tasks finished or stuck, tasks running, new notes from the winds), worded without a model, and `pet` (see `/api/winds/cap/play`). Each GET marks the visit. |
| `/api/winds/cap` | POST | `{message,lang,force}` → `{action,reply,winds,task,rotllana,history,confirm,message}`. The mascot decides who handles the message: `self` (it answers, `reply` is the answer), `wind` (one wind, named in the message or chosen by the model), `rotllana` (2-3 winds; `rotllana` is an existing group with exactly those winds, if any) or `crew` (long work; `task` is the brief). For real questions it prefers gathering the specialists of the subject; `create` lists new specialists it proposes when none exist, and `novices` the chosen winds that know nothing yet (no knowledge, no memory). Nothing runs: the app shows the decision and acts on "go ahead". `force` is the user's choice for the same message (`self`, `wind:<id>`, `rotllana`, `crew`) and replaces the previous decision in the thread. A short "go ahead" ("endavant", "sí", "som-hi", "yes") right after a proposal returns that proposal again with `confirm:true` and `message` = the original request, without calling the model; the app carries it out at once (a crew is proposed and started). |
| `/api/winds/cap/stream` | POST | Same body and decision as `POST /api/winds/cap`, as SSE: `token` `{token}` carries the text of `reply` while the model writes it (only for `self`, or a reply in plain prose; a hand-off sentence arrives with `done`), then `done` with the same body as the POST, or `error` `{error}`. Clients without the route fall back to the POST. |
| `/api/winds/cap/go` | POST | `{message,lang,winds:[id],create:[{name,role,persona,kit}],course}` → `{wind}` or `{rotllana}`, plus `{created,studying}`. Carries out the mascot's decision: creates the proposed specialists (names, colours and faces kept distinct, an existing wind of the same trade reused), opens the chat (one wind, or the group with exactly those winds, created if missing) and, with `course`, starts a crash course (`/api/winds/expert` on its role) for every member that knows nothing yet. |
| `/api/winds/cap/link` | POST | `{link,text}` → `{history}`. Notes in Ventet's thread where a delegation ended up (`link` is `wind:<id>` or `rot:<id>`); `/api/winds/cap/go` does it by itself, the app uses this for crews started from the crew sheet. Thread messages carry `action` (`self`, `wind`, `rotllana`, `crew`, `link`), `winds`, `task`, `create`, `novices` and `link`, so a pending delegation can be shown again after reopening the app. The thread keeps up to 1000 messages. |
| `/api/winds/summaries` | GET | `{items:[{key,from,speaker,text,ts,count}]}`: the last message and its time (seconds) for every wind (`wind:<id>`), group (`rot:<id>`) and Ventet (`cap`), for the conversation list without loading every thread. |
| `/api/winds/cap/play` | POST | `{act,lang}` → `{pet,say,level_up,unlocked}`. Looking after the mascot: `pet`, `feed:galeta|poma|cafe`, `game:<id>:<score>`, `sleep`, `wear:<outfit>` (`wear:` takes it off). `pet` is `{happy,energy,full,xp,level,level_xp,level_need,outfit,outfits,played}`; time makes energy recover, hunger grow and happiness drop slowly, never below 25. Outfits unlock with level and by season. |
| `/api/winds/cap/profile` | POST | `{name,color,style}` → `{name,color,style}`. Renames or restyles the mascot. |
| `/api/winds/tasks` | GET | `{tasks}` returns up to 100 recent delegated tasks for the authenticated user with folder, status and persisted public events/results (bounded to 160 events per task). No tool arguments or hidden reasoning. Execution still requires Gregal to remain open. With `?summary=1`, each task is a light summary (`status` running/done/failed/cancelled/interrupted, `agents`, `files`, `result`, `error`, `updated`) and crew tasks still in their design discussion are included. |
| `/api/winds/chat` | GET | `?wind=<id>` → `{wind,history:[{from,text}],busy,inflight}`; the durable conversation with a wind, persisted as `company-<wind>`. `busy` is true while a turn for that wind is still running on the server (a phone that lost the stream keeps waiting instead of calling the turn failed; the same field is on the rotllana GET). `inflight` is true while a turn is running in this very thread: `history` then already ends with the turn's own `from:"user"` message and the ones added to it with `/api/winds/steer`, which the server only saves with the reply; clients show «working» until a GET returns `inflight:false` (the same field is on the rotllana GET and on `/api/winds/session/open`). A steer message the model never read is sent back on the stream as `steer_unread` for the client to resend; if that client is gone (reloaded, closed) the server saves it to the thread instead. A message another wind handed over with the `wind` tool (`action:"ask"`) is a `from:"user"` row with `by:{id,name}` of the wind that asked (`gregal` when Gregal, Codi's main chat or a rotllana asked) and text «Task from <name>: …» / «Encàrrec de <name>: …»; other messages have no `by`. When the wind asked other winds during a turn (`wind` tool, `ask` or `all`), each wind that answered leaves one row `{kind:"consult",speaker_id,speaker_name,text}` (its answer) just before the asking wind's reply; clients fold a run of them like `debate`, and they never go back to the model. |
| `/api/winds/sessions` | GET, POST, DELETE | The wind's threads: separate conversations with the same wind, like `/api/sessions` for the main chat. GET `?wind=<id>` → `{wind,sessions:[{name,title,msgs,when,at,current?}]}` (the active one first). POST `{wind}` creates a new empty session, makes it the active one (the chat writes there from now on) and saves it → `{wind,name,sessions}`. DELETE `{wind,name}` removes a session that is not the active one → `{ok:true}` (409 if it is). The historical conversation `company-<wind>` is also a session; sessions are named `company-<wind>-s<unix>`. |
| `/api/winds/threads` | GET | The latest one-to-one conversations across all winds, newest first (max 12, only threads with messages): `{threads:[{wind,name,title,at,msgs}]}`. `title` is the first thing the person asked. The sidebar lists them under Conversations, because a new conversation now has one wind as its owner by default. |
| `/api/winds/session/open` | POST | `{wind,name}` makes that session the active one → `{wind,name,history,sessions}` with the session's history so the client can repaint the thread in one call. 404 when the session does not exist; the name must belong to that wind. |
| `/api/winds/chat/stream` | POST | Same turn as `/api/winds/chat` but as SSE: `phase` (`thinking|searching|scheduling|working`), `token` (reply-text fragments; speculative tokens before a phase must be discarded), `done` (same payload as the classic POST plus `actions`), `error`, `activity` (`{phase,tool?,step?,winds?}`: the real stage of the turn; never tool arguments, results, paths or reasoning). For the `wind` tool the `phase:"tool"` event carries `winds:[id]`, the winds being asked (one for `ask`, the ones asked for `all`), resolved against the account's winds after the tool reads its arguments; it has no `winds` when none was resolved (`list`, an unknown wind). Body: `{wind,message,tempesta?}`. `tempesta:true` («A fons» / Deep) runs several read-only agents in parallel (stream event `tempesta` with each agent's state) and merges them into one reply; it only researches. When the message asks to make or change something (`/api/winds/intent` → `work`, or a request such as «Vull una pàgina web…» or «Write me a report.md» that is not a question, a negation or a research request), the server ignores `tempesta` and runs a normal turn with the write tools, and the reply ends with one short line in the server language saying Deep is for research and this one ran in normal mode. Clients send the flag unchanged. Such a turn is a **task** (see `/api/winds/encarrecs`): when it does not fit, `done` carries `background:{id,state:"running"}`, `parcial:false` and a reply saying it carries on in the background; the wind stays busy (`busy:true` in `GET /api/winds/chat`), `/api/winds/cancel` stops it, and the final answer arrives later in the same thread as a novetat (source `feina:encarrec`, push to the phone). A message sent to the wind while its task runs is not a new turn: in the task's thread it is saved, delivered to the task at once (steer) and answered with `done` + `background` and a short «noted» reply; in another thread the reply says the wind is busy. |
| `/api/winds/intent` | POST | Classifies `{message}` as `{intent:"chat"\|"review"\|"work"}` using the same server rules as a group turn. It makes no model call and starts no work. |
| `/api/winds/cancel` | POST | Stop the turn in flight for a wind and/or a rotllana → `{ok:true,aturat:<bool>}`. Body: `{wind}` or `{rotllana}`. Cancelling is idempotent; the stopped turn answers `{error:"aturat",cancelat:true}` and keeps whatever work was already done (no message is deleted). |
| `/api/winds/steer` | POST | Message to a turn that is already working, without stopping it: `{kind:"wind"\|"rotllana", id, text, interrupt?}` → `{ok:true,interrupt}`. The turn delivers it at the next safe point (between model steps, never mid-tool) as a user interjection the model must take into account; the reply reflects it. 409 `{ok:false}` when no turn is live for that id — the client should then send it as a new message. `interrupt:true` also cuts the model call in flight so the next step restarts with the message; running tools are never cut. Messages the model read are saved in the thread before the reply; ones that arrived too late come back as the `steer_unread` stream event `{texts:[…]}` for the client to send as a new message. |
| `/api/winds/regles` | GET, POST | The person's natural-language rules for the winds: `{alone:[…], ask:[…], never:[…]}` (≤30 per list, ≤300 chars each; POST replaces and returns the cleaned set). They go into every wind turn's context, and before each action that changes something a reviewer (the side model) checks them: *never* denies the call, *ask* raises a permission card with `kind:"rule"` and the rule in `reason`, *alone* lets an ordinary permission request through (never the hard gates: deleting outside the project, installing, first public publish). |
| `/api/winds/secrets` | GET, DELETE | Keys and passwords the person gave through the secure form (the wind tool `secret` raises a decision with `type:"secret"`; `/api/winds/answer` takes `{key, approve:true, secret}` and stores the value in the encrypted vault, never in the decision, thread or model). GET → `{secrets:[{id}]}` (ids only, never values); DELETE `?id=` forgets one. In a bash command `{{secret:id}}` becomes `$GREGAL_SECRET_ID`, set only for that process, and the value is masked as `[secret]` in the output. |
| `/api/winds/apres` | GET, POST | «What it knows about you»: GET → `{personal:[…], winds:[{id,name,notes:[…]}]}` (personal memory and each wind's memory about the person). POST `{wind?, text?, all?:[…]}` forgets those facts (`wind` empty = personal memory) → `{ok, forgot}`. When a wind turn teaches the background learner something new, a history row with `kind:"memory"` (one fact per line) is appended to the direct thread; it is never sent to the model. |
| `/api/winds/invite` | POST | «X knows more · Ask them» invites another wind into the same direct thread instead of opening a new one: `{wind, session?, guest, question?}` (`question` empty = the last user message). The guest answers with the last messages of the thread as context; its reply is appended to the host thread as a history row with `kind:"guest"`, `speaker_id` and `speaker_name` → `{reply, guest, history}`. The host wind later reads it marked as another wind's contribution. |
| `/api/winds/rotllana/stream` | POST | Same group turn as `/api/winds/rotllana` but as SSE with the same event protocol; `done` carries `{reply:{wind,text},history,actions}`. Between speakers the server emits `phase: speaker:<windID>` so the client can start a new bubble. Body: `{rotllana,message,wind?}`. |
| `/api/winds/shared` | GET, POST | Shared chats: group chats between people on the same server (accounts) plus the creator's winds. 404 when the server has no accounts (local mode, shared token). GET → `{me,chats:[…],invites:[…]}`; `chats` are the ones you own or accepted, `invites` the ones waiting for your answer. Each item: `{id,name,owner,mine,winds:[{id,name,color,style,role}],people:[{name,status}],created,updated,last?:{author_name,text,ts}}`, `status` is `invited`, `accepted`, `declined` or `left`. POST `{id?,name,winds:[windID],people:[account]}` creates a chat (or, with `id`, updates one you own, e.g. to add or remove winds at any time) → `{chat}`. `winds` may be empty: then it is a plain chat between people. Only your own winds (400 for any other id); at least one other existing account; every new person gets an invitation (someone who had declined or left gets a new one). With a chief of staff the item also has `chief:{id,name,color,style}`. Wind persona text, other winds, memories and files are never part of the view. |
| `/api/winds/shared/people` | GET | `{people:[account]}`: the other accounts on this server, to invite. |
| `/api/winds/shared/answer` | POST | `{id,accept}` answers your pending invitation → `{ok,status,chat?}`. 404 when you have no pending invitation for that chat. |
| `/api/winds/shared/leave` | POST | `{id}`: a participant leaves (status `left`, invitation can be renewed by the owner); the owner deletes the chat and its whole history for everyone → `{ok,deleted?}`. |
| `/api/winds/shared/chat` | GET, POST | GET `?id=<id>&since=<unix>` → `{chat,history,busy}`; only the owner and people who accepted can read it (404 for anyone else, invited or not). `history` items: `{from,text,ts,speaker_id,speaker_name}` like a rotllana; human messages have `from:"user"`, `speaker_id:"user:<account>"`, `author` and `mine`; wind messages carry the wind id. `busy` while the winds are answering. POST `{id,message}` → `{history,silenci}`: the message is saved at once (others see it on their next poll), then the owner's winds answer with the rotllana rules (named winds, up to two, or the one who has spoken least). People also talk to each other: a message for a person (`@<person>` anywhere, or starting with `<person>,`) or one answering another person's message gets no wind answer unless it names a wind. With no winds nobody else answers (`silenci:true`). In a shared chat the winds know the humans by name but get no personal memory, files, workspace or other chats, and their only tools are `web_search`, `web_fetch` and `web_images`. **With a chief of staff** (`POST /api/winds/gabinet {shared,chief}`) GET also returns `gabinet` (same shape as `/api/winds/gabinet?rotllana=`) and every message to the group goes to the chief instead of the winds: one that is for a person or answers another person still wakes nobody, unless it names the chief, a wind or a worker (`@<worker>` goes to that worker). POST then returns at once with `{history,silenci:true,busy,gabinet}` and the work goes on on the server (409 without saving the message while the chief is already working; messages between people still go through). The chief's and workers' messages are wind messages with `speaker_id` `gregal` or `gab-<n>` and a `kind` (`gabinet-plan`, `worker`, `question`), as in a gabinet rotllana. The workers follow the shared chat's rules: they see only this chat, get no one's memory, notes, files or workspace, can only use the web tools (never `acts`), and the chief only offers the chat's winds as workers. Deleting the chat stops the chief. |
| `/api/winds/memoria` | GET | `?wind=<id>` → `{wind,memoria}`. What the wind remembers about the user (markdown, user facts only, no citations). Unknown wind is 400. |
| `/api/winds/memoria` | PUT | Replace the wind's memory → `{ok:true}`. Body: `{wind,memoria}`. Atomic write, max 8,192 bytes; bumps the revision so stale background extractions cannot restore edited-out facts. The wind learns on its own after each conversation; the user can read/edit here, on mobile, on desktop, or by hand (`wind-memory/<id>.md`). |
| `/api/winds/coneixements` | GET | `?wind=<id>` → `{wind,coneixements:[{nom,titol,descripcio}]}` (index only: descriptions go in the prompt, bodies load on demand via the `skill` tool). Unknown wind is 400. |
| `/api/winds/coneixements` | PUT | Create/update a wind knowledge entry → `{ok:true,nom}`. Body: `{wind,nom,titol?,descripcio,cos}` (markdown `SKILL.md` with frontmatter, stored at `wind-skills/<wind>/<nom>.md`). Incomplete is 400. |
| `/api/winds/coneixements` | DELETE | Delete a wind knowledge entry. Body: `{wind,nom}`. Missing is 404. |
| `/api/winds/coneixement` | GET | `?wind=<id>&nom=<nom>` → `{wind,nom,titol,descripcio,cos}` (full body for the editor). Missing is 404. |
| `/api/winds/resum` | GET | → `{vents:[{id,nom,rol,coneixements:[{nom,titol,descripcio}]}]}`. All winds with role and knowledge index in one call, for the member picker (name + what each one is expert in). |
| `/api/winds/novetats` | GET | `?des_de=<unix>` → `{novetats:[{wind,name,source,text,ts,job?,card?,quiet?,message_id?}]}` (max 50, best-effort). What the winds said on their own (heartbeats, reminders) since the timestamp, for the app's local notifications. `text` is the preview: the first line of what the wind said, without markdown markers (the whole message is in the thread). `job` is the reminder job id on reminder voices only; the Android app uses it to skip a voice it already showed from its offline reminder mirror. No auth beyond the user session; empty when nothing is new. `card` is the id of the Today card it became; `quiet` means it arrived during quiet hours or in calm mode: keep it in the tray, do not ring the phone. `message_id` is the `id` of the thread message this voice is (heartbeats and reminders): open the thread at that message instead of showing a copy. `conversation` (source `torn`) is the saved Codi conversation a finished turn, an approval or a question belongs to: a tap opens that conversation, not the wind's chat. A `torn` voice about a wind's approval carries that wind's `wind` and `name`. |
| `/api/winds/novetats` (B7) | GET | Each voice also carries `id` (opaque `n-…`, stable), `owner` and `read`. Only the caller's voices are returned. `?id=<n-…>` → `{novetat:{…}}` or 404 (another account's or unknown): the authenticated read the app does after a push, which only carries the id. |
| `/api/winds/novetats/read` | POST | `{ids?:[…], message_ids?:[…], wind?}` → `{ok, marked:[ids]}`. Marks the caller's voices read (idempotent) and appends a `novetat_read` event `{ids, winds}` so other devices drop the notification and badge. Today `done`/`dismiss`/`later` also mark the voice that brought the card. |
| `/api/v2/push` | GET · POST · DELETE | GET → `{enabled, mode:"fcm"\|"polling", devices}` (never tokens). POST/DELETE `{token, platform?}` registers/forgets this device for the caller. With `GREGAL_FCM_CREDENTIALS` (service-account JSON path, outside the repo) a ringing voice sends an FCM data message `{k:"novetat", id}` only, no text; without it nothing is sent and the app keeps polling. |
| `/api/winds/avui` | GET, POST | The Today tray. Every voice a wind sends on its own (morning brief items, watch findings, reminders, finished work) becomes a card with a decision. GET → `{date,now:[card],fyi:[card],ahead:[card],done:[card],held,settings,glance}` with card = `{id,wind,wind_name,source,section,title,why?,body?,actions:[{label,prompt?,thread?}],state,feedback?,saved?,held?,created,days?}`; an action with `thread` opens that one-to-one thread of the card's wind (a session name of `/api/winds/sessions`) instead of sending a prompt. Open threads: a daily routine of the account (`loops-<owner>` in `/api/jobs`, one hour before the settings `quiet_to`) looks at the one-to-one threads with activity in the last 24 h whose last wind message was left open (it ends in a question or says something is pending, for tomorrow, or «let me know»); at most 3 of them per night and account get a read-only search turn, and a thread already looked at (same last wind message) is never looked at again, so a dismissed one never comes back. Each finding is an "fyi" card with source `loop`, `why` naming the thread (its first message) and one action `{label,thread}`; when the turn finds nothing new there is no card. Watch offers: after a one-to-one chat turn whose exchange cites a public page about something that changes over time (a price, a release, availability, a date), a side-model call may leave one "fyi" card with source `offer`, title «Want me to keep an eye on it?», `why` = what to watch, `body` = that page's URL and one action whose `prompt` asks the wind to watch it; sent, the wind creates the watch with its `watch` tool (nothing is watched before the person sends it). At most one offer per account and day; a topic or page already offered (in any state) or already watched is never offered again. An offer never notifies; during quiet hours or in calm mode it has `held:true`. The server start (for every account with winds), the GET and a settings POST create or move that routine; turning it off keeps it off. Open "now" cards come back for 14 days (`days` = how long they have been open); "fyi" expires after 48 h and "ahead" after 7 days unless saved. POST `{id,action}` with action `done|later|dismiss|useful|notuseful|save|reopen|resume` → `{ok:true}`; `notuseful` also dismisses it, and the wind takes feedback into account in its next brief or watch. A «no» also slows the watch down for real: when 3 cards of the same responsabilitat (source `responsabilitat`, or `heartbeat` for its wind's `cor-<wind>`) have been dismissed or marked `notuseful` within 7 days, its `budget.messagesPerDay` is halved (minimum 1) and a `budget` act goes to its `log`; at 5 a watch is paused (a `pause` act) and one open "now" card with source `pausa` («I've stopped watching: …») appears, whose `resume` action resumes the watch and marks the card done (`resume` on any other card is 400); web and Android show it as a «Resume» button that posts `resume` instead of its chip. The heartbeat and watches whose only source is the `agenda` (reminders) are never paused: at 5 their budget is halved again. `useful` on a later card of the same responsabilitat starts the count again. 404 for an unknown card. `glance` = `{weather?,weather_error?,events:[{start,end?,title,calendar}],follows:[follow]}`: `weather` = `{place,now_c,min_c,max_c,rain_mm,rain_hours:["HH"],code,sunrise:"HH:MM",sunset:"HH:MM"}` is today's forecast for the settings `place` from Open-Meteo (`code` is the WMO weather code, `rain_hours` the hours left today with at least 0.1 mm), absent when there is no place or no forecast yet; `weather_error` says why there is none for a place that is set (the place was not found, Open-Meteo failed), and a place with neither is still being looked up; `events` are today's and tomorrow's events of the connected calendars, times in RFC 3339 (an all-day event runs from midnight to the next midnight; `end` is absent when the event has no length); follow = `{id,kind:"team"|"other",name,wind?,title?,when?,detail?,url?,updated?,none?,error?}`, one per thing followed, with the last good answer of its daily routine (`when` RFC 3339 or absent, `updated` unix seconds; no `title` until the first answer; `none:true` when the last look found nothing coming up; `error` says why the last look failed, and the previous answer stays). Clients look again while a follow has none of `title`, `none` or `error`, or the place has neither `weather` nor `weather_error`. The weather and the events are cached for 15 minutes per account and refreshed in the background: the GET never waits more than about 3 s for them (only the first time), and serves the previous ones meanwhile. Nothing in `glance` notifies on its own. Meeting prep: once a calendar is connected (seen when the glance refreshes or at server start) the account gets an `interval` job `avui-prep-<owner>` (every 30 min; turning it off keeps it off). For each event that starts in 45-120 min, is not all-day and has a title, a read-only wind turn (web, calendar, mail, memory) writes an open "now" card with `source:"prep"`, title `Prep: <event title> · HH:MM` (local time) and the prep as `body`; the wind also says it in its thread (a novetat with `source:"prep"` whose `card` is that card, so deciding the card marks it read). At most one card per event and 3 per day; `notuseful` on a prep card stops prep for later events with the same title. During quiet hours or in calm mode the card has `held:true` and does not ring. |
| `/api/winds/avui/settings` | GET, POST | Quiet hours and calm mode for the Today tray: `{quiet_from:"HH:MM",quiet_to:"HH:MM",level:"calm"|"normal",tune}`. During quiet hours (or all day in calm mode) watch findings wait in the tray without ringing the phone; reminders, finished work and the morning brief always notify. `tune` is what the morning brief should take into account; omitting it in a POST leaves it unchanged. 400 for times that are not HH:MM. Per account it also holds `place` (a city name for the Today weather; `""` = none) and `follows:[{id,kind:"team"|"other",name,wind?}]`. POST `{place}` changes the place; POST `{follow:{kind,name,wind?}}` adds a follow (`id` is the slug of the name; the same name updates it; any kind other than `team` is `other`; at most 12) and `{unfollow:"<id>"}` removes it (400 if unknown). Each follow gets a daily read-only routine (`follow-<owner>-<id>` in `/api/jobs`) of its wind, Gregal by default, that answers `{title,when,detail,url}` or `{none:true}`; a malformed answer keeps the previous one. A wind can also add or remove a follow from chat with its `routine` tool (`action:"follow"|"unfollow"`, `name`, `kind`). |
| `/api/winds/local` | GET, POST | «Near you»: local news around the user's place (concerts, local festivals, events, shop and venue openings, local news, other local things), looked up on the web by a wind at the chosen time and left in the Today tray as cards with `source:"local"`, each citing its source URL. With `voice:true` the wind also says it in its thread (rings only outside quiet hours and calm mode); that novetat's `card` is the first of those cards. GET → `{settings:{enabled,consent,place:{label,region?,country?,source},topics:[id],interests?,avoid?,radius_km,frequency:"daily"|"2days"|"weekly",time:"HH:MM",wind?,voice,last_run?},seen,topics:[{id,label}],job:{id,enabled?,last_at?,last_status?,next_due_at?}}`. POST takes any of those fields (omitted = unchanged) and returns the same view; enabling needs `consent:true` (now or before), a place label and at least one topic (400 otherwise); `consent:false` turns it off. POST `{action:"run"}` looks now (409 if off or another routine runs); `{action:"forget"}` turns it off and forgets the place, the consent and what was already told. Only the place name is stored, never coordinates. POST `{action:"try", place?, topics?, interests?, avoid?, radius_km?, wind?}` («Try it now») starts one look with those fields over the saved ones, without turning anything on or saving anything (no consent needed, no Today cards, the seen list untouched) → `{try}`; 400 without a place or topics. With the `festes` topic the look also finds when the next festa major is and brings it up to 45 days ahead, then its programme. |
| `/api/winds/local/try` | GET | `?id=` → the try: `{id,state:"running"|"done"|"error",place,wind,items:[{section,topic,title,detail?,url,host,repeated?}],dropped,searches:[query],nothing?,error?,seconds}`. Items go through the same filter as a real look (source URL, chosen topics, at most 6); ones already told are kept and marked `repeated`. `dropped` counts parsed lines left out; `searches` are the wind's web searches. Kept for an hour, only for the user who started it (404 otherwise). One running try per user. |
| `/api/winds/local/locate` | POST | `{lat,lon,source?:"device"|"browser"}` → `{place:{label,region,country,source}}`: the name of the town or neighbourhood (never the street) from approximate coordinates, rounded to ~1 km before leaving the server (Photon/OpenStreetMap). Stores nothing. 400 without valid coordinates, 502 if the name cannot be found. |
| `/api/winds/calaix` | GET, POST | A wind's drawer: what it keeps to answer at once (standings, release calendars, the recipe book, the places it follows). GET `?wind=<id>` → `{shelves:[{name,title,kind,note?,updated,items:[object]}]}`; kind is `table`, `releases` (rows with `date` YYYY-MM-DD, sorted by date), `recipes` (title, servings, time, ingredients[], steps[], tips, source, added, reviewed), `places` (name, lat, lon, primary) or `list`. Each trade gets its default shelves even when empty. POST `{wind,shelf,action,key?,item?}` with action `add` (an item with the same id/title replaces it), `remove` (by key), `clear` or `primary` (the place the weather chart shows) → the drawer. The winds fill it with their `calaix` tool. |
| `/api/winds/weather` | GET | `?wind=<id>` (its primary place) or `?lat=&lon=&name=` → `{place,forecast}`: Open-Meteo's current conditions, 48 hours and 7 days, cached 20 minutes. `{place:null}` when the wind follows no place yet. 502 when Open-Meteo fails. |
| `/api/winds/weather/places` | GET | `?q=<text>` → `{places:[{name,where,lat,lon}]}` (Open-Meteo geocoding) to choose a place to follow. |
| `/api/winds/programats` | GET | `{reminders:[{id,wind,wind_name,at,text}], hearts:[{wind,wind_name,next_at,last_at,last_status}], stats:[{wind,wind_name,beats,spoke,silent,reminders,last_at}]}`. The winds' proactive schedule for the app's "Programats" view: pending reminders (what each wind will say and when), hearts on watch (next look) and per-wind alert stats derived from real runs (beats, spoken, silent). With accounts, only the account's own; a heartbeat saved without `wind` by an older app shows to no account (here, in `/activity`, in `/automations` or in `/api/jobs`). |
| `/api/winds/activity` | GET `?wind=&before=&limit=` | `{items:[{at,wind,kind,title,status,ref}]}`, newest first: what the account's winds did in the background, in one list. `kind` is `task` (delegated work from `/api/winds/tasks`; `status` running/done/failed/cancelled/interrupted; `ref` = task id; `at` = when it was created; `wind` = the first seat that is one of the account's winds, or the `wind` asked for if it worked on it), `news` (`/api/winds/novetats`; `status` unread/read; `ref` = the `n-…` id, readable with `?id=`), `routine` (a run of `/api/winds/rutines/runs`; `status` ok/error; `ref` = the routine's job id; `at` = when it finished), `heartbeat` or `reminder` (the `last_at`/`last_status` of the wind's heartbeat or of a reminder that fired, as in `/api/winds/programats`; `ref` = job id). Without `wind`, all of the account's winds; another account's items never appear. `before` (RFC 3339, the `at` of the last item seen, URL-encoded; or unix seconds) returns only older items, 400 if it is neither; `limit` defaults to 50, max 200. |
| `/api/winds/outputs` | GET `?wind=` | The wind's shelf: `{items:[{at,kind,title,url}]}`, newest first, what the wind made in its own chat turns. `kind` is `doc`, `deck` or `sheet` (a live document it created or changed; `url` = `/api/docs/<id>/export?scope=mine&format=docx|pptx|xlsx`, and the id in it opens the document with `scope=mine`), `site` (a published site: `/share/<id>/` or a named web's address), `link` (a share link `/share/<id>`) or `file` (a file it wrote in its documents folder: `/api/winds/doc?name=…`, or a file it sent with `send_file` or that a task delivered by itself: `/f/<key>/<name>`, no key needed). `at` = the last time the wind touched it. Deleted documents and files, and revoked or expired links, disappear; only the caller's account is listed. Without `wind`, 400; a wind with nothing, `{items:[]}`. |
| `/api/winds/encarrecs` | GET `?wind=` | A wind's **tasks** (encàrrecs, [docs/vents-encarrecs.ca.md](vents-encarrecs.ca.md)): `{items:[{id,wind,goal,state,reason?,steps,legs,active_s,created,updated,messageId?}]}`, newest first, only the caller's account. A wind chat turn that asks to make something (the same signals as `/api/winds/intent` → `work`) is a task: it is saved to disk at every step and, if it does not fit in the turn (rounds or round time used up with work in progress), it carries on in the background instead of closing with a partial answer; it also resumes after a server restart. `state`: `live` (the turn is still streaming), `running` (background), `waiting` (a decision in `/api/winds/pending`; answering it resumes the task), `done`, `blocked` (`reason`: `budget` = 8 h of active work or 400 steps, `stuck` = three rounds in a row without writing anything, or empty when the wind answered `BLOCKED:` because it needs the person), `stopped`, `failed`. A task does not finish while it has edited files with no command run since: it is sent back to build and test, at most twice (a live turn then goes to the background). Approving an install or a download inside a task approves the later ones of that task; removals, deletions and the rest still ask every time. Finished tasks are kept 7 days. `messageId` is the final message in the thread. |
| `/api/winds/encarrecs` | POST | `{id, action:"stop"}` stops a task → `{ok, state}`. A running one stops at once and says so in its thread (like `/api/winds/cancel` on the wind); a waiting one is marked `stopped` and does not resume when its decision is answered. 404 if unknown or another account's. |
| `/api/winds/automations` | GET `?wind=` | `{items:[{id,kind,wind,wind_name,wind_color,wind_style,title,detail,repeat,time,interval_h,enabled,next_at,last_at,last_status,can_pause}], counts:{total,today,week,paused}}`. Everything the account's winds will do on their own, in one list sorted by next time: `kind` is `reminder`, `task` (a reminder that does work), `followup` (offered by the wind itself), `watch` (heartbeat) or `routine`. Actions reuse `/api/winds/rutines/run`, `/toggle`, `/delete` and `/runs`, which accept any own automation. |
| `/api/notes` | GET `?q=&tag=&notebook=&project=&kind=` | `{notes:[{id,title,notebook,kind,project,tags,hashtags,pinned,private,locked,created,updated,by,edited_by,excerpt,snippet,tasks_open,tasks_total}], tags:[{name,count}], notebooks:[{name,count}], projects:[{name,count}], kinds:[{name,count}], total, agenda:[{note_id,note_title,index,text,due,time,done}]}`. The user's notes (per account, `notes/<id>.md` with YAML front matter). List items carry no `body`; pinned first, then newest. `q` matches title, tags, notebook and text, all words, accents and case ignored, with a `snippet`. `tags` are explicit, `hashtags` come from `#tag` in the text; `tag=` matches either. `project` is the folder of a Gregal project the note is associated with (as in `/api/workspaces`); `project=<path>` keeps that project's notes and `project=-` the notes without one; `projects` counts notes per project. `kind` marks a saved item (a reply the person kept: `recipe`, `tip`, `plan`, `route`, `compare`, `facts`, `result`, `chart`, `web` or `text`); its body is the reply's markdown with its card fences as they were. `kind=<kind>` keeps those, `kind=*` every saved item; `kinds` counts saved items per kind, most first. `agenda` lists open tasks with a due date (`- [ ] text @YYYY-MM-DD [HH:MM]` or `📅 YYYY-MM-DD`) across all notes, overdue first (max 60); `index` is the task's position in its note (code blocks skipped). `?id=<id>` → `{note:{…,body}, backlinks:[{id,title}]}` (notes linking it with `[[Title]]` or `[[Title\|label]]`); unknown id is 404. |
| `/api/notes` | POST | `{action:"save",id?,title?,body?,notebook?,kind?,project?,tags?,pinned?,private?,locked?,base?}` → the note. No `id` creates it (title defaults to the first line); omitted fields are kept. `kind` is one of the kinds above (400 otherwise) or `auto`: the kind of the first card fence in the body (`gregal-recipe` → `recipe`, `chart`/`gregal-plot` → `chart`, `gregal-web` → `web`, …) or `text` without one; a note without a title then takes the card's `title`. `base` is the `updated` value the client opened: if the note changed since, 409 `{error,note}` with the current version. `{action:"pin",id,pinned}` pins without changing `updated`. `{action:"delete",id}` → `{ok:true}`, moving the file to `notes/.trash`. Limits: body 200 KB, title 200, 20 tags, 5,000 notes. Winds use the `notes` tool (`list`, `search`, `read`, `agenda`, `create`, `update`, `append`): private notes are invisible to it, locked notes are read-only, and a wind cannot change `pinned`, `private` or `locked`. Writes are denied in read-only turns (Codi in Ask or Plan; for the winds, a rotllana voice after the first, a review and a peer reviewer; the author's reply to a peer review keeps the permission of its own turn). |
| `/api/notes/ai` | POST | `{action,instruction?,id?,title?,body?}` → `{body,changed}`. Asks the side model to rewrite a note: `tidy` (spelling, markdown, duplicates), `organize` (sections and tasks), `summarize` (short summary on top), `tasks` (action items as a checklist) or `custom` with `instruction`. Uses `title`/`body` if given (the editor's unsaved text), else the saved note `id`. Saves nothing: the client shows the proposal and the user applies it with a normal save. 400 for an unknown action or no model, 502 if the model fails. |
| `/api/winds/saved` | GET `?wind=` | `{items:[{kind,title,url,spec,id,wind,wind_name,where,ts}], counts:{kind:n}}`. What the winds made for the user, collected from their own chats and the groups where they spoke: `doc` (relative URL, download with the app's key), `web` (shared site), `chart` (`spec` is the plot JSON), `image`, `card` (reference card id) `link` (cited sources) and `received` (something another account sent you: `id` is the inbox id, plus `text`, `from`, `unread`; only without `?wind=`). Newest first, deduplicated, at most 400; deleted documents are omitted. |
| `/api/winds/clip` | POST | `{text,title?,from?}` → a read-only public page for one message or card: a published site (`clip:true`, does not count towards the site limit) at `/share/<id>/` that renders the markdown with the app's `md.js`, cards, charts and the wind photos copied next to it; links to private documents become plain text. → `{id,path,url,public,link,private}`; `link` is absolute (public URL or the request's), `private` is true when it is a home/LAN address that won't open from outside. Revoke with `DELETE /api/shares/{id}`. |
| `/api/winds/send` | POST | `{to:[account],text,title?,from?}` sends a copy of a message to other accounts on the server (unknown names and yourself are skipped) → `{sent:[account]}`. 404 without accounts. Wind photos in the text are copied so the recipient can see them; the recipient gets a novetat from their Gregal and the item in Desat. |
| `/api/winds/inbox` | GET, POST | GET → `{items:[{id,from,wind_name,title,text,ts,read}], unread}` (newest first, at most 200). POST `{id,action}`: `read` (id `*` marks all) or `forget`; 404 if the id isn't in your inbox. |
| `/api/winds/wiki` | GET, POST, DELETE | GET → `{pages:[{nom,titol,descripcio,updated,font,autor}]}` (cos no inclòs; les més recents primer); POST desa `{nom,titol,descripcio,cos}` → `{page}`; DELETE `?nom=` o `/api/winds/wiki/{nom}` esborra. Pàgines de resum de l'espai vents, markdown amb frontmatter a `wind-wiki/`. |
| `/api/winds/wiki/{nom}` | GET | `{page:{nom,titol,descripcio,cos,updated,font,autor}}` — la pàgina sencera amb el cos. `font` és la conversa d'origen (`wind:<id>` o `rotllana:<id>`) i `autor`, qui l'ha escrita. |
| `/api/winds/wiki/summary` | POST | `{wind}` o `{rotllana}` (+ `titol` opcional) → `{page, updated}`. Resumeix la conversa desada en una pàgina amb títol, descripció, gràfics ```chart amb els números reals, imatges i fonts. Si la conversa ja tenia pàgina (`font`), l'actualitza amb el que és nou (`updated:true`); si no, en crea una de nova sense trepitjar-ne cap amb el mateix títol. 400 si el vent/rotllana no existeix o la conversa és buida; 502 si el proveïdor falla o el resum surt buit. |
| `/api/winds/rutina` | POST | `{wind, kind: "daily"|"interval", time: "HH:MM" | interval_h, prompt, name?}` → la rutina creada. El vent la fa de veres: model i eines, i decideix si cal avisar. |
| `/api/winds/rutines` | GET | `{rutines:[…]}`: les rutines dels vents visibles per a l'usuari. |
| `/api/winds/rutines/delete` | POST | `{id}` → `{ok:true}`. Esborra una rutina de vent. |
| `/api/winds/rutines/run` | POST | `{id}` → `{accepted:true}`. Executa ara una rutina (o recordatori, resum, cor) d'un vent **del compte**; el resultat arriba com sempre al xat del vent i com a novetat. 404 si el job no és d'un vent propi (els jobs sense vent són de `/api/jobs/run`, admin); 409 si ja n'hi ha una en marxa. |
| `/api/winds/rutines/toggle` | POST | `{id, enabled}` → `{id, enabled}`. Pausa o reprèn una rutina d'un vent propi; en reprendre no es dispara per les franges saltades. 404 com a `run`. |
| `/api/winds/rutines/edit` | POST | `{id, name?, prompt?, howto?, kind?, time?, interval_h?, keep_refs?:[id]}` → `{job}`. Edita una rutina d'un vent propi **sense canviar-ne l'id**; camps absents = sense canvis; `keep_refs` tria quins exemples desats es queden (`[]` = cap). 404 si no és pròpia. (B8) |
| `/api/winds/rutines/teach` | POST | `{id, instruction?, ref_run?, ref_message?, ref_last?}` → `{job}`. «Fes-ho així la propera vegada»: afegeix la indicació a `howto` (sense duplicar) i, si cal, desa un resultat (run de la rutina o missatge del fil del vent) com a exemple amb un extracte (màxim 3). Entra a la consigna només d'aquesta rutina. 404 si no és pròpia. (B8) |
| `/api/winds/remind/edit` | POST | `{id, op, at?, text?, minutes?, tz?}` → `{ok, id, message, item?}`. `op`: `edit` (text i/o hora) · `snooze` (d'aquí a `minutes`, per defecte 10) · `reschedule` (`at`) · `pause` · `resume` · `cancel`. Sempre el mateix id; `at` com a RFC3339, `HH:MM`, `dd/mm HH:MM` o `+2h`, entès a la zona `tz` (IANA) de l'usuari. Ajornar un recordatori que ja ha sonat el torna a deixar pendent. Disparar-lo no crida cap model. 404 si no és del compte. (B8) |
| `/api/winds/responsabilitats` | GET | → `{responsabilitats:[{id, wind, windName, kind, objective, sources:[{kind, url?, ref?, label, checkedAt?, changedAt?, error?}], allowed, askFirst, budget:{prepsPerDay, messagesPerDay, maxSteps}, spent:{day, preps, messages}, state, until?, everyMinutes?, origin, createdAt, updatedAt, pending, waitingComputer?, nextAt?, log:[…]}]}`. Responsabilitats del compte (B6): `kind` `watch` (fonts vigilades) o `heartbeat` (el cor d'un vent, `cor-<vent>`, migrat sense tocar el seu job). `state` `active` · `paused` · `done`. `sources[].kind` `web` · `agenda` · `page` (amb l'ordinador personal) · `connection` (B5) · `topic` (cor). `log` són les últimes actuacions, de més nova a més vella: `{at, kind, sources, changes, runId, messageId, resultId, result, proposal, held, note}`. Mai no porta instantànies de les fonts. |
| `/api/winds/responsabilitats` | POST | `{action, id?, wind?, objective?, sources?, urls?, agenda?, allowed?, askFirst?, everyMinutes?, until?, budget?}` → `{ok, responsabilitat?}`. `action`: `create` (cal `wind`, `objective` i almenys una font) · `update` · `pause` · `resume` · `finish` · `delete`. `allowed` només admet `explore` i `prepare`; enviar, comprar o publicar sempre passen per una decisió. El cor es pausa i es reprèn (és el seu job `wind-<vent>`), no s'acaba ni s'esborra (400). 404 si no és del compte. La primera comprovació és la línia de base: no crida el model. (B6) |
| `/api/winds/responsabilitats/why` | GET | `?message_id=` o `?result=` → `{responsabilitat, act}`: «per què ho has fet?» d'un missatge del fil (el missatge porta `relatedRunId` i `resultRefs`). 404 si el missatge no ve de cap responsabilitat del compte. (B6) |
| `/api/profile` | GET/POST | The signed-in person's UI preferences, stored on the server so any device they log in from can restore them. GET → `{prefs:{key:{v,t}}, keys:[…]}` (`keys` = the syncable keys; `v` string or null = removed, `t` unix ms). POST the same shape with only the changed keys → the merged profile; per key the newest `t` wins, unknown keys and values over 512 characters are ignored. Per account (a state folder of its own, `profile.json`): nobody, admins included, can read another account's profile. Only a fixed list of keys travels (theme, language, density, font size, view…), never the token, open sessions or device state. `gregal_user_name` is the name the person goes by (empty = the account name from `/api/me`, or «Tu»/«You» in local mode) and `gregal_user_color` the background of their initials avatar, a `#RRGGBB` from the wind palette. |
| `/api/profile/photo` | GET/POST/DELETE | The signed-in person's avatar photo, stored per account next to `profile.json` (`profile-photo.png`). POST with the raw image as the body (JPEG, PNG or WebP, up to 5 MB) → `{photo}`: the server crops the centre square, scales it to at most 256×256 and stores it as PNG; 400 if the body is larger than 5 MB or not one of those images. GET → the PNG (`Cache-Control: private, no-cache`), 404 when the account has none (another account's photo is never reachable). DELETE → `{photo:""}`. `photo` is `/api/profile/photo?v=<ms>` (the stored file's time, so a client that saw an older one fetches again) or `""`; `/api/me` carries the same field, which is how another browser of the same person finds it. The photo needs the token, so the web fetches it with `api()` and shows it from a blob URL, and Android with its authenticated client; without one, or if it fails to load, the initials avatar. Android turns a HEIC photo, or one over 5 MB, into a JPEG on the phone before the POST. |
| `/api/image/normalize` | POST | `{image: data URL}` → `{image: data URL}`. Validates an image and returns it in a form models and browsers accept: HEIC/HEIF phone photos become JPEG (max 2560 px side). The web uses it when attaching a HEIC photo so the preview works; `/api/chat` images and `/api/office/upload` convert HEIC on their own too. |
| `/api/think` | POST | `{level}` with level in default, auto, no, low, medium, high, max → `{think, levels}`. Sets the thinking (reasoning) level of the work roles (not the reviewer, not the winds); saved per user. `default` = whatever the role says in the config. `/api/state` carries `think`, `think_options` (what the current model admits, from the models.dev catalogue; empty = the model does not reason), `think_effective` and `model_name` (human name from the catalogue); `/api/models` carries `names` (id → name) and `unlimited` (provider names with no per-call cost: local servers, self-hosted llama-server/Ollama, or `unlimited: true` in the provider's config); the clients recommend one of those when switching to autonomous mode. |
| `/api/winds/pending` | GET | `{pending:[{key,type,query?,options?:[{label,description?}],name?,kind?,what?,reason?,canRemember?,at,expires, id,owner?,wind?,runId?,messageId?,proposedEffect?:{type,tool?,kind?,summary,hash},revision,state,expiresAt?}]}`: the decisions a wind turn is waiting on, oldest first: approvals (`type:"approve"`, with `kind` install\|download\|delete\|system\|other and `what` = the command) and questions (`type:"question"`, with `options`). They are **durable**: stored per user under the wind state folder, so they survive a server restart and a user never sees another user's. Fields after `expires` follow the decision contract and are optional for older clients: `id` (= `key`), `state` (`pending` here; see below), `revision` (starts at 1), `proposedEffect` (the exact action being approved; `hash` binds the approval to the tool and its arguments), `runId` (the run that will carry the work once it is detached from the request), `messageId` (the "waiting for you" message in the thread), `expiresAt` (RFC 3339; `expires` is the same in ms). Wind turns have their own registry, apart from the main chat's `/api/approve` and `/api/question`. **Handoffs** (B3, `type:"handoff"`, `name:"browser"`, `kind:"login"`): the wind needs the person to do something themselves on the computer's browser (sign in, a password, a 2FA code); `what` = the instruction, `page` = the page (origin + path, never query or fragment) and `site` = its host; they wait 24 h. The stream sends them as `approve_request` so older clients show an approval (allow = done, decline = cancel). **Connections** (B5, `type:"connection"`, `name:"connector"`, `kind:"connect"`): the task waits until the person connects an account (task state `waiting_connection`; the run is parked like any decision and the event log says `run_waiting_connection`); `what` = the account or connector, `reason` = why, `site` = the target (`con-…` to sign in again, or `mcp:<connector>` for a new account). Connecting it through `/api/connexions/connect` resolves it by itself and the task carries on; decline = cancel. Also sent as `approve_request` to older clients. They wait 72 h. |
| `/api/winds/answer` | POST | `{key, approve?, answer?, revision?, remember?}` resolves a pending decision. `remember:true` with `approve:true`, on an approval whose pending item has `canRemember:true`, also allows that kind of call from then on in the same project folder (the store of `/api/approve` `remember`); public publishing is never remembered: `approve:true` allows the action, `approve:false` declines it (the wind is told not to retry or work around it); for a `handoff`, `approve:true` = «done» (control goes back to the agent and the resumed turn checks the browser without reading any field: still a password or one-time-code form → the wind says the sign-in is not complete) and `approve:false` = cancel (`state:"rejected"`); for a question, `answer` is the chosen option label or free text (max 2000 chars). → `{ok, id, state, runId?}`. If the turn is still waiting live it continues at once; if it was parked (see below) it resumes as run `runId`. Idempotent: repeating the same answer on an already resolved decision → 200 `{ok, duplicate:true, state}` and nothing runs again. 409 `{error, state, revision, supersededBy?}` if the decision is no longer pending (answered differently, `expired`, `superseded`) or `revision` is given and is not the current one; 404 if unknown or another user's. The same requests arrive live in the wind chat SSE streams (`/api/winds/chat/stream`, `/api/winds/rotllana/stream`) as `approve_request` / `question_request` (payload = the pending item) and `ask_resolved` (`{key, answered}`). |
| `/api/winds/rutines/runs` | GET | `?id=` → `{runs:[{id,job_id,job_name,started_at,finished_at,status,output?,error?}]}` (les 20 últimes). Historial d'una rutina d'un vent propi; 404 com a `run`. |
| `/api/winds/meta` | GET / POST | `{meta:{favorites:["wind:<id>"\|"rot:<id>"], sections:[{id,name,items:[…]}]}}`. Preferències d'organització de la llista (favorits i seccions); POST desa l'estat complet. |
| `/api/winds/collective` | GET / POST | `{singular, plural, asked}` (`asked`: ja s'ha preguntat en algun dispositiu; qualsevol POST el posa a cert): com anomena la persona els seus ajudants en lloc de «vents» (buit = vents). Per usuari; POST el desa i, si és un nom inventat, prepara en segon pla els noms que hi encaixen. |
| `/api/winds/names?n=8&lang=ca\|en` | GET | `{collective, names:[…]}`: noms per a ajudants nous al gust del col·lectiu (llistes pròpies per a vents, fullets/follets, minairons i esperits; per a un nom inventat, els proposa el model i es desen), sense els que ja porta algun ajudant. Els fan servir el creador, les colles i les colles fetes. |
| `/api/winds/expert` | GET/POST | POST `{wind,tema}` → `{ok,wind,tema}` starts a study session (409 if one is already running); GET `?wind=` → `{wind,tema,fase,pas,passos,iniciat,acabat}` with fase "" (never) / `cerca` (searching the web) / `lectura` (reading or practising) / `apren` (writing the knowledge) / `fet` (done) / `error`. The study is a real working session (up to 14 steps per round, two automatic extra rounds, 25 minutes): for a craft ("fer jocs web") the wind researches it, practises in its own folder `<projectes>/_practica/<wind>/<topic>/` (it may write and run commands only there, with the same rules as a wind turn) and writes a playbook (checklist, commands that worked here, a minimal template, known errors and fixes, how to publish or serve); for a subject it writes a sourced summary. If it already had a knowledge file on the topic it improves it (same `nom`) and folds in its lessons. The result is saved as one of its knowledge files, the wind says what it learned in its own chat (a novetat for the app) and the face animates with the live fase. Writing "aprèn a …", "estudia …", "fes-te expert en …" or "learn …" at the start of a message in `/api/winds/chat/stream` starts the same study: the turn answers at once with `done` carrying `learning:<topic>`. |
| `/api/winds/specialists` | GET | `?task=<text>` → `{specialists:[{id,name,role,kit,score,why,coneixements:[{nom,titol,descripcio}],lessons}]}`: the registry of what each wind is good at (its role, its knowledge files and its job lessons), best match for `task` first. The score is local and explainable (`why` lists the matched words: `role:joc`, `<skill>:web`, `kit:frontend`); no model call. Without `task` every wind scores 0 in list order. The main agent uses the same registry through its `wind` tool (`list`, and `ask` without a wind picks the best match with score > 0; with no match it says so instead of guessing). |
| `/api/winds/chat` | POST | Chat with a wind → `{reply,wind,history}`. Body: `{wind,message}`. Context includes persona, wind knowledge, the authenticated user's memory, active project, up to 5 open goals, last work-session digest, and the previous conversation (last 40 messages, digest capped at 16,000 characters plus an omission marker). The durable history is not truncated. Keeps the existing direct individual conversation; named independent threads use singleton rotllanes. The turn always runs in Act under the `/api/access` permission, whatever the session mode is. |
| `/api/winds/chat` | DELETE | Clear the chat with a wind → `{ok:true}`. Body: `{wind}`. Removes the `company-<wind>` session from disk and memory; the wind itself stays. Unknown wind is 400. |
| `/api/winds/profile` | GET | `?wind=<id>` → `{wind:{id,name,color,role,persona,style},knowledge:string,personal_memory:string}`. Full persona and exact knowledge markdown; personal memory is a read-only prompt preview (up to 2,000 characters plus truncation marker). Unknown wind is 400; other methods are 405. |
| `/api/winds/memory` | POST | `{wind,text}` → the same full profile shape. Replaces all that wind's knowledge markdown atomically; `text:""` clears it. Text is required, must be a string, and is bounded to 24,576 UTF-8 bytes. Unknown wind, missing/null/non-string/oversized text, extra fields or trailing JSON are 400; other methods are 405. Never edits personal memory. |
| `/api/winds/tidy` | GET | «Posa ordre»: → `{total, groups:[{reason:same_name|same_role, keep, winds:[{id,name,role,squad,msgs,threads,memory,knowledge,skills,jobs,last_at}]}], test:[…], unused:[…]}`. Duplicate winds (same name or same trade), test winds (keyboard-mash names with little use) and unused ones (no messages, memory, knowledge, skills or jobs, and created 7 days ago or more; a wind with no `created` date, saved before it existed, still counts). `keep` is the suggested one to keep (Gregal, else the one with most conversations). |
| `/api/winds/tidy` | POST | `{action:"merge", keep, from}` moves everything of `from` into `keep` (memory, knowledge and skills; every one-to-one thread; jobs; group memberships; cards; favourites; local-info wind) and archives `from` (recoverable from the library) → `{keep,from,threads,jobs,groups,cards,memory,archived}`. `{action:"archive", id}` archives one wind. Gregal can be kept but never merged away or archived. |
| `/api/winds/rotllanes` | GET | → `{rotllanes:[{id,name,members:[windID]}]}`. Group chats: each member sees the whole conversation. When two or more members answer, they work in parallel (stream event `tempesta` with each voice's state), their replies are saved as `kind:"debate"` (shown folded) and the lead closes with one joint answer; a single voice, or `continue`, answers as before. Members that no longer exist are dropped from the list. |
| `/api/winds/rotllanes` | POST | Create/update a rotllana → `{rotllana}`. Body: `{id?,name,members:[windID]}`. Needs a name and ≥1 existing wind: one member is a named independent chat. Without id, always creates a new thread with a generated id (name slug plus random suffix), even after deleting a same-name thread. Explicit id edits an existing thread without changing id/history; unknown explicit id is 400. Existing groups keep their original ids/history without migration. |
| `/api/winds/rotllanes` | DELETE | Remove a rotllana. Body: `{id}`. Also removes the `rotllana-<id>` conversation from disk and memory (no orphan history). |
| `/api/winds/tempesta/models` | GET | Models of «A fons» / Deep (`tempesta:true` on `/api/winds/chat/stream`) → `{models:{direct,sources,skeptic,synth}}`: the `"provider/model"` chosen for each agent (`direct` = Direct, `sources` = Sources, `skeptic` = Devil's advocate) and for the synthesis, or `""` = automatic (the server picks, as before). Saved per user with the other model preferences. A chosen model whose provider is no longer in the config, or that the provider no longer lists, is used as automatic but still returned here. The model list for a picker comes from `/api/models`. |
| `/api/winds/tempesta/models` | POST | `{slot, model}` with `slot` one of `direct`, `sources`, `skeptic`, `synth`; `model` = `"provider/model"` or `""` (back to automatic) → same body as GET. 400 for an unknown slot, a model without an explicit provider, a provider not in the config or a model the provider does not list; 502 if the provider cannot be asked. During a Deep turn, `/api/winds/chat/stream` sends `tempesta` events `{agents:[{index,angle,label,ca,en,desc_ca,desc_en,model,state,chars?,error?}]}`: `angle` is the slot key (`direct`, `sources`, `skeptic`), `ca`/`en` the agent's name, `desc_ca`/`desc_en` a one-line description of what it does in Catalan and English (the client picks by its language), `model` the model id without the provider and `state` `working`, `done` or `failed`. Crew agents (`/api/winds/crew/status` and the rotllana stream) may also carry `now_ca`/`now_en` (what the agent is doing right now, e.g. `writing styles.css`: a fixed phrase or a file base name, never a command or argument contents; omitted when unknown or not working) and `steps` (tool calls made so far this round; omitted when 0). The `tempesta` events of a rotllana turn (`/api/winds/rotllana/stream`) have `angle` = wind id, an empty `model` and no `desc_ca`/`desc_en`; older servers send no descriptions either. |
| `/api/winds/rotllana` | GET | `?rotlla=<id>` → `{rotllana,history:[{from,text,speaker_id,speaker_name}]}`; the group conversation, persisted as `rotllana-<id>`. New assistant replies persist speaker identity even if a wind is later renamed. Old name-prefixed entries resolve identity only when a unique matching wind exists; unknown/ambiguous speakers and user messages use empty speaker fields. Legacy `from` (`user`/`pet`) and `text` (including the assistant's `Name: ` prefix) remain unchanged. |
| `/api/winds/rotllana` | POST | Talk to a group → `{reply:{wind,text},history:[{from,text,speaker_id,speaker_name}]}`. Body: `{rotllana,message,wind?}`. With `wind`, that member answers. Without `wind`, a router (the same wind model, one cheap call with member cards: role + knowledge descriptions + memory notes) picks 1-3 speakers by relevance: the knowledgeable expert first, else the closest role/affinity (they search the web and discuss findings); nobody relevant = silence (`{reply:{wind:"",text:""},silenci:true}`, the user message is still saved). If the router fails, the least-recently-spoken member answers. Each speaker runs its own turn seeing the previous speakers' replies: the first speaker works in Act with the Act permission (`/api/access`, the same rule as the main chat, whatever the session mode is) unless the message is a review request; the other speakers, and every speaker of a review, are read-only. In a peer review the reviewer is read-only, and the author answers it with the permission of its own turn in that message, so a first speaker can apply the fix it accepts. Multi-voice `Name: ` lines still split into separate messages. |
| `/api/winds/suggest` | POST | AI-written persona + face for a new wind → `{persona,style}`. Body: `{name,role}`. Style is 3 letters (eyes/mouth/shape; shape `o` ball, `n` cloud, `s` curl, `g` drop, `u` sun, `w` wave); invalid letters fall to defaults. With `{description}` and no name, the whole wind from one sentence → `{name,role,persona,style,color,kit}`: `name` fits the collective and is never one of the user's winds, `color` is `#rrggbb`, `role` names the trade so `kit` (the role→kit rule, `""` if none) is what the wind will get once created. An unparsable model reply falls back to defaults (the description as role); a model error is 502. Nothing is created. |
| `/api/user/skills` | GET | User's own skills → `{skills:[{nom,titol,descripcio}]}` (index only); `?nom=x` adds `cos`. Requires a logged-in user (400 otherwise). |
| `/api/user/skills` | POST | Create/update a user skill → `{ok}`. Body: `{nom,titol,descripcio,cos}`. Name is slugified; description is required (falls back to titol). Stored at `users/<name>/skills/`. |
| `/api/user/skills` | DELETE | Delete a user skill. Body: `{nom}`. |
| `jobs` (convention) | — | Jobs with id `wind-<windID>` are wind heartbeats: the server builds the prompt (search the wind's topic; speak only if something is worth telling; reply `(res)` to stay silent) and appends the message to the wind's chat (`company-<wind>`). The run output carries `Wind: message` when it speaks. Jobs with id `remind-<windID>-<stamp>` and kind `remind` are one-shot wind reminders (tool `remind`; optional `task` and `retry_minutes`): with a `task`, at fire time the wind runs a full turn (web search, tools) and the result enters its chat; reply `NOT_YET` reschedules it every `retry_minutes` (up to 8 tries, the last always answers); without a task the prompt text enters the wind's chat, the run output carries it (notification), and the job disables itself. The wind chat reply (`done` event and classic POST) lists the reminders set in that turn as `actions:[{kind:"remind",at:"02/01 15:04",at_iso:<RFC3339>,text}]`, scoped to the signed-in account; the app uses `at_iso` to schedule its next check right after the reminder fires. |

**Durable wind decisions (B4).** A 1:1 wind chat turn waits live for a decision for up to 3 minutes. If nobody answers, the turn is **parked** at a safe point (every call of the step decided, none executed): the request ends with `done` carrying the waiting text as `reply` plus `waiting:{id, runId, messageId}`, the thread keeps the user's message and that waiting message, and a run is registered in state `waiting_user` (no goroutine holds it). The decision then waits up to 72 h. When it is answered, the run is queued again with the same id, re-decides the pending calls against the **current** policy (an approval only applies to the exact `proposedEffect`, and only once), continues the loop, appends the reply to the same thread and records a novetat (`source:"feina:decisio"`, with `message_id`). If the same thread later asks for the same tool and kind again while one is pending, the old decision becomes `superseded` (`supersededBy` = the new id), its parked run is cancelled, and the new one gets `revision` + 1. Decision states: `pending`, `approved` (also a question that was answered), `rejected`, `expired` (`stateReason`: `timeout`, `cancelled`, or `restart` for a live-only wait whose process died) and `superseded`. Group turns (`rotllana`, colles) are not parked: they wait live up to 20 minutes as before, and their decisions expire on restart.

## Language

| Route | Method | Request and response |
|---|---|---|
| `/api/lang` | POST | `{lang}` (`ca` or `en`): sets the UI and agent-response language. Stored in config; application-wide, not per session. |
| `/api/brands` | GET/POST | GET → `{active, brands:[{id, name, version, author?, mode, theme, colors, fonts, logo?, swatches, css}]}`. `theme` is the `data-theme` value (`brand-<id>`) and `css` its `:root` block. POST takes a branding file as the body (`gregal-brand/1` JSON) and installs it or replaces the one with the same id → same as GET plus `installed`. Application-wide; with several users only the administrator can install. |
| `/api/brands/preview` | POST | Validates a branding file without installing it → `{brand, status, installed_version?}`, where `status` is `new`, `update`, `same` or `older` compared with the installed one. Invalid file → 400 `{error}`. |
| `/api/brands/active` | POST | `{id}` (`""` = none): the branding used by the app on every surface and by generated documents (docx, pptx, xlsx) that do not ask for another theme. Stored in config as `brand`. Administrator only with several users. |
| `/api/brands/{id}` | DELETE | Uninstalls a branding; if it was active, no branding stays active. |
| `/api/brands/{id}/file` | GET | Downloads the branding file (`<id>.gregal-brand.json`) to share it. |

## Sessions

Before version 1.1, the server had one conversation and one active turn; a
second `POST /api/agent` returned 409. Since 1.1, each client can open multiple
sessions and work in them in parallel.

- Select a session with the `X-Gregal-Session: <id>` header or `?session=<id>`.
  An ID must match `[A-Za-z0-9_-]{1,64}`.
- Without an ID, requests use the `default` session, preserving the previous
  behavior for older clients.
- Each session has its own conversation, mode, role, permissions, workspace
  and processes. Providers, models, jobs and Office state are application-wide
  and shared.

| Route | Method | Behavior |
|---|---|---|
| `/api/sessions/live` | GET | `{sessions:[{id,title,msgs,busy,mode,role,cwd,project,created_at,activity?}], current}` |
| `/api/sessions/open` | POST | `{id?,title?,cwd?,parent?}` → `{id,title,cwd,project}`; generates an ID when omitted. `parent` is the `name` of the saved conversation this session is opened from: the session's conversation remembers it and `/api/sessions` returns it, so the sidebar nests it under its mother (400 if it is not a conversation name). |
| `/api/sessions/close` | POST | `{id}` → `{ok,closed}`; stops that session's processes. The `default` session cannot be closed (400). |
| `/api/agent/cancel` | POST | Stops the active turn in the selected session (agent turns and team pipeline runs alike) → `{ok,cancelled}`. |
| `/api/md` | POST | `{text,tema}` → `{html}`: renders response Markdown on the server (goldmark + Chroma with the `internal/tema` palette) and sanitizes it with bluemonday. The client requests it after a turn; while text is arriving, `app/md.js` renders it without a request per fragment. |

## Users and Authentication

The optional session `activity` snapshot describes the latest real agent turn:
`{state,task,model?,step?,limit?,tool?,message?,started_at,updated_at,agents}`.
`busy` in `/api/sessions/live` covers agent turns and team pipeline runs.
A team run publishes into its session as `kind: "team"` with its `flow`
spec, so the single 2D room renders pipeline runs next to agent sessions;
role agents arrive as child entries with live `working` states.
States are `thinking`, `tools`, `waiting`, `compacting`, `reviewing`,
`completed`, `failed`, and `cancelled`. Step/limit counts describe the step
budget, not a percentage of task completion. Child entries carry
`{id,task,status,model?,step?,max_steps?,tool?,message?,output?,started_at,updated_at}`;
their status is `working`, `completed`, `failed`, or `cancelled`.
The latest 32 children are retained, keeping active children in preference to
finished entries. A new turn resets the snapshot. Snapshots are session- and
user-scoped and are kept in memory until the session closes or server restarts.
Delegate updates also use SSE event `delegate` and the durable event payload.
Output previews are limited to 2000 Unicode characters plus an ellipsis.
Turn and child entries also report real model consumption: `up_tokens`,
`down_tokens` and `calls`, plus `tokens_source` (`api` when every call
declared usage, `mixed` when only some did, absent when the provider said
nothing) on the turn, `usage_known` per child, and `cost_usd` on the turn only
when the model has a configured price — never estimated. The turn keeps an
inspection-only step timeline (`history`, newest last, bounded to 40 entries)
with `{step,state,tool?,message?,at}` per rung.
Child entries may carry `agent` (user-defined subagent name; `scout` for the
turn-start researcher). Agent turns also report role lanes for the room:
`role` (who holds the turn: `coordinator`, `researcher`, `builder`, `tester`
or `reviewer`), `lanes` (newest last, at most 60, `lanes_trimmed` counts the
dropped ones) with
`{seq,step,role,kind,target?,n?,tools?,files?,command?,result?,done?,agent?,started_at,duration_ms?}`
(`kind`: `scout`, `plan`, `delegate`, `read`, `search`, `web`, `edit`,
`commit`, `run`, `test`, `review`, `verify`, `tool`; `result`: `ok`|`fail`
once done), `handoffs` (at most 30) with
`{seq,step,from,to,kind,n?,target?,files?,at}` (`kind`: `read`, `web`,
`edit`, `run`, `commit`, `test`, `review`, `brief`, `report`) and
`role_usage` (`{<role>: {up_tokens?,down_tokens?,calls?}}`, the token delta
observed while each role held the turn). Lanes and handoffs share one `seq`
counter per turn. They are visual attribution only; the coordinator remains a
single agent.

Without user accounts, the server uses a single token and its holder has
administrator access. With `users:` in the config, each user has an account
(passwords use PBKDF2-HMAC-SHA256 and are never stored in plaintext) and
workspace roots.

- A client obtains a token from `/api/login` and sends it in
  `Authorization: Bearer <token>`. The existing admin token (`--token` /
  `GREGAL_API_TOKEN`) remains supported for older clients.
- Live and saved conversations are scoped to the authenticated user
  (`sessions/<user>/`); users cannot view or resume another user's sessions.
- File routes (tree, files, diffs, directories, execution and Office) are
  restricted to the user's configured `roots`; paths outside them return 403.
- With no users and no token configured, the server remains open for local use.

| Route | Method | Request and response |
|---|---|---|
| `/api/login` | POST | `{user,password}` → `{token,user,roots,admin}`. The only `/api` route that does not require a token. Limited to 8 failed attempts per IP address every 5 minutes. |
| `/api/logout` | POST | Invalidates the caller's token → `{ok}`. |
| `/api/me` | GET | `{user,roots,admin,usuaris,local,photo}`: identity and allowed workspaces; `photo` is the avatar photo URL from `/api/profile/photo` or `""`. |

## State and Discovery

| Route | Method | Response |
|---|---|---|
| `/api/state` | GET | `{role:[], current_role, mode, model, provider, verify, agent_busy, cwd, project, branch, git, worktree?, worktree_repo?, permissive, auto_review, ui_mode, access, sandbox, used_tokens, context_window}`. `ui_mode` is what the mode picker shows (`ask` for chat/inspect, `plan` for plan/goal, `act` for code/autonomous/debug) and `access` is the Act permission (`ask`, `edits` or `full`); see [modes and permissions](modes.md). `git` says whether `cwd` is inside a git working tree (`branch` is empty on a detached HEAD); `worktree`/`worktree_repo` appear only when `cwd` is a gregal worktree (`<repo>/.gregal/worktrees/<name>`) and give its name and the main repository root. `used_tokens` estimates conversation context usage; `context_window` is 0 when the role does not declare it. `auto_review` is true in auto-review permission mode. `sandbox` is the shell sandbox status: `{mode: off\|workspace\|strict, requested_backend, backend: none\|bwrap\|landlock\|sandbox-exec\|docker, active, refuses, network: on\|off, network_isolated, allow_write?, warning?, guarantee}`; `active` means commands really run confined, `refuses` means strict mode without a usable backend (shell commands are denied). |
| `/api/browser/extension` | WebSocket | Only from a `chrome-extension://` origin. The Gregal extension connects when the user turns on "Let Gregal use this browser"; its first message is `{type:"hello",key,version}` (the key is checked like a Bearer token when the server has one). The backend then sends `{id,op}` requests (`open`, `cdp`, `tabs`, `select`, `close`, `detach`) and the extension answers `{id,result}` or `{id,error}`; it also sends `{event:"detached"|"stop"|"ping"}`. |
| `/api/browser/extension/status` | GET | `{connected, stopped, version?, since?}`: whether the user's Chrome is connected for the agent. |
| `/api/plugins` | GET/POST | Optional features (plugins): Corner (`corner`); Gregal Jocs adds Games (`games`) and Arena (`arena`). GET → `{plugins:[{id,name,description,icon,view,default_on,enabled}], admin}` (`name`/`description` in the server language; `view` is the web view it opens). POST (admin; 403 otherwise) `{id, enabled}` turns one on or off, persists it in the config (`plugins: {id: bool}`) and returns the same list; 404 for an unknown id. All plugins are on by default. A disabled plugin answers every one of its routes (the Corner rows below; Games and Arena in the Gregal Jocs section) with 404 `{"error":"plugin disabled"}`, its background work stops (the Corner's meeting clock; the Arena's resumed competitions and live matches, which continue when it is turned back on) and clients hide it. |
| `/api/corner` | GET/POST | The winds' Corner. GET → `{paused, running, current, versions:[{n,at,builder,builder_name,reviewer,reviewer_name,summary,review,reverted_from,bytes}], journal:[{at,kind,wind,name,text}], winds, budget:{sessions,max_sessions,calls,max_calls,talks,max_talks}}`. POST `{action}`: `pause`, `resume`, `meet` (a session now; 409 if one is running, 429 over budget), `stop` (cancels the running session and pauses), `comment` (`text`, read at the next meeting), `revert` (`version` → a new version equal to it). A new Corner starts paused. |
| `/api/corner/page` | GET | `?v=<n>` (default current) → `{version, doc?, data:{winds,version,lang}}`: `doc` is the page wrapped with its CSP (no connections) and the `gregal` bridge, for an `iframe sandbox="allow-scripts"` srcdoc or a WebView. The page posts `{gregalCorner:'hello'}` and `{gregalCorner:'ask',id,wind,text}` to its parent (or `GregalAndroid.send`); the host answers with `{gregalCorner:'init',data}` and `{gregalCorner:'reply',id,reply|error}`. |
| `/api/corner/ask` | POST | `{wind,text}` → `{reply}`: a visitor of the Corner talks to a wind (in character, 1-4 sentences). 60 a day (429 after). |
| `/api/health` | GET | `{status, protocol, instance_id, products, capabilities}` for discovering and validating the service instance. `products` lists the products built into this binary (`["jocs"]` in Gregal Jocs, `[]` in Gregal); the Gregal Jocs desktop app only attaches to a server that has `jocs`. `capabilities.interactive_events` is `true` only when durable storage and payload serialization are available. |
| `/api/active` | GET | `{active:{id,task,started_at,role,mode,project,events[],progress?}}` for the active turn. `progress` is the latest `progress` event payload (see below); progress events never enter `events[]`. |
| `/api/v2/events` | GET | `?after=<cursor>&limit=1..500&session=<id>` → `{events:[{id,at,session_id,run_id,kind,text,payload?}],cursor,next}`; durable reads can resume after a disconnect. |
| `/api/v2/events/stream` | GET **SSE** | `?after=<cursor>&limit=1..500&session=<id>` → streams subsequent events and stays open; also accepts `Last-Event-ID`. Each message has `id: <cursor>`, `event: <kind>` and the same event JSON (including `payload` when present); sends `: heartbeat` every 15 seconds. |
| `/api/v2/events`, `/api/v2/events/stream` (B7) | GET | `scope=user` reads all of the caller's events (not one session); `kinds=a,b` returns only those kinds while the cursor still advances past the rest. Voices emit `novetat` (`payload {id, message_id, wind, source, quiet, ts}`, no text) and `novetat_read`. |
| `/api/v2/runs` | POST | `{task, images?, mode?, idempotency_key?, workspace?}` → 202 `{run:{id,state,session,workspace,...},cursor}` when queued. `workspace` is the absolute directory the turn runs in (tools, map, verify); empty = the session cwd. It must exist and pass the user's guard (400 if relative/missing, 403 outside their roots). `cursor` is the last event before this run, so a client can follow its stream without replaying older history. Returns 200 with an existing run if the idempotency key was already used; 423 if strict review has blocked; 429 if the session queue is full. |
| `/api/steer` | POST | `{text, interrupt?}` → 200 `{ok:true}`: a message for the turn that is running in this session. It is added at the next safe point (after the current tool batch) and the agent takes it into account in its next step; if the agent had already written its final answer, the turn reopens. With `interrupt:true` the model call in progress is cut and redone with the message (running tools are never cut). The turn emits a `steer` event `{text}` when the message enters, and `steer_restart` when a model call was cut. 409 if no turn is running (send it as a normal message instead); 400 if empty. |
| `/api/v2/runs` | GET | `{runs:[...]}`: runs in the session, newest first. |
| `/api/v2/runs/{id}` | GET | `{run}` with state and timestamps; 404 if it does not exist or belongs to another session. |
| `/api/v2/runs/{id}/cancel` | POST | Cancels the identified turn: a queued run will not execute; a running turn has its context cancelled (its tools are stopped); a run parked in `waiting_user` (also one from before a restart) is closed with `run_cancelled` and its pending decisions become `expired` with `stateReason:"cancelled"` → `{ok,cancelled}`. Returns 404 outside the session. |
| `/api/models` | GET | `{models:{provider:[]}, errors:{}, current, role, vents_selected}`. `vents_selected` is the winds' own default model (`""` = they use the work one). |
| `/api/sessions` | GET/DELETE | GET: saved conversations on disk, newest first: `[{name,title,msgs,when,at,current,pinned,workspace,project_dir,parent?}]` (`title` comes from the first message; `at` is RFC3339 for date grouping; `current` marks the conversation currently being written). `project_dir` is the project the conversation belongs to in the sidebar: the main repo for a Gregal worktree (`<repo>/.gregal/worktrees/<name>`), the workspace itself otherwise, and `""` (always present) when it belongs to none (no workspace, the home folder or a drive root); clients put those in the general list, and treat a missing field (older servers) as the workspace. `parent` is the `name` of the conversation it was opened from (a worktree session, `/api/sessions/open` with `parent`); clients nest it under that conversation when it is listed and show it on its own otherwise. Each conversation is shown in one place only. DELETE `?name=` removes one. Saved automatically after each turn. |
| `/api/sessions/pin` | POST | `{name,pinned}` updates the navigation pin without cloning the conversation and returns `{name,pinned}`. |
| `/api/goal` | GET | Compatibility view of the backlog for older clients: the open items as `{goals:[{id,title,body,status,project}]}` (`id` is the item number). Goal mode saves each ```goal block as a backlog item and emits `backlog_item` `{item, created, note}`; goals saved before are migrated to the backlog the first time. |
| `/api/backlog` | GET | The work items of the session's project (resolved to the main checkout from a worktree): `{root, project, storage: app\|repo, items:[{id,type,title,status,priority,size,parent,depends_on,why,criteria:[{text,done,evidence}],out_of_scope,reason,workdir,base,review?:{status: running|met|not_met|error, at, summary, criteria:[{text,status: MET|NOT MET|UNVERIFIED,evidence}], checks:[{command,passed}]},log:[{at,who,text}],created,updated}], types, statuses, priorities, sizes}`. `storage: repo` means the items are `.gregal/backlog/<id>.md` in the project. |
| `/api/docs` | GET | The live documents of the session's project, last changed first: `{items:[{id,title,kind,version,updated}]}`. Every `/api/docs` route (list, document, `stream`, `export`, the block routes and the image routes) takes `?scope=mine` to use the caller's wind documents (per user with accounts, the same folder as `/api/winds/doc`) instead of the session's project; a wind document without `scope=mine`, 404. |
| `/api/docs` | POST | `{title, kind:"doc"}` creates an empty text document written by the person, with no agent involved (Gregal Docs' «New document», which sends `?scope=mine`, so it lands in the person's own documents); `{title, kind:"deck"}` an empty presentation («New presentation», web); `{title, kind:"sheet"}` a spreadsheet with one empty sheet named `Sheet1` («New spreadsheet», web and Android) → the whole document, as `GET /api/docs/{id}`, with no blocks (one sheet for a spreadsheet). Its first block comes in through `POST /api/docs/{id}/blocks` (`author: user`). A `kind` other than `doc`, `deck` or `sheet`, an empty title or invalid JSON, 400. |
| `/api/docs/theme` | GET | The look of a text document's page, from the theme Word and PowerPoint export use: `?theme=<name>` if given and known (one of `themes`), else the active brand if there is one, else `gregal` (graphite and ochre, Georgia headings and Calibri body). → `{vars: {"--doc-page-w": "595.3", "--doc-body-font": "\"Calibri\"", "--doc-h1-color": "#1E3640", ...}, name, default, themes: [{name, heading_font, body_font, dark, primary, accent, accent2, light, text, muted, rules}]}`; `rules` is `"1"` for a theme that draws a short `accent2` rule under titles (slides and the Word title) and uses `accent2` for subtitles on dark slides, else empty. `vars` are CSS custom properties the web page applies as they are: sizes are points without a unit (page width, top and side margins, paragraph spacing, body, heading 1–3 and code sizes), colours have `#`, fonts are quoted. `name` is the theme of `vars`, `default` the one used without `?theme=`, and `themes` every theme that can be chosen (Gregal Docs' picker and the slide colours). The same for every project: `?scope=mine` is accepted and changes nothing. |
| `/api/docs/{id}` | GET | The whole document: `{id,title,kind,version,created,updated,blocks:[{id,md,slide?,name?,cells?,values?,version,author,updated}]}`. A block's `version` is the document version at which it last changed. `kind` is `doc` (text: each block is markdown in `md`, with the block markdown extension below), `sheet` (a spreadsheet: each block is one named sheet, `md` empty, `name` the sheet name, `cells` = `{"A1": raw input}` where the input is a number, text or a formula starting with `=`, and `values` = `{"A1": shown value}` for every cell in `cells`, calculated by the server with excelize after every change, with references to other sheets as `Sheet!A1`; a formula that fails shows its error, such as `#DIV/0!`, `#REF!` or `#NAME?` (an unknown function or sheet); a formula in a circular reference, or that depends on one, shows `#REF!` (as Google Sheets does); a sheet whose values change because another sheet changed gets a `replace` stream event without a new block `version`) or `deck` (a presentation: each block is one slide, `md` empty and `slide` = `{layout, title?, subtitle?, body?, bullets?, left?, right?, left_title?, right_title?, number?, caption?, image?, table?, chart?: {type, title?, categories, series:[{name, values}], num_format?}, notes?}`, the fields of the deck builder; empty fields are omitted; `layout` is one of `title`, `section`, `content`, `two_columns`, `comparison`, `big_number`, `image`, `title_only`, `blank`, `closing`). Stream events carry the same block shape. An id from another project, or that does not exist, returns 404. **Block markdown extension** (text documents; the agent's `doc` tool, the editor and the Word export all use it): besides CommonMark, GFM tables and `~~strike~~`, `++text++` is underline; a span `[text]{color=#rrggbb bg=#rrggbb font="Name" size=N}` (after Pandoc's bracketed spans) takes any subset of the four keys, each at most once, separated by spaces: `color` the text colour and `bg` the highlight as six-digit hex, `font` a quoted family name, `size` in points (`10.5` allowed, up to 1638); spans can hold bold, italic and other spans (the inner one wins per key) and sit inside them; and a line `{align=left\|center\|right\|justify}` right after a paragraph, heading, quote or list item (no blank line between) aligns that block. An unknown key, a repeated key, a malformed value or an align line after a blank line is not an error: it stays as plain text. Code spans and code blocks are never read for it. Word export: run font, colour, size, single underline, shading for `bg` and paragraph alignment (`justify` as `both`). A slide's text fields (`body`, `bullets`, `left`, `right`, ...) take the same extension, and the PowerPoint export applies it: run font, colour, size, single underline, `bg` as highlight and paragraph alignment. |
| `/api/docs/{id}/stream` | GET | SSE. One `block` event per block changed after the stream opens: `{op: insert\|replace\|delete, block, after?, version, author}`. `insert` puts `block` after the block `after` (none = at the start); `replace` carries the whole new block; `delete` carries only `block.id`; its `author` comes from the block's tombstone. `version` is the document version after the change. The headers are sent once the stream is subscribed, so a client that reads `/api/docs/{id}` after they arrive misses nothing: it drops events with a `version` it already has. `ping` every 15 s. If the client falls too far behind the server ends the stream; read the document again. Another project's id, 404. |
| `/api/docs/{id}/export` | GET | `?format=docx` downloads a text document (`kind: doc`) of the session's project as Word, its blocks joined as markdown; `?format=pptx` downloads a presentation (`kind: deck`) as PowerPoint, one slide per block in order; `?format=xlsx` downloads a spreadsheet (`kind: sheet`) as Excel, one worksheet per block in order, keeping the formulas (Excel recalculates them on open) with the server's value of each formula whose result is a number stored next to it, so previewers that do not recalculate show it. Without `format`, the document's own format. Word and PowerPoint use `?theme=<name>` (as in `GET /api/docs/theme`), else the active brand's theme, else `gregal`; all are named after the title (`Content-Disposition: attachment`). The agent's `doc` tool creates and edits these documents block by block, every change bumping the block and document `version` and recording `author` (`agent` or `user`); after `create` it gives the person the link `[title](/api/docs/{id}/export?format=docx)` (`format=pptx` for a deck, `format=xlsx` for a sheet). Its `set_cells` action (`id`, `block` = the sheet, `cells` = `{"A1": input}`, an empty input clears the cell) edits a sheet's cells like the PUT below. Its `image` action (`id`, `image` = the path of a PNG, JPEG or GIF file inside the project root, or the wind's documents folder for a wind, 10 MB at most; a path outside it, also through a link, fails) copies the file into the document's `images/` folder like `POST /api/docs/{id}/images` and returns the `images/<name>` path. An id from another project, or that does not exist, returns 404; a format that is not the document's own (a doc as `pptx` or `xlsx`, a deck as `docx`), 400. |
| `/api/docs/{id}/ask` | POST **SSE** | Gregal Docs' assistant, the chat next to the open document: `{message, history?:[{role:"user"|"assistant", text}], selection?}` (`message` and `selection` up to 8,000 characters, the last 20 `history` turns) → `token` `{token}` while the model writes, `tool` `{action, ok}` for each call to the `doc` tool, then `done` `{text, changed}` (`changed` = successful edits) or `error` `{error}`. A short turn with the session's model and a single tool, `doc`, that only works on this document: `read`, `insert`, `replace`, `delete` and `set_cells` (the call's `id` is ignored; `create`, `list` and `image` fail). The document's current blocks go in the system prompt, `selection` is quoted before the message, and the edits reach the editor through `/api/docs/{id}/stream` like the agent's, as `author: agent`. `?scope=mine` for a personal document. Empty `message`, 400; an unknown document, 404; no model configured, 400. |
| `/api/docs/{id}/blocks` | POST | `{after, md}` inserts blocks written by the person (`author: user`) after the block `after` (empty = at the start); `md` is split into blocks like the agent's `insert`. On a deck, `{after, slide}` inserts one slide (`slide` as in `GET /api/docs/{id}`; only `layout` is required). On a sheet, `{after, name}` inserts an empty sheet with that name («New sheet»). → `{version, blocks:[...]}`, the new blocks in order, with the ids the server gave them. None of `md`, `slide` or `name`, an edit of the wrong kind (`md` in a deck, `slide` in a doc), an unknown `layout`, or a sheet name Excel refuses or that is already used (case-insensitive), 400; unknown document or `after`, 404. Every open stream gets one `insert` per block. |
| `/api/docs/{id}/blocks/{block}` | PUT, DELETE | PUT `{md, base_version}` replaces the block's markdown as `author: user` → `{version, block}`; on a sheet, PUT `{cells, base_version}` sets those cells of the sheet `{block}` (`{"B2": "=B1*2"}`, an empty input clears the cell, the other cells stay) → `{version, block}` with the recalculated `values`; empty `cells`, 400. On a deck, PUT `{slide, base_version}` replaces the whole slide (send every field to keep, chart and table included) → `{version, block}`. An empty `md` (DELETE the block instead), an edit of the wrong kind for the document, an unknown slide `layout`, a cell name that is not like `B2`, a formula with a range over 100 000 cells, or a sheet over 50 000 cells, 400; values are cut to 32 767 characters, and cells not calculated within 3 s show `#CALC!`. DELETE `?base_version=N` deletes it → `{version}`. `base_version` is the block `version` the person last had: if the block changed after it, the server writes nothing and returns **409** `{error, block}` with the current block. Unknown document or block, 404. Every open stream gets the `replace` or `delete`. The agent's `doc` tool has the same guard the other way: its `replace` and `delete` fail, asking it to read the document again, when the person changed that block after the version its session last read or wrote. |
| `/api/docs/{id}/images` | POST | The body is one image (PNG, JPEG or GIF, at most 10 MB; the type is read from the bytes, not from `Content-Type`), stored in the document's own folder → `{path: "images/<name>"}`. The client then writes `![caption](images/<name>)` as a block of its own (the web editor's «Insert an image»). Not an image, 400; over 10 MB, 413; another project's or unknown document, 404. Takes `?scope=mine` like the other `/api/docs` routes. **Image paths in documents:** a text block's `![…](path)` and a slide's `image` resolve only to `images/<name>` in that document's own folder, in the editor and in the Word and PowerPoint exports; an absolute path, a path with `..` or any other relative path is not loaded (the Word export writes `[imatge no trobada: path]`, the slide has no picture). |
| `/api/docs/{id}/images/{name}` | GET | The image `images/{name}` of the document, with its type and `X-Content-Type-Options: nosniff`. A name that is not a plain file name, an unknown image or another project's document, 404. The web editor fetches it with its session and token headers (an `<img src>` would not carry them). |
| `/api/checkpoints` | GET | `[{seq,op,path,at,git?,kind?}]` sorted by time (journal entries filtered to the workspace when multiple sessions are live). In git repositories it also lists the session's git snapshots: `op: "snapshot"`, `git: N` (rewind with `{"git": N}`), `kind: turn|step` (`turn` = start of a turn, `step` = before a shell command that may write), `path` = label. |
| `/api/worktrees` | GET | `{available, main, current, worktrees:[{name,path,branch,head,base,dirty,ahead,main}]}`: gregal worktrees of the session's repository (`current` = the worktree the session runs in, if any). `available:false` outside git. |
| `/api/providers` | GET | `{providers:[{name,url,type?,key,used_by}], roles}`; `type` is omitted for Chat Completions providers. |
| `/api/github` | GET | `{available, cwd}`. |
| `/api/jobs` | GET | Scheduled jobs; `next_due_at` is the next slot in RFC 3339. |
| `/api/jobs/runs` | GET | `?job=` (or legacy `?id=`) returns run history. Wind routine runs retain their owner even after deletion. |
| `/api/mcp` | GET | `{summary,servers:[{name,status,transport,tools,prompts,resources?,auth?,host?,error?}],tools:[name],prompts:[{command,server,name,description,arguments}]}`: safe diagnostics for MCP connectors; does not expose commands, headers, tokens or environment. `status` is `connected`, `error` or `needs_auth`; `auth` (remote servers only) is `none`, `authorized` or `required`. |
| `/api/mcp/connect` | POST | Admin. `{name}` → `{status:"connected",servers}` or `{status:"needs_auth",auth_url}`: (re)connects a server; when it asks for OAuth 2.1 the UI opens `auth_url` in the browser (PKCE, dynamic client registration when offered). 502 `{error,servers}` if it cannot connect. |
| `/api/mcp/disconnect` | POST | Admin. `{name}` → `{servers}`: forgets the stored OAuth token of a remote server and disconnects it. |
| `/api/mcp/servers` | POST/DELETE | Admin. POST `{name,command?,args?,env?,url?,transport?,headers?,client_id?,scopes?,readonly?,preset?}` (`readonly: true` lets the server's tools run without permission prompts; `preset: "demo"` replaces the other fields with the demo database: `name` defaults to `demo`, command = the running Gregal executable with `mcp demo`, `readonly: true`) validates, writes `mcp.<name>` to config.yaml and connects it → `{saved,servers,error?}` (`${VAR}` in headers is stored as written and expanded when connecting). DELETE `?name=` removes it from the config and from the live manager. |
| `/api/mcp/prompt` | POST | `{text:"/mcp__server__prompt args"}` → `{text}`: expands an MCP prompt for the composer (positional or `key=value` arguments). 404 if it is not an MCP prompt, 400 on a missing required argument. |
| `/api/mcp/oauth/callback` | GET | OAuth redirect target (`?code&state` or `?error`). It carries no Gregal token: the single-use `state` authenticates it. Two kinds of state: an account connection started with `/api/connexions/connect` (the pending authorization is stored encrypted, so it survives a restart; the tokens go to that person's encrypted vault, the connection is checked with `tools/list` and any task waiting for it resumes; the page says «connected as …» and, when `returnTo` was given, links back to the app as `<returnTo>?id=<con-…>`), or an administrator server started with `/api/mcp/connect` (token in `<data dir>/mcp-oauth.json`, 0600, server reconnected). The code never appears on the page, in logs or in events. |


## Turn Execution

| Route | Method | Notes |
|---|---|---|
| `/api/skills` | GET/PUT | Admin global preference. GET → `{skills:[{name,title,description,enabled}]}`; PUT `{enabled:[name...]}` saves selected specialist skills to `skills.enabled`. Only short routing descriptions enter the system prompt; the full skill body is loaded on demand through the `skill` tool. |
| `/api/chat` | POST **SSE** | `{message}` → `token`, `done`, `verify`, `error`. |
| `/api/vscode/completion` | POST | `{language,prefix,suffix,workspace}` → `{completion}`. Tool-free, does not read or change conversation history, requires an allowed workspace, limits cursor context to 9,000 characters, output to 128 tokens and each call to 10 seconds; returns 429 when its four-call shared limit is full. |
| `/api/agent` | POST **SSE** | `{task, images?, mode?}` → see the event table below. `mode: chat|inspect` only restricts the turn (the Office add-in uses `chat` for read-only requests). If the session is already working, the request waits in the shared turn queue with SSE heartbeats; it does not return 409. |
| `/api/parallel` | POST | `{message}` → `{results:[{role,provider,model,reply?,error?}]}`, up to 4 roles. |
| `/api/plan` | POST | `{task}` → `{plan, critic?}`: read-only exploration that proposes a plan. With `plan.critic: on` (default) the reviewer role critiques it: `critic: {issues:[{kind: missing\|risky\|assumption, text}], model?, skipped?}` (`skipped` explains why no critique ran, e.g. no reviewer role). |
| `/api/plan/progress` | GET | `{running, steps:[{tool, target?, ms}]}`: the steps of the plan exploration in progress (or the last one), so the client can show what it is reading while `/api/plan` waits. `target` is the path, pattern or query of read-only tools; `ms` is the time since the exploration started. At most 200 steps. |
| `/api/goal` | POST | `{action: task, id}` starts the item (proposed → ready → in_progress) and returns `{id,title,task}`; `{action: delete, id}` drops it. |
| `/api/backlog` | POST | `{action}` with `create` (item fields; always starts `proposed`), `edit` (`id` + fields), `move` (`id, status, reason?`; `reason` required for `blocked`/`dropped`), `check` (`id, n` from 1, `evidence`; `done:false` unticks), `log` (`id, text`), `to_repo` (moves the backlog into `.gregal/backlog/`), `work` (`id, session`; moves a ready item to `in_progress`, records the session's folder and starting commit, logs where and returns `{item, task}`; with `dry:true` only checks and returns `{item, branch}`) or `review` (`id`; reruns the independent review of an item in `in_review` and returns at once with `review.status: running`). Moving an item to `in_review` starts that review by itself in the web, TUI and Telegram front ends: the project's checks (`agent.autonomous.verify`, else `make check`/`just check`/`scripts/check`/`npm run check`), then the reviewer role judging each criterion against the diff since `base`. `not_met` sends the item back to `in_progress` and unticks the criteria it could not confirm; `done` is refused while a review is running and for items not in review. Rule violations return 400 `{error}`; an unknown id, 404. |
| `/api/approve` | POST | `{key, approve, remember?}` → `{ok, note?}`. `remember:true` («Always in this project») allows the same kind of call from then on in the turn's project folder, for this user: it is stored on disk (`permisos-projecte.json` in the user's sessions folder) and survives a new or resumed conversation and a server restart. A chained command is remembered by the program of each stage and the folder of each `cd` (`cd android && ./gradlew assembleDebug 2>&1 | tail` → `cd android && gradlew assembleDebug`; quiet stages such as `echo`, `tail` or `2>&1` are skipped; a program given with a path, other than a project wrapper such as `./gradlew`, is remembered as the exact command), and `git_commit` ignores the message. The file carries a `version`: one written with another signature format is ignored. Calls sent with `forced` or `auto_approve_allowed:false` cannot be remembered, and hard gates (installing, downloading, deleting outside the project, system services, a first public publish) always ask, also when a remembered command has the same signature. |
| `/api/permissions/remembered` | GET, DELETE | `?project=<dir>` (default: the session's folder). GET → `{project, remembered:[{tool, what}]}`: what «Always in this project» allows there. DELETE forgets them all for that project (and the session's in-memory ones) and returns the same shape with an empty list. |
| `/api/question` | POST | Answers a selectable question: `{key, answer}` (label or `text:<free text>`) → `{ok}`. |
| `/api/verify` | POST | `{mode}`: `off`, `manual`, `auto`, `both` or `strict`. |
| `/api/verify-approve` | POST | Clears a `strict` review block. |
| `/api/access` | GET/POST | `{access}`: the Act permission, `ask` (ask before changes, including edits inside the project), `edits` (auto-approve edits in the project; the default) or `full` (full autonomy: autonomous mode). Picking one switches to Act (`debug` stays in debug for `ask`/`edits`), turns off the legacy `permissive` flag and saves `permissions.access` and `mode` to the config. The old menu names `manual`, `accept`, `review` (→ `edits`) and `auto` (→ `full`) are accepted. Returns `{access, mode}`. The same permission applies to the winds' turns (1:1 chat, the first speaker of a rotllana, delegated work): a given action gets the same decision in the main chat and in a wind, and the hard gates (installing, downloading, deleting outside the project, system services, a site's first public publish) always ask; see [modes and permissions](modes.md). Approvals still arrive through each chat's own channel (`/api/approve` for the main chat, `/api/winds/pending` + `/api/winds/answer` for winds). |
| `/api/permissive` | GET/POST | Legacy; no client shows it any more. `{on, review}`. `on` lets the agent proceed without asking; `deny` rules still block. `review: true` selects auto-review mode instead (a reviewer model decides calls that need approval; exclusive with `on`). Session only; the initial value of `review` comes from `permissions.mode: auto-review`. |
| `/api/mode`, `/api/role`, `/api/model` | POST | Changes the active mode, role or model (per session). `/api/mode` accepts the internal ids (`chat`, `plan`, `code`, `autonomous`, `inspect`, `goal`, `debug`) and the picker names `ask`, `plan`, `act`. The mode is Codi's: wind turns and crews ignore it and always run in Act under the `/api/access` permission. `/api/model` accepts `{model, scope?}`: without scope it changes the work model (persisted per role); with `scope: "vents"` it sets the winds' own default model (xat, rotllana i cor) without touching the work one. The provider must be explicit (`"provider/model"`) for the winds scope. |
| `/api/save`, `/api/new`, `/api/resume` | POST | Operates on conversations saved to disk. |
| `/api/rewind`, `/api/rewind-to` | POST | Reverts file changes → `{summary}`. `/api/rewind` undoes the journal and, in git repositories, restores the workspace to the session's first git snapshot (shell changes included). `/api/rewind-to` takes `{seq: N}` (journal checkpoint, as before) or `{git: N}` (git snapshot: journal back to that point, then every file that differs from the snapshot is restored and files created afterwards that are not ignored are deleted; a `turn` snapshot also trims the conversation to that turn). HEAD, the index, branches and the stash are never touched. |
| `/api/worktrees` | POST/DELETE | POST `{name?, open_session?=true, title?}` creates `<repo>/.gregal/worktrees/<name>` on a new branch `gregal/<name>` from HEAD (files listed in `.worktreeinclude` are copied) and, by default, opens a new session in it → `{worktree, session?:{id,title,cwd,project,worktree}}`. DELETE `?name=&delete_branch=1` runs `git worktree remove` (never forced; 409 if it has uncommitted changes or a live session uses it); the branch is deleted only with `git branch -d`. |
| `/api/worktrees/apply` | POST | `{name, how}`: `diff` → `{worktree, diff, truncated}` (all the worktree's work against its base, uncommitted and new files included); `patch` applies that diff to the main working tree with `git apply` (no commit, index untouched; nothing changes if it does not apply); `merge` runs `git merge --no-ff gregal/<name>` only if the main tree is clean and the worktree has no uncommitted changes (aborted on conflicts) → `{summary}`. |
| `/api/git/commit` | POST | `{message, paths?, all?}` → `{summary}`. From the UI, no paths = every change in the workspace. Only those paths are committed (other staged files are left out); git hooks run. |
| `/api/git/pr` | POST | `{title, body?, base?, draft?, branch?}` → `{summary}` with the PR URL. Uses `gh`; on the default branch it first creates a new branch (`branch` or `gregal/<title>`), pushes without force and runs `gh pr create`. |
| `/api/git/suggest` | POST | `{kind: commit|pr}` → `{message}` or `{title, body}`: a suggestion generated by the chat role from the workspace diff (and the branch commits for a PR). Nothing is committed. |
| `/api/providers`, `/api/github` | POST | Adds/tests providers; `gh` remains read-only. |
| `/api/office/upload` | POST | Uploads a docx/xlsx/pptx as base64 → `{id, kind, name, size, path}`; `path` is the disk path for giving the document to the agent with `@path`. |
| `/api/office/read` | POST | Reads text or data from an uploaded document. |
| `/api/office/edit` | POST | `{id, op, …}` with the same operations as the `office_edit` tool: docx `replace`, `insert`, `append`, `delete`, `comment`, `fill_vars`, `accept_changes` (`track` for tracked changes); pptx `replace`, `add_slide`, `duplicate_slide`, `delete_slide`, `move_slide`, `fill`, `notes`; xlsx `set_cell`, `set_cells`, `set_range`, `format`, `recalc`. An edit that would leave the package structurally broken is refused (400). Records the change in the journal. |
| `/api/office/download` | GET | `?id=` → returns the edited file. |
| `/api/office/render` | POST | `{id, pages?}` → `{report, images, engine}`: renders the document with LibreOffice (or Microsoft Office on Windows) to PNG data URLs (a numbered thumbnail grid, or the requested pages at full size) plus automatic QA. Without a render engine, `images` is empty and `report` says so. |
| `/api/office/open` | POST | `{id}` → opens the document with the server's associated application (local/desktop only). |
| `/api/jobs/save` | POST | Creates or updates a scheduled job. Optional `wind` binds a reading/research routine to the wind's current persona, memory and knowledge. The server assigns its owner; other users cannot read, change or run it. Existing shared jobs keep their behavior. A wind's heartbeat (`kind:"event"` with `id:"wind-<wind>"`, or with no `id` and a `wind`) gets its id from the server: `wind-<wind>` without accounts, `wind-<wind>@<account>` with accounts, so two accounts with a wind of the same id each have their own; clients use the returned `job.id` and find the heartbeat in `/api/jobs` by `wind` and `kind`. Saving with another account's heartbeat id is 404. Gregal must remain running for the local scheduler. |
| `/api/jobs/delete` | POST | Deletes a scheduled job. |
| `/api/jobs/run` | POST | Runs a job immediately. `scheduled: true` is a slot fired by an external scheduler (`GREGAL_JOBS_SCHEDULER=external`, the Android app): it queues behind an interactive turn and refuses a paused job. |

### `/api/agent` SSE Events

`route` (the router changed roles) · `thinking` (reasoning accompanying a
tool call) · `tool_call` · `approve_request` (`{key, call_id, name, args,
timeout_s, auto_approve_allowed, conversation}`, plus `reason` and `forced` for `browser`:
why it asks — a new site or an irreversible action — and whether it can never
be remembered or auto-approved; `timeout_s` is a number of seconds from
`agent.approval_timeout_s`, default 1800; `0` means no limit) ·
`approve_timeout` (no response within `timeout_s` seconds means denied) ·
`approve_resolved` (`{key, call_id, approved}`: answered, here or on another
client; every client closes its dialog and drops the «needs you»
notification) · `question_resolved` (`{key, call_id}`, the same for a
question) ·
`question_request` (selectable question:
`{key, query, options:[{label, description}], timeout_s}`; answer with
`/api/question`; it also carries `conversation`) · `question_timeout` (no response within `timeout_s` seconds
means the agent continues without it) · `tool_result` (`{id, name, output}`;
`browser` screenshots add `image`, a `data:image/…;base64` URL of at most
1.5 MB) · `blocked` ·
`review` (auto-review decision `{id, name, decision: allow|deny|ask, reason}`;
sent before the call's `tool_result`, `blocked` or `approve_request`; also
stored in the durable log as kind `review`) ·
`bet` (confidence bet resolved for a verification command: `{id, p, passed,
command, source, text}`, all strings; `p` is 0-100, `passed` is `true`/`false`,
`source` is `model` or `side`; sent after the call's `tool_result`; durable
kind `bet` with payload `{id, p, passed, command, source}`) ·
`assistant` · `token` (`{text}`: answer text of the current step, sent while
the model writes it) · `steer_restart` (`{}`: the model call in progress is
being redone, either cut by `/api/steer` with `interrupt` or retried because
its stream closed before the end; a client must drop the `token` text it has
shown for the current step, the redone call sends it again) · `fallback` (the
secondary model responded) · `escalate` · `budget` · `gated` (strict review
required) · `steps_exhausted` (the `agent.max_steps` limit was reached; the
following response is a summary, not completed work) · `progress` (turn
liveness, see below) · `lane` (a step attributed to a room role; same
fields as an activity `lanes` entry plus `text`; sent when the step starts and
again when it ends with `result`/`done`/`duration_ms`) · `handoff` (the turn
moves between roles: activity `handoffs` fields plus `text`) · `delegate`
(child agent progress, including the turn-start researcher `scout`) ·
`doc_changed` (`{id, title}`: the agent's `doc` tool created or edited a live
document of the project; the web opens it in its side panel, or brings it to
front, and follows it with `/api/docs/{id}/stream`; in the durable log the
kind is `doc_changed` with that payload). The wind chat streams
(`/api/winds/chat/stream`, `/api/winds/rotllana/stream`) send it too, as
`{id, title, scope:"mine"}`, when a wind's `doc` call creates or edits one
of the person's wind documents: the client passes `scope=mine` to the docs
routes, and the export link the wind gives already carries it ·
`verify_start` · `verify` · `done` (`{reply, conversation}`) · `error`.
`conversation` is the name of the saved conversation the turn belongs to (as
in `/api/resume`); the turn is autosaved before `done`, so a client can open
exactly that conversation from a notification.
`/api/chat` emits a subset (`token`, `done`, `verify`, `error`).

`progress` tells a client what the turn is doing right now, so a long silent
model call (queued at the provider, or reasoning while the answer is still
buffered) is distinguishable from a hung agent. `data` is a JSON object of
strings:

| Field | Present | Meaning |
|---|---|---|
| `phase` | always | `model` (a model call for the next step), `tools` (tool calls executing), `review` (autonomous checkpoint, step-extension decision or final summary), `compact` (history compaction). |
| `state` | always | For `model`: `waiting` (request sent, no bytes yet) or `receiving` (the response is streaming). Otherwise `running`. |
| `since` | always | RFC 3339 UTC timestamp (nanosecond precision) when the current phase started; it does not change on `waiting` → `receiving`. |
| `tail` | `phase=model` | Optional. The last ≤280 characters of the model's reasoning, present only while the call has produced no answer text or tool arguments yet. Lets a client show what the model is thinking live; older clients ignore it. |
| `reasoning`, `text`, `tool` | `phase=model` | Cumulative characters received in the current model call (decimal strings): reasoning, answer text and tool-call arguments. They count every delta as it arrives, including output that is buffered and only shown when the call finishes, and output of attempts that are later retried. |
| `tool_name` | `phase=model` | Optional. The tool whose arguments the model is writing, as soon as its name arrives (the latest one if the call has several). Lets a client say "Preparing bash" instead of "Thinking". |
| `tool_target` | `phase=model` | Optional. The `path` or `file` argument of that tool, once its value is complete in the partial JSON. Lets a client say "Writing index.html · 67k characters" while a long `write` streams. |
| `tools` | `phase=tools` | Comma-separated tool names of the step, in call order. |

Cadence: one event when a phase starts (`model`/`waiting` when the request is
sent, `tools` before the calls run, `review`, `compact`); one immediately when
the first chunk of a model response arrives (`receiving`), and again on
`waiting` if the provider call is retried; while receiving, at most one count
update every second and only when a count changed; and one final count
update when the model call returns if the counts changed since the last one.
A silent provider therefore produces no events: clients should derive elapsed
time from `since`. Approval and question waits are signalled by their own
events, not by `progress`. In the durable log (`/api/v2/events` and
`/api/v2/events/stream`) the event kind is `progress`, `text` is a short label
such as `model · receiving` or `tools · read,web_fetch`, and `payload` holds
exactly the fields above.

Durable interactive events `approve_request` and `question_request` include an
optional JSON `payload` so a reconnecting client can restore the interaction.
The approval payload contains `{key,call_id,name,args,timeout_s,
auto_approve_allowed,reason?,forced?,conversation}`; the question payload
contains `{key,call_id,query,options,timeout_s,conversation}`. The durable
`approve_resolved` / `question_resolved` events carry `{key,call_id,approved?}`.
Older events have only `text` and no `payload`.

Autonomous runs also emit `autonomous_checkpoint` with a structured durable
`payload`: `{number, checks:[{command,code,output?}], review}`. The same data
is available through event polling and SSE replay, even when the event's
display `text` is shortened. `checks` is always an array: `[]` when no
`agent.autonomous.verify` commands are configured (older servers sent
`null`). `review` is empty when no review ran at this checkpoint, otherwise
the reviewer verdict (`APROVAT`, `CAL REVISAR: <summary>` or
`error: <message>`). A zero `code` means the check passed; a missing or
invalid code does not establish a result. A `status` line in the session
language accompanies the checkpoint only when there is something to report
(check results or a review). Older events may contain only JSON in `text`;
clients should ignore checkpoint details they cannot parse.

## Shared Run Queue

All turns (web, delegated TUI and API v2) use the same service queue. A session
can run at most one turn at a time; additional messages are queued (up to 8
live entries per session). Turns sharing a workspace run serially. Interactive
work takes priority over unattended work. Run states are `queued`, `running`,
`waiting_user`, `waiting_computer`, `completed`, `failed` and `cancelled`.
`waiting_user` is a run parked on a durable wind decision: it holds no worker
and is queued again (same id) when the decision is answered. `waiting_computer`
(B6) is a run that needs the personal computer while it is saved or stopped: the
computer has been asked to wake, the run holds no worker, and it is queued again
(same id) when the computer reports `running`; if it does not start in time the
run ends `failed` with the reason, and it can be cancelled like any parked run.

The lifecycle is recorded durably with `run_queued`, `run_started`,
`run_completed`, `run_failed` and `run_cancelled` events, each with its
`run_id`, plus `run_waiting_user` when a run parks on a decision,
`run_waiting_connection` when it parks waiting for an account to be connected,
or `run_waiting_computer` when it parks waiting for the computer (a parked run
is not closed as an orphan on restart). Every change of a wind decision is
recorded as kind `decision`: `text` = the new state, `run_id` = its run when it
has one, and `payload` = the same object `/api/winds/pending` returns
(deduplicate by `id` + `revision` + `state`). Each pointer action of the agent's browser on the personal computer (B13) is recorded as kind `computer_action` before it runs: `text` = a short summary (`click: Book`), `run_id` = its run, and `payload` = `{type, owner, x, y, toX?, toY?, rect?, dir?, target?, text?, masked?, view:{w, h, screenW?, screenH?, left?, top?}, at, run?, step?, shot?}` (`type` ∈ `click · type · scroll · drag · select`; `x`/`y`/`rect` are fractions 0..1 of the page viewport; `view` places the viewport on the computer screen in CSS pixels; `step` is the task's current checklist step; `shot` is the id of a small replay screenshot, never the image). The text typed into a password, card or one-time-code field is always `masked:true` with dots, and every text passes the secret redactor. A resumed wind run also records
its `approve_request` / `question_request` / `ask_resolved` (payload as in the
stream) and a final `done` with the reply. A client can follow them through `/api/v2/events` without duplicates
or reruns. Idempotency keys prevent retrying the same message from creating a
second run while the first is active. Closing a client does not stop the run;
it continues on the service and can be observed or cancelled by ID. The TUI
can delegate turns here with `/connect` and display their events.

## Workspaces and Files

The working directory is selected per session rather than fixed at startup.

| Route | Method | Notes |
|---|---|---|
| `/api/workspaces` | GET/POST | GET: `{current, project, project_dir, branch, workspaces:[{path,name,last,missing?,project_dir}]}`; `project_dir` follows the same rule as in `/api/sessions` (`""` for a folder that is not a project). POST `{path}` changes it for the session. |
| `/api/preview` | GET | `{root, roots:[{Slug,Dir}], base, index, webs:[{path,name,size,mtime}]}` — what can be previewed (up to 20 `.html` per folder, `index.html` first). Two folders are published: `projectes` (the winds' project folder, `$GREGAL_PROJECTES` or `~/gregal/projectes`) and `carpeta` (the session working folder); `webs[].path` carries the folder slug, so the client only appends it to `base`. The files themselves are served read-only at `/p/<key>/<slug>/<path>` (outside `/api`, so a WebView or a phone browser opens it with no header); `<key>` is derived from the server token, so changing the token kills old links and the token never appears in the URL. A path with no slug is tried in every folder (old links). Anything outside the folders, dotfiles, `node_modules` or symlinks pointing out are 404; symlinked folders are resolved on both sides (Android's `/data/user/0` → `/data/data`). Directories answer with a plain index page. `Cache-Control: no-store`. |
| `/api/apps` | GET/POST | Managed apps: projects that need their own server (node, python, go, a game server), run and watched by Gregal. GET → `{apps:[{id,name,dir,command,port,status,restarts,last_exit,path,url,created}]}` (the caller's); `?id=<id or name>&logs=1&lines=N` → `{app}` with `logs` (last N lines of output, `! ` marks stderr). POST `{action:"start",name,dir,command}` starts it (or restarts it with the new command; `dir` is resolved and permission-checked like `/api/file`), `{action:"stop"\|"restart"\|"remove",id\|name}` → `{app}`. Each app gets a free port on 127.0.0.1 and `PORT`, `HOST=127.0.0.1` and `BASE_PATH=/apps/<id>/` in its environment; it keeps running after the turn, is restarted when it crashes (backoff 1, 2, 4… s; after 5 crashes in 2 minutes `status:"crashed"`) and apps that were running start again with the server (`<data>/apps.json`). `status`: `running` (the port answers), `starting`, `restarting`, `crashed`, `stopped`. At most 20 apps per owner. Agents and winds use the same thing through the `app` tool (start, status, logs, restart, stop, list); with the Act permission `edits` (main chat and winds alike) starting an app is allowed alone only for a folder inside the project and a command that passes the same rules as `bash`; with `ask` it asks. |
| `/api/dirs` | GET | `?path=` (defaults to the session workspace) → `{path, name, git, parent, home, roots, dirs:[{name,path,git}], hidden, truncat}`; directory picker for project selection, names only. |
| `/api/tree` | GET | `?path=&depth=1..6` → `{path, root, project, entries:[{name,path,dir,size,status,children}], truncated}`. Skips `.git`, `node_modules`, `dist`, `target`, etc. |
| `/api/file` | GET | `?path=` → `{path,size,content,lines}`; returns `{binary:true}` or `{too_big:true}` when it cannot display the file. Maximum 2 MB. `&raw=1` returns the file's bytes instead (always `application/octet-stream`, `Content-Disposition: attachment`, `nosniff`; up to 40 MB, else 413), so a client can preview a project document or image (docx, xlsx, pptx, png…). Same path rules as without it. |
| `/api/diff` | GET | Optional `?path=` → `{files:[{path,status,binary,untracked,added,removed,hunks:[{index,header,lines:[{kind,text,old,new}],added,removed,patch}]}], added, removed, branch, project}`. |
| `/api/diff/discard` | POST | `{path, hunk?}`: without `hunk`, discards the whole file; a new file is deleted. Returns 409 if the patch no longer applies. |

All file routes are relative to the workspace and reject `..`, absolute paths
and `~` (400).

## Background Processes

The agent's `bash` command has a two-minute limit. Longer processes (such as a
server, build or test suite) run here and can outlive the turn; the agent uses
`bash_background`, `bash_output` and `bash_kill` for them.

| Route | Method | Notes |
|---|---|---|
| `/api/exec` | GET | `{procs:[{id,cmd,dir,session,started,running,exit,lines}]}` for the session. |
| `/api/exec` | POST | `{cmd}` → `{id,cmd,dir,running}`. Applies the same policy as the agent's `bash`; a denied command does not start (403). |
| `/api/exec/output` | GET | `?id=&from=` → `{lines:[{n,stream,text}], done, exit, running}`. |
| `/api/exec/stream` | GET **SSE** | `?id=&from=` → `line`, `end`. |
| `/api/exec/kill` | POST | `{id}` → `{ok,killed}`; stops the entire process group. |
| `/api/terminal` | POST | `{cols,rows}` (cols 20-400, rows 5-200) → `{ok,cols,rows}`. Opens the session's interactive shell (PowerShell on Windows, `$SHELL` or `/bin/sh` elsewhere) in a pseudo-terminal in `cwd`, or returns to the one already open and resizes it. One per session; it lives until the shell exits or the session is closed. It is the person's own shell: what is typed is not checked against the `bash` policy. With accounts, admin only (403); POSTs must be `application/json` (415). |
| `/api/terminal/input` | POST | `{data}` → `{ok}`: keys already encoded as a terminal sends them. 409 if no terminal is open. |
| `/api/terminal/stream` | GET **SSE** | `frame` (same shape as `/api/kanban/stream`: the first has every row, later ones only changed rows), `history` `{lines}` (HTML rows that scrolled off the top, up to 2000 kept), `exited` `{exit}`. 409 if no terminal is open. In the row HTML (here and in the Kanban), the 16 basic colours are `var(--ansi-N,#hex)` and the defaults `var(--term-fg,#hex)` / `var(--term-bg,#hex)`, so a client can theme them; the fallback is the old colour. |

## Kanban mode (experimental)

A board where every card is a live Gregal TUI running in a pseudoterminal
(ConPTY on Windows, `/dev/ptmx` on Linux and macOS). The server keeps each
screen in its own VT emulator and sends rendered lines, so the browser needs
no terminal emulator and minimised cards cost only a summary. Only the local
owner or an administrator can use it (403 otherwise).

Cards move between columns from the state the TUI itself publishes: the
server starts it with `GREGAL_KANBAN_STATUS=<file>` and the TUI writes
`{state,detail,intent,task,turns,mode,pid,at}` there whenever its state
changes. States map to columns: `idle`/`planning` → `definition`; no state
yet (starting, or waiting for a free slot) → `ready`; `working` →
`progress`; `approval`/`question`/`plan_review` → `review`; `done` → `done`.
A manual move holds until the TUI reports a different state. At most
`GREGAL_KANBAN_MAX` terminals (default 6) run at once; extra cards wait in
`ready` and start when a slot frees. The board is saved to
`<data>/kanban/board.json`; after a server restart cards come back stopped
and can be restarted.

| Route | Method | Notes |
|---|---|---|
| `/api/kanban` | GET | `{columns, cards:[{id,title,prompt,dir,column,activity,manual,detail,intent,task,turns,alive,queued,exit?,pid?,idle_ms?,tail:[html]}], live, max_live}`. `tail` is the last non-empty screen lines as HTML. |
| `/api/kanban` | POST | `{title?,prompt?,dir?}` → the new card. `prompt` is submitted to the TUI once it starts (`GREGAL_KANBAN_PROMPT`); `dir` defaults to the session folder and must exist and be inside the user's roots. |
| `/api/kanban/card` | POST | `{id,action,column?,title?}` with `action` = `move` (needs `column`), `rename` (needs `title`), `stop`, `restart` (409 while running; re-sends the prompt only if the card never started work) or `delete`. |
| `/api/kanban/input` | POST | `{id,data}`: keystrokes as a terminal would encode them. 409 if the terminal is stopped. |
| `/api/kanban/resize` | POST | `{id,cols,rows}` (20–400 × 5–200); also used for later restarts. |
| `/api/kanban/stream` | GET **SSE** | `?id=` → `frame` `{cols,rows,full,lines:{row:html},app_cursor,paste,mouse,mouse_sgr,title}` (only changed rows after the first), `stopped` (the card, when the terminal exits; the stream keeps waiting for a restart), `gone`, `ping`. |

## Drassana

Long-running autonomous work on GitHub or Gitea (see `drassana.md`): a plan
is split into pieces, and each one goes through issue → branch → worker →
checks → review → PR → CI → merge into the integration branch. One run per
project, keyed by the session's project root. Administrators only (403
otherwise). The state lives in `<data>/drassana/<project>-<hash>/`, and runs
that were `running` resume when the server starts.

| Route | Method | Notes |
|---|---|---|
| `/api/drassana` | GET | `{project, root, state, running, log, forge}`. `state` is `null` with no run, or `{version, root, base, base_from, plan_title, dry_run, status, reason, current, pieces:[…], blocked_in_row, errors, scout, last_sync, started, updated}`. `status` is `running`, `paused`, `waiting` (everything left is blocked, or the queue is empty) or `stopped`. Each piece is `{piece:{key,title,type,why,size,depends_on,hints,criteria,check,out_of_scope,release?}, kind, issue, item, phase, branch, pr, pr_url, checked_sha, attempts, blocked, note, …}`. `phase` is one of `queued start branch implement bump check fix review pr ci merge after done blocked skipped`. `running` says whether this process drives it now. `log` holds the last 80 entries `{at, piece, phase, text}`. `forge` is `github` or `gitea`. |
| `/api/drassana?issues=1` | GET | The selector: `{issues:[{number,title,labels,body,piece?,phase?}], forge}`, every open issue of the repository, with the piece and phase when Drassana already knows it. 502 if the forge fails. |
| `/api/drassana` | POST | `{action, …}` → `{ok, state}`, or `{error}` with 400 for a bad request or plan. The actions: <ul><li>`validate {plan}` → `{ok, plan}`</li><li>`start {plan, dry_run?}`, 409 while a run is open</li><li>`pause {reason?}`</li><li>`resume`</li><li>`stop {reason?}`</li><li>`answer {piece, note}`: unblocks a blocked piece and gives the worker the note</li><li>`skip {piece}`</li><li>`attack {issue}` and `dismiss {issue}` → `{ok}`: add or remove the `drassana:ready` label, 502 if the forge fails</li></ul> |

Blocks, waits, pauses and releases are also durable events of kind
`drassana` (`/api/v2/events`) with `{kind, text, project, root}`, where `kind`
is `blocked`, `waiting`, `paused` or `release`.

## Compatibility

Clients may ignore new fields; existing required fields are not reused with a
different type. Images are `image/png`, `image/jpeg`, `image/webp` or
`image/gif` data URLs, up to 3 per turn and 8 MB each.

### Known Limits

- The change journal (`/rewind`) is process-wide, not session-scoped. With
  multiple live sessions, `rewind`, `rewind-to` and `checkpoints` are filtered
  to the requesting session's workspace; with one session, behavior is
  unchanged. Git snapshots are per session, but restoring one rewrites the
  whole workspace directory: two sessions on the same directory share it.
  Snapshot refs live under `refs/gregal/checkpoints/` (the newest
  `git.checkpoint_keep`, default 50, are kept per repository).
- `/api/office/*` and `/api/jobs/*` are application-wide and are not scoped by
  the session ID.

## Graphs

A **graph** is a saved procedure: its steps, their order, and the branch taken
based on each result. Graphs are stored under `.gregal/flows/*.json` in the
project, not per user, because procedures belong to the repository. These
routes are scoped to the session, so changing workspaces changes the available
graphs.

| Route | Method | Notes |
|---|---|---|
| `/api/flows` | GET | `{flows:[{name,slug,desc,steps}], dir}`, alphabetically ordered. |
| `/api/flows/load` | GET | `?name=` → `{flow}`; 404 when absent. |
| `/api/flows/save` | POST | `{flow, rename?}` → `{ok,path,slug}`. Validates before writing; an invalid graph returns 400 with the reason. `rename` is the previous name and is removed when the name changes. |
| `/api/flows/delete` | POST | `{name}` → `{ok}`. |
| `/api/flows/run` | GET **SSE** | `?name=&auto=1&input=` → `start`, `step`, `done`. Returns 409 if an agent turn, job or another graph is already running; they share a worker. |

Events from `/api/flows/run`:

- `start` → `{flow, steps, auto}`
- `step` → `{node, kind, title, input, output, error, ms}` after each step
- `done` → `{steps, stopped, error?, answer?}`

`auto=1` allows tools marked as requiring permission to proceed; a graph then
runs unattended and no one is available to answer the prompt. Explicitly
denied tools remain blocked. Closing the `EventSource` stops the graph; no
separate stop route is needed.

When a graph finishes, its summary is added to the session conversation so it
can be discussed in a follow-up turn.

## Plot library and project dashboard

`/api/plots` uses the authenticated user and the workspace of `X-Gregal-Session`.
Libraries are stored on the server, separately for each user and project, and survive restarts.

- GET returns `{revision, plots}`. Each plot has `id`, `spec`, `session` (source), `created`, `dashboard`, `width` (1 or 2), and `note`.
- POST accepts `{revision, spec, dashboard}` and creates a saved snapshot. A spec contains `title`, `type` (exactly `line`, `bar`, `scatter`, `area`, `horizontal-bar`, `pie`, `doughnut`, or `radar`), string `labels`, and `series` of `{label, values}`. This data-only contract is shared by the server, web/desktop, and Android clients; executable options are never accepted. For scatter, labels contain finite numeric x coordinates written as JSON-number strings. Values must be finite and match the labels. Area supports signed values with a zero baseline; horizontal-bar supports signed, grouped series. Pie/doughnut require exactly one series, nonnegative values, and at least one positive value. Radar requires 3–32 category labels and nonnegative values; all-zero series are valid. Generic limits remain 2000 labels, 20 series, 200 plots per library; request bodies at most 1 MiB.
- Web rendering maps `area` to a filled line and `horizontal-bar` to a bar chart with a horizontal value axis. Pie/doughnut use per-slice palette colors and no Cartesian scales; radar uses a radial scale. Circular render values are divided by their largest slice when needed to avoid overflow/underflow; trusted local tooltip code displays original values, and saved/exported JSON and data tables retain the original values. No model-supplied callbacks or options are forwarded.
- PATCH accepts `{revision, id, dashboard, width, note, spec?, direction?, dashboard_only?}`. It updates the card, optionally replaces its data/title, and moves it one position with `direction: -1` or `1`. Set `dashboard_only: true` to skip cards outside the dashboard when reordering. Notes are limited to 4000 bytes.
- DELETE accepts `{revision, id}` and removes the saved plot.

GET also returns `boards: [{id, name}]`; saved plots have a `board` ID. The
initial dashboard is `default`; existing libraries migrate to it automatically.
POST/PATCH plot requests accept `board` (default: `default`). Each saved plot
can belong to one dashboard at a time.
POST with `{revision, operation, board?, name?}` manages named dashboards:
`create_board` needs a name, `rename_board` needs a board ID and name, and
`delete_board` needs a board ID. The default dashboard cannot be deleted.
Deleting another dashboard removes its membership but preserves all plots,
data and notes in the library. Names are limited to 200 bytes and a project
can have up to 30 dashboards. All operations use the same revision control.

Mutations return the updated library. A stale revision returns 409; reload before retrying. Invalid requests return 400, unknown plot IDs 404, and storage failures 500. Chart options and executable code are not accepted. Snapshots do not refresh automatically.

## Knowledge collections

Knowledge collections are searchable sets of documents and notes. All routes use the project (workspace) and session of `X-Gregal-Session`. A collection has a `scope`:

- `global`: every project; stored under `<data>/knowledge/` (`GREGAL_DATA_DIR` or `~/.local/share/gregal`).
- `project`: stored in `<project>/.gregal/knowledge/` and travels with the repository; sources inside the project are saved as relative paths. Index files (`*/index.gob`) are git-ignored automatically.
- `session`: tied to one session; stored under `<data>/knowledge/sessions/<session>/`.

IDs carry the scope prefix (`g-`, `p-`, `s-`). A collection object is `{id, name, description, scope, enabled, sources: [{id, path, include, exclude, added}], notes: [{id, title, text, author, created}], created, updated}` plus `stats: {docs, chunks, errors, unsupported, skipped, truncated, limit, indexed, embed_model, embed_error}`, `progress: {running, phase, done, total, current, started, finished, error}`, `source_paths` (source ID to absolute path) and `missing_sources`.

- `/api/knowledge`: GET returns `{collections, project, session, embeddings, embed_model, limits: {max_files, max_mb, max_file_mb}, can_global}`. POST `{name, description, scope, path?, include?, exclude?}` creates a collection (default scope `project`); with `path` it also adds that folder or file as a source and starts indexing in the background.
- `/api/knowledge/{id}`: GET returns the collection plus `docs: [{key, path, source, kind, size, mtime, status, error, chunks, indexed}]` (`status` is `indexed`, `empty`, `skipped`, `unsupported` or `error`). PATCH `{name?, description?, enabled?}`. DELETE removes the collection and its index (never the source files); 409 while indexing.
- `/api/knowledge/{id}/sources`: POST `{path, include?, exclude?}` links a folder or file; DELETE `{id}` unlinks a source. Globs match the path relative to the source (`*.md`, `docs/**`, `**/*.pdf`); without `include` every readable file is indexed. Both start a background reindex.
- `/api/knowledge/{id}/reindex`: POST `{force?, wait?}`. Incremental by default: files with the same size and modification time keep their chunks and vectors; `force` re-reads everything. Without `wait` it returns immediately; poll GET `/api/knowledge/{id}` for `progress`. 409 if an indexing run is already active.
- `/api/knowledge/{id}/notes`: POST `{title?, text}` adds a note (at most 8000 characters) and indexes it immediately; DELETE `{id}` removes it.
- `/api/knowledge/search`: GET `?q=&collection=&k=` or POST `{query, collection?, k?}` returns `{query, hits: [{collection_id, collection, scope, path, file, loc, kind, snippet, score}]}`. Without `collection` it searches every enabled collection. Ranking is BM25 over words (accent- and case-insensitive); with `knowledge.embeddings` configured and indexed vectors it fuses BM25 and vector similarity (reciprocal rank fusion).
- `/api/knowledge/memory`: GET returns `{memories: [{kind, path, text, hash, exists, editable}], project}` for the user memory (`user`, `~/.config/gregal/memory.md` or `GREGAL_MEMORY`), the project notes (`project`, `.gregal/memory.md`) and the read-only project rules (`rules`, `AGENTS.md` or `CLAUDE.md`). PUT `{kind: "user"|"project", text, hash}` replaces the file only if `hash` matches the current content; otherwise 409 with `current`.

Indexing reads Markdown, plain text and code, HTML (main content), PDF (text layer; encrypted or scanned PDFs are reported as `unsupported` or `error`), and `.docx`/`.xlsx`/`.pptx`. Binary files, images and archives are skipped silently; legacy office formats are listed as `unsupported`. Folders such as `.git`, `node_modules`, `vendor`, `dist` and hidden folders are skipped. Limits come from `knowledge.max_files` (2000), `knowledge.max_mb` (200) and `knowledge.max_file_mb` (25). Chunk locations name the heading path and line range, PDF page, sheet or slide.

On servers with configured users, only administrators can change global collections or the user memory, and source folders must be inside the user's roots (403 otherwise). Errors return `{error}` with 400, 403, 404 or 409.

The agent uses the same collections through the `knowledge_search` tool (allowed in every mode) and `knowledge_note` (with the Act permission `edits`, project and session collections pass alone and a global collection asks; with `ask` it asks; denied in read-only modes; allowed without asking in autonomous mode). Enabled collections are listed in the system prompt.

## Retro channel (#retro)

A Slack-style debrief for a finished turn. The agents that worked on it (`coordinator`, delegated children such as `builder`/`researcher`, the `reviewer` verification gate, or team roles) post short, informal messages grounded in an evidence pack built from the run's durable events and the current git diff. All routes use the session of `X-Gregal-Session`. Channels are stored next to the session data (`<sessions>/retro/<conversation>.json`) and survive restarts.

- `/api/retro` GET with optional `?key=`, `?run_id=` or `?source=team` → `{channel|null, key, latest:{run_id, key, title, running, team?}, cursor, emojis}`. Without parameters, the channel of the latest run (or latest finished team run).
- `/api/retro/start` POST `{run_id?, source?: "team", regenerate?, persona?}` → `{channel, cursor}`. Default: last run of the session. 409 while the run is still in progress. Idempotent unless `regenerate`; on an existing channel a valid `persona` only updates the channel tone (no model call).
- `/api/retro/message` POST `{text, thread_id?, key?, persona?}` → `{message, replies, mentions, channel}`. `@agent` mentions choose who answers (default: coordinator); replies go into the thread of the user message.
- `/api/retro/react` POST `{message_id, emoji, action: "add"|"remove", key?, persona?}` → `{message_id, action, reactions, replies, channel}`. Emojis: 👍 🎉 🔥 🤔 👀 ✅ 👎 😂 🙏. 🤔 on an agent message makes it justify (or concede) in its thread; 👎 stores a `Prefer …` line in `.gregal/memory.md` and the agent acknowledges.
- `/api/retro/rewrite` POST `{key?, persona}` → `{channel, cursor}`. Applies the new tone to the channel and rewrites the already-published agent messages with the model, one by one, in place (same IDs and order; user/system messages untouched, receipts kept). On model failure the rewritten-so-far result is kept.
- `/api/retro/fix` POST `{message_id, key?}` → same body as `POST /api/v2/runs` (`{run, cursor}`) plus `channel`; enqueues a normal turn with the message's `fix_suggestion`.

Channel: `{key, run_id, source, title, lang, model, persona, created_at, degraded, agents:[{id,name,avatar,role,model}], evidence:[{id,agent,kind,title,detail,ok}], messages:[{id,thread_id,author,text,receipts,reactions:[{emoji,by}],concede,fix_suggestion,fix_run,note,at}]}`. Durable events: `retro_message` `{key, message}`, `retro_reaction` `{key, message_id, emoji, by, action, reactions}`, `retro_typing` `{key, agents, typing}`. Optional `retro.webhook_url` in the config file posts the stand-up summary as `{text}` (Slack/Teams incoming-webhook compatible).

Personas: `persona` is `neutral` | `sarcastic` | `playful` | `sharp` | `flirty` | `serious` (`friendly` | `mentor` still accepted for old channels). It changes only the tone of agent messages: the prompt adds a tone line *after* the strict grounding rules, which stay identical (receipts, no invented facts, honest failures). New channels take the request `persona`, else the previous channel's, else `retro.persona` from the config file, else `neutral`. `message`/`react` with a valid `persona` update the channel before replying; `rewrite` additionally regenerates the published agent messages in the new tone.

## Room replay

Replays a finished run in the 2D agents room from the durable event log. The server only lists runs and returns their events; the room states (thinking/tools/reviewing/waiting, delegated children entering and finishing, tool names, role lanes and handoffs from the durable `lane`/`handoff` events) are reconstructed in the browser (`app/replay-core.js`). Uses the session of `X-Gregal-Session` and the authenticated user.

- `/api/replay` GET → `{runs:[{run_id, state: "completed"|"failed"|"cancelled"|"running", started_at, ended_at?, events, tools, agents}]}`, newest first, at most 50.
- `/api/replay` GET `?run_id=N` → `{run_id, events:[durable event…], truncated}` in log order. `token` and `retro_*` events are omitted; at most 4000 events (`truncated: true` beyond that). 400 for an invalid id, 404 for a run that is not in this conversation, 503 if the event log is unavailable.

## Usage stats (Gregal Wrapped)

- `/api/stats` GET `?range=week|month` (default `week`; anything else → 400). Computed from the authenticated user's durable events (all conversations) plus saved conversations. Days are local server time; `week` = the last 7 days including today, `month` = the last 30.

Response: `{range, from, to, sessions, saved_sessions, turns, tool_calls, tools_by_kind:{read,search,edit,shell,web,delegate,mcp,other}, top_tools:[{name,count}], files_changed, top_files:[{name,count}], check_runs, checks_failed, tests_turned_green, stubborn_bug:{run_id, session, command, failures, at}|null, tokens:{known, up, down, estimated, cost_usd|null}, favorite_model, favorite_model_turns, active_days, longest_streak_days, current_streak_days, days:[{date, turns, tools}]}`.

- `turns`: distinct `run_started` events; `sessions`: conversations with events in range; `saved_sessions`: saved conversations whose `saved_at` is in range.
- `files_changed`: distinct paths of `write`/`edit`/`patch` calls whose result was not an `ERROR`.
- Checks are test-like `bash` commands (same detector as #retro: `go test`, `npm test`, `pytest`, `cargo test`, …) and autonomous checkpoint checks. `tests_turned_green` counts passes that follow one or more failures of the same command in the same conversation; `stubborn_bug` is the run with most failures of a command before it turned green.
- Tokens, cost and favourite model come from durable `usage` events, written at the end of each web turn with payload `{model, provider, up_tokens, down_tokens, estimated: true, cost_usd?}` (local estimates; `cost_usd` only when the config has prices). Older logs without `usage` events report `tokens.known: false`, and the favourite model falls back to delegated children's models.
- Streaks are computed over all days with events (all time); the current streak still counts if today has no activity yet.

## Transcript export and share links

Exports mirror what the conversation view shows: user messages, assistant work groups (intermediate notes plus tool calls with name, pretty-printed arguments and results truncated to 2000 characters) rendered collapsed, and final answers. System messages, the project map appended to tasks (`[project map …]`, legacy `[mapa del projecte …]`), `[hook context]` blocks, compaction summaries, autonomous checkpoints and the loop's internal guidance messages are never exported. `todowrite`/`todoread` calls are omitted, as in the UI.

| Route | Method | Description |
|---|---|---|
| `/api/export` | GET | Downloads the live conversation of the `X-Gregal-Session` tab. Query: `format=md\|html` (default `md`), `redact=1` (sanitize), `emails=1` (also hide e-mail addresses; only with `redact`). Responds with `Content-Disposition: attachment; filename="gregal-<title>.<ext>"`; 400 on an unknown format. |
| `/api/sessions/{name}/export` | GET | Same as `/api/export` for a saved conversation of the authenticated user (404 if it does not exist). |
| `/api/shares` | GET/POST | GET: `{shares:[{id,owner,session,title,created,bytes,emails_hidden,url}]}`, the caller's share links, newest first. POST `{name?, emails?}` creates a read-only snapshot of a saved conversation (`name`) or of the live one (empty body) → `{id,url,title,created}`; `emails` defaults to `true`. 400 for an empty conversation, 404 for an unknown `name`. |
| `/api/shares/{id}` | DELETE | Revokes one of the caller's share links (deletes the snapshot) → `{deleted}`; 404 if unknown or owned by someone else. Also unpublishes a published page (`kind:"site"`), deleting its files. |
| `/api/shares/site` | POST | Publishes a page → `{id, kind:"site", path:"/share/<id>/", url, public, title, created, updated, expires, files, bytes}`. Body: `{kind:"html"\|"markdown", content, title?}` (one `index.html`; Markdown is rendered and sanitized server-side) or `{dir, title?}` (a copy of a workspace folder that has an `index.html`, resolved and permission-checked like `/api/file`; dot-files/folders, `node_modules` and non-regular files are skipped). `id` of one of the caller's pages republishes it in place (same link, new content); someone else's or an unknown id → 404. `expires_days` 0 (default, never) or 1-365. `url` is the absolute link when `GREGAL_PUBLIC_URL` is set (`public:true`); otherwise empty and clients join `path` to the address they use. Limits: 10 MB per file, 20 MB and 1,000 files per page (400), 100 pages per owner (409). |

`GET /share/{id}` (outside `/api`) serves the stored snapshot. Share snapshots are always sanitized and stored as rendered HTML under `<data>/shares/<id>.html` with metadata in `<id>.json` (`<data>` is the parent of the sessions directory, honouring `GREGAL_DATA_DIR`). The id is 160 random bits (`crypto/rand`, 40 hex characters). Like `/` and `/app/`, the page needs no API token — the unguessable id is the capability — but it is only reachable where the server itself is reachable (without a token or users the server listens on loopback only). Responses carry `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'` (no scripts), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` and `Cache-Control: no-store`. Unknown, malformed or revoked ids return 404.

`GET /share/{id}/{path...}` (also without a token) serves a published page's files from its snapshot under `<data>/shares/<id>/` (`index.html` for a directory; `/share/{id}` redirects to `/share/{id}/`). The snapshot is copied at publish time, so later workspace edits don't change it. Responses carry `Content-Security-Policy: sandbox allow-scripts allow-forms allow-popups allow-modals allow-downloads; frame-ancestors 'none'; base-uri 'self'` (scripts run in an opaque origin, so they cannot read the Gregal web UI's stored token or call `/api` with it), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Robots-Tag: noindex, nofollow` and `Cache-Control: no-cache`. Expired pages return 404 and are deleted.

`/apps/<id>/<path>` (outside `/api`, no token: the id is 160 random bits) is a reverse proxy to a managed app (also WebSockets). The app sees the path without the prefix (`X-Forwarded-Prefix: /apps/<id>`), so it must use relative URLs; `Location` headers starting with `/` get the prefix back. Gregal's credentials never reach the app (`Authorization` and `Cookie` are removed) and the app cannot set cookies on Gregal's origin (`Set-Cookie` is dropped). Responses carry the same CSP `sandbox` as published pages (an opaque origin that cannot read the Gregal web token) plus `Access-Control-Allow-Origin: *`; CORS preflights are answered by the proxy (204). `/apps/<id>` redirects to `/apps/<id>/`; an unknown id is 404 and a stopped or crashed app answers 503 with a short page. HTML pages that carry scripts (here and in published pages under `/share/`) get a small first script that swaps `localStorage`/`sessionStorage` for an in-memory store when the sandbox blocks them, so a game that saves its high score does not break on load.

Winds and the main agent publish a folder with the `publish` tool (`{dir,title}`): the same snapshot as `POST /api/shares/site {dir}`, but publishing the same folder again republishes the same id (`source` in the share metadata), and the link it returns is absolute (`GREGAL_PUBLIC_URL`, or the address the client used for that turn, so a link made from the phone opens on the phone).

Sanitization replaces with `[REDACTED]`: API keys and tokens (`sk-…`, `sk-ant-…`, `ghp_`/`gho_`/`ghu_`/`ghs_`/`ghr_`, `github_pat_…`, `xox[baprs]-…`, `AKIA…`/`ASIA…`, `AIza…`, JWTs, `Bearer …`), generic assignments such as `api_key=…`, `"token": "…"` or `PASSWORD: …` whose value looks like a secret (contains a digit, is not a call or expression), PEM private-key blocks, every secret value known to the server (expanded provider `api_key`s, the Telegram token, MCP `env`/`headers` values, environment variables whose name contains KEY/TOKEN/SECRET/PASSWORD/CREDENTIAL, and the API token). Home directories (`C:\Users\<name>`, `/home/<name>`, `/Users/<name>` and the server's own home, any slash style, case-insensitive) become `~`. With `emails`, addresses become `[email]`. HTML exports are self-contained (inline CSS, no scripts or external assets) and carry the same CSP as a `<meta>` tag.

## Named sites (publish)

Named sites live on the always-on host and keep working with the person's computer off. The base domain is installation config: `publish.domain` (or `GREGAL_PUBLISH_DOMAIN`; an optional `:port` for installs without a proxy on 80/443), `publish.scheme` (`https` by default), `publish.tunnel` (named Cloudflare tunnel that gets one wildcard ingress rule `*.<domain>` → this Gregal) and `publish.publishers` (accounts that may publish besides administrators; `"*"` = all). Without a domain sites are only served at `/w/<name>/`.

| Route | Method | Behavior |
|---|---|---|
| `/api/webs` | GET/POST | GET → `{domain, canPublish, sites:[site]}` for the caller. POST `{name, kind:"html"\|"markdown", content \| dir, title?, visibility?, preview?}` stages a new immutable version; unless `preview`, the host checks the real URL and activates it only if the check passes → `{site, version, check, ok, receipt, held}`. 400 invalid or reserved name (`www`, `gregal`, `api`, `lan`, `preview`; DNS label a-z 0-9 -), 403 without the publish capability, 409 if another account owns the name. |
| `/api/webs/{name}` | GET/DELETE | The caller's site, or unpublish it and release the name. 404 for someone else's. |
| `/api/webs/{name}/{action}` | POST | `visibility {visibility}` changes `public`/`lan`/`private` without republishing; `undo` switches back to the previously active version instantly (no new check); `activate {version?, visibility?}` checks and activates a staged version (latest by default); `check` re-checks the active one; `open {preview?}` → `{url}` with a one-time ticket when the owner session is needed (private site or preview). |
| `/api/webs/publishers` | GET/POST | Administrator only. GET → `{config, allow}`; POST `{user, allow}` grants or removes the publish capability. |

`site` = `{name, title, visibility, kind:"static", version, latest, versions:[{n, created, files, bytes, active, checked}], state:"live"|"draft"|"check_failed", check, canUndo, publicConfirmed, url, path:"/w/<name>/", previewUrl, previewPath:"/wp/<name>/", host, created, updated}`. `check` = `{at, ok, url, version, status, links, problems[]}`. The last 10 versions are kept (and always the active one).

Serving (no API token): `Host: <name>.<domain>` and `<name>.lan.<domain>` serve the active version; `<name>.preview.<domain>` serves the latest version to the owner only; `/w/<name>/` and `/wp/<name>/` do the same on any host (with the same CSP `sandbox` as `/share/`, since they share Gregal's origin). Reserved labels, the bare domain and the host of `GREGAL_PUBLIC_URL` fall through to the app. Visibility: `public` for everyone; `lan` only for private/loopback client addresses and never when Cloudflare headers (`Cf-Connecting-Ip`, `Cf-Ray`, `Cf-Visitor`, `Cdn-Loop: cloudflare`) are present; `private` only with the owner session cookie (`__Host-gregal_web` on https, `gregal_web` otherwise; HttpOnly, SameSite=Lax, 12 h), obtained by opening the URL from `open` (`?gregal_ticket=`, one use, 2 min). Anything not visible answers 404. Responses carry `X-Gregal-Web-Version`.

The `publish` tool takes `{dir, title, name?, visibility?, preview?}`: with `name` it publishes a named site and returns the receipt (`Published at <host> · version N · checked`). The first time a name goes `public` it always asks: from a wind it is a durable decision (kind `publish_public`), from the main chat an `approve_request` that can be neither remembered nor auto-approved; without approval the site stays private. Changes emit an event `kind:"web"` with `{name, visibility, version, state}`.

## Agent capabilities: debug mode, best-of-N, plan critic, confidence bets

**Debug mode.** `mode: debug` (`/api/mode`, `/api/agent` `mode`, `--mode debug`, TUI `/mode debug`) runs the code-mode engine with a debugging contract: ranked hypotheses, temporary instrumentation tagged `GREGAL-DEBUG`, reproduction (the agent runs the repro command when one is given or obvious, otherwise asks the user), evidence, root-cause fix, clean-up and a final answer that lists each hypothesis as confirmed or refuted with its evidence. Writes follow the normal code policy. Before the turn closes, the engine searches the workspace for `GREGAL-DEBUG` (`git grep`, or a bounded walk outside git) and compares it with the count at the start of the turn; if new tags remain it sends the agent back to clean up (at most twice) and otherwise closes with a warning `status`.

**Confidence bets.** Before a verification command (tests, build, vet, lint) the agent can pass `bet` (0-100) in the `bash` call. The engine resolves it against the outcome, emits `bet` and appends `{ts, session, project, command, p, passed, source}` to `<data>/bets.jsonl` (`GREGAL_DATA_DIR` or `~/.local/share/gregal`). `agent.bets`: `on` (default), `side` (also asks the chat role for a probability when the model gave none) or `off`.

| Route | Method | Notes |
|---|---|---|
| `/api/calibration` | GET | `?scope=session\|project\|all` (default `project`) → `{scope, enabled, mode, calibration:{count, brier, mean_p, pass_rate, overconfidence, buckets:[{from,to,count,mean_p,pass_rate}], recent:[bet]}}`. `brier` is the mean of (p − outcome)²; `null` fields when there are no bets. |
| `/api/bestof` | GET/POST/DELETE | POST `{task, n: 2-4, models?: [role or provider/model per attempt], verify?: [commands], max_steps?}` → 202 with the run snapshot. It creates `n` worktrees `bestof-<id>-<k>` from HEAD, runs the task in each (non-interactive, session mode or `code`; ask-actions are auto-approved only while the session is permissive) through the shared run queue (one queue session per attempt, keyed by the worktree, so attempts run in parallel and serialise with any other turn on the same directory), then runs `verify` (default `agent.autonomous.verify`) in each worktree and asks the reviewer role for a rubric score. GET `?id=` → `{id, task, main, running, applied, message, recommended, started_at, attempts:[{index, worktree, path, branch, role, model, state: queued\|running\|checking\|done\|failed, answer, error, files, added, deleted, diff_bytes, checks:[{command,code,output}], checks_passed, score, score_note, cost_usd, steps, seconds}]}`; GET without `id` → `{runs:[…]}` (this session's). DELETE `?id=` cancels and force-removes every attempt worktree and branch → `{id, removed}`. Runs live in memory (lost on restart; the worktrees stay on disk). |
| `/api/bestof/apply` | POST | `{id, attempt, keep?}` → `{id, applied, message, removed}`: applies the attempt's diff to the main working tree with `git apply` (no commit; nothing changes if it does not apply → 409), then force-removes the other worktrees (and the chosen one unless `keep`). 409 while attempts are still running or the session agent is busy. |

**Plan critic.** Besides `/api/plan`, in autonomous mode the first milestone checklist (`todowrite` with two or more items) is critiqued once by the reviewer role; if there are concerns the agent is asked to revise the checklist once before executing, and a `status` line `plan critic: N concerns` lists them. `plan.critic: off` disables both.

**Design decision.** In autonomous mode, the first turn of a conversation in a new project (five files or fewer, not counting hidden, dependency and build folders) starts with one side call to the `think` role (the reviewer role when there is none). If the task leaves the stack or architecture open, the reply (`REQUIREMENTS` / `OPTIONS` / `DECISION` / `RISK FIRST`) is appended to the task message and painted before the first step as a `status` line `design decision (<provider>/<model>)` followed by the text. A failed call is a `status` line `design decision: <error>` and the turn goes on. `plan.decision: off` disables it.

## Server accounts and wind cards

Multi-user servers keep accounts apart from `config.yaml`: the ones created here
are *managed* and land in `managed-accounts.json` (PBKDF2, 0600) with their own
home inside `GREGAL_ACCOUNTS_DIR`. Without that variable the account routes
answer 503, so a single-user install behaves as before.

| Route | Method | Notes |
|---|---|---|
| `/api/winds/cards` | GET/POST | Reference cards of one wind. GET `?wind=` → `{cards:[{id,title,prompt,content,updated}]}`; 400 for an unknown wind. POST `{wind, action:"create", title, prompt}` → the created card (title ≤ 200, prompt ≤ 4000; 400 otherwise). |
| `/api/server/accounts` | GET/POST | Administrator only (403 for anyone else). GET → `{accounts:[{name,managed,admin}]}`, config users plus managed ones. POST `{name,password}` creates a managed account, `{action:"reset",name,password}` changes its password and closes its sessions, `{action:"admin",name,admin}` makes a managed account an administrator (or not), effective immediately and persisted, `{action:"delete",name}` removes a managed account (404 for config users), closes its sessions and moves its workspace and per-user state aside as `<dir>.deleted-<unix>` so a new account with the same name starts empty → `{name,deleted,archived}`. Names are unique ignoring case (409 for `anna` when `Anna` exists, also on `/api/register`). Passwords need 8 to 1024 characters (400 otherwise) and are never echoed back. The list is sorted by name. |
| `/api/server/invitations` | POST | Administrator only → `{code,expires}`: a single-use 32-hex code that lives 30 minutes. |
| `/api/connections` | GET/POST | Per account (session user). GET → `{calendars:[{id,name,url (host only, e.g. "calendar.example.org/…"),status}], mail:{id?,host,port,user,has_password,folder,status?} (the first mailbox), mails:[same, one per mailbox], briefing:{enabled,time,wind}}` (never the app password or the secret iCal address). POST any of: `{add_calendar:{name,url}}` (fetched and validated, max 10; stores the calendar time zone), `{remove_calendar:name}`, `{mail:{host?,port?,user,password?}}` (logs in over IMAPS before saving; the same host+user updates that mailbox, another user adds a second one; empty password keeps the saved one; spaces removed), `{remove_mail:true}` (all mailboxes), `{briefing:{enabled,time:"HH:MM" in the user's zone,wind}}` (creates or removes the daily job `briefing-<user>`, first run at the next slot), or `{action:"test"}` → `{calendar:{events_next_7_days,problems}, mail:{unread}|{error}}`. Since B5 every calendar and mailbox is a connection of `/api/connexions` and its secret lives in the encrypted vault; `connections.json` (account state folder, 0600) keeps only the briefing and the time zone. An older `connections.json` with the app password or the iCal address in clear is migrated on first read, and only rewritten once the vault holds them. |
| `/api/connexions` | GET | Per account. `{connexions:[{kind:"connexio",id:"con-…",owner,method:"api"|"browser",service:"mcp"|"calendar-ics"|"mail-imap"|"browser",provider?,accountLabel,status,capabilities,allowed,effective,authRef:"auth:…",lastCheckedAt?,error?,host?,hint?}], catalogue:[{service,provider?,method,how:"oauth"|"form"|"viewer",available?}]}`. `status` is `available`, `connecting`, `connected`, `needs_session` (sign in again), `error` or `disconnected`, always the result of the last real check (`lastCheckedAt`), never assumed. `capabilities` is what the tool can do (`read`, `prepare`, `send`), `allowed` what the person authorizes, `effective` the intersection. `authRef` is opaque: secrets (tokens, app passwords, iCal addresses, cookies) never leave the server. Several accounts of the same service are separate connections with their own `id` and `accountLabel`. Catalogue `mcp` entries are the administrator's remote MCP servers; the browser entry says whether a computer viewer is reachable. Abandoned authorizations are swept. |
| `/api/connexions/connect` | POST | Per account. `{service:"mcp",provider}` (new account) or `{id}` (sign in again) plus optional `label` and `returnTo` (an app scheme ending in `://connexions`, e.g. `xyz.solanes.gregal://connexions`; anything else is ignored) → `{connexio (status connecting), authUrl}`: open `authUrl` in the system browser; `/api/mcp/oauth/callback` finishes it. 502 `{error, code:"needs_client_id"|"error", browserPath}` when the provider offers no dynamic client registration and the administrator configured no `mcp.<name>.oauth.client_id` (the UI says so and offers signing in on the computer's browser when `browserPath` is true). 400 `{code:"form"}` for calendars and mail (use `/api/connections`), 400 `{code:"viewer",available}` for browser sessions (sign in from the computer viewer; the session is recorded after the checked handoff). 404 for an id that is not this account's. |
| `/api/connexions/check` | POST | Per account. `{id}` → `{connexio}` after a real check (iCal fetch, IMAP login, MCP `tools/list` with the account's tokens, refreshing them if needed). A disconnected connection stays disconnected. |
| `/api/connexions/disconnect` | POST | Per account. `{id}` → `{connexio (disconnected), revoked, note?}`: revokes the tokens at the provider when it offers RFC 7009 revocation (`revoked:true`), deletes the secret from the vault and stops every use. `note` explains what Gregal could not close itself (no revocation endpoint; a browser session still open on the computer). |
| `/api/connexions/remove` | POST | Per account. `{id}` → `{ok}`: disconnects and forgets the connection. |
| `/api/connexions/update` | POST | Per account. `{id, label?, allowed?}` → `{connexio}`: renames the account (not for mailboxes, whose label is the login) or sets what the person authorizes (`read`, `prepare`, `send`; unknown values are dropped). An `act` on a connector needs `send` here and is still confirmed each time. |
| tools `calendar`, `mail` | — | Server tools, read-only, available to the agent and winds: `calendar {action: today|tomorrow|week|range, from?, to?, days?}`; `mail {action: unread|recent|search|read, query?, id?, limit?, days?}` (IMAP EXAMINE + BODY.PEEK; with Gmail, search uses X-GM-RAW). Email bodies are returned marked as untrusted content. |
| `/api/server/powers` | GET/POST | Administrator only. GET → `{enabled, notes, notes_path, os, user, home, tools:[installed programs], tunnels:[{id,name,target,url,status,hostname?,tunnel?}]}`. POST `{enabled?, notes?}` (notes ≤ 64 KB). With `enabled`, the administrator's winds (never other accounts) run bash through the server classifier (internet, ssh and normal sysadmin work allowed; sudo, stopping Gregal, `rm -rf /`, download-to-shell and critical-path writes still denied), may write outside their project except critical paths, may serve folders outside their roots with `app`/`publish`, may use the `tunnel` tool, and read the server notes plus a machine summary in every turn. Only an explicit config `deny` limits them; `ask` does not. |
| tool `tunnel` | — | Server tool (like `app`/`publish`). `start {target, name?, hostname?, tunnel?}`: target is a port, a loopback URL, a managed app name or `gregal`. Without hostname: a quick `trycloudflare.com` link; with hostname: adds the DNS route to the named tunnel (`tunnel`, `GREGAL_CF_TUNNEL` or the last one used) and writes the ingress to `<data>/cloudflared/config.yml`. `list`, `status`, `logs`, `stop {name or hostname}`. Records in `<data>/tunnels.json`; supervised and reopened on boot. `GREGAL_CLOUDFLARED` overrides the binary, `GREGAL_CF_CREDENTIALS` the credentials file. Winds may start tunnels only with server powers. |
| `/api/register` | POST | Public, no session: `{code,name,password}` spends the invitation and creates the account → `{name}`. 401 when the code is invalid, expired or already used; 400 for a bad name or a password under 8 characters; 429 after too many attempts from the same address. |

## Message ids

Every message in a wind thread (`history` rows from `/api/winds/chat`, the wind stream `done`, sessions, rotllanes) and in the Ventet thread (`/api/winds/cap` `history`) carries a stable `id`. New messages get `m-…` when they enter the thread; older stored messages get a deterministic `h-…` derived from role, timestamp and text, so the same message keeps the same id across routes and restarts without a migration. The id is never sent to the model provider. Clients must treat it as optional (older servers send none). See `docs/assistant-contract.ca.md`.

## Personal computer (ordinador)

| Path | Method | Contract |
|---|---|---|
| `/api/ordinador` | GET | The caller's personal computer (package B2, `docs/assistant-contract.ca.md`). → `{kind:"ordinador", id, owner, health, capabilities, controlOwner, leaseExpiry, lastSeenAt, browserMode, power?, usage?, checks:[{name,ok,detail?}]}`. `health` ∈ `starting · running · stopped · unreachable`, `controlOwner` ∈ `agent · user · none` (vocabularies in `internal/web/assistant_contract.go`). **Host mode** (`GREGAL_ORDINADORS` registry: one VM per account that wakes on demand, `internal/ordinador`): `power` comes from the hypervisor command (`running · saved · stopped · starting · unknown`; `saved` = memory saved to disk, the normal state); a saved or stopped VM answers `stopped` at once without contacting it, and a health check never wakes the computer; `usage` = `{onSince, onSeconds, wakes, lastWakeReason}` from the host's usage log; a VM woken less than `wake_timeout_seconds` ago whose agent does not answer yet is `starting`; a running VM whose agent does not answer is `unreachable`; otherwise the computer agent's own checks (browser CDP, profile, files, terminal, noVNC) decide. Every remote call has a 3 s limit. `?id=` of another account's computer → 403 (no state in the body); unknown id or an account without a computer → 404; a registry that fails to load → 503 (never a local guess). **Local mode** (no registry: desktop or single machine): the same checks run on this machine (`browserMode` `attach` = `GREGAL_BROWSER_CDP`, `launched`, `on_demand`); a refused CDP connection → `stopped`; a CDP or noVNC address outside loopback is never used. `controlOwner` is `agent` while an agent task holds a tab, else `none` (`user` + `leaseExpiry` while the person holds the control lease, B3). `lastSeenAt` is the last `running` answer since the server started, or `null`. |
| `/api/ordinador` | POST | Host mode only. `{action:"wake"|"suspend"|"stop"}` (`wake` is logged with reason `user`; `suspend` saves to disk) on the caller's own computer (or `?id=` of it) → 202 with the same body as GET; 400 for another action; 403/404 as GET; 502 when the hypervisor command fails. |
| `/api/ordinador/viewer` | POST | Remote viewer (B3). `{id?, control?, handoff?}` → `{url, expiresAt, id, health, controlOwner, leaseExpiry, viewer, handoff?}`. `url` (`/ordinador/visor/entra?t=…`, relative to the server) carries a one-shot ticket bound to the caller that expires in 60 s; opening it sets an HttpOnly session cookie limited to `/ordinador/visor/` (5 min without heartbeat, 2 h at most) and shows the viewer page (state, take/give back control, noVNC read-only unless you hold control). A saved or stopped computer is woken with reason `viewer` and the answer says `starting` without waiting. `control:true` takes the control lease; `handoff` = the id of the caller's own pending handoff decision, which also takes it. 403 for another account's `id`, 404 without a computer, 503 `{reason:"no_viewer"}` when this server has no viewer (local mode without `GREGAL_ORDINADOR_VISOR`). Nothing under `/ordinador/visor/` works without the session; the cookie never reaches the computer. The viewer page also reads `/ordinador/visor/accions` (SSE of the owner's `computer_action` events from now on, `?after=` to resume), `/ordinador/visor/accions/recents` and `/ordinador/visor/captura/<id>` (the replay, as `/api/ordinador/accions`), and draws the agent's cursor, click halo, typed field and scroll/drag trace over the screen; it stops drawing while the person holds control. |
| `/api/ordinador/live` | GET | Local mode (no remote computer, no noVNC): Gregal's computer is this server's own browser. Returns `{live,mode:"local",url,title,image,usedAt}` with a fresh JPEG of the tab the agent is working in (`image` is a data URL), or `live:false` when no browser is open. Never starts a browser. With a remote computer it answers 409 `reason:"remote"` (use the viewer). Clients poll it about once a second while the computer sheet is open. |
| `/api/ordinador/control` | GET, POST | Control lease (B3). POST `{id?, action:"take"|"release"}`; GET (`?id=`) reads it. → same state as the viewer (`controlOwner` `user` + `leaseExpiry` while the person holds it). The lease lasts 2 min and the open viewer renews it; while the person holds it the agent's browser actions (including screenshots) wait and the computer is not saved for idleness. Answering a `handoff` decision (`/api/winds/answer`) releases it. 400 for another action; 403/404 as above. |
| `/api/ordinador/accions` | GET | Replay of the agent's last actions on the caller's computer (B13). `?run=` (default: the last run that acted) and `?limit=` (default 40, at most 120) → `{run?, actions:[{id, at, run, step?, type, owner, x, y, toX?, toY?, rect?, dir?, target?, text?, masked?, view, shot?, shotUrl?}]}`, oldest first; only the caller's own actions (the owner key of the account, or the single-user principal). `shotUrl` = `/api/ordinador/accions/captura?id=…`. The last 120 actions per account are kept with their screenshots. |
| `/api/ordinador/accions/captura` | GET | `?id=` → the JPEG screenshot of one of the caller's actions, taken just before it ran (viewport only, at most 960 px wide); 404 for another account's id or an unknown one. |

The computer agent (`cmd/gregal-ordinador`, inside each VM) is not part of this API: it listens only on a private address, requires the per-computer bearer token, serves `GET /v1/health` and `POST /v1/exec {owner, session, tool, args, dir}`, accepts only its owner and that owner's sessions, and runs only computer tools (browser, shell, files, office/pdf) inside its files folder. The host's `ordinador.Manager` (`EnsureRunning(ctx, c, reason, poll)`, `Exec`, `Hold`, and `ParkIdle`, which saves an idle computer to disk after `idle_minutes`, default 10) is the integration point for `waiting_computer`.

The agent's browser profile belongs to the owner, not to the task: every session of one account shares one Chrome profile (`<config>/browser/ordinadors/<key>`, or the base `<config>/browser` in single-user mode) with one tab per session; two accounts never share a profile or a Chrome process. With `GREGAL_BROWSER_CDP` each session opens its own tab in the supervised Chrome, and only the account named by `GREGAL_ORDINADOR_OWNER` (or the single-user principal) may attach; without that variable no account of a multi-user server may attach, since one Chrome has one profile. The VM recipe is `deploy/ordinador/README.ca.md`.
