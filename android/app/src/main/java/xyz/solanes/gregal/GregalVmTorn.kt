package xyz.solanes.gregal

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.job
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import android.net.Uri
import androidx.compose.ui.graphics.ImageBitmap
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

internal fun GregalViewModel.beginTurn() {
    stopRequested = false
    synchronized(tokenLock) { tokenBuffer.clear() }
    _live.value = ""
    val now = System.currentTimeMillis()
    val m = ChatMsg("assistant", "", "work", at = now, work = WorkGroup(started = now))
    workId = m.id
    _msgs.value = _msgs.value + m
    setActivity("start", appText("app.work.starting"))
}

internal fun GregalViewModel.updateWork(f: (WorkGroup) -> WorkGroup) {
    val id = workId
    if (id == 0L) return
    val cur = _msgs.value
    val i = cur.indexOfLast { it.id == id }
    if (i < 0) return
    val w = cur[i].work ?: return
    val nw = f(w)
    if (nw !== w) _msgs.value = cur.toMutableList().also { it[i] = cur[i].copy(work = nw) }
}

internal fun GregalViewModel.step(kind: StepKind, label: String, target: String = "", meta: String = "",
                 detail: String = "", state: StepState = StepState.Ok) {
    updateWork { it.add(WorkStep("s${nextMsgId()}", kind, label, target, meta, detail, state)) }
}

internal fun GregalViewModel.setActivity(key: String, text: String, tail: String = "") {
    val a = _activity.value
    _activity.value = if (a != null && a.key == key) a.copy(text = text, tail = tail)
        else Activity(key, text, System.currentTimeMillis(), tail)
}

/**
 * La narració escrita abans d'una eina (o del raonament) és part del
 * treball, no la resposta: va dins el grup com a frase, amb les pastilles
 * de les crides que la segueixen, com a la web. No desapareix de la vista
 * perquè el grup és obert mentre el torn treballa (WorkGroupCard).
 */
private fun GregalViewModel.narrationToWork() {
    flushTokens()
    val live = _live.value.trim()
    _live.value = ""
    if (live.isNotEmpty()) step(StepKind.Note, oneLine(live, 140), detail = live)
    // El proper text serà un missatge nou, no continuació del que ja s'ha vist.
    answerId = 0L
}

/** Primer el missatge i després es buida el directe: mai cap fotograma sense cap dels dos. */
private fun GregalViewModel.settleLive(text: String): ChatMsg {
    val m = ChatMsg("assistant", text, id = _liveId.value)
    push(m)
    _live.value = ""
    _liveId.value = nextMsgId()
    return m
}

internal fun GregalViewModel.endTurn(failed: Boolean) {
    flushTokens()
    val live = _live.value.trim()
    if (live.isNotEmpty()) settleLive(live) else _live.value = ""
    val id = workId
    workId = 0L
    if (id != 0L) {
        val cur = _msgs.value
        val i = cur.indexOfLast { it.id == id }
        if (i >= 0) {
            val w = cur[i].work
            _msgs.value = if (w == null || w.steps.isEmpty()) cur.filterIndexed { k, _ -> k != i }
            else cur.toMutableList().also { it[i] = cur[i].copy(work = w.close(System.currentTimeMillis(), failed, stopped = stopRequested)) }
        }
    }
    _activity.value = null
}

private fun GregalViewModel.appendLive(tok: String) {
    if (tok.isEmpty()) return
    synchronized(tokenLock) {
        tokenBuffer.append(tok)
        if (tokenFlush?.isActive != true) {
            // ~16 fps: prou fluid i sense refer el markdown a cada token.
            tokenFlush = viewModelScope.launch {
                delay(60)
                flushTokens()
            }
        }
    }
}

private fun GregalViewModel.flushTokens() {
    val text = synchronized(tokenLock) {
        val out = tokenBuffer.toString()
        tokenBuffer.clear()
        out
    }
    if (text.isNotEmpty()) {
        _live.value = _live.value + text
        if (_activity.value?.key != "write") setActivity("write", appText("app.work.writing"))
    }
}

internal fun GregalViewModel.onSse(ev: SseEvent) {
    val o = try { JSONObject(ev.data) } catch (_: Exception) { JSONObject() }
    onEvent(ev.name, o)
}

internal fun GregalViewModel.showError(raw: String) {
    if (turnErrorShown) return
    turnErrorShown = true
    push(ChatMsg("assistant", friendlyError(raw.removePrefix("⚠️").trim()
        .ifEmpty { appText("app.status.requestFailed") }, _idioma.value), "error"))
}

/**
 * Un sol renderer per a la via SSE i la durable. Els events que no
 * coneix s'ignoren: abans sortien com a files de JSON cru.
 */
