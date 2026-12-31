package xyz.solanes.gregal

import xyz.solanes.gregal.GregalViewModel.TodayBrief
import xyz.solanes.gregal.GregalViewModel.WindLibraryState
import xyz.solanes.gregal.GregalViewModel.PetMsg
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

fun GregalViewModel.localAvailable(): Boolean = LocalServer.available(appContext)

/** El fil obert d'un vent (el seu `session`): per saber quin encàrrec és el «treballant» del xat. */
fun GregalViewModel.openWindThread(windId: String): String = selectedWindThreads[windId].orEmpty()

/** El fil que el xat d'un vent ensenya: el triat o, si no n'has triat cap, el que el servidor té actiu
 *  (o la conversa històrica). Les decisions d'un altre fil no hi surten (abans, sense fil triat, sortien totes). */
fun GregalViewModel.shownWindThread(windId: String): String = shownThread(windId, selectedWindThreads[windId].orEmpty(), _windSessions.value[windId].orEmpty())

internal fun GregalViewModel.isCompanionOrigin(source: Conn, epoch: Long) =
    _conn.value == source && companionEpoch == epoch

internal fun GregalViewModel.resetServerState() {
    areaHistory.clear()
    companionEpoch++
    persistentChats.value = emptyMap()
    persistentSeedUsed()
    connectionAttempt?.cancel()
    connectionAttempt = null
    restoringSession.value = false
    openingNotice.value = null
    MessageFocus.request.value = null
    decisions = WindDecisionGate()
    _windAsks.value = emptyList()
    consultationParents.clear()
    lateSteer.clear()
    expertPolling.values.toList().forEach { it.cancel() }
    expertPolling.clear()
    crewPolling.values.toList().forEach { it.cancel() }
    crewPolling.clear()
    _crewStep.value = emptyMap()
    _crewProgress.value = emptyMap()
    windHistoryRequests.clear()
    deletingWindSessions.clear()
    selectedWindThreads.clear()
    windNewPending.clear()
    windDrafts.files.clear()
    windDrafts = ThreadDrafts()
    _windThreads.value = emptyList()
    _webs.value = WebsState()
    clearProjectFocus()
    websRequest++
    _windSessions.value = emptyMap()
    _windSessionsLoading.value = emptySet()
    rotllanaHistoryRequests.clear()
    _winds.value = emptyList()
    _avatarTheme.value = "pelut"
    _me.value = MeInfo()
    _userName.value = ""
    _userColor.value = USER_DEFAULT_COLOR
    _userPhoto.value = null
    _projectIcons.value = emptyMap()
    projectIconsTried.clear()
    _offline.value = false
    probeJob?.cancel()
    probeJob = null
    probeWake = Channel(Channel.CONFLATED)
    _probing.value = false
    offlineCheck?.cancel()
    offlineCheck = null
    falseAlarms = emptyList()
    offlineSince = 0L
    _outbox.value = emptyList()
    outboxElsewhere.clear()
    _windChatLoading.value = emptySet()
    _automations.value = emptyMap()
    _saved.value = emptyMap()
    _windActivity.value = WindActivityFeed()
    _notes.value = null
    _openNote.value = null
    _savedNotes.value = null
    notesQuery = NotesQuery()
    _turnActions.value = emptyMap()
    _suggestedNames.value = emptyList()
    skillOffers.value = emptyMap()
    _windChat.value = emptyMap()
    _windBusy.value = emptySet()
    _windResuming.value = emptySet()
    _windLive.value = emptyMap()
    _lastWindReply.value = null
    _stoppedWind.value = null
    setWindNews(emptyList())
    knownNews = null
    _windArrival.value = null
    _rotllanes.value = emptyList()
    _rotllanaChat.value = emptyMap()
    _rotllanaBusy.value = emptySet()
    _activeWind.value = null
    _ventsOpen.value = null
    _windCreator.value = false to null
    profileRequest++
    _windProfile.value = null
    _windProfileBusy.value = false
    _windProfileError.value = null
    libraryRequest++
    _windLibrary.value = WindLibraryState(generation = companionEpoch)
    _company.value = CompanyState()
    _checkin.value = null
    _pets.value = emptyList()
    _petCheckins.value = emptyMap()
    _petChat.value = emptyMap()
    _petChatBusy.value = emptySet()
    _backStack.value = emptyList()
    _msgs.value = emptyList()
    _state.value = ServerState()
    _sessions.value = emptyList()
    _active.value = null
    _approve.value = null
    _wikiPages.value = null
    _wikiError.value = null
    _wikiBusy.value = false
    _rutines.value = null
    _rutinesError.value = null
    _programats.value = null
    _programatsError.value = null
    _plugins.value = emptyMap()
    _windsMeta.value = GregalApi.WindsMeta(emptyList(), emptyList())
    _windExpert.value = emptyMap()
    _ventDetall.value = emptyMap()
    _windsResum.value = emptyMap()
    _summaries.value = emptyMap()
    _question.value = null
    _backlog.value = null
    _jobs.value = emptyList()
    _runs.value = emptyList()
    _models.value = emptyMap()
    _workModel.value = ""
    _windsModel.value = ""
    _windChatModel.value = emptyMap()
    modelRead++
    providerRead++
    _modelMeta.value = ModelMeta()
    _imagesSetting.value = null
    tempestaLock = kotlinx.coroutines.sync.Mutex()
    gabinetLock = kotlinx.coroutines.sync.Mutex()
    selectionLock = kotlinx.coroutines.sync.Mutex()
    _tempestaModels.value = null
    _gabinetModels.value = null
    _providers.value = emptyList()
    _catalog.value = emptyList()
    _provMsg.value = ""
    _needsProvider.value = false
    _providerSetupBusy.value = false
    _retro.value = null
    _windTasks.value = null
    eventCursor = 0L
    activeRunId = null
}

