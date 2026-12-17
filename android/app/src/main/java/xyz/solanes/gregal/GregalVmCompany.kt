package xyz.solanes.gregal

import xyz.solanes.gregal.GregalViewModel.StoppedWind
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

fun GregalViewModel.loadFlows() {
    viewModelScope.launch {
        try {
            _flows.value = loadingOf("flows") { withContext(Dispatchers.IO) { _conn.value.api().getFlows() } }
        } catch (e: Exception) {
            notify(appText("app.status.flows", e.message.orEmpty()))
        }
    }
}

fun GregalViewModel.openFlow(name: String) {
    _flowLog.value = emptyList()
    _flowAnswer.value = ""
    viewModelScope.launch {
        try {
            _flow.value = withContext(Dispatchers.IO) { _conn.value.api().getFlow(name) }
        } catch (e: Exception) {
            notify(appText("app.status.flowOpen", e.message.orEmpty()))
        }
    }
}

fun GregalViewModel.closeFlow() {
    _flow.value = null
    _flowLog.value = emptyList()
    _flowAnswer.value = ""
}

/** Executa el graf (GET SSE: start/step/done). El resultat queda al xat. */
fun GregalViewModel.runFlow(name: String, input: String) {
    if (_flowRunning.value) return
    _flowRunning.value = true
    _flowLog.value = emptyList()
    _flowAnswer.value = ""
    viewModelScope.launch {
        try {
            val q = "name=" + java.net.URLEncoder.encode(name, "UTF-8") + "&auto=1" +
                (if (input.isBlank()) "" else "&input=" + java.net.URLEncoder.encode(input, "UTF-8"))
            withContext(Dispatchers.IO) {
                _conn.value.api().streamGet("/api/flows/run?$q") { ev ->
                    try {
                        val o = JSONObject(ev.data)
                        when (ev.name) {
                            "step" -> _flowLog.value = _flowLog.value + FlowStep(
                                o.optString("node"), o.optString("title"),
                                o.optString("error"), o.optLong("ms"))
                            "done" -> {
                                _flowAnswer.value = o.optString("answer")
                                if (o.optString("error").isNotBlank()) {
                                    _flowLog.value = _flowLog.value + FlowStep(
                                        "", "", o.optString("error"), 0)
                                }
                            }
                        }
                    } catch (_: Exception) {
                    }
                }
            }
        } catch (e: Exception) {
            notify(appText("app.status.flowRun", e.message.orEmpty()))
        } finally {
            _flowRunning.value = false
        }
    }
}

fun GregalViewModel.deleteFlow(name: String) {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().deleteFlow(name) }
            closeFlow()
            loadFlows()
        } catch (e: Exception) {
            notify(appText("app.status.flowDelete", e.message.orEmpty()))
        }
    }
}

/** Canvia només a un model anunciat pel servidor i confirma l'estat final. */
/** Nivell de raonament (think): el servidor el desa per usuari. */
fun GregalViewModel.setThink(level: String) {
    val cur = _state.value
    _state.value = cur.copy(think = if (level == "default") "" else level)
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().post("/api/think", JSONObject().put("level", level)) }
            _state.value = withContext(Dispatchers.IO) { _conn.value.api().getState() }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            _state.value = cur
            notify(requestMessage(e))
        }
    }
}

fun GregalViewModel.setModel(model: String) = chooseModel(model, winds = false)

// Serialize writes so a slow previous selection cannot overwrite the last tap.
private fun GregalViewModel.chooseModel(model: String, winds: Boolean) {
    val c = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        selectionLock.withLock {
            if (!isCompanionOrigin(c, epoch)) return@withLock
            try {
                val selected = withContext(Dispatchers.IO) {
                    if (winds) c.api().setWindsModel(model)
                    else c.api().post("/api/model", JSONObject().put("model", model))
                }
                if (!isCompanionOrigin(c, epoch)) return@withLock
                if (winds) {
                    _windsModel.value = selected.optString("selection").ifBlank { model }
                    notify(appText("app.vents.modelSelected", _windsModel.value))
                } else {
                    val after = withContext(Dispatchers.IO) { c.api().getState() }
                    if (!isCompanionOrigin(c, epoch)) return@withLock
                    if (after.provider != selected.optString("provider") || after.model != selected.optString("model")) {
                        throw ApiException(appText("app.status.modelNotConfirmed"))
                    }
                    _state.value = after
                    _workModel.value = after.provider + "/" + after.model
                    notify(appText("app.status.modelSelected", after.model))
                }
                loadModels()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (isCompanionOrigin(c, epoch)) {
                    notify(appText("app.status.modelChange", e.message.orEmpty()))
                    loadModels()
                }
            }
        }
    }
}