internal fun GregalViewModel.onEvent(kind: String, o: JSONObject, text: String = "") {
    val lang = _idioma.value
    fun f(k: String) = o.optString(k)
    if (kind != "token") flushTokens()
    when (kind) {
        "token" -> appendLive(f("text").ifEmpty { text })
        "assistant", "text" -> {
            val t = f("text").ifEmpty { text }
            if (t.isNotBlank()) answerId = settleLive(t).id else _live.value = ""
        }
        "thinking", "thought", "reasoning" -> {
            narrationToWork()
            val t = f("text").ifEmpty { f("content") }.ifEmpty { text.removePrefix("💭").trim() }
            // Si el raonament és el mateix text que la narració, no el repeteixis.
            val dup = msgs.value.lastOrNull { it.id == workId }?.work?.steps?.lastOrNull()
                ?.let { it.kind == StepKind.Note && it.detail.trim() == t.trim() } == true
            if (t.isNotBlank() && !dup) step(StepKind.Think, appText("app.work.thought"), oneLine(t, 140), detail = t)
        }
        "tool_call" -> {
            narrationToWork()
            val name = f("name").ifEmpty { text.removePrefix("🔧").trim() }
            // La llista de tasques no és cap eina que hagis de veure: abans
            // en quedava una pastilla «Actualitza el pla» a la targeta.
            if (name == "todowrite" || name == "todoread") return
            val args = o.opt("args")?.toString().orEmpty()
            val sum = summarizeTool(name, args, lang)
            val id = f("id").ifEmpty { "c${nextMsgId()}" }
            updateWork { it.add(WorkStep(id, StepKind.Tool, sum.label, sum.target, sum.meta, "", StepState.Running, name, exploreTool(name, args), args)) }
            if (name == "preview") previewArgs[id] = args
            setActivity("tool:$id", sum.label + if (sum.target.isNotEmpty()) " · " + oneLine(sum.target, 48) else "")
        }
        "visual_checkpoint" -> updateWork { it.withPreview(f("visual_kind"), f("visual")) }
        "tool_result" -> {
            val out = f("output").ifEmpty { text.substringAfter(": ", "") }
            // La llista de tasques va a la targeta de feina, no com a pas.
            if (f("name") == "todowrite" || f("name") == "todoread") {
                val todos = parseTodos(out)
                if (todos.isNotEmpty()) updateWork { it.copy(todos = todos) }
                return
            }
            updateWork {
                it.finishTool(f("id"), f("name"), out, toolOutputFailed(out))
                    .withPreview(f("visual_kind"), f("visual"), f("visual_second"),
                        if (f("name") == "local_art") f("visual_asset") else "")
            }
            if (f("name") == "preview") {
                val args = previewArgs.remove(f("id"))
                if (!toolOutputFailed(out)) (parsePreviewRequest(out) ?: parsePreviewRequest(args))?.let {
                    _preview.value = it
                    _previewOpen.value = true
                }
            }
            setActivity("model", appText("app.work.thinking"))
        }
        "blocked" -> {
            val r = f("reason").ifEmpty { text.removePrefix("⛔️").trim() }
            updateWork { it.finishTool(f("id"), "", r, true) }
            step(StepKind.Blocked, appText("app.work.blocked"), oneLine(r, 140), detail = r, state = StepState.Failed)
        }
        "review" -> {
            val d = f("decision")
            step(StepKind.Review, appText("app.work.review"), listOf(d, f("name")).filter { it.isNotEmpty() }.joinToString(" · "),
                "", f("reason"), if (d == "deny" || d == "block" || d == "reject") StepState.Failed else StepState.Ok)
        }
        "delegate" -> {
            val st = f("status").lowercase()
            val state = when {
                "fail" in st || "error" in st -> StepState.Failed
                st in setOf("done", "completed", "ok", "finished", "success") -> StepState.Ok
                else -> StepState.Running
            }
            val agent = f("agent").ifEmpty { "subagent" }
            val meta = if (o.optInt("max_steps") > 0) "${o.optInt("step")}/${o.optInt("max_steps")}" else f("tool")
            val task = f("task").lineSequence().firstOrNull { it.isNotBlank() }.orEmpty()
            updateWork { it.upsert(WorkStep("d" + f("id").ifEmpty { agent }, StepKind.Delegate,
                appText("app.work.subagent", agent), oneLine(task, 110), meta,
                f("output").ifEmpty { f("message") }.take(4000), state)) }
            if (state == StepState.Running) setActivity("delegate:$agent", appText("app.work.subagent", agent) + "…")
        }
        "progress" -> {
            val p = mutableMapOf<String, String>()
            o.keys().forEach { k -> p[k] = o.optString(k) }
            val (k, t, tail) = progressLine(p, lang)
            // Mentre corre una eina concreta, la seva línia és més útil.
            if (!(k.startsWith("tools") && _activity.value?.key?.startsWith("tool:") == true)) setActivity(k, t, tail)
        }
        "status", "route" -> f("message").ifEmpty { text }.takeIf { it.isNotBlank() }?.let { _statusLine.value = it }
        "fallback" -> step(StepKind.Warn, appText("app.chat.fallback", f("model")))
        "verify_start" -> setActivity("verify", appText("app.chat.verifyStart", f("cmd")))
        "verify" -> {
            val v = f("verdict").ifEmpty { text.removePrefix("✅").trim() }
            step(StepKind.Review, appText("app.work.verify"), oneLine(v, 120), detail = f("detail"),
                state = if (v.contains("fail", true)) StepState.Failed else StepState.Ok)
        }
        "compact" -> step(StepKind.Info, appText("app.chat.compacted"))
        "budget" -> step(StepKind.Warn, f("message").ifEmpty { text })
        "steps_exhausted" -> {
            val info = if (o.has("max") || text.isBlank()) o else runCatching { JSONObject(text) }.getOrDefault(o)
            push(ChatMsg("assistant", partialTurnText(lang, info.optString("reason"), info.optInt("steps"),
                info.optInt("max"), info.optInt("tools", -1)), "partial"))
        }
        "tool_text" -> step(StepKind.Info, f("message").ifBlank { appText("app.chat.toolTextFallback") })
        "escalate", "gated" -> step(StepKind.Info, oneLine(f("message").ifBlank { f("reason") }.ifBlank { text }, 140))
        "autonomous_checkpoint" -> {
            val checks = o.optJSONArray("checks")?.let { a -> (0 until a.length()).mapNotNull { a.optJSONObject(it) } }.orEmpty()
            step(StepKind.Info, appText("app.work.checkpoint", o.optInt("number")),
                oneLine(checks.joinToString(" · ") { (if (it.optInt("code", 1) == 0) "✓ " else "✗ ") + it.optString("command") }, 120), detail = f("review"),
                state = if (checks.any { it.optInt("code", 1) != 0 }) StepState.Failed else StepState.Ok)
        }
        "bet" -> step(StepKind.Info, appText("app.work.bet"), oneLine(f("command"), 100),
            f("p").takeIf { it.isNotEmpty() }?.let { "p=$it" }.orEmpty(),
            state = if (o.has("passed") && !o.optBoolean("passed")) StepState.Failed else StepState.Ok)
        // Una targeta per document: les edicions següents ja es veuen a la pantalla.
        "doc_changed" -> DocsJson.changed(o.toString())?.let { d ->
            if (_msgs.value.none { it.doc?.id == d.id }) push(ChatMsg("assistant", d.title, "doc", doc = d))
            docsChanged()
        }
        "goal" -> push(ChatMsg("assistant", "◆ ${f("title")} (${f("id")})", "goal"))
        // El mode objectiu desa la tasca al backlog: el número queda al fil.
        "backlog_item" -> o.optJSONObject("item")?.let { it ->
            push(ChatMsg("assistant", "◆ Backlog #${it.optInt("id")} · ${it.optString("title")} (${it.optString("status")})", "goal"))
        }
        "approve_request" -> {
            noteConversation(f("conversation"))
            _approve.value = ApproveReq(f("key"), f("call_id"), f("name"), o.opt("args")?.toString().orEmpty(),
                canRemember = ApproveLogic.canRemember(if (o.has("auto_approve_allowed")) o.optBoolean("auto_approve_allowed") else null,
                    o.optBoolean("forced")),
                reason = f("reason"))
            setActivity("approve", appText("app.work.waitApprove"))
            GregalNotifications.needsYou(appContext, target = codiTarget())
        }
        "question_request" -> {
            noteConversation(f("conversation"))
            _question.value = QuestionReq(f("key"), f("call_id"), f("query"), parseQuestionOptions(o.optJSONArray("options")?.toString()))
            setActivity("question", appText("app.work.waitAnswer"))
            GregalNotifications.needsYou(appContext, target = codiTarget())
        }
        // Contestada aquí o en un altre dispositiu: el diàleg i l'avís se'n van.
        // L'avís, també si el diàleg ja no hi era (contestada aquí mateix) o si
        // ha caducat; i es queda si encara hi ha una altra cosa per contestar.
        "approve_resolved" -> {
            if (_approve.value?.key == f("key")) _approve.value = null
            needsYouSettled()
        }
        "question_resolved" -> {
            if (_question.value?.key == f("key")) _question.value = null
            needsYouSettled()
        }
        "done" -> noteConversation(f("conversation"))
        "question_timeout" -> { _question.value = null; needsYouSettled(); step(StepKind.Warn, appText("app.chat.questionTimeout")) }
        "approve_timeout" -> { _approve.value = null; needsYouSettled(); step(StepKind.Warn, appText("app.chat.approvalTimeoutDenied")) }
        // Aturar és una acció teva, no un error: el «torn aturat per
        // l'usuari» del servidor sortia en vermell sota «Torn cancel·lat».
        "error" -> if (!stopRequested) showError(f("message").ifEmpty { text })
        "run_failed" -> showError(text.ifEmpty { f("error") })
        "run_queued" -> setActivity("queued", appText("app.chat.runQueued"))
        "run_started" -> setActivity("start", appText("app.work.starting"))
        "run_cancelled" -> step(StepKind.Warn, appText("app.chat.cancelled"))
        // Missatges escrits mentre treballava (POST /api/steer).
        "steer" -> { steerDelivered(f("text").ifEmpty { text }); setActivity("model", appText("app.steer.applying")) }
        "steer_restart" -> { synchronized(tokenLock) { tokenBuffer.clear() }; _live.value = "" }
        "steer_unread" -> {
            val raw = text.ifEmpty { o.toString() }
            val arr = try { JSONObject(raw).optJSONArray("texts") } catch (_: Exception) { null } ?: o.optJSONArray("texts")
            if (arr != null) for (i in 0 until arr.length()) afterTurn += arr.optString(i)
        }
        else -> {} // done, run_completed, usage, lane, handoff…: res a pintar
    }
}