/**
 * L'app passa a segon pla. Si l'agent ja esperava una aprovació o una
 * resposta (va arribar amb l'app oberta), ara cal avisar: si no, el torn
 * es quedava aturat sense que ho sabessis.
 */
fun GregalViewModel.onBackgrounded() {
    if (_approve.value != null || _question.value != null) GregalNotifications.needsYou(appContext, target = codiTarget())
    // Feina en marxa al servidor: el vigilant hi torna en 3 minuts per
    // avisar quan acabi (sense, esperava la passada normal de 15).
    if (!_conn.value.local && _windTasks.value.orEmpty().any { it.running }) {
        WindWatch.schedule(appContext, WindWatch.SOON_MS)
    }
    // Els sondeigs d'estat (agent lliure, expert, colla) viuen al
    // viewModelScope i sobrevivien al segon pla: amb l'app tancada la
    // ràdio seguia picant cada 2-3 s. Aquí s'aturen; en tornar, la
    // primera passada de cada pantalla els reactiva.
    pauseBackgroundPolling()
}

/** Atura els sondeigs que només tenen sentit amb l'app a primer pla. */
private fun GregalViewModel.pauseBackgroundPolling() {
    waiter?.cancel(); waiter = null
    expertPolling.values.toList().forEach { it.cancel() }
    expertPolling.clear()
    crewPolling.values.toList().forEach { it.cancel() }
    crewPolling.clear()
}

/**
 * En tornar a primer pla després d'haver aturat els sondeigs: una
 * passada immediata de feines i veus noves (els sondeigs de pantalla
 * ja es reactiven sols amb LifecyclePoll).
 */
fun GregalViewModel.onForegrounded() {
    // Un torn que s'ha quedat sense xarxa en segon pla segueix al servidor.
    if (_connected.value && !_sending.value) attachToRunning()
    if (_connected.value && !_conn.value.local) {
        retryServerNow()
        // The look of the winds (theme, pack, face) may have changed on the desktop meanwhile.
        loadWinds()
        loadWindTasks()
        refreshWindNews()
    }
}

/** Switching views must not kill an in-flight phone turn or its embedded server. */
internal fun GregalViewModel.workPreventsOriginSwitch(): Boolean = _sending.value || _windBusy.value.isNotEmpty() ||
    outboxElsewhere.isNotEmpty() || _rotllanaBusy.value.isNotEmpty() || (_conn.value.local && _windTasks.value.orEmpty().any { it.running })

internal fun GregalViewModel.warnOriginBusy() = notify(if (_idioma.value == "en")
    "A turn is still running here. Finish it before switching where it runs."
    else "Aquí encara hi ha una feina en marxa. Acaba-la abans de canviar on s'executa.")

/** Fes servir Gregal en aquest dispositiu (el mode per defecte). */
fun GregalViewModel.useThisDevice(retries: Int = 3) {
    if (!_conn.value.local && workPreventsOriginSwitch()) { warnOriginBusy(); return }
    if (!_conn.value.local) resetServerState()
    prefsStore?.target = Prefs.TARGET_LOCAL
    // En local els jobs els dispara l'app; el vigilant segueix el
    // servidor desat (si n'hi ha) i cada avís porta el seu origen.
    WindWatch.schedule(appContext)
    setConn(Conn("127.0.0.1", "", "", local = true))
    LocalServer.resetCrashes()
    connect(retries) { go(landing()) }
}

/** Fes servir un servidor remot; el local s'atura per no gastar bateria. */
internal fun GregalViewModel.useRemote(c: Conn) {
    if (_conn.value.local || _conn.value.host != c.host || _conn.value.port != c.port) resetServerState()
    prefsStore?.target = Prefs.TARGET_REMOTE
    // Al servidor remot els jobs els programa ell: res a despertar aquí,
    // però sí a vigilar les veus dels vents per avisar amb notificació.
    JobAlarms.clear(appContext)
    WindWatch.schedule(appContext)
    setConn(c)
    viewModelScope.launch { try { LocalServer.stop() } catch (_: Exception) {} }
}