internal fun GregalViewModel.simplePost(path: String, payload: JSONObject) {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().post(path, payload) }
            refresh()
        } catch (e: Exception) { notify(appText("app.status.error", e.message.orEmpty())) }
    }
}

fun GregalViewModel.loadModels(refresh: Boolean = false) {
    val c = _conn.value; val epoch = companionEpoch; val request = ++modelRead
    viewModelScope.launch {
        try {
            val info = withContext(Dispatchers.IO) { c.api().getModels(refresh) }
            if (isCompanionOrigin(c, epoch) && request == modelRead) {
                _models.value = info.models
                _modelMeta.value = info.meta
                _windsModel.value = info.windsSelected
                _workModel.value = info.current
            }
        } catch (e: CancellationException) { throw e } catch (e: Exception) {
            if (isCompanionOrigin(c, epoch) && request == modelRead) notify(appText("app.status.models", e.message.orEmpty()))
        }
    }
}

private fun GregalViewModel.updateAgentModels(
    lock: kotlinx.coroutines.sync.Mutex,
    state: MutableStateFlow<Map<String, String>?>,
    errorKey: String?,
    request: (GregalApi) -> Map<String, String>,
) {
    val c = _conn.value
    val epoch = companionEpoch
    viewModelScope.launch {
        lock.withLock {
            if (!isCompanionOrigin(c, epoch)) return@withLock
            try {
                val models = withContext(Dispatchers.IO) { request(c.api()) }
                if (isCompanionOrigin(c, epoch)) state.value = models
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (errorKey != null && isCompanionOrigin(c, epoch)) notify(appText(errorKey, e.message.orEmpty()))
            }
        }
    }
}

fun GregalViewModel.loadTempestaModels() =
    updateAgentModels(tempestaLock, _tempestaModels, "app.tempesta.loadFailed") { it.getTempestaModels() }

fun GregalViewModel.setTempestaModel(slot: String, model: String) =
    updateAgentModels(tempestaLock, _tempestaModels, "app.status.modelChange") { it.setTempestaModel(slot, model) }

// Older servers have no team preferences, so keep that section hidden.
fun GregalViewModel.loadGabinetModels() =
    updateAgentModels(gabinetLock, _gabinetModels, null) { it.getGabinetModels() }

fun GregalViewModel.setGabinetModel(slot: String, model: String) =
    updateAgentModels(gabinetLock, _gabinetModels, "app.status.modelChange") { it.setGabinetModel(slot, model) }

/** Model per defecte dels vents: el tria l'usuari, el valida el servidor. */
fun GregalViewModel.setWindsModel(model: String) = chooseModel(model, winds = true)

// --- objectius ---

/** Demana un pla read-only (/api/plan): explora sense actuar. */
fun GregalViewModel.requestPlan(task: String) {
    val t = task.trim()
    if (t.isEmpty() || _planning.value || _sending.value) return
    if (_state.value.agentBusy) {
        notify(appText("app.status.planBusy"))
        return
    }
    _planning.value = true
    planTask = t
    viewModelScope.launch {
        try {
            val p = withContext(Dispatchers.IO) {
                _conn.value.api().postPlan(t)
            }
            if (p.isBlank()) notify(appText("app.status.planEmpty"))
            else _plan.value = p
        } catch (e: Exception) { notify(appText("app.status.plan", e.message.orEmpty())) }
        _planning.value = false
        refresh()
    }
}

fun GregalViewModel.dismissPlan() { _plan.value = null }

/** Executa el pla: passa a Actua (amb el seu permís) i fa el torn d'agent. */
fun GregalViewModel.runPlan() {
    val p = _plan.value ?: return
    _plan.value = null
    setMode("act")
    val task = planTask.also { planTask = "" }
    val prompt = if (task.isBlank()) p else task + "\n\n" + appText("app.runPlanTask") + "\n" + p
    send(prompt, forceAgent = true)
}

// ---- Mode company (estil Dot): memòria personal + check-ins ----

fun GregalViewModel.loadCompany() {
    viewModelScope.launch {
        try {
            _company.value = loadingOf("company") { withContext(Dispatchers.IO) { _conn.value.api().getCompany() } }
        } catch (e: Exception) { companyError(e) }
    }
}

fun GregalViewModel.acceptFact(fact: String) {
    viewModelScope.launch {
        try {
            _company.value = withContext(Dispatchers.IO) { _conn.value.api().companyAccept(fact) }
        } catch (e: Exception) { companyError(e) }
    }
}