internal fun GregalViewModel.push(m: ChatMsg) {
    val stamped = if (m.at == 0L) m.copy(at = System.currentTimeMillis()) else m
    _msgs.value = _msgs.value + stamped
}

internal fun GregalViewModel.queueAfterBusy(text: String, alreadyShown: Boolean = false, persistent: Boolean = false) {
    queuedTasks.addLast(GregalViewModel.QueuedTurn(text, persistent))
    _queued.value = true
    if (!alreadyShown) push(ChatMsg("user", text))
    push(ChatMsg("assistant", appText("app.chat.queuedNotice"), "activity"))
    waitUntilFree()
}

/** Espera que l'agent quedi lliure (sondeja l'estat cada 3 s). */
fun GregalViewModel.waitUntilFree() {
    if (waiter?.isActive == true) return
    waiter = viewModelScope.launch {
        repeat(100) {
            delay(3000)
            try {
                _state.value = withContext(Dispatchers.IO) { _conn.value.api().getState() }
            } catch (_: Exception) { }
            if (!_state.value.agentBusy && !_sending.value) {
                val pending = queuedTasks.removeFirstOrNull()
                _queued.value = queuedTasks.isNotEmpty()
                if (pending == null) return@launch
                push(ChatMsg("assistant", appText("app.chat.continueQueued"), "activity"))
                runTurn(pending.text, emptyList(), persistent = pending.persistent)
                if (queuedTasks.isEmpty()) return@launch
            }
        }
        if (queuedTasks.isNotEmpty()) notify(appText("app.chat.busyTimeout"))
    }
}