/** Connecta amb el token (servidor sense comptes d'usuari). */
fun GregalViewModel.connectRemote(host: String, port: String, token: String) {
    if (workPreventsOriginSwitch()) { warnOriginBusy(); return }
    // La clau no és de cap compte: el nom d'un compte d'abans no hi pinta res.
    _usuari.value = ""
    prefsStore?.save(host, port, token, "")
    useRemote(Conn(host, port, token, ""))
    connect { go(Screen.Company) }
}

/** Binder calls to the notification service and launcher need neither
 * the Activity nor the UI thread. Run once with the saved app language. */
internal fun GregalViewModel.prepareLauncher() {
    val lang = idioma.value
    viewModelScope.launch(Dispatchers.IO) {
        try { creaCanalActualitzacions(appContext) } catch (_: SecurityException) { }
        publishQuickNoteShortcut(appContext, lang)
    }
}

/** Reprèn la connexió desada en obrir l'app. */
fun GregalViewModel.startSaved(p: Prefs) {
    when {
        p.target == Prefs.TARGET_LOCAL && localAvailable() -> useThisDevice(retries = 3)
        // Sense token (has sortit o la sessió ha caducat) toca entrar de nou.
        p.host.isNotBlank() && p.token.isNotBlank() -> {
            setConn(Conn(p.host, p.port, p.token, p.usuari))
            restoringSession.value = true
            connect(retries = 8) { go(landing()) }
            viewModelScope.launch(Dispatchers.IO) { WindWatch.schedule(appContext) }
        }
    }
}

fun GregalViewModel.switchServer() {
    if (workPreventsOriginSwitch()) { warnOriginBusy(); return }
    choosingServer = true
    disconnect()
}

internal fun GregalViewModel.handleWindAskEvent(e: GregalApi.WindStreamEvent, threadId: String = "", rotllana: Boolean = false) {
    if (threadId.isNotEmpty() && (e is GregalApi.WindStreamEvent.Ask || e is GregalApi.WindStreamEvent.AskResolved)) {
        val target = (if (rotllana) "rot:" else "wind:") + threadId
        val waiting = e is GregalApi.WindStreamEvent.Ask
        val stage = if (!waiting) appText("app.notifications.workingBody")
            else if (_idioma.value == "ca") "Obre el xat per respondre." else "Open the chat to respond."
        GregalNotifications.workUpdated(appContext, target, stage, _conn.value.notificationOrigin().id, waiting)
    }
    when (e) {
        is GregalApi.WindStreamEvent.SteerUnread -> if (threadId.isNotEmpty()) {
            val k = (if (rotllana) "rot:" else "wind:") + threadId
            lateSteer[k] = lateSteer[k].orEmpty() + e.texts
        }
        is GregalApi.WindStreamEvent.Ask -> {
            if (decisions.visible(e.ask.key)) {
                decisions.changed()
                _windAsks.value = _windAsks.value.filter { it.key != e.ask.key } + e.ask
            }
        }
        is GregalApi.WindStreamEvent.AskResolved -> {
            decisions.finish(e.key, true)
            _windAsks.value = _windAsks.value.filter { it.key != e.key }
        }
        // Una targeta per document, com a Codi; la bombolla en directe ha de quedar l'última.
        is GregalApi.WindStreamEvent.DocChanged -> if (!rotllana) {
            _windChat.update { chats ->
                val cur = chats[threadId].orEmpty()
                if (cur.any { it.doc?.id == e.doc.id }) chats else {
                    chats + (threadId to cur.beforeLiveAnswer(PetMsg("pet", e.doc.title, kind = "doc", doc = e.doc)))
                }
            }
            docsChanged()
        }
        is GregalApi.WindStreamEvent.DoneRotllana -> if (e.failed.isNotEmpty()) {
            notify(appText("wind.turn.incomplete", e.failed.joinToString(", ")))
        }
        else -> {}
    }
}

/** Tornar a trobar el que espera (en obrir un xat, o mentre un vent treballa). */
fun GregalViewModel.loadWindAsks() {
    val c = _conn.value
    if (c.host.isBlank() && !c.local) return // sense servidor: res a preguntar
    viewModelScope.launch {
        val gate = decisions
        val ticket = gate.poll()
        try {
            val asks = withContext(Dispatchers.IO) { c.api().getWindAsks() }
            if (gate === decisions && c == _conn.value && gate.current(ticket)) {
                gate.changed()
                _windAsks.value = asks.distinctBy { it.key }.filter { gate.visible(it.key) }
            }
        }
        catch (e: Exception) { if (e is CancellationException) throw e }
    }
}

fun GregalViewModel.loadEncarrecs(wind: String) {
    val c = _conn.value; val epoch = companionEpoch
    if (c.host.isBlank() && !c.local) return
    viewModelScope.launch {
        try {
            val listed = withContext(Dispatchers.IO) { c.api().windEncarrecs(wind) }
            if (!isCompanionOrigin(c, epoch)) return@launch
            val items = listed.filterNot { it.id in removedEncarrecs }
            val before = _encarrecs.value[wind].orEmpty()
            _encarrecs.value = _encarrecs.value + (wind to items)
            // Un que treballava i ja ha acabat: la seva resposta és al fil del
            // servidor. Es torna a llegir (abans calia sortir i tornar a entrar).
            if (EncarrecLogic.justEnded(before, items)) loadWindChat(wind)
            // Un que s'acaba d'acabar: l'última lectura del rastre i res no hi queda en marxa.
            for (e in items) {
                val t = _encarrecTraces.value[e.id] ?: continue
                if (!t.ended && !EncarrecLogic.active(e.state)) loadEncarrecTrace(e.id, last = true)
            }
        } catch (e: Exception) { if (e is CancellationException) throw e }
    }
}