fun GregalViewModel.dismissFacts() {
    viewModelScope.launch {
        try {
            _company.value = withContext(Dispatchers.IO) { _conn.value.api().companyDismiss() }
        } catch (e: Exception) { companyError(e) }
    }
}

fun GregalViewModel.forgetCompany(term: String) {
    viewModelScope.launch {
        try {
            _company.value = withContext(Dispatchers.IO) { _conn.value.api().companyForget(term) }
            notify(appText("app.company.forgotten"))
        } catch (e: Exception) { companyError(e) }
    }
}

/**
 * Job diari de revisió del projecte actiu (per defecte 08:00, editable a Feines).
 * Idempotent: preserva l'horari, l'estat i les notificacions configurades per l'usuari.
 */
fun GregalViewModel.ensureCheckinJob() {
    viewModelScope.launch {
        try {
            val api = _conn.value.api()
            val jobs = withContext(Dispatchers.IO) { api.getJobs() }
            val existing = jobs.firstOrNull { it.id == CompanyJobId }
            if (existing == null) {
                withContext(Dispatchers.IO) {
                    api.saveJob(JobItem(
                        id = CompanyJobId,
                        name = appText("app.company.jobName"),
                        prompt = COMPANY_CHECKIN_PROMPT,
                        kind = "daily", time = "08:00",
                        enabled = true, notify = true,
                    ))
                }
            } else if (existing.prompt != COMPANY_CHECKIN_PROMPT || existing.name != appText("app.company.jobName")) {
                // Actualitza el contingut sense trepitjar l'horari o les opcions de notificació.
                withContext(Dispatchers.IO) {
                    api.saveJob(existing.copy(name = appText("app.company.jobName"), prompt = COMPANY_CHECKIN_PROMPT))
                }
            }
            if (_conn.value.local) {
                val current = withContext(Dispatchers.IO) { api.getJobs() }
                JobAlarms.sync(appContext, current)
            }
        } catch (e: Exception) { /* el job és optatiu: mai no tomba la pantalla */ }
    }
}

fun GregalViewModel.triggerCheckin() {
    viewModelScope.launch {
        try {
            _checkin.value = withContext(Dispatchers.IO) { _conn.value.api().companyCheckin() }
        } catch (e: Exception) { companyError(e) }
    }
}

/** Inicia una tasca real al workspace amb el motor d'agent i les aprovacions habituals. */
fun GregalViewModel.startCompanyWork(request: String, makeChanges: Boolean) {
    val mode = if (makeChanges) "code" else "inspect"
    val task = CompanyWorkPrompt.build(request, makeChanges)
    if (task.isBlank() || _sending.value) return
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) {
                val api = _conn.value.api()
                if (makeChanges) {
                    api.post("/api/permissive", JSONObject().put("on", false).put("review", false))
                }
                api.post("/api/mode", JSONObject().put("mode", mode))
            }
            _state.value = if (makeChanges) {
                _state.value.copy(mode = mode, permissive = false, autoReview = false)
            } else {
                _state.value.copy(mode = mode)
            }
            go(Screen.Chat)
            send(task, forceAgent = true)
        } catch (e: Exception) { companyError(e) }
    }
}

// ---- Mascotes del company ----