/**
 * Submit + consum d'events durables. Un sol GET per volta; el torn acaba
 * amb l'event terminal del registre (i, si cal, confirmant /runs/{id}).
 * Els talls de xarxa curts no fan fallar el torn: es reintenta amb espera.
 */
internal suspend fun GregalViewModel.runV2Turn(text: String, mode: String, images: List<String>, persistent: Boolean): Boolean {
    val api = _conn.value.api()
    val run = submitRetrying(api, text, mode, images, persistent)
    turnAccepted = true
    if (run.id <= 0L) throw ApiException("no run returned by the server")
    // El registre és de tota la sessió: el que hi havia abans no és d'aquest torn.
    if (run.cursor > eventCursor) eventCursor = run.cursor
    return followRun(api, run)
}

/**
 * Envia el torn i, si un tall de xarxa el talla, el torna a enviar amb la
 * mateixa clau: el servidor no el duplica. Abans un sol tall (una connexió
 * reaprofitada que el túnel ja havia tancat) deia «no s'ha enviat» amb el
 * servidor funcionant.
 */
private suspend fun GregalViewModel.submitRetrying(api: GregalApi, text: String, mode: String, images: List<String>, persistent: Boolean): RunV2 {
    val key = UUID.randomUUID().toString()
    var tries = 0
    while (true) {
        try {
            return withContext(Dispatchers.IO) { api.submitRun(text, mode, images, key, persistent) }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (!retrySubmit(e, ++tries)) throw e
            setActivity("net", appText("app.work.reconnecting"))
            delay(700L * tries)
        }
    }
}

/**
 * Segueix un torn pel registre durable fins que acaba. Serveix per als
 * torns nous i per enganxar-se a un que ja corria en obrir l'app.
 */