/**
 * Llegeix el que és nou del rastre d'un encàrrec (after = l'últim seq que
 * es té) i ho afegeix. [last]: l'encàrrec ja ha acabat; després d'aquesta
 * lectura res no hi queda «en marxa» i ja no se'n demana més.
 */
fun GregalViewModel.loadEncarrecTrace(id: String, last: Boolean = false) {
    val c = _conn.value; val epoch = companionEpoch
    if (c.host.isBlank() && !c.local || id.isBlank()) return
    // Un d'acabat ja no canvia (si es reprèn, torna a treballar i es torna a llegir).
    if (last && _encarrecTraces.value[id]?.ended == true) return
    if (!encarrecTraceLoading.add(id)) return
    viewModelScope.launch {
        try {
            var cur = _encarrecTraces.value[id]
            var page = withContext(Dispatchers.IO) { c.api().encarrecTrace(id, cur?.seq ?: 0) }
            if (EncarrecLogic.restart(cur, page)) {
                // S'han perdut events o el servidor ha començat de nou: des del principi.
                cur = null
                page = withContext(Dispatchers.IO) { c.api().encarrecTrace(id, 0) }
            }
            if (!isCompanionOrigin(c, epoch)) return@launch
            val merged = EncarrecLogic.merge(cur, id, page)
            val next = if (last) EncarrecLogic.end(merged) else merged.copy(ended = false)
            if (next != _encarrecTraces.value[id]) _encarrecTraces.update { it + (id to next) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            // Desconegut (404) o ja oblidat: si havia acabat, que no es torni a demanar.
            if (last) _encarrecTraces.value[id]?.let { t -> _encarrecTraces.update { it + (id to EncarrecLogic.end(t)) } }
        } finally { encarrecTraceLoading.remove(id) }
    }
}

/** Atura o reprèn un encàrrec i torna a llegir la llista (i el vent, que torna a treballar). */
fun GregalViewModel.encarrecAction(wind: String, id: String, action: String) {
    val c = _conn.value
    viewModelScope.launch {
        val ok = withContext(Dispatchers.IO) { runCatching { c.api().encarrecAction(id, action) }.isSuccess }
        if (!ok) notify(appText("act.failed"))
        loadEncarrecs(wind)
    }
}

/** Elimina per sempre un encàrrec que ja no treballa; si falla, la targeta torna i es diu per què. */
fun GregalViewModel.removeEncarrec(wind: String, id: String) {
    val c = _conn.value; val epoch = companionEpoch
    val at = _encarrecs.value[wind].orEmpty().indexOfFirst { it.id == id }
    val card = _encarrecs.value[wind].orEmpty().getOrNull(at)
    removedEncarrecs += id
    _encarrecs.update { all -> all + (wind to all[wind].orEmpty().filterNot { it.id == id }) }
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { c.api().deleteWindTask(id) }
            if (isCompanionOrigin(c, epoch)) _encarrecTraces.update { it - id }
        } catch (e: Exception) {
            removedEncarrecs -= id
            if (e is CancellationException) throw e
            if (isCompanionOrigin(c, epoch)) {
                // Sense connexió la llista tampoc es pot tornar a llegir: la targeta es posa on era.
                if (card != null) _encarrecs.update { all ->
                    val now = all[wind].orEmpty()
                    if (now.any { it.id == id }) all else all + (wind to now.toMutableList().apply { add(at.coerceAtMost(size), card) })
                }
                notify(appText("app.encarrec.removeFailed", e.message.orEmpty().take(120)))
            }
        }
        if (isCompanionOrigin(c, epoch)) loadEncarrecs(wind)
    }
}

/** Respon: aprovar o rebutjar, o triar una opció (o escriure-la). Desbloqueja el torn. */
fun GregalViewModel.answerWindAsk(ask: GregalApi.WindAsk, approve: Boolean = false, answer: String = "", secret: String = "",
    remember: Boolean = false, onConfirmed: () -> Unit = {}) {
    val c = _conn.value
    // Send only the revision and contents actually on screen. A newer
    // poll or another device can replace the decision before the tap.
    if (ask !in _windAsks.value) return
    val key = ask.key
    val wind = ask.wind
    val before = _windChat.value[wind].orEmpty()
    val gate = decisions
    if (!gate.begin(key)) return
    _windAsks.value = _windAsks.value.filter { it.key != key }
    viewModelScope.launch {
        try { withContext(Dispatchers.IO) { c.api().answerWindAsk(key, approve, answer, secret, remember, ask.revision) } }
        catch (e: Exception) {
            gate.finish(key, false)
            if (e is CancellationException) throw e
            if (gate === decisions) {
                notify(e.message.orEmpty())
                loadWindAsks()
            }
            return@launch
        }
        if (gate !== decisions) return@launch
        gate.finish(key, true)
        onConfirmed()
        // A refusal also resumes a parked turn so that it can explain
        // what was skipped. Never refresh a different thread in its place.
        if (wind.isNotBlank() && wind !in _windBusy.value) watchResumedWind(ask, before)
    }
}