internal suspend fun GregalViewModel.syncWindPhotos(list: List<Wind>) {
    val c = _conn.value
    val want = list.filter { it.photo.isNotEmpty() }.associate { it.id to it.photo }
    if (list.isEmpty() || want.isEmpty()) {
        if (_windPhotos.value.isNotEmpty() && (list.isEmpty() || want.isEmpty())) { _windPhotos.value = emptyMap(); windPhotoPaths.clear() }
        return
    }
    var next = _windPhotos.value.filterKeys { it in want }
    windPhotoPaths.keys.retainAll(want.keys)
    for ((id, path) in want) {
        if (windPhotoPaths[id] == path && next.containsKey(id)) continue
        val img = try {
            withContext(Dispatchers.IO) { decodeChatBytes(c.api().windPhoto(path)) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            null
        }
        if (_conn.value != c) return
        if (img != null) { next = next + (id to img); windPhotoPaths[id] = path }
    }
    _windPhotos.value = next
}

/** Puja la foto retallada d'un vent i la posa al catàleg (i a la cara, a tot arreu). */
fun GregalViewModel.uploadWindPhoto(windId: String, bytes: ByteArray) {
    val c = _conn.value
    changeWindPhoto(c, windId) {
        val ready = try { photoForUpload(bytes) } catch (_: OutOfMemoryError) { null }
        val (body, type) = ready ?: throw ApiException(appText("app.prefs.userPhotoBad"))
        c.api().uploadWindPhoto(windId, body, type)
    }
}

/** Treu la foto d'un vent: torna la cara dibuixada. */
fun GregalViewModel.removeWindPhoto(windId: String) {
    val c = _conn.value
    changeWindPhoto(c, windId) { c.api().deleteWindPhoto(windId) }
}

private fun GregalViewModel.changeWindPhoto(c: Conn, windId: String, call: () -> String) {
    viewModelScope.launch {
        try {
            val path = withContext(Dispatchers.IO) { call() }
            if (_conn.value != c) return@launch
            if (path.isEmpty()) { _windPhotos.value = _windPhotos.value - windId; windPhotoPaths.remove(windId) }
            _winds.value = _winds.value.map { if (it.id == windId) it.copy(photo = path) else it }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            notify(appText("app.photo.failed", e.message.orEmpty().take(120)))
        }
    }
}

/** Desa el tema d'avatars del compte; totes les cares el segueixen quan el servidor l'ha desat. */
fun GregalViewModel.setAvatarTheme(theme: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().post("/api/winds/avatar-theme", JSONObject().put("theme", theme)) }
            if (isCompanionOrigin(source, epoch)) _avatarTheme.value = theme
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            // A server from before avatar themes has no such route.
            if (e.message.orEmpty().startsWith("HTTP 404")) notify(appText("winds.avatarServerOld")) else companyError(e)
        }
    }
}

internal fun GregalViewModel.live(id: String, change: (WindLive) -> WindLive) {
    // Cada token del streaming passa per aquí. Si només canviava l'hora de
    // l'últim esdeveniment, publicar-ho feia recompondre tot el xat a cada
    // fragment: l'hora només serveix per a «sense novetats des de fa N s»,
    // i n'hi ha prou de refrescar-la un cop per segon.
    val now = System.currentTimeMillis()
    val cur = _windLive.value[id]
    val next = change(cur ?: WindLive()).copy(lastEventAt = now)
    val same = cur != null && cur == next.copy(lastEventAt = cur.lastEventAt)
    if (!same || now - cur!!.lastEventAt >= 1_000) _windLive.value = _windLive.value + (id to next)
    val target = if (id in _rotllanaBusy.value) "rot:$id" else "wind:$id"
    if (!same) {
        val label = TurnTraceLogic.notificationLabel(_idioma.value, _windTrace.value[id], next)
        GregalNotifications.workUpdated(appContext, target, label, _conn.value.notificationOrigin().id)
    }
}

internal fun GregalViewModel.endLive(id: String) { _windLive.value = _windLive.value - id }

internal fun GregalViewModel.traceStart(id: String) { _windTrace.value = _windTrace.value + (id to TurnTraceLogic.start()) }

internal fun GregalViewModel.traceEvent(id: String, e: GregalApi.WindStreamEvent) {
    val cur = _windTrace.value[id] ?: return
    val next = TurnTraceLogic.reduce(cur, e)
    if (next !== cur) _windTrace.value = _windTrace.value + (id to next)
}

/** La resposta ha arribat: el rastre queda lligat al seu text (els 40 últims torns). */
internal fun GregalViewModel.traceDone(id: String, reply: String) {
    val t = _windTrace.value[id] ?: return
    if (t.steps == 0 || reply.isBlank()) return
    val all = _windTraceDone.value + (TurnTraceLogic.key(id, reply) to TurnTraceLogic.finish(t))
    _windTraceDone.value = if (all.size > 40) all.entries.drop(all.size - 40).associate { it.key to it.value } else all
}

internal fun GregalViewModel.traceEnd(id: String) { _windTrace.value = _windTrace.value - id }

internal fun GregalViewModel.dismissStoppedWind(stopped: StoppedWind) {
    _stoppedWind.compareAndSet(stopped, null)
}

internal fun GregalViewModel.endWindReply(id: String, complete: Boolean) {
    if (complete) _lastWindReply.value = id to System.currentTimeMillis()
    _windBusy.value = _windBusy.value - id
    endLive(id)
    flushLateSteer(id, rotllana = false)
    // El torn ja és al disc: la conversa entra (o puja) a les recents de la portada.
    loadWindThreads()
    // La memòria s'aprèn en segon pla: es torna a mirar el fil per ensenyar «Memòria actualitzada».
    if (complete) viewModelScope.launch {
        for (wait in listOf(9_000L, 12_000L)) {
            kotlinx.coroutines.delay(wait)
            if (id in _windBusy.value) return@launch
            if (_windChat.value[id].orEmpty().lastOrNull()?.kind == "memory") return@launch
            loadWindChat(id)
        }
    }
}