internal suspend fun GregalViewModel.followRun(api0: GregalApi, run: RunV2, replay: List<DurableEvent> = emptyList()): Boolean {
    var api = api0
    val clock = RunClock(run)
    var missing = 0
    activeRunId = run.id
    updateWork { it.copy(runId = run.id) }
    var final = ""
    var runError = ""
    fun accept(ev: DurableEvent, batch: List<DurableEvent>? = null) {
        if (ev.runId != run.id) return
        clock.observe(ev)
        if (batch != null) receiveDurable(ev, batch)
        when (ev.kind) {
            "run_completed" -> final = "completed"
            "run_failed" -> { final = "failed"; runError = ev.text }
            "run_cancelled" -> final = "cancelled"
        }
    }
    var errors = 0
    var lastCheck = System.currentTimeMillis()
    try {
        // Reconnecting may have consumed the terminal event already. Recover
        // timing from the full turn, without painting any messages twice.
        replay.forEach { accept(it) }
        while (final.isEmpty()) {
            val page = try {
                withContext(Dispatchers.IO) { api.getEvents(eventCursor, 200, sessioApp) }.also { errors = 0 }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                // En segon pla Android talla la xarxa: el torn segueix al
                // servidor, així que s'espera sense gastar els reintents.
                // En local, en canvi, vol dir que el backend ha caigut.
                val waiting = !AppVisibility.foreground && !_conn.value.local && isUnreachable(e)
                if (!waiting && ++errors > 30) {
                    // Sense xarxa el torn no ha fallat: en tornar a primer
                    // pla s'hi torna a enganxar, sense bombolla d'error.
                    if (isUnreachable(e) && !_conn.value.local) return false
                    throw e
                }
                setActivity("net", appText("app.work.reconnecting"))
                delay(if (waiting) 5000L else minOf(5000L, 400L * errors))
                // En local, si el backend ha caigut es torna a engegar
                // (potser en un altre port): segueix pel nou.
                if (_conn.value.local && errors % 3 == 0) {
                    try { ensureLocal(); api = _conn.value.api() } catch (_: Exception) {}
                }
                continue
            }
            if (page.next > eventCursor) eventCursor = page.next
            page.events.forEach { accept(it, page.events) }
            if (final.isNotEmpty()) break
            val now = System.currentTimeMillis()
            if (page.events.isEmpty() && now - lastCheck > 4000) {
                lastCheck = now
                val cur = try {
                    withContext(Dispatchers.IO) { api.getRun(run.id) }.also { missing = 0 }
                } catch (e: CancellationException) { throw e } catch (e: Exception) {
                    // Un servidor reiniciat ja no coneix el torn i, si és
                    // antic, tampoc el tanca al registre: sense això
                    // s'esperava el final per sempre.
                    if ((e.message ?: "").contains("HTTP 404") && ++missing >= 2) {
                        final = "failed"
                        runError = appText("app.chat.runLost")
                    }
                    null
                }
                if (final.isNotEmpty()) break
                if (cur != null && cur.state in setOf("completed", "failed", "cancelled")) {
                    // Buida el que s'hagi escrit just abans de tancar.
                    val tail = try {
                        withContext(Dispatchers.IO) { api.getEvents(eventCursor, 200, sessioApp) }
                    } catch (e: CancellationException) { throw e } catch (e: Exception) {
                        // Sense xarxa: la volta següent ho torna a provar.
                        if (!isUnreachable(e)) throw e
                        continue
                    }
                    if (tail.next > eventCursor) eventCursor = tail.next
                    tail.events.forEach { accept(it, tail.events) }
                    clock.snapshot(cur)
                    if (final.isEmpty()) {
                        final = cur.state
                        runError = cur.error
                    }
                }
            }
            if (final.isEmpty()) delay(if (page.events.size >= 200) 0L else if (page.events.isEmpty()) 450L else 150L)
        }
        return when (final) {
            "failed" -> { showError(runError.ifBlank { appText("app.chat.turnFailed") }); false }
            "cancelled" -> false
            else -> true
        }
    } finally {
        updateWork { clock.applyTo(it) }
        if (activeRunId == run.id) activeRunId = null
    }
}

/** Traducció del registre durable al mateix renderer de la via SSE. */
internal fun GregalViewModel.receiveDurable(ev: DurableEvent, batch: List<DurableEvent> = emptyList()) {
    when (ev.kind) {
        "approve_request", "question_request" -> {
            // Never send a new phone notification for a prompt already resolved
            // in the same replay. The clock still observes both ends of the wait.
            val o = durablePayload(ev)
            if (batch.any { ev.wasSettledBy(it, o) }) return
            if (o != null) onEvent(ev.kind, o)
            else push(ChatMsg("assistant", appText(if (ev.kind == "approve_request") "app.chat.approvalNoPayload" else "app.chat.questionNoPayload"), "error"))
        }
        else -> {
            val o = if (ev.payload.isNotBlank()) try { JSONObject(ev.payload) } catch (_: Exception) { JSONObject() } else JSONObject()
            onEvent(ev.kind, o, ev.text)
        }
    }
}

private fun DurableEvent.wasSettledBy(next: DurableEvent, prompt: JSONObject?): Boolean {
    if (next.runId != runId || next.id <= id) return false
    when (next.kind) {
        "run_completed", "run_failed", "run_cancelled" -> return true
        "approve_resolved", "approve_timeout", "question_resolved", "question_timeout" -> {
            if (next.kind.substringBefore('_') != kind.substringBefore('_')) return false
            val reply = runCatching { JSONObject(next.payload) }.getOrNull()
            for (field in listOf("key", "call_id")) {
                val key = prompt?.optString(field).orEmpty()
                val other = reply?.optString(field).orEmpty()
                if (key.isNotEmpty() && other.isNotEmpty()) return key == other
            }
            return true // Older servers omit the ID on timeout and ask one question at a time.
        }
        else -> return false
    }
}

/** Payload estructurat d'un event interactiu, amb tolerància a wrappers. */
private fun GregalViewModel.durablePayload(ev: DurableEvent): JSONObject? {
    if (ev.payload.isBlank()) return null
    var o = try { JSONObject(ev.payload) } catch (_: Exception) { return null }
    repeat(3) {
        val nested = listOf("payload", "interaction", "data")
            .firstNotNullOfOrNull { key -> o.optJSONObject(key) }
        if (nested == null) return@repeat
        o = nested
    }
    return o.takeIf { it.optString("key").isNotBlank() }
}

