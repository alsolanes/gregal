package xyz.solanes.gregal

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
import kotlinx.coroutines.withTimeoutOrNull
import android.net.Uri
import androidx.compose.ui.graphics.ImageBitmap
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

internal fun GregalViewModel.offlineStore(source: Conn = _conn.value): VentsOfflineStore? =
    if (source.local || source.host.isBlank()) null else VentsOffline.store(appContext, NotificationOrigins.of(source).id)

internal fun GregalViewModel.reloadOutbox(source: Conn = _conn.value) { _outbox.value = offlineStore(source)?.outbox().orEmpty() }

/** Parse one response once, off the UI thread, for both the team and its appearance. */
internal class WindRoster(raw: String) {
    val winds: List<Wind>
    val theme: String
    init {
        val data = JSONObject(raw)
        require(data.has("winds") && (data.isNull("winds") || data.optJSONArray("winds") != null))
        winds = Wind.parseRoster(data)
        theme = rosterTheme(data)
    }
}

internal suspend fun GregalViewModel.cachedRoster(source: Conn): WindRoster? = withContext(Dispatchers.IO) {
    val raw = offlineStore(source)?.windsRaw() ?: return@withContext null
    try { WindRoster(raw) } catch (_: org.json.JSONException) { null } catch (_: IllegalArgumentException) { null }
}

internal fun GregalViewModel.showRoster(roster: WindRoster) {
    _winds.value = roster.winds
    _avatarTheme.value = roster.theme
    _activeWind.value = roster.winds.firstOrNull { it.id == _activeWind.value?.id } ?: roster.winds.firstOrNull()
}

internal fun GregalViewModel.cacheChat(source: Conn, windId: String) {
    val store = offlineStore(source) ?: return
    val msgs = _windChat.value[windId].orEmpty()
    val thread = shownWindThread(windId)
    viewModelScope.launch(Dispatchers.IO) { store.saveChat(windId, msgs, thread) }
}

/** Obrir l'app sense servidor però amb còpia: dins, amb la còpia, i reprovant sol. */
internal suspend fun GregalViewModel.enterOffline(source: Conn, roster: WindRoster, onOk: () -> Unit) {
    val epoch = companionEpoch
    val (items, savedAt) = withContext(Dispatchers.IO) {
        val store = offlineStore(source) ?: return@withContext null
        store.outbox() to store.savedAt()
    } ?: return
    if (!isCompanionOrigin(source, epoch)) return
    choosingServer = false
    _connected.value = true
    _signInReason.value = ""
    clearNotice()
    _outbox.value = items
    showRoster(roster)
    markOffline(source, savedAt)
    onOk()
    _ventsOpen.value?.takeIf { it.startsWith("wind:") }?.let { loadWindChat(it.substringAfter(':')) }
}

/**
 * Error d'una crida als vents. Si és que el servidor no respon, no és un
 * error per ensenyar (sortia «failed to connect … after 15000ms»): l'app
 * passa a la còpia del mòbil i la xapa ja ho diu.
 */
internal fun GregalViewModel.companyError(e: Exception) {
    val source = _conn.value
    if (!source.local && (isUnreachable(e) || _offline.value)) { goOffline(source); return }
    // A server that does not know the pack (before v1.93: cap, rosa, mapa) answers 400 with this text.
    if (e.message.orEmpty().startsWith("HTTP 400: unknown avatar")) { notify(appText("winds.avatarServerOld")); return }
    notify(appText("app.status.company", e.message.orEmpty()))
}

/**
 * Una crida ha fallat com si el servidor no hi fos. Un sol error no ho
 * demostra: una connexió reutilitzada que el túnel ja havia tancat o un
 * 502 d'un moment donaven «s'enviarà quan torni la connexió» amb la xarxa
 * bé. Abans de passar a la còpia del mòbil es pregunta al servidor; si
 * respon, l'app segueix connectada i el que hagi quedat a la cua surt.
 */
internal fun GregalViewModel.goOffline(source: Conn) {
    if (source.local || _conn.value != source) return
    if (_offline.value) { startProbe(source); return }
    if (offlineCheck?.isActive == true) return
    offlineCheck = viewModelScope.launch {
        val ok = withContext(Dispatchers.IO) {
            try { source.api().forProbe().getState(); true } catch (_: Exception) { false }
        }
        if (_conn.value != source) return@launch
        // Si respon però les crides segueixen fallant (tres cops en un minut), no s'insisteix a cegues.
        val now = System.currentTimeMillis()
        // Les lectures auxiliars fallides no han de bloquejar un xat accessible.
        if (_outbox.value.isEmpty() && ok) return@launch
        falseAlarms = falseAlarms.filter { now - it < OfflineLogic.ALARM_WINDOW_MS } + now
        if (OfflineLogic.staysOnline(ok, falseAlarms, now)) { reloadOutbox(source); flushOutbox() } else markOffline(source)
    }
}

private fun GregalViewModel.markOffline(source: Conn, savedAt: Long? = null) {
    if (source.local || _conn.value != source) return
    if (!_offline.value) {
        _offline.value = true
        _serverReach.value = false
        _offlineCopyAt.value = savedAt ?: offlineStore(source)?.savedAt() ?: 0L
        offlineSince = System.currentTimeMillis()
    }
    startProbe(source)
}