/** El torn aparcat continua al servidor, fora d'aquest xat: el fil ensenya que treballa i,
 *  quan arriba el missatge (la resposta o una altra pregunta), el llegeix i deixa de dir-ho. */
private fun GregalViewModel.watchResumedWind(ask: GregalApi.WindAsk, before: List<GregalViewModel.PetMsg>) {
    val windId = ask.wind
    val gate = decisions
    val thread = shownWindThread(windId)
    if (ask.thread.isNotBlank() && ask.thread != thread) return
    if (windId in _windResuming.value || startingThread(windId)) return
    _windResuming.value = _windResuming.value + windId
    viewModelScope.launch {
        try {
            repeat(100) { poll ->
                delay(if (poll == 0) 750L else DetachedTurn.delayMs(poll, 0))
                if (gate !== decisions || windId in _windBusy.value || startingThread(windId) ||
                    shownWindThread(windId) != thread || _offline.value) return@launch
                val now = _windChat.value[windId].orEmpty()
                if (DetachedTurn.result(now, before, "") != null) { loadWindAsks(); return@launch }
                if (_windAsks.value.any { it.key != ask.key && it.wind == windId && (it.thread.isBlank() || it.thread == thread) }) return@launch
                if (windId !in _windChatLoading.value) loadWindChat(windId)
            }
        } finally { if (gate === decisions) _windResuming.value = _windResuming.value - windId }
    }
}

internal fun GregalViewModel.clearProjectFocus() { _focusedProject.value = "" }

internal fun GregalViewModel.openProjectAlert(key: String) {
    _focusedProject.value = key
    openTab(NavDest.Projects)
}

fun GregalViewModel.loadWebs() {
    val request = ++websRequest
    val c = _conn.value
    viewModelScope.launch {
        try {
            val items = withContext(Dispatchers.IO) {
                val api = c.api()
                // Cada part per separat: els túnels són només de l'administrador (403 si no).
                val (shares, apps, powers) = listOf("shares", "apps", "server/powers").map { route ->
                    async { runCatching { api.get("/api/$route") }.getOrNull() }
                }.map { it.await() }
                if (shares == null && apps == null && powers == null) throw java.io.IOException(appText("app.status.unreachable"))
                parseWebs(api.base, shares, apps, powers)
            }
            if (request == websRequest) _webs.value = WebsState(items, loaded = true)
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (request == websRequest) _webs.value = _webs.value.copy(loaded = true, error = e.message.orEmpty())
        }
    }
}

/** unpublish (una web), restart/stop/remove (una app). */
internal fun GregalViewModel.webAction(item: WebItem, action: String) {
    val c = _conn.value
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) {
                val api = c.api()
                when {
                    item.kind == "site" && action == "unpublish" -> api.deleteShare(item.id)
                    item.kind == "app" -> api.post("/api/apps", JSONObject().put("action", action).put("id", item.id))
                    else -> Unit
                }
            }
            loadWebs()
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            notify(e.message.orEmpty())
        }
    }
}

fun GregalViewModel.loadTodayBrief() {
    val c = _conn.value
    viewModelScope.launch {
        _todayBrief.value = try {
            withContext(Dispatchers.IO) {
                val rut = c.api().getWindRutines().firstOrNull { it.id.startsWith("briefing-") && it.enabled } ?: return@withContext null
                val (started, text) = c.api().getWindRutinaLastOutput(rut.id) ?: return@withContext null
                val at = runCatching { java.time.OffsetDateTime.parse(started).atZoneSameInstant(java.time.ZoneId.systemDefault()) }.getOrNull()
                    ?: return@withContext null
                if (at.toLocalDate() != java.time.LocalDate.now()) return@withContext null
                TodayBrief(rut.wind, rut.windName, "%02d:%02d".format(at.hour, at.minute), text)
            }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            null
        }
    }
}