/** Atura el torn actual; usa l'ID v2 quan està disponible. */
fun GregalViewModel.cancelCurrent() {
    stopRequested = true
    setActivity("cancel", appText("app.work.stopping"))
    viewModelScope.launch {
        try {
            val id = activeRunId
            withContext(Dispatchers.IO) {
                if (_v2Runs.value && id != null) _conn.value.api().cancelRun(id)
                else _conn.value.api().cancelLegacy()
            }
        } catch (e: Exception) { notify(appText("app.status.cancel", e.message.orEmpty())) }
    }
}

/** Darrera resposta d'assistent en text (per a l'extracte de l'avís). */
internal fun GregalViewModel.lastAssistantText(): String =
    _msgs.value.lastOrNull { it.role == "assistant" && it.kind == "text" }?.text.orEmpty()

internal fun GregalViewModel.connectionMessage(e: Exception): String = when {
    isUnauthorized(e.message) -> appText("app.status.connectionBadToken")
    (e.message ?: "").contains("failed to connect", true) ||
        (e.message ?: "").contains("timed out", true) ->
        appText("app.status.connectionOffline")
    else -> appText("app.status.connectionFailed")
}

internal fun GregalViewModel.requestMessage(e: Exception): String {
    val m = e.message.orEmpty()
    return when {
        isUnauthorized(m) -> appText("app.status.requestBadToken")
        m.contains("failed to connect", true) || m.contains("unreachable", true) || neverSent(e) -> appText("app.status.requestConnection")
        // Tallat després de sortir del mòbil: potser ha arribat. «No s'ha enviat» seria fals.
        isUnreachable(e) -> appText("app.status.requestCut")
        m.isNotBlank() -> friendlyError(m, _idioma.value)
        else -> appText("app.status.requestFailed")
    }
}

fun GregalViewModel.answerApprove(ok: Boolean, remember: Boolean = false) {
    val a = _approve.value ?: return
    _approve.value = null
    // Acceptar no deixa cap «permès» al fil: l'acció ja es veu pel resultat.
    // El «no» sí que es deixa dit, perquè explica per què no s'ha fet res.
    if (!ok) {
        val label = appText("app.chat.approvalDenied", a.name)
        if (workId != 0L) step(StepKind.Info, label, state = StepState.Failed)
        else push(ChatMsg("assistant", label, "activity"))
    }
    setActivity("model", appText("app.work.thinking"))
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) {
                _conn.value.api().post("/api/approve",
                    JSONObject().put("key", a.key).put("approve", ok).put("remember", remember))
            }
        } catch (e: Exception) {
            push(ChatMsg("assistant", appText("app.chat.approvalError", e.message.orEmpty()), "error"))
        }
    }
}

// --- sessions ---

/** [quiet]: la portada de Codi les carrega de passada i, sense xarxa, no ha d'omplir-se d'avisos. */
fun GregalViewModel.loadSessions(quiet: Boolean = false) {
    val source = _conn.value
    val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val api = source.api()
            val (sessions, active) = loadingOf("sessions") {
                withContext(Dispatchers.IO) { api.getSessions() to api.getActive() }
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _sessions.value = sessions
            _active.value = active
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (!quiet && isCompanionOrigin(source, epoch)) notify(appText("app.status.sessionsLoad", e.message.orEmpty()))
        }
    }
}

/** Actualitza només la sessió que ocupa el worker, sense tocar el xat local. */
fun GregalViewModel.loadActive() {
    viewModelScope.launch {
        try {
            _active.value = withContext(Dispatchers.IO) { _conn.value.api().getActive() }
        } catch (_: Exception) { /* una actualització visual no ha d'omplir el xat d'errors */ }
    }
}

/**
 * En local, recorda en quina conversa érem. Si el sistema mata l'app,
 * el backend mor amb ella (línia de vida) i el nou arrenca amb una
 * conversa buida: sense això, reobrir l'app semblava haver-ho perdut tot.
 */
internal fun GregalViewModel.rememberLocalSession() {
    if (!_conn.value.local) return
    viewModelScope.launch {
        val cur = try {
            withContext(Dispatchers.IO) { _conn.value.api().getSessions() }.firstOrNull { it.current }
        } catch (_: Exception) { null } ?: return@launch
        prefsStore.localSession = cur.name
    }
}

/** Després d'un reinici del backend local, torna a la conversa d'abans. */
internal fun GregalViewModel.restoreLocalSession() {
    if (!_conn.value.local || _msgs.value.isNotEmpty() || _sending.value) return
    val name = prefsStore.localSession
    if (name.isBlank()) return
    viewModelScope.launch {
        val known = try {
            withContext(Dispatchers.IO) { _conn.value.api().getSessions() }
        } catch (_: Exception) { return@launch }
        if (known.any { it.current && it.name == name }) return@launch
        if (known.none { it.name == name }) { prefsStore.localSession = ""; return@launch }
        // La pantalla ja l'ha triada la connexió (pot ser l'execució
        // d'una notificació de job): només es recupera la conversa.
        resumeSession(name, navigate = false)
    }
}

private fun GregalViewModel.noteConversation(name: String) { if (name.isNotBlank()) codiConversa = name }