/** Comprova el servidor cada cop més espaiadament, amb un màxim d’un minut. */
private fun GregalViewModel.startProbe(source: Conn) {
    if (probeJob?.isActive == true) return
    watchNetwork()
    val wake = probeWake
    probeJob = viewModelScope.launch {
        var wait = 3_000L
        while (_offline.value && _conn.value == source) {
            // Un toc o un canvi de xarxa interromp l'espera, mai una comprovació activa.
            val requested = withTimeoutOrNull(wait) { wake.receive() } != null
            if (!_offline.value || _conn.value != source) return@launch
            _probing.value = true
            try {
                if (backOnline(source)) {
                    wake.tryReceive()
                    return@launch
                }
            } finally {
                if (wake === probeWake) _probing.value = false
            }
            wait = if (requested) 3_000L else minOf(wait * 2, 60_000L)
        }
    }
}

/** Només es poden enviar elements que encara siguin a la cua. */
fun GregalViewModel.retryServerNow() {
    val source = _conn.value
    if (source.local || !_connected.value) return
    if (!_offline.value) {
        if (_outbox.value.isNotEmpty() && offlineCheck?.isActive != true) flushOutbox()
        return
    }
    startProbe(source)
    probeWake.trySend(Unit)
}

private fun GregalViewModel.watchNetwork() {
    if (netCallback != null) return
    val cm = appContext.getSystemService(android.net.ConnectivityManager::class.java) ?: return
    val cb = object : android.net.ConnectivityManager.NetworkCallback() {
        override fun onAvailable(network: android.net.Network) {
            viewModelScope.launch {
                delay(1_500)
                ServerPick.networkChanged()
                retryServerNow()
            }
        }
    }
    try { cm.registerDefaultNetworkCallback(cb); netCallback = cb } catch (_: Exception) {}
}

/** El servidor torna: estat fresc, la llista, el xat obert i la cua surt. */
internal suspend fun GregalViewModel.backOnline(source: Conn): Boolean {
    if (_conn.value != source) return true
    try { connectOnce(reconnecting = true) } catch (e: CancellationException) { throw e } catch (_: Exception) { return false }
    if (_conn.value != source || !_offline.value) return true
    _offline.value = false
    _serverReach.value = true
    // Un tall de dos segons no és cap notícia: el popup només surt si de
    // debò has estat una estona amb la còpia del mòbil.
    val away = if (offlineSince > 0) System.currentTimeMillis() - offlineSince else 0L
    offlineSince = 0L
    syncAgentLanguage()
    syncJobAlarms()
    loadWinds()
    loadRotllanes()
    loadAutomations("")
    reloadOutbox(source)
    val waiting = _outbox.value.size
    flushOutbox()
    _ventsOpen.value?.takeIf { it.startsWith("wind:") }?.let { loadWindChat(it.substringAfter(':')) }
    if (OfflineLogic.announceBack(waiting, away)) notify(if (waiting > 0) appText("app.offline.backSending", waiting) else appText("app.offline.back"))
    return true
}

internal fun GregalViewModel.enqueueOffline(source: Conn, windId: String, text: String, ts: Long, session: String = shownWindThread(windId)) {
    val store = offlineStore(source) ?: return
    val items = OfflineLogic.enqueue(store.outbox(), OutboxItem(windId, text, ts, session))
    store.saveOutbox(items)
    _outbox.value = items
    _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(_windChat.value[windId].orEmpty(), items, windId, shownWindThread(windId)))
}

/** Treu un missatge de la cua abans que surti. */
fun GregalViewModel.discardQueued(windId: String, ts: Long) {
    val store = offlineStore() ?: return
    val items = store.outbox().filterNot { it.wind == windId && it.ts == ts && it.session == shownWindThread(windId) }
    store.saveOutbox(items)
    _outbox.value = items
    _windChat.value = _windChat.value + (windId to _windChat.value[windId].orEmpty().filterNot { it.kind == "queued" && it.ts == ts })
}

/** Envia el primer de la cua de cada vent lliure; en acabar cada torn, el següent. */
internal fun GregalViewModel.flushOutbox() {
    val source = _conn.value
    if (source.local || _offline.value) return
    val store = offlineStore(source) ?: return
    for (item in OfflineLogic.nextToSend(store.outbox(), _windBusy.value + outboxElsewhere)) {
        val rest = store.outbox() - item
        store.saveOutbox(rest)
        _outbox.value = rest
        if (item.session != openWindThread(item.wind)) {
            sendOutboxElsewhere(source, item)
            continue
        }
        _windChat.value = _windChat.value + (item.wind to _windChat.value[item.wind].orEmpty().filterNot { it.kind == "queued" && it.ts == item.ts })
        sendWindMessage(item.wind, item.text, item.ts)
    }
}

/** Un altre avís pot haver obert un fil diferent durant el tall. L'enviament
 * conserva el destí original i no escriu ni fa steer al fil de la pantalla.
 * La cua antiga sense session manté el destí per defecte del servidor. */
