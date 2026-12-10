package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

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

    /** Obre el #retro d'un torn (0 = l'últim acabat) i, si encara no té xat, l'engega. */
    internal fun GregalViewModel.openRetro(runId: Long = 0L) {
        go(Screen.Retro)
        if (_retroState.value in setOf("loading", "starting", "replying")) return
        _retroState.value = "loading"
        viewModelScope.launch {
            try {
                val api = _conn.value.api()
                val info = withContext(Dispatchers.IO) { api.getRetro(runId = runId) }
                _retroEmojis.value = info.emojis
                retroKey = info.key
                if (info.channel != null && info.channel.messages.isNotEmpty()) {
                    _retro.value = info.channel
                    _retroState.value = ""
                    return@launch
                }
                val run = if (runId > 0) runId else info.latestRun
                when {
                    run <= 0L && info.key.isBlank() -> { _retro.value = null; _retroState.value = appText("app.retro.none") }
                    run == info.latestRun && info.latestRunning -> { _retro.value = null; _retroState.value = appText("app.retro.running") }
                    else -> {
                        _retroState.value = "starting"
                        val ch = withContext(Dispatchers.IO) { api.startRetro(info.key, run) }
                        _retro.value = ch
                        if (ch != null) retroKey = ch.key
                        _retroState.value = ""
                    }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _retroState.value = requestMessage(e)
            }
        }
    }

    /** Pregunta o rebat als agents; @nom adreça el missatge a un de concret. */
    internal fun GregalViewModel.sendRetro(text: String, thread: String = "") {
        val t = text.trim()
        val ch = _retro.value ?: return
        if (t.isEmpty() || _retroState.value == "replying") return
        // Es veu a l'instant; la resposta del servidor porta el canal sencer.
        _retro.value = ch.copy(messages = ch.messages + RetroMsg("local-${nextMsgId()}", thread, "user", t))
        _retroState.value = "replying"
        viewModelScope.launch {
            try {
                val out = withContext(Dispatchers.IO) { _conn.value.api().retroMessage(ch.key.ifBlank { retroKey }, t, thread) }
                if (out != null) _retro.value = out
                _retroState.value = ""
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _retroState.value = requestMessage(e)
            }
        }
    }

    /** Canvia el mood del #retro: el servidor reescriu els missatges
    d'agent ja publicats amb el to nou (mateixos IDs i ordre). */
    internal fun GregalViewModel.setRetroMood(persona: String) {
        val ch = _retro.value ?: return
        if (persona == ch.persona || _retroState.value == "rewriting") return
        if (persona !in RETRO_MOODS.map { it.id }) return
        _retroState.value = "rewriting"
        viewModelScope.launch {
            try {
                val out = withContext(Dispatchers.IO) { _conn.value.api().retroRewrite(ch.key.ifBlank { retroKey }, persona) }
                if (out != null) _retro.value = out
                _retroState.value = ""
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _retroState.value = requestMessage(e)
            }
        }
    }

    /** «Arregla-ho»: l'arranjament d'una troballa passa a ser un torn. */
    internal fun GregalViewModel.fixRetro(messageId: String) {
        val ch = _retro.value ?: return
        viewModelScope.launch {
            try {
                val out = withContext(Dispatchers.IO) { _conn.value.api().retroFix(ch.key.ifBlank { retroKey }, messageId) }
                if (out != null) _retro.value = out
                val run = out?.messages?.firstOrNull { it.id == messageId }?.fixRun ?: 0L
                notify(appText("app.retro.fixStarted").replace("{n}", run.toString()))
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                notify(requestMessage(e))
            }
        }
    }

    internal fun GregalViewModel.reactRetro(messageId: String, emoji: String) {
        val ch = _retro.value ?: return
        val m = ch.messages.firstOrNull { it.id == messageId } ?: return
        val had = m.reactions.any { it.emoji == emoji && it.mine }
        // Optimista: la reacció canvia al moment.
        val reactions = if (had) m.reactions.map { if (it.emoji == emoji) it.copy(by = it.by - "user") else it }.filter { it.by.isNotEmpty() }
            else if (m.reactions.any { it.emoji == emoji }) m.reactions.map { if (it.emoji == emoji) it.copy(by = it.by + "user") else it }
            else m.reactions + RetroReaction(emoji, listOf("user"))
        _retro.value = ch.copy(messages = ch.messages.map { if (it.id == messageId) it.copy(reactions = reactions) else it })
        viewModelScope.launch {
            try {
                val out = withContext(Dispatchers.IO) { _conn.value.api().retroReact(ch.key, messageId, emoji, !had) }
                if (out != null) _retro.value = out
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) { }
        }
    }

    /** Modes que van a l'agent (la web: code|autonomous|debug, més inspect i goal). */
    internal fun GregalViewModel.isAgentMode(m: String) = m in setOf("code", "inspect", "goal", "autonomous", "debug")

    /**
     * Un torn sencer: obre el treball plegable, consumeix els events en ordre
     * (un sol fil, el principal) i el tanca. Els events no es llancen en
     * corrutines soltes: abans el torn es donava per acabat abans de pintar
     * la resposta final.
     */
    internal fun GregalViewModel.runTurn(t: String, imgs: List<String>, forceAgent: Boolean = false) {
        _sending.value = true
        _turnStart.value = System.currentTimeMillis()
        _statusLine.value = ""
        val agentMode = forceAgent || isAgentMode(_state.value.mode)
        turnErrorShown = false
        turnAccepted = false
        answerId = 0L
        beginTurn()
        viewModelScope.launch {
            var answered = false
            var failed = false
            try {
                GregalNotifications.workStarted(appContext)
                if (_v2Runs.value) {
                    val mode = if (agentMode) _state.value.mode.takeIf { isAgentMode(it) } ?: "code" else "chat"
                    answered = runV2Turn(t, mode, if (agentMode) imgs else emptyList())
                    failed = !answered
                } else {
                    val path = if (agentMode) "/api/agent" else "/api/chat"
                    val payload = JSONObject().put(if (agentMode) "task" else "message", t)
                    if (agentMode && imgs.isNotEmpty()) payload.put("images", JSONArray(imgs))
                    val api = _conn.value.api()
                    // El fil de xarxa només encua; el principal pinta en ordre.
                    coroutineScope {
                        val ch = Channel<SseEvent>(Channel.UNLIMITED)
                        launch(Dispatchers.IO) {
                            try { api.stream(path, payload) { ch.trySend(it) } } finally { ch.close() }
                        }
                        for (ev in ch) onSse(ev)
                    }
                    answered = !turnErrorShown
                    failed = turnErrorShown
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                failed = true
                if ((e.message ?: "").contains("409")) {
                    // Ja hi ha una bombolla d'usuari: guarda-la per reintentar,
                    // no la facis perdre ni hi afegeixis un error tècnic.
                    queueAfterBusy(t, alreadyShown = true)
                } else if (!turnErrorShown) {
                    // Sense connexió el missatge no ha arribat: torna al camp, i no
                    // l'has de tornar a escriure (si no hi has escrit res més).
                    // Només si no ha sortit del mòbil: un tall després d'enviar-lo
                    // (EOF, 502-504) pot arribar amb el torn ja acceptat, i tornar-lo
                    // a enviar el duplicaria.
                    val kept = !turnAccepted && neverSent(e) && _draft.value.isBlank()
                    if (kept) saveDraft(t)
                    push(ChatMsg("assistant", if (kept) appText("app.status.requestConnectionKept") else requestMessage(e), "error"))
                }
            }
            endTurn(failed)
            rememberLocalSession()
            GregalNotifications.workFinished(appContext, answered, t, lastAssistantText(), openTarget = codiTarget())
            _sending.value = false
            _turnStart.value = 0L
            _statusLine.value = ""
            refresh()
            // Missatges que no van arribar a entrar al torn: ara com a missatge nou.
            if (afterTurn.isNotEmpty()) {
                val next = afterTurn.joinToString("\n\n")
                afterTurn.clear()
                send(next)
            } else if (_queue.value.isNotEmpty() && !stopRequested) {
                val next = _queue.value.first()
                _queue.value = _queue.value.drop(1)
                send(next)
            } else if (stopRequested) _queue.value = emptyList()
        }
    }

    /** Compara els models (operació explícita; no duplica el cost dels torns normals). */
    internal fun GregalViewModel.parallel(text: String) {
        val t = text.trim()
        if (t.isEmpty() || _sending.value) return
        if (_state.value.agentBusy) { notify(appText("app.chat.compareBusy")); return }
        _sending.value = true
        push(ChatMsg("user", "⇄ $t"))
        viewModelScope.launch {
            try {
                val rows = withContext(Dispatchers.IO) { _conn.value.api().parallel(t) }
                rows.forEach { r ->
                    val title = "◆ ${r.role} · ${r.provider}/${r.model}"
                    push(ChatMsg("assistant", if (r.error.isNotBlank()) "$title\n⚠️ ${r.error}" else "$title\n${r.reply}"))
                }
                if (rows.isEmpty()) notify(appText("app.chat.compareEmpty"))
            } catch (e: Exception) {
                push(ChatMsg("assistant", appText("app.status.compareError", requestMessage(e)), "error"))
            }
            _sending.value = false
            refresh()
        }
    }

    internal fun GregalViewModel.github(tool: String, action: String, number: Int = 0, query: String = "", repo: String = "") {
        viewModelScope.launch {
            _github.value = withContext(Dispatchers.IO) { _conn.value.api().github(tool, action, number, query, repo) }
        }
    }