/** «code:<nom>» per als avisos, o buit si encara no se sap. */
internal fun GregalViewModel.codiTarget(): String = codiConversa.takeIf { it.isNotBlank() }?.let { "code:$it" }
    ?: _codeChat.value.takeIf { it.startsWith("code:") && !it.startsWith("code:new") }.orEmpty()

/** Atura el torn en curs i espera el temps just perquè el servidor quedi lliure. */
private suspend fun GregalViewModel.stopBeforeNewConversation(): Boolean {
    if (!_sending.value && !_state.value.agentBusy) return true
    cancelCurrent()
    var waited = 0
    while ((_sending.value || _state.value.agentBusy) && waited < 15_000) {
        delay(150)
        waited += 150
        if (waited % 1_000 == 0) {
            try { _state.value = withContext(Dispatchers.IO) { _conn.value.api().getState() } } catch (_: Exception) { }
        }
    }
    return !_sending.value && !_state.value.agentBusy
}

/** Una conversa nova de Codi al projecte obert; l'anterior ja és desada. */
internal fun GregalViewModel.newCodeChat(clearDraft: Boolean = false, then: () -> Unit) {
    viewModelScope.launch {
        try {
            if (!stopBeforeNewConversation()) {
                notify(appText("app.chat.busyTimeout"))
                return@launch
            }
            withContext(Dispatchers.IO) { _conn.value.api().post("/api/new", JSONObject()) }
            _msgs.value = emptyList()
            _codeChat.value = "code:new${nextMsgId()}"
            codiConversa = ""
            if (clearDraft) {
                saveDraft("")
                _pendingImgs.value = emptyList()
            }
            refresh()
            go(Screen.Chat)
            then()
        } catch (e: Exception) { notify(appText("app.status.sessionNew", e.message.orEmpty())) }
    }
}

fun GregalViewModel.resumeSession(name: String, navigate: Boolean = true) {
    if (_conn.value.local) prefsStore.localSession = name
    viewModelScope.launch {
        try {
            val o = withContext(Dispatchers.IO) {
                _conn.value.api().post("/api/resume", JSONObject().put("name", name))
            }
            val tr = o.optJSONArray("transcript")
            val serverMsgs = o.optInt("msgs", -1)
            val list = mutableListOf<ChatMsg>()
            if (tr != null) for (i in 0 until tr.length()) {
                val m = tr.getJSONObject(i)
                val role = m.optString("role")
                val text = transcriptText(m.toString())
                if ((role == "user" || role == "assistant") && text.isNotBlank()) {
                    list += ChatMsg(if (role == "user") "user" else "assistant", text)
                }
            }
            _msgs.value = list
            _codeChat.value = "code:$name"
            codiConversa = name
            if (list.isEmpty() && serverMsgs > 0) {
                notify(appText("app.status.sessionHidden", serverMsgs))
            }
            refresh()
            if (navigate) go(Screen.Chat)
        } catch (e: Exception) { notify(appText("app.status.sessionResume", e.message.orEmpty())) }
    }
}

// --- rewind: desfés canvis de l'agent (paritat amb el web) ---

fun GregalViewModel.obreGithub() { _ghObert.value = true }

fun GregalViewModel.tancaGithub() { _ghObert.value = false }

fun GregalViewModel.closeRewind() { _showRewind.value = false }

fun GregalViewModel.rewindAll() {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().postRewind() }
            _showRewind.value = false
            notify(appText("app.status.rewindAllDone"))
            refresh()
        } catch (e: Exception) { notify(appText("app.status.rewind", e.message.orEmpty())) }
    }
}

fun GregalViewModel.rewindTo(seq: Int) {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().postRewindTo(seq) }
            _showRewind.value = false
            notify(appText("app.status.rewindToDone", seq))
            refresh()
        } catch (e: Exception) { notify(appText("app.status.rewind", e.message.orEmpty())) }
    }
}

// --- controls: mode, model ---

/**
 * Canvia el mode. «act» torna a l'últim mode d'Actua amb el seu permís
 * (el servidor el recorda); la resta són ids interns (chat, plan, goal…).
 */
fun GregalViewModel.setMode(mode: String) {
    // Optimista: el composer canvia a l'instant; refresh() ho confirma.
    val cur = _state.value
    val optimistic = when {
        mode != "act" -> mode
        uiModeOf(cur.mode) == "act" -> cur.mode
        cur.access == "full" -> "autonomous"
        else -> "code"
    }
    _state.value = cur.copy(mode = optimistic)
    simplePost("/api/mode", JSONObject().put("mode", mode))
}

/** Permís d'Actua (com la web i el TUI): ask, edits o full. Hi passa. */
fun GregalViewModel.setAccess(access: String) {
    val cur = _state.value
    val mode = if (access == "full") "autonomous" else if (cur.mode == "debug") "debug" else "code"
    _state.value = cur.copy(access = access, mode = mode, permissive = access == "full")
    simplePost("/api/access", JSONObject().put("access", access))
    if (access == "full") checkAutonomyModel()
}

fun GregalViewModel.checkAutonomyModel() {
    val c = _conn.value
    viewModelScope.launch {
        val tria = runCatching { withContext(Dispatchers.IO) { c.api().unlimitedSuggestion() } }.getOrNull()
        if (_conn.value == c) _autonomyHint.value = tria
    }
}