private fun GregalViewModel.sendOutboxElsewhere(source: Conn, item: OutboxItem) {
    val epoch = companionEpoch
    val wind = item.wind
    val target = "wind:$wind"
    val origin = source.notificationOrigin().id
    val name = _winds.value.firstOrNull { it.id == wind }?.name.orEmpty().ifBlank { "Vent" }
    val automatic = wind in _windAutonomous.value
    val model = _windChatModel.value[wind].orEmpty()
    val think = turnThinking(source, wind, item.session, model)
    outboxElsewhere.add(wind)
    viewModelScope.launch {
        var retry = false
        var answer: WindReply? = null
        var error = ""
        GregalNotifications.workStarted(appContext, target, name, origin, item.session)
        try {
            answer = withContext(Dispatchers.IO) {
                source.api(_idioma.value).windChatStream(wind, item.text, session = item.session, autonomous = automatic, model = model, think = think) { e ->
                    if (isCompanionOrigin(source, epoch) && (e is GregalApi.WindStreamEvent.Ask || e is GregalApi.WindStreamEvent.AskResolved))
                        handleWindAskEvent(e, wind)
                }.also { reply ->
                    if (isCompanionOrigin(source, epoch))
                        NoticePage.rememberReply(appContext, origin, wind, item.session, reply)
                }
            }
        } catch (e: CancellationException) {
            throw e
        } catch (_: StreamLost) {
            if (isCompanionOrigin(source, epoch)) unconfirmedWindTurn(source)
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (neverSent(e)) {
                retry = true
                enqueueOffline(source, wind, item.text, item.ts, item.session)
                goOffline(source)
            } else {
                error = e.message.orEmpty().ifBlank { "interrupted" }
                companyError(e)
            }
        } finally {
            val current = isCompanionOrigin(source, epoch)
            val done = answer?.takeIf { current && !it.pending && it.text.isNotBlank() }
            GregalNotifications.workFinished(appContext, done != null, item.text, done?.text.orEmpty(), target, name,
                done?.parcial == true, if (current) error else "", origin,
                session = done?.confirmedThread(wind, item.session) ?: item.session, messageId = done?.messageId.orEmpty())
            if (current) {
                outboxElsewhere.remove(wind)
                if (!retry) {
                    if (openWindThread(wind) == item.session) loadWindChat(wind)
                    loadWindThreads()
                    flushOutbox()
                }
            }
        }
    }
}

/**
 * Els recordatoris del servidor desat també els vigila el mòbil: si a
 * l'hora el servidor no respon, l'avís surt igualment (WindWatch).
 */
private fun GregalViewModel.mirrorReminders(source: Conn, fresh: List<MirroredReminder>, wind: String?) {
    if (source.local) return
    val store = offlineStore(source) ?: return
    if (NotificationOrigins.remote(Prefs(appContext))?.id != NotificationOrigins.of(source).id) return
    val merged = OfflineLogic.mergeReminders(store.reminders(), fresh, wind)
    store.saveReminders(merged)
    WindWatch.expect(appContext, merged.map { it.at })
}

private fun GregalViewModel.forgetMirrored(source: Conn, id: String) {
    val store = offlineStore(source) ?: return
    store.saveReminders(store.reminders().filterNot { it.id == id })
}

fun GregalViewModel.loadWinds() {
    val source = _conn.value
    val epoch = companionEpoch
    val request = ++windsRequest
    viewModelScope.launch {
        try {
            val (raw, roster) = withContext(Dispatchers.IO) {
                val data = source.api().getWindsRaw()
                data to WindRoster(data)
            }
            if (!isCompanionOrigin(source, epoch) || request != windsRequest) return@launch
            showRoster(roster)
            withContext(Dispatchers.IO) { offlineStore(source)?.saveWinds(raw) }
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (!source.local && isUnreachable(e)) {
                val cached = cachedRoster(source)
                if (!isCompanionOrigin(source, epoch) || request != windsRequest) return@launch
                if (cached != null && _winds.value.isEmpty()) showRoster(cached)
                goOffline(source)
                if (cached != null) return@launch
            }
            companyError(e)
        }
    }
}

fun GregalViewModel.loadWindLibrary() {
    if (_windLibrary.value.pending != null) return
    val source = _conn.value; val epoch = companionEpoch; val request = ++libraryRequest
    _windLibrary.value = _windLibrary.value.copy(loading = true, error = null, requiresReview = false)
    viewModelScope.launch {
        try {
            val items = withContext(Dispatchers.IO) { source.api().getWindLibrary() }
            if (isCompanionOrigin(source, epoch) && request == libraryRequest)
                _windLibrary.value = _windLibrary.value.copy(items = items, loading = false)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch) && request == libraryRequest)
                _windLibrary.value = _windLibrary.value.copy(items = _windLibrary.value.items.orEmpty(),
                    loading = false, error = appText("app.library.loadError"))
        }
    }
}

fun GregalViewModel.restoreWindLibrary(item: GregalApi.WindLibraryItem, onDone: (Boolean) -> Unit = {}) =
    mutateWindLibrary(item, null, true, true, onDone)

fun GregalViewModel.assignWindLibrary(item: GregalApi.WindLibraryItem, target: Wind, memory: Boolean,
                      knowledge: Boolean, onDone: (Boolean) -> Unit = {}) =
    mutateWindLibrary(item, target, memory, knowledge, onDone)