/** «Oblida-ho» de l'avís «Memòria actualitzada» (POST /api/winds/apres). */
fun GregalViewModel.forgetLearned(windId: String, facts: List<String>) {
    val c = _conn.value
    viewModelScope.launch {
        val ok = withContext(Dispatchers.IO) { runCatching { c.api().forgetApres(windId, facts) }.getOrDefault(false) }
        if (!ok) notify(appText("act.failed"))
    }
}

/**
 * Envia el que ha arribat tard al torn que acaba. El primer obre un torn
 * nou; els altres hi entren com a steer (el vent ja torna a treballar).
 * La bombolla local del steer es treu: el missatge nou en posa una altra.
 */
internal fun GregalViewModel.flushLateSteer(id: String, rotllana: Boolean) {
    val texts = lateSteer.remove((if (rotllana) "rot:" else "wind:") + id).orEmpty()
    if (texts.isEmpty()) return
    val store = if (rotllana) _rotllanaChat else _windChat
    var cur = store.value[id].orEmpty()
    for (t in texts) {
        val i = cur.indexOfLast { it.from == "user" && it.kind.startsWith("steer") && it.text == t }
        if (i >= 0) cur = cur.filterIndexed { j, _ -> j != i }
    }
    store.value = store.value + (id to cur)
    for (t in texts) if (rotllana) sendRotllanaMessage(id, t) else sendWindMessage(id, t)
}

internal fun GregalViewModel.setWindNews(list: List<WindNovetat>) {
    val counts = list.groupingBy { it.wind }.eachCount()
    _windPending.value = list
    _windNews.value = counts.keys
    _windNewsCount.value = counts
}

fun GregalViewModel.refreshWindNews() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val prefs = newsPrefs
            var floor = prefs.getLong("floor", 0L)
            if (floor == 0L) {
                floor = System.currentTimeMillis() / 1000 - WindNewsLogic.FIRST_RUN_WINDOW
                prefs.edit().putLong("floor", floor).apply()
            }
            val list = withContext(Dispatchers.IO) { source.api().windNovetats(floor) }
            val seen = prefs.all.mapNotNull { (k, v) -> if (k.startsWith("w:") && v is Long) k.removePrefix("w:") to v else null }.toMap()
            if (isCompanionOrigin(source, epoch)) {
                setWindNews(WindNewsLogic.pending(list, seen, floor))
                val arrived = WindNewsLogic.arrived(list, seen, floor, knownNews)
                knownNews = WindNewsLogic.keys(list, seen, floor)
                if (arrived.isNotEmpty()) {
                    loadWindThreads()
                    arrived.filterNot { _ventsOpen.value == "wind:" + it.wind && it.forThread(it.wind, shownWindThread(it.wind)) }
                        .maxByOrNull { it.ts }?.let {
                            _windArrival.value = WindArrival(it.wind, it.name, it.text, it.messageId,
                                System.currentTimeMillis(), it.session, WindNotifications.targetOf(it))
                        }
                }
            }
        } catch (_: Exception) {
            // Sense servidor o en mode local: cap novetat, cap soroll.
        }
    }
}

fun GregalViewModel.dismissWindArrival(a: WindArrival) { _windArrival.compareAndSet(a, null) }

/** Tocar el bàner: el xat del vent, al missatge de la novetat. */
fun GregalViewModel.openWindArrival(a: WindArrival) {
    _windArrival.compareAndSet(a, null)
    MessageFocus.open(a.target, a.messageId)
    openNoticeTarget(a.target, a.session)
}

fun GregalViewModel.markWindNewsSeen(visible: List<WindNovetat>) {
    val source = _conn.value
    val read = _windPending.value.intersect(visible.toSet())
    if (read.isEmpty()) return
    setWindNews(_windPending.value - read)
    // Només els servidors antics no tenen identificadors de novetat.
    val legacy = read.filter { it.id.isBlank() }
    if (legacy.isNotEmpty()) {
        val prefs = newsPrefs.edit()
        for (n in legacy) prefs.putLong("w:" + n.session.ifBlank { n.wind }, n.ts)
        prefs.apply()
    }
    val ids = read.map { it.id }.filter { it.isNotBlank() }
    if (ids.isNotEmpty()) viewModelScope.launch(Dispatchers.IO) {
        runCatching { source.api().post("/api/winds/novetats/read", JSONObject().put("ids", JSONArray(ids))) }
    }
}