fun GregalViewModel.acceptAutonomyHint() {
    val m = _autonomyHint.value ?: return
    _autonomyHint.value = null
    setModel(m)
}

fun GregalViewModel.dismissAutonomyHint() { _autonomyHint.value = null }

/**
 * El menú de permisos de Codi (com la web): «Només lectura» passa a mode
 * chat; un altre permís des de només lectura passa primer a act i després
 * desa el permís, en ordre.
 */
fun GregalViewModel.pickPermission(pick: String) {
    val steps = permSteps(_state.value.mode, pick)
    if (steps.none { it.first == "access" }) { setMode("chat"); return }
    val cur = _state.value
    val mode = if (pick == "full") "autonomous" else if (cur.mode == "debug") "debug" else "code"
    _state.value = cur.copy(access = pick, mode = mode, permissive = pick == "full")
    if (pick == "full") checkAutonomyModel()
    val c = _conn.value
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) {
                val api = c.api()
                steps.forEach { (k, v) -> api.post(if (k == "mode") "/api/mode" else "/api/access", JSONObject().put(k, v)) }
            }
            refresh()
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            notify(appText("app.status.error", e.message.orEmpty()))
        }
    }
}

/** Revisor de permisos (Preferències): no toca el permís d'Actua. */
fun GregalViewModel.setReviewer(on: Boolean) {
    val cur = _state.value
    _state.value = cur.copy(autoReview = on)
    simplePost("/api/permissive", JSONObject().put("on", cur.permissive && !on).put("review", on))
}

/** Envia segons el composer: a Planifica, primer el pla.
 *  Si l'agent ja treballa, el missatge li arriba ara (steer). */
fun GregalViewModel.submit(text: String, interrupt: Boolean = false, persistent: Boolean = false) {
    when {
        // Amb l'agent treballant, escriure posa el missatge a la cua (com a la web amb
        // Alt+Enter); toca'l o prem «Ara» per dir-li ja (steer). Mantenir premut interromp.
        _sending.value && interrupt && workId != 0L -> steer(text, true)
        _sending.value -> enqueue(text, persistent)
        _state.value.mode == "plan" -> requestPlan(text)
        else -> send(text, persistent = persistent)
    }
}

/**
 * Missatge per al torn en curs (com els altres agents de codi): entra al
 * següent punt segur i el model el té en compte; amb interrupt, talla la
 * crida al model que estigui fent. Si el torn acabava just ara, s'envia
 * com un missatge nou en acabar.
 */
fun GregalViewModel.steer(text: String, interrupt: Boolean = false) {
    val t = text.trim()
    if (t.isEmpty()) return
    updateWork { it.add(WorkStep("u${nextMsgId()}", StepKind.User,
        appText(if (interrupt) "app.steer.tagInterrupt" else "app.steer.tag"), oneLine(t, 200),
        appText("app.steer.pending"), t, StepState.Running)) }
    setActivity("steer", appText("app.steer.applying"))
    viewModelScope.launch {
        val ok = try {
            withContext(Dispatchers.IO) { _conn.value.api().steer(t, interrupt) }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            notify(requestMessage(e)); null
        }
        if (ok == false) afterTurn += t
    }
}

fun GregalViewModel.enqueue(text: String, persistent: Boolean = false) {
    val t = text.trim()
    if (t.isEmpty()) return
    _queue.value = _queue.value + GregalViewModel.QueuedTurn(t, persistent)
}

fun GregalViewModel.removeQueued(index: Int) {
    _queue.value = _queue.value.filterIndexed { i, _ -> i != index }
}

/** «Ara»: el missatge de la cua passa a ser un steer del torn en curs. */
fun GregalViewModel.steerQueued(index: Int) {
    val t = _queue.value.getOrNull(index)?.text ?: return
    if (!_sending.value || workId == 0L) return // sense torn viu es queda a la cua
    removeQueued(index)
    steer(t, false)
}

private fun GregalViewModel.steerDelivered(text: String) {
    updateWork { w ->
        val i = w.steps.indexOfLast { it.kind == StepKind.User && it.state == StepState.Running && it.detail == text }
        if (i < 0) w.add(WorkStep("u${nextMsgId()}", StepKind.User, appText("app.steer.tag"), oneLine(text, 200), appText("app.steer.read"), text, StepState.Ok))
        else w.copy(steps = w.steps.toMutableList().also { it[i] = it[i].copy(state = StepState.Ok, meta = appText("app.steer.read")) })
    }
}

/** Revisor automàtic on/off (la web: auto/manual; aquí interruptor). */
fun GregalViewModel.setVerify(auto: Boolean) = simplePost("/api/verify", JSONObject().put("mode", if (auto) "auto" else "manual"))

/** Esborra una conversa i refresca la llista. */
fun GregalViewModel.deleteSession(name: String) {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().deleteSession(name) }
            loadSessions()
        } catch (e: Exception) {
            notify(appText("app.status.sessionDelete", e.message.orEmpty()))
        }
    }
}

// ---- Grafs: llista, detall, execució SSE i esborrat. ----