private fun GregalViewModel.mutateWindLibrary(item: GregalApi.WindLibraryItem, target: Wind?, memory: Boolean,
                              knowledge: Boolean, onDone: (Boolean) -> Unit) {
    if (_windLibrary.value.pending != null) { onDone(false); return }
    val source = _conn.value; val epoch = companionEpoch; val request = ++libraryRequest
    val chosen = _windLibrary.value.items?.singleOrNull { it.kind == "active" && it.wind.id == target?.id }
    _windLibrary.value = _windLibrary.value.copy(pending = item.id, loading = false, error = null, success = false, requiresReview = false)
    viewModelScope.launch {
        try {
            require(if (target == null) item.restorable else target.id != item.wind.id && (memory || knowledge))
            val api = source.api()
            val targetId = target?.id ?: item.wind.id
            val activeBefore = withContext(Dispatchers.IO) {
                val before = api.getWindLibrary()
                val current = before.singleOrNull { it.id == item.id }?.let(api::libraryDetail)
                check(current != null && item.sameInformation(current)) { "libraryChanged" }
                val record = before.singleOrNull { it.kind == "active" && it.wind.id == targetId }
                if (target != null) {
                    check(record?.wind == target && (chosen == null || chosen.windCreated == record.windCreated)) { "libraryChanged" }
                }
                record?.let(api::libraryDetail)
            }
            if (!isCompanionOrigin(source, epoch) || request != libraryRequest) return@launch
            // Check the destination before retrying an uncertain restore or assignment.
            if (target == null && activeBefore != null) {
                check(libraryRestoreMatches(item, activeBefore)) { "libraryConflict" }
            } else if (target == null || activeBefore == null ||
                !libraryAssignmentMatches(item, activeBefore, activeBefore, memory, knowledge)) {
                withContext(Dispatchers.IO) {
                    if (target == null) api.restoreWindLibrary(item.id, item.revision)
                    else api.assignWindLibrary(item.id, target.id, memory, knowledge, item.revision,
                        activeBefore?.takeIf { it.compact }?.windCreated)
                }
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val (after, active) = withContext(Dispatchers.IO) {
                val rows = api.getWindLibrary()
                rows to rows.singleOrNull { it.kind == "active" && it.wind.id == targetId }?.let(api::libraryDetail)
            }
            check(active != null && if (target == null) libraryRestoreMatches(item, active)
                else libraryAssignmentMatches(item, activeBefore!!, active, memory, knowledge)) { "libraryReadback" }
            val winds = withContext(Dispatchers.IO) { api.getWinds() }
            check(winds.any { it.id == targetId }) { "libraryReadback" }
            if (!isCompanionOrigin(source, epoch) || request != libraryRequest) return@launch
            ++windsRequest // Invalidate catalog GETs started before the verified mutation.
            _winds.value = winds
            _activeWind.value = winds.firstOrNull { it.id == _activeWind.value?.id } ?: winds.firstOrNull()
            _ventDetall.value = _ventDetall.value - targetId
            _windsResum.value = _windsResum.value - targetId
            if (_windProfile.value?.wind?.id == targetId) loadWindProfile(targetId)
            _windLibrary.value = _windLibrary.value.copy(items = after, pending = null, success = true, error = null)
            onDone(true)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch) && request == libraryRequest) {
                val key = when {
                    e.message == "libraryChanged" || e.message.orEmpty().contains("library_changed") -> "app.library.changed"
                    e.message == "libraryConflict" || e.message.orEmpty().contains("HTTP 409") -> "app.library.conflict"
                    else -> "app.library.saveError"
                }
                _windLibrary.value = _windLibrary.value.copy(pending = null, error = appText(key),
                    requiresReview = key == "app.library.changed" || key == "app.library.conflict")
                onDone(false)
            }
        }
    }
}

private fun GregalViewModel.libraryRestoreMatches(source: GregalApi.WindLibraryItem, active: GregalApi.WindLibraryItem): Boolean =
    source.wind.copy(kit = "") == active.wind.copy(kit = "") &&
        (source.memory.isBlank() || active.memory.contains(source.memory.trim())) &&
        (source.knowledge.isBlank() || active.knowledge.contains(source.knowledge.trim())) &&
        source.skills.all { sk -> active.skills.any { it == sk } }

private fun GregalViewModel.libraryAssignmentMatches(source: GregalApi.WindLibraryItem, before: GregalApi.WindLibraryItem,
                                     after: GregalApi.WindLibraryItem, memory: Boolean, knowledge: Boolean): Boolean {
    fun merge(old: String, incoming: String): String = when {
        incoming.isBlank() -> old
        old.isBlank() -> incoming
        old.contains(incoming.trim()) -> old
        else -> old.trimEnd('\r', '\n') + "\n\n" + incoming
    }
    val expectedSkills = before.skills.associateBy { it.nom }.toMutableMap()
    if (knowledge) {
        for (incoming in source.skills) {
            val current = expectedSkills.put(incoming.nom, incoming)
            if (current != null && current != incoming) return false
        }
    }
    return before.wind == after.wind && before.windCreated == after.windCreated &&
        after.memory == (if (memory) merge(before.memory, source.memory) else before.memory) &&
        after.knowledge == (if (knowledge) merge(before.knowledge, source.knowledge) else before.knowledge) &&
        after.skills.size == expectedSkills.size && after.skills.associateBy { it.nom } == expectedSkills
}