fun GregalViewModel.loadAvui() {
    val c = _conn.value
    viewModelScope.launch {
        try {
            val v = withContext(Dispatchers.IO) { c.api().avui() }
            if (_conn.value == c) { _avui.value = v; _avuiError.value = false; pollAvuiWhilePending(v) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (_conn.value == c) _avuiError.value = true
        }
    }
}

/**
 * Una decisió sobre una targeta. La targeta canvia d'estat al moment (la
 * safata l'anima fora) i, si el servidor no ho accepta, torna on era.
 */
fun GregalViewModel.avuiAct(id: String, action: String) {
    val c = _conn.value
    val before = _avui.value ?: return
    _avui.value = AvuiLogic.apply(before, id, action)
    viewModelScope.launch {
        val ok = try { withContext(Dispatchers.IO) { c.api().avuiAction(id, action) } } catch (e: Exception) {
            if (e is CancellationException) throw e
            false
        }
        if (_conn.value != c) return@launch
        if (!ok) _avui.value = AvuiLogic.revert(_avui.value ?: before, before, id)
        if (action == "resume") notify(appText(if (ok) "app.avui.resumed" else "app.avui.resumeError"))
    }
}

/**
 * Una acció de la targeta: obre la conversa amb el vent i li diu el que demana.
 * Si porta [AvuiAction.thread] (un fil obert, task 148), reprèn aquell fil i no hi envia res.
 */
fun GregalViewModel.avuiRun(card: AvuiCard, action: AvuiAction) {
    monitoredKey(card.source)?.let { openProjectAlert(it); return }
    if (card.wind.isBlank()) return
    if (action.thread.isNotBlank()) { resumeWindThread(card.wind, action.thread); return }
    openVentsChat("wind:" + card.wind)
    if (action.prompt.isNotBlank()) sendWindMessage(card.wind, avuiPrompt(card, action))
}

/**
 * La conversa no sap res de la targeta: només el títol no bastava i el vent
 * responia «no hi ha més detalls». S'hi afegeix el que la targeta ja diu.
 */
internal fun GregalViewModel.avuiPrompt(card: AvuiCard, action: AvuiAction): String {
    val extra = listOf(card.why, card.body).map { it.trim() }
        .filter { it.isNotEmpty() && it != card.title && !action.prompt.contains(it) }
        .joinToString("\n")
        .take(700)
    if (extra.isEmpty()) return action.prompt
    val en = _idioma.value == "en"
    return action.prompt + "\n\n" + (if (en) "What the card says:" else "El que diu la targeta:") + "\n" + extra
}

/** Desa hores tranquil·les, mode tranquil i (si no és null) el que ha de tenir en compte el resum de demà. */
fun GregalViewModel.saveAvuiSettings(next: AvuiSettings, tune: String? = null) {
    val c = _conn.value
    val before = _avui.value
    if (before != null) _avui.value = before.copy(settings = next.copy(tune = tune ?: before.settings.tune))
    viewModelScope.launch {
        try {
            val saved = withContext(Dispatchers.IO) { c.api().saveAvuiSettings(next, tune) }
            if (_conn.value == c) _avui.value?.let { _avui.value = it.copy(settings = saved) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (_conn.value == c && before != null) _avui.value?.let { _avui.value = it.copy(settings = before.settings) }
        }
    }
}

/** On ets, per al temps de dalt d'«Avui». */
fun GregalViewModel.setAvuiPlace(place: String) = avuiGlanceChange({ it }) { it.avuiPlace(place.trim()) }

fun GregalViewModel.avuiFollow(kind: String, name: String) = avuiGlanceChange({ it }) { it.avuiFollow(kind, name.trim()) }

/** Deixa de seguir: la targeta marxa al moment i torna si el servidor no ho accepta. */
fun GregalViewModel.avuiUnfollow(id: String) = avuiGlanceChange({ v ->
    v.copy(settings = v.settings.copy(follows = v.settings.follows.filterNot { it.id == id }),
        glance = v.glance.copy(follows = v.glance.follows.filterNot { it.id == id }))
}) { it.avuiUnfollow(id) }

// Mentre es busca (un seguiment nou, el temps del lloc) la safata torna a mirar sola, uns minuts com a molt.
private fun GregalViewModel.pollAvuiWhilePending(v: AvuiView) {
    if (!GlanceLogic.pending(v)) { avuiPolls = 0; return }
    if (avuiPoll?.isActive == true || avuiPolls >= 20) return
    avuiPolls++
    avuiPoll = viewModelScope.launch { delay(15_000); loadAvui() }
}

/** Desa el canvi i torna a llegir la safata: la ullada nova (el temps del lloc, el que segueixes) la fa el servidor. */
private fun GregalViewModel.avuiGlanceChange(optimistic: (AvuiView) -> AvuiView, call: (GregalApi) -> AvuiSettings) {
    val c = _conn.value
    val before = _avui.value
    if (before != null) _avui.value = optimistic(before)
    viewModelScope.launch {
        try {
            val saved = withContext(Dispatchers.IO) { call(c.api()) }
            if (_conn.value != c) return@launch
            _avuiGlanceMsg.value = null
            avuiPolls = 0
            _avui.value?.let { _avui.value = it.copy(settings = saved) }
            loadAvui()
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (_conn.value != c) return@launch
            if (before != null) _avui.value = before
            _avuiGlanceMsg.value = errorText(_idioma.value, LocalLogic.serverMessage(e)).ifBlank { tr(_idioma.value, "app.avui.glance.saveError") }
        }
    }
}

private fun GregalViewModel.localCall(okMsg: String?, block: suspend (GregalApi) -> LocalInfo?) {
    val c = _conn.value
    viewModelScope.launch {
        try {
            val v = withContext(Dispatchers.IO) { block(c.api()) }
            if (_conn.value == c) { if (v != null) _local.value = v; _localMsg.value = okMsg }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (_conn.value == c) _localMsg.value = errorText(_idioma.value, LocalLogic.serverMessage(e)).ifBlank { tr(_idioma.value, "app.local.error") }
        }
    }
}

fun GregalViewModel.loadLocal() = localCall(null) { it.localInfo() }

fun GregalViewModel.saveLocal(i: LocalInfo) {
    _localFound.value = null
    localCall(tr(_idioma.value, if (i.enabled) "app.local.saved" else "app.local.savedOff")) { it.saveLocalInfo(i) }
}

fun GregalViewModel.runLocal() = localCall(tr(_idioma.value, "app.local.running")) { it.localAction("run") }

fun GregalViewModel.forgetLocal() {
    _localFound.value = null
    localCall(tr(_idioma.value, "app.local.forgotten")) { it.localAction("forget") }
}

/** Coordenades aproximades del mòbil → nom del lloc (el servidor no desa res). */
fun GregalViewModel.locateLocal(lat: Double, lon: Double) {
    val c = _conn.value
    _localMsg.value = tr(_idioma.value, "app.local.locating")
    viewModelScope.launch {
        try {
            val place = withContext(Dispatchers.IO) { c.api().localLocate(lat, lon) }
            if (_conn.value == c) { _localFound.value = place; _localMsg.value = tr(_idioma.value, "app.local.found", place.label) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (_conn.value == c) _localMsg.value = errorText(_idioma.value, LocalLogic.serverMessage(e)).ifBlank { tr(_idioma.value, "app.local.noLocation") }
        }
    }
}

/**
 * La ubicació del mòbil és la que mana (el servidor és a casa, el mòbil
 * va amb tu). Si «A prop teu» fa servir el lloc del mòbil i hi has donat
 * permís, en obrir l'app es torna a mirar (com a molt cada 3 h) i, si has
 * canviat de poble, es desa el nou nom. Res de coordenades al servidor.
 */
fun GregalViewModel.refreshDeviceLocation(ctx: android.content.Context) {
    val prefs = ctx.getSharedPreferences("gregal_local", android.content.Context.MODE_PRIVATE)
    val now = System.currentTimeMillis()
    if (!LocalLogic.autoLocateDue(prefs.getLong("auto_at", 0L), now)) return
    val c = _conn.value
    viewModelScope.launch {
        val info = runCatching { withContext(Dispatchers.IO) { c.api().localInfo() } }.getOrNull() ?: return@launch
        if (!LocalLogic.followsDevice(info)) return@launch
        coarseLocation(ctx) { loc ->
            if (loc == null) return@coarseLocation
            prefs.edit().putLong("auto_at", now).apply()
            viewModelScope.launch {
                try {
                    val place = withContext(Dispatchers.IO) { c.api().localLocate(loc.latitude, loc.longitude) }
                    if (_conn.value != c || place.label.isBlank() || place.label == info.place.label) return@launch
                    val saved = withContext(Dispatchers.IO) { c.api().saveLocalInfo(info.copy(place = place.copy(source = "device"))) }
                    if (_conn.value == c) _local.value = saved
                } catch (e: Exception) {
                    if (e is CancellationException) throw e
                }
            }
        }
    }
}

fun GregalViewModel.localMessage(msg: String?) { _localMsg.value = msg }

/** «Prova-ho ara»: una mirada amb el formulari; es mostra allà mateix. */
fun GregalViewModel.tryLocal(i: LocalInfo) {
    if (i.place.label.isBlank()) { _localMsg.value = tr(_idioma.value, "app.local.tryNeedPlace"); return }
    if (i.topics.isEmpty()) { _localMsg.value = tr(_idioma.value, "app.local.needTopic"); return }
    val c = _conn.value
    localTryJob?.cancel()
    _localMsg.value = null
    _localTry.value = LocalTryResult(place = i.place.label)
    localTryJob = viewModelScope.launch {
        try {
            val id = withContext(Dispatchers.IO) { c.api().localTryStart(i) }
            var misses = 0
            while (true) {
                val r = try {
                    withContext(Dispatchers.IO) { c.api().localTry(id) }.also { misses = 0 }
                } catch (e: Exception) {
                    if (e is CancellationException || LocalLogic.tryGivesUp(e, ++misses)) throw e
                    kotlinx.coroutines.delay(3000)
                    continue
                }
                if (_conn.value != c) return@launch
                _localTry.value = r
                if (r.state != "running") break
                kotlinx.coroutines.delay(2000)
            }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (_conn.value == c) {
                _localTry.value = null
                _localMsg.value = errorText(_idioma.value, LocalLogic.serverMessage(e)).ifBlank { tr(_idioma.value, "app.local.error") }
            }
        }
    }
}

fun GregalViewModel.loadConnections() {
    val c = _conn.value
    viewModelScope.launch {
        if (_connections.value == null) _connectionsMsg.value = ""
        _connections.value = try { withContext(Dispatchers.IO) { c.api().getConnections() } } catch (e: Exception) {
            if (e is CancellationException) throw e
            // El motiu a la targeta: abans es quedava «Carregant connexions…» i «Torna-ho a provar» semblava no fer res.
            _connectionsMsg.value = "⚠ " + serverReasonText(e.message.orEmpty()).take(240)
            null
        }
    }
}

/** Desa un canvi de connexions i torna a llegir l'estat; l'error es mostra a la targeta. */
fun GregalViewModel.saveConnections(body: org.json.JSONObject, okText: String) {
    val c = _conn.value
    _connectionsMsg.value = "…"
    viewModelScope.launch {
        _connectionsMsg.value = try {
            withContext(Dispatchers.IO) { c.api().postConnections(body) }
            _connections.value = withContext(Dispatchers.IO) { c.api().getConnections() }
            okText
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            "⚠ " + e.message.orEmpty().substringAfter(": ").take(240)
        }
    }
}

fun GregalViewModel.testConnections() {
    val c = _conn.value
    _connectionsMsg.value = "…"
    viewModelScope.launch {
        _connectionsMsg.value = try { withContext(Dispatchers.IO) { c.api().testConnections() }.ifBlank { "—" } } catch (e: Exception) {
            if (e is CancellationException) throw e
            "⚠ " + e.message.orEmpty().take(240)
        }
    }
}

fun GregalViewModel.loadServerPowers() {
    val c = _conn.value
    viewModelScope.launch {
        _serverPowers.value = try { withContext(Dispatchers.IO) { c.api().getServerPowers() } } catch (e: Exception) {
            if (e is CancellationException) throw e
            null
        }
    }
}

fun GregalViewModel.setServerPowers(enabled: Boolean? = null, notes: String? = null, onDone: (Boolean) -> Unit = {}) {
    val c = _conn.value
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { c.api().setServerPowers(enabled, notes) }
            _serverPowers.value = withContext(Dispatchers.IO) { c.api().getServerPowers() }
            onDone(true)
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            companyError(e); onDone(false)
        }
    }
}

/** Crea un codi d'invitació (només l'admin d'un servidor amb comptes). */
fun GregalViewModel.createInvitation(onCode: (Invitation) -> Unit) {
    val c = _conn.value
    viewModelScope.launch {
        try {
            val inv = withContext(Dispatchers.IO) { c.api().createInvitation(baseUrlOf(c.host, c.port)) }
            if (inv.code.isNotBlank()) onCode(inv) else notify(appText("app.invite.failed", ""))
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            notify(appText("app.invite.failed", if ((e.message ?: "").contains("404")) appText("app.invite.notConfigured") else e.message.orEmpty().take(120)))
        }
    }
}

/** Hi ha un compte (usuari i contrasenya) obert en aquest servidor. */
fun GregalViewModel.signedInWithAccount(): Boolean = !_conn.value.local && _conn.value.user.isNotBlank()

/**
 * Surt del compte: tanca la sessió al servidor i oblida el token en
 * aquest mòbil. L'adreça i el nom es queden per tornar a entrar d'un toc.
 */
fun GregalViewModel.signOut() {
    val c = _conn.value
    if (c.local || workPreventsOriginSwitch()) { if (!c.local) warnOriginBusy(); return }
    viewModelScope.launch(Dispatchers.IO) { runCatching { c.api().logout() } }
    prefsStore?.save(c.host, c.port, "", c.user)
    disconnect()
    _signInReason.value = appText("app.server.signedOut")
}

internal fun GregalViewModel.sessionExpired(base: String, token: String) {
    val c = _conn.value
    if (c.local || !_connected.value || c.token != token || baseUrlOf(c.host, c.port) != base) return
    prefsStore?.save(c.host, c.port, "", c.user)
    disconnect()
    _signInReason.value = appText(if (c.user.isBlank()) "app.server.keyRejected" else "app.server.sessionExpired")
}

// --- Mòbil o servidor, d'un toc ---

/** Hi ha un servidor desat amb credencials (encara que ara siguis al mòbil). */
fun GregalViewModel.hasSavedServer(): Boolean = prefsOrNull?.let { it.host.isNotBlank() && it.token.isNotBlank() } == true

/** El nom curt del servidor desat («vents.exemple.cat»), per al selector. */
fun GregalViewModel.savedServerName(): String = displayServerName(prefsOrNull?.host.orEmpty())

/** Engega (o reaprofita) el backend local i hi apunta la connexió. */
internal suspend fun GregalViewModel.ensureLocal() {
    val c = _conn.value
    val epoch = companionEpoch
    val r = LocalServer.ensure(appContext, _idioma.value)
    if (!c.local || !isCompanionOrigin(c, epoch)) throw CancellationException("Connection changed")
    if (c.port != r.port.toString() || c.token != r.token) {
        _conn.value = c.copy(host = "127.0.0.1", port = r.port.toString(), token = r.token)
    }
}

// --- Primer ús: connectar un proveïdor ---