fun GregalViewModel.loadWindProfile(id: String) {
    val source = _conn.value; val epoch = companionEpoch; val request = ++profileRequest
    _windProfile.value = null
    _windProfileBusy.value = true
    _windProfileError.value = null
    viewModelScope.launch {
        try {
            val profile = withContext(Dispatchers.IO) { source.api().getWindProfile(id) }
            check(profile.wind.id == id) { "Profile identity does not match" }
            if (isCompanionOrigin(source, epoch) && request == profileRequest) _windProfile.value = profile
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch) && request == profileRequest)
                _windProfileError.value = appText("app.status.company", e.message.orEmpty())
        } finally {
            if (isCompanionOrigin(source, epoch) && request == profileRequest) _windProfileBusy.value = false
        }
    }
}

suspend fun GregalViewModel.windCards(windId: String): org.json.JSONObject {
    val source = _conn.value; val epoch = companionEpoch
    val result = withContext(Dispatchers.IO) { source.api().get("/api/winds/cards?wind=" + java.net.URLEncoder.encode(windId, "UTF-8")) }
    if (!isCompanionOrigin(source, epoch)) throw IllegalStateException("Connection changed")
    return result
}

suspend fun GregalViewModel.windCardAction(windId: String, action: String, id: String = "", title: String = "", prompt: String = ""): org.json.JSONObject {
    val source = _conn.value; val epoch = companionEpoch
    val payload = org.json.JSONObject().put("wind", windId).put("action", action).put("id", id).put("title", title).put("prompt", prompt)
    val result = withContext(Dispatchers.IO) { source.api().post("/api/winds/cards", payload) }
    if (!isCompanionOrigin(source, epoch)) throw IllegalStateException("Connection changed")
    return result
}

/** Activa una vigilància de l'ofici: una rutina del vent (POST /api/winds/rutina), com a l'escriptori. */
fun GregalViewModel.activateTradeWatch(windId: String, watch: WindTradeWatch, lang: String, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        val ok = try {
            withContext(Dispatchers.IO) { source.api().post("/api/winds/rutina", watch.rutina(windId, lang)).has("job") }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            false
        }
        if (!isCompanionOrigin(source, epoch)) return@launch
        if (ok) loadRutines()
        onDone(ok)
    }
}

fun GregalViewModel.updateWindKnowledge(id: String, text: String, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val result = withContext(Dispatchers.IO) {
                val api = source.api()
                api.updateWindKnowledge(id, text)
                api.getWindProfile(id)
            }
            check(result.wind.id == id && result.knowledge == text) { "Knowledge readback does not match" }
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (_windProfile.value?.wind?.id == id) _windProfile.value = result
            onDone(true)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) {
                companyError(e); onDone(false)
            }
        }
    }
}

fun GregalViewModel.createWind(name: String, color: String, role: String, style: String = "pso", persona: String = "", id: String = "", avatar: String = "", onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().saveWind(name, color, role, style, persona, id, avatar) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            // Read back the exact catalogue before reporting success to the creator.
            val list = withContext(Dispatchers.IO) { source.api().getWinds() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _winds.value = list
            _activeWind.value = list.firstOrNull { it.id == _activeWind.value?.id } ?: list.firstOrNull()
            if (id.isNotBlank() && _windProfile.value?.wind?.id == id) loadWindProfile(id)
            onDone(true)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) {
                // A server from before avatar themes rejects the unknown `avatar` field.
                if (avatar.isNotEmpty() && e.message.orEmpty().startsWith("HTTP 400: invalid request")) notify(appText("winds.avatarServerOld"))
                else companyError(e)
                onDone(false)
            }
        }
    }
}

fun GregalViewModel.loadRotllanes() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val list = withContext(Dispatchers.IO) { source.api().getRotllanes() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _rotllanes.value = list
            list.forEach { loadRotllanaChat(it.id) }
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) companyError(e)
        }
    }
}

fun GregalViewModel.createRotllana(name: String, members: List<String>, onError: () -> Unit = {}, onDone: () -> Unit = {}, onOpened: (String) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val result = withContext(Dispatchers.IO) { source.api().saveRotllana(name, members) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val id = result.optJSONObject("rotllana")?.optString("id").orEmpty()
            val list = withContext(Dispatchers.IO) { source.api().getRotllanes() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _rotllanes.value = list
            onDone()
            if (id.isNotBlank() && list.any { it.id == id }) { openVentsChat("rot:" + id); onOpened(id) }
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) { companyError(e); onError() }
        }
    }
}

fun GregalViewModel.editRotllana(rot: Rotllana, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().saveRotllana(rot.name, rot.members, rot.id) }
            val list = withContext(Dispatchers.IO) { source.api().getRotllanes() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _rotllanes.value = list
            onDone(true)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) { companyError(e); onDone(false) }
        }
    }
}

fun GregalViewModel.deleteRotllana(id: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().deleteRotllana(id) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            crewPolling.remove(id)?.cancel()
            _crewStep.value = _crewStep.value - id
            _crewProgress.value = _crewProgress.value - id
            _rotllanes.value = _rotllanes.value.filterNot { it.id == id }
            ventsRecency.clear(source, "rot", id)
            _rotllanaChat.value = _rotllanaChat.value - id
            if (_ventsOpen.value == "rot:$id") _ventsOpen.value = null
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
    }
}

suspend fun GregalViewModel.loadEarlier(group: Boolean, id: String, first: PetMsg): Boolean {
    val source = _conn.value
    val epoch = companionEpoch
    val session = if (group) "" else selectedWindThreads[id].orEmpty()
    val chats = if (group) _rotllanaChat else _windChat
    if (first.pageStart <= 0) return true
    return try {
        val (thread, older) = withContext(Dispatchers.IO) {
            source.api().chatPage(group, id, session, first.pageStart, first.id)
        }
        if (!isCompanionOrigin(source, epoch) || (!group && selectedWindThreads[id].orEmpty() != session)) return true
        val current = chats.value[id].orEmpty()
        if (current.firstOrNull() != first) return true
        if ((!group && session.isNotBlank() && thread != session) || older.isEmpty() ||
            older.first().pageStart + older.size != first.pageStart) return false
        chats.value = chats.value + (id to (older + current))
        true
    } catch (e: CancellationException) {
        throw e
    } catch (e: Exception) {
        // The server may have replaced or compacted the thread since it was opened.
        if (e.message?.startsWith("HTTP 409:") == true && isCompanionOrigin(source, epoch) &&
            (group || selectedWindThreads[id].orEmpty() == session) && chats.value[id]?.firstOrNull() == first) {
            if (group) loadRotllanaChat(id) else loadWindChat(id)
            true
        } else false
    }
}

fun GregalViewModel.loadRotllanaChat(id: String, full: Boolean = false) {
    val source = _conn.value; val epoch = companionEpoch
    if (_rotllanaBusy.value.contains(id)) { _rotllanaChatLoading.value = _rotllanaChatLoading.value - id; return }
    val request = (rotllanaHistoryRequests[id] ?: 0L) + 1
    rotllanaHistoryRequests[id] = request
    val skeleton = _rotllanaChat.value[id].isNullOrEmpty()
    if (skeleton) _rotllanaChatLoading.value = _rotllanaChatLoading.value + id
    viewModelScope.launch {
        try {
            val (_, msgs) = noticeHistory("rot:$id", full, {
                isCompanionOrigin(source, epoch) && request == rotllanaHistoryRequests[id]
            }) { all ->
                withContext(Dispatchers.IO) {
                    if (all) "" to source.api().getRotllanaChat(id) else source.api().chatPage(true, id)
                }
            }
            if (isCompanionOrigin(source, epoch) && request == rotllanaHistoryRequests[id] &&
                !_rotllanaBusy.value.contains(id))
                _rotllanaChat.value = _rotllanaChat.value + (id to mergeChatPage(_rotllanaChat.value[id].orEmpty(), ventsRecency.restore(source, "rot", id, msgs)))
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
        finally { if (skeleton) _rotllanaChatLoading.value = _rotllanaChatLoading.value - id }
    }
}

fun GregalViewModel.sendRotllanaMessage(rotllanaId: String, rawMessage: String, wind: String = "") {
    // Com al xat 1:1: sense salts ni espais de més (un Enter de més deixava
    // la bombolla amb una línia buida).
    val message = rawMessage.trim()
    if (message.isEmpty()) return
    // El torn treballa: el missatge hi entra com a steer (sense aturar
    // res); si el servidor ja no té el torn viu, com a missatge nou.
    if (_rotllanaBusy.value.contains(rotllanaId)) {
        sendSteer(rotllanaId, message, rotllana = true)
        return
    }
    val source = _conn.value; val epoch = companionEpoch
    rotllanaHistoryRequests[rotllanaId] = (rotllanaHistoryRequests[rotllanaId] ?: 0L) + 1
    val before = _rotllanaChat.value[rotllanaId].orEmpty()
    _rotllanaBusy.value = _rotllanaBusy.value + rotllanaId
    live(rotllanaId) { WindLive() }
    val sentHistory = before + PetMsg("user", message, ts = System.currentTimeMillis())
    _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to sentHistory)
    viewModelScope.launch {
        var answered = false
        var answer = ""
        var answerId = ""
        var partial = false
        var turnError = ""
        val target = "rot:$rotllanaId"
        val displayName = _rotllanes.value.firstOrNull { it.id == rotllanaId }?.name.orEmpty().ifBlank { if (_idioma.value == "en") "Group" else "Grup" }
        val notificationOrigin = source.notificationOrigin().id
        GregalNotifications.workStarted(appContext, target, displayName, notificationOrigin)
        try {
            try {
                // Directe primer; el done porta l'historial amb veus.
                val buf = WindStreamText()
                var streamSpeaker = ""
                val (_, replyText, hist) = withContext(Dispatchers.IO) {
                    source.api(_idioma.value).rotllanaChatStream(rotllanaId, message, wind) { e ->
                        if (!isCompanionOrigin(source, epoch)) return@rotllanaChatStream
                        when (e) {
                            // Batec del transport: el servidor és viu, no és progrés.
                            is GregalApi.WindStreamEvent.Ping -> live(rotllanaId) { it }
                            is GregalApi.WindStreamEvent.Phase -> {
                                val sp = e.phase.removePrefix("speaker:")
                                if (sp != e.phase) {
                                    // Una veu que respon una altra veu del mateix torn: discussió.
                                    val answering = streamSpeaker.isNotEmpty() && streamSpeaker != sp
                                    live(rotllanaId) { it.copy(phase = "thinking", writing = false, receivedText = false, tool = "", voices = if (answering) it.voices + 1 else it.voices) }
                                    // Nova veu: la bombolla anterior queda com a missatge.
                                    commitRotllanaStreamBubble(rotllanaId, buf.take(), streamSpeaker)
                                    streamSpeaker = sp
                                    val who = _winds.value.firstOrNull { it.id == sp }?.name.orEmpty()
                                    live(rotllanaId) { it.copy(speaker = who) }
                                    // The shared status row identifies the speaker; do not add a fake reply bubble.
                                } else {
                                    // Una eina pel mig no esborra el que ja s'ha llegit.
                                    val text = buf.take()
                                    if (e.phase != "refocusing") commitRotllanaStreamBubble(rotllanaId, text, streamSpeaker)
                                    live(rotllanaId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                    dropStreamingBubble(rotllanaId, rotllana = true)
                                }
                            }
                            is GregalApi.WindStreamEvent.Activity -> {
                                live(rotllanaId) { it.copy(phase = e.phase, tool = e.tool, step = e.step, draftChars = e.draftChars, writing = false) }
                            }
                            is GregalApi.WindStreamEvent.Token -> {
                                buf.append(e.token)?.let { text ->
                                    live(rotllanaId) { it.copy(writing = true, receivedText = true) }
                                    setStreamingBubble(rotllanaId, text, rotllana = true, speakerId = streamSpeaker)
                                }
                            }
                            is GregalApi.WindStreamEvent.Tempesta -> live(rotllanaId) { it.copy(tempesta = e.agents) }
                            else -> handleWindAskEvent(e, rotllanaId, true)
                        }
                    }
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                dropStreamingBubble(rotllanaId, rotllana = true)
                _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to ventsRecency.completed(source, "rot", rotllanaId,
                    hist.ifEmpty { sentHistory + if (replyText.isBlank()) emptyList() else listOf(PetMsg("pet", replyText)) }, System.currentTimeMillis(), sentHistory))
                val speakerReply = hist.lastOrNull { it.isReply && it.kind !in setOf("progress", "error", "doc") }
                partial = speakerReply?.parcial == true
                answerId = speakerReply?.takeIf { replyText.isNotBlank() && it.text.endsWith(replyText) }?.id.orEmpty()
                if (replyText.isNotBlank()) { answered = true; answer = replyText }
            } catch (_: StreamLost) {
                val recovered = awaitDetachedTurn(source, epoch, rotllanaId, true, "", message) ?: return@launch
                val hist = recovered.history
                if (!isCompanionOrigin(source, epoch)) return@launch
                _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to ventsRecency.completed(source, "rot", rotllanaId, hist, System.currentTimeMillis(), sentHistory))
                val last = recovered.message
                answerId = last.id
                partial = last.parcial && recovered.answered
                if (recovered.failed) turnError = last.text else if (recovered.answered) {
                    answered = true
                    answer = last.text
                }
            }
            // El torn pot haver programat avisos (remind): posa al dia
            // els jobs perquè l'alarma soni encara que tanquis l'app.
            if (isCompanionOrigin(source, epoch)) loadJobs()
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            turnError = turnFailed(source, epoch, rotllanaId, true, e)
        } finally {
            aturats.remove(rotllanaId) // un «atura» que arriba tard no amaga el proper error
            if (isCompanionOrigin(source, epoch)) {
                _rotllanaBusy.value = _rotllanaBusy.value - rotllanaId; endLive(rotllanaId)
                if (before.lastOrNull()?.kind == "question") followCrew(rotllanaId)
                flushLateSteer(rotllanaId, rotllana = true)
            }
            GregalNotifications.workFinished(appContext, answered && isCompanionOrigin(source, epoch), message, answer,
                target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "", origin = notificationOrigin,
                messageId = answerId)
        }
    }
}

/** Carrega els missatges programats i les estadístiques dels vents. */
fun GregalViewModel.loadProgramats() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val p = loadingOf("programats") { withContext(Dispatchers.IO) { source.api().getWindsProgramats() } }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _programatsError.value = null
            _programats.value = p
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            // Mateixa regla que la wiki: cap spinner etern si falla.
            _programatsError.value = e.message ?: "error"
            if (_programats.value == null) _programats.value = WindsProgramats(emptyList(), emptyList(), emptyList())
        }
    }
}

fun GregalViewModel.loadAutomations(wind: String = "") {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getWindAutomations(wind) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _automations.value = _automations.value + (wind to got)
            mirrorReminders(source, OfflineLogic.remindersOf(got.items), wind)
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            _automations.value = _automations.value + (wind to WindAutomations(emptyList(), WindAutomationCounts(), e.message ?: "error"))
            notify(appText("act.loadError", e.message.orEmpty()))
        }
    }
}

/** Fes-ho ara / pausa / reprèn / esborra; després refresca la llista global i la del vent. */
fun GregalViewModel.automationAction(item: WindAutomation, action: String, wind: String = "") {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val ok = withContext(Dispatchers.IO) { source.api().windAutomationAction(item.id, action) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            notify(appText(if (ok) "act.done.$action" else "act.failed"))
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) notify(appText("act.failedWhy", e.message.orEmpty()))
        }
        for (w in setOf("", wind, item.wind)) if (w == "" || _automations.value.containsKey(w)) loadAutomations(w)
        if (action == "delete" || action == "resume" || action == "pause") loadJobs()
    }
}

internal fun GregalViewModel.showTurnActions(windId: String, r: WindReply) {
    _turnActions.value = _turnActions.value + (windId to r.actions)
    r.chat?.let(::followChatJump)
    val name = _winds.value.firstOrNull { it.id == windId }?.name.orEmpty()
    mirrorReminders(_conn.value, r.actions.mapNotNull { a ->
        JobSchedule.parseInstant(a.atIso)?.let { MirroredReminder(a.id, windId, name, it, a.text) }
    }, null)
    if (r.actions.isNotEmpty()) refreshAutomations()
    else if (r.reminds.isNotEmpty()) notify(appText("app.vents.remindSet", r.reminds.joinToString(", ")))
}

fun GregalViewModel.jumpSeen() { _jumpSent.value = null }

/**
 * El vent ha obert un xat («fes un xat amb un grup de vents i parlem de…»): s'hi va i s'hi
 * diu el que hi volies dir, com si ho haguessis escrit allà. El grup respon al seu fil i,
 * si és feina, se la reparteix.
 */
internal fun GregalViewModel.followChatJump(jump: WindChatJump) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        val bare = jump.link.substringAfter(':')
        if (jump.link.startsWith("rot:")) {
            val list = try { withContext(Dispatchers.IO) { source.api().getRotllanes() } } catch (_: Exception) { return@launch }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _rotllanes.value = list
            if (list.none { it.id == bare }) return@launch
        } else if (_winds.value.none { it.id == bare }) return@launch
        // Si mentrestant has sortit dels Vents, no et mou de lloc: el xat queda a la llista.
        if (_screen.value != Screen.Company) return@launch
        openVentsChat(jump.link)
        if (jump.message.isBlank()) return@launch
        _jumpSent.value = jump.link
        if (jump.link.startsWith("rot:")) sendRotllanaMessage(bare, jump.message) else sendWindMessage(bare, jump.message)
    }
}

/** Desfà un avís o seguiment des de la seva targeta al xat. */
fun GregalViewModel.undoTurnAction(windId: String, a: WindTurnAction) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        val ok = withContext(Dispatchers.IO) { runCatching { source.api().windAutomationAction(a.id, "delete") }.getOrDefault(false) }
        if (!isCompanionOrigin(source, epoch)) return@launch
        if (ok) {
            _turnActions.value = _turnActions.value + (windId to _turnActions.value[windId].orEmpty().filter { it.id != a.id })
            forgetMirrored(source, a.id)
            notify(appText("act.done.delete"))
            refreshAutomations()
        } else notify(appText("act.failed"))
    }
}

/** Torna a llegir les llistes d'activitat ja obertes (global i per vent). */
fun GregalViewModel.refreshAutomations() { for (w in _automations.value.keys) loadAutomations(w) }

fun GregalViewModel.loadSaved(wind: String = "") {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getWindSaved(wind) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _saved.value = _saved.value + (wind to got)
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (_saved.value[wind] == null) _saved.value = _saved.value + (wind to emptyList())
            notify(appText("saved.loadError", e.message.orEmpty()))
        }
    }
}

fun GregalViewModel.openWindActivity(wind: String) {
    _windActivity.value = WindActivityFeed(wind)
    go(Screen.Activitat)
    loadWindActivity()
}

/** Obre el xat del vent; una novetat, pel seu missatge (com des de l'avís) i llegida a tot arreu. */
fun GregalViewModel.openWindActivityItem(item: WindActivityItem) {
    if (item.kind == "news" && item.ref.isNotBlank()) {
        _windActivity.value = _windActivity.value.let { f -> f.copy(items = f.items.map { if (it == item) it.copy(status = "read") else it }) }
        val source = _conn.value
        viewModelScope.launch(Dispatchers.IO) {
            try {
                val api = source.api()
                AvuiJson.novetat(api.get("/api/winds/novetats?id=" + java.net.URLEncoder.encode(item.ref, "UTF-8")).toString())
                    ?.let { MessageFocus.open("wind:" + item.wind, it.messageId) }
                api.post("/api/winds/novetats/read", JSONObject().put("ids", JSONArray().put(item.ref)))
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                // Sense xarxa es conserva el fil indicat per l'activitat.
            }
        }
    }
    openNoticeTarget("wind:" + item.wind, item.session)
}

/** La primera pàgina de nou o, amb `older`, la següent de més velles (`before` = l'«at» de l'última). */
fun GregalViewModel.loadWindActivity(older: Boolean = false) {
    val cur = _windActivity.value
    if (cur.loading || (older && (!cur.more || cur.items.isEmpty()))) return
    val before = if (older) cur.items.last().at else ""
    val source = _conn.value; val epoch = companionEpoch
    _windActivity.value = cur.copy(loading = true, error = null)
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getWindActivity(cur.wind, before, WIND_ACTIVITY_PAGE) }
            if (!isCompanionOrigin(source, epoch) || _windActivity.value.wind != cur.wind) return@launch
            _windActivity.value = _windActivity.value.copy(items = if (older) cur.items + got else got, loading = false, loaded = true,
                more = got.size == WIND_ACTIVITY_PAGE)
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch) || _windActivity.value.wind != cur.wind) return@launch
            _windActivity.value = _windActivity.value.copy(loading = false, loaded = true, error = e.message ?: "error")
        }
    }
}
