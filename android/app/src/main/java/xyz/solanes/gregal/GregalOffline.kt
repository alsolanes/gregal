package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.GregalViewModel.PetMsg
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

    internal fun GregalViewModel.offlineStore(source: Conn = _conn.value): VentsOfflineStore? =
        if (source.local || source.host.isBlank()) null else VentsOffline.store(appContext, NotificationOrigins.of(source).id)

    internal fun GregalViewModel.reloadOutbox(source: Conn = _conn.value) { _outbox.value = offlineStore(source)?.outbox().orEmpty() }

    /** Errors de xarxa seguits abans de passar a la còpia del mòbil. */
    internal const val OFFLINE_STRIKES = 2

    /** Un episodi més curt que això no mereix cap avís de «ja torno a ser aquí». */
    internal const val OFFLINE_QUIET_MS = 20_000L

    internal fun GregalViewModel.showCachedWinds(raw: String) {
        val list = try { Vent.parse(raw) } catch (_: Exception) { return }
        _winds.value = list
        _avatarTheme.value = avatarThemeOf(raw)
        _activeWind.value = list.firstOrNull { it.id == _activeWind.value?.id } ?: list.firstOrNull()
    }

    internal fun GregalViewModel.cacheChat(source: Conn, windId: String) {
        val store = offlineStore(source) ?: return
        val msgs = _windChat.value[windId].orEmpty()
        viewModelScope.launch(Dispatchers.IO) { store.saveChat(windId, msgs) }
    }

    /** Obrir l'app sense servidor però amb còpia: dins, amb la còpia, i reprovant sol. */
    internal fun GregalViewModel.enterOffline(source: Conn, onOk: () -> Unit) {
        val store = offlineStore(source) ?: return
        _connected.value = true
        _signInReason.value = ""
        clearNotice()
        reloadOutbox(source)
        store.windsRaw()?.let { showCachedWinds(it) }
        goOffline(source)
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
     * Un sol error de xarxa no és «el servidor no hi és»: el túnel, el WiFi que
     * canvia a dades o un torn llarg fan fallar una petició i la següent ja va
     * bé. Abans, aquell únic error passava a la còpia i, pocs segons després,
     * el sondeig tornava a connectar: sortia el popup «el servidor torna a
     * respondre» molt sovint. Ara calen dos errors seguits ([OFFLINE_STRIKES]).
     */
    internal fun GregalViewModel.goOffline(source: Conn) {
        if (source.local || _conn.value != source) return
        if (!_offline.value) {
            if (++offlineStrikes < OFFLINE_STRIKES) return
            _offline.value = true
            _serverReach.value = false
            _offlineCopyAt.value = offlineStore(source)?.savedAt() ?: 0L
            offlineSince = System.currentTimeMillis()
        }
        startProbe(source)
    }

    /** Una petició ha anat bé: el comptador d'errors seguits torna a zero. */
    internal fun GregalViewModel.serverReached() { offlineStrikes = 0 }

    /** Reprova el servidor: de seguida i després cada cop més espaiat (fins a 1 min). */
    internal fun GregalViewModel.startProbe(source: Conn) {
        if (probeJob?.isActive == true) return
        watchNetwork()
        probeJob = viewModelScope.launch {
            var wait = 8_000L
            while (_offline.value && _conn.value == source) {
                delay(wait)
                val ok = withContext(Dispatchers.IO) { pingServer(source.host, source.port, source.token) }
                if (ok && backOnline(source)) return@launch
                wait = minOf(wait * 2, 60_000L)
            }
        }
    }

    /** «Torna-ho a provar» o la xarxa ha tornat: prova ara, sense esperar la propera passada. */
    internal fun GregalViewModel.retryServerNow() {
        val source = _conn.value
        if (source.local || !_offline.value) return
        probeJob?.cancel()
        probeJob = viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) { pingServer(source.host, source.port, source.token) }
            if (ok && backOnline(source)) return@launch
            probeJob = null
            startProbe(source)
        }
    }

    internal fun GregalViewModel.watchNetwork() {
        if (netCallback != null) return
        val cm = appContext.getSystemService(android.net.ConnectivityManager::class.java) ?: return
        val cb = object : android.net.ConnectivityManager.NetworkCallback() {
            override fun onAvailable(network: android.net.Network) {
                viewModelScope.launch { delay(1_500); retryServerNow() }
            }
        }
        try { cm.registerDefaultNetworkCallback(cb); netCallback = cb } catch (_: Exception) {}
    }


    /** El servidor torna: estat fresc, la llista, el xat obert i la cua surt. */
    internal suspend fun GregalViewModel.backOnline(source: Conn): Boolean {
        if (_conn.value != source) return true
        try { connectOnce() } catch (e: CancellationException) { throw e } catch (_: Exception) { return false }
        _offline.value = false
        _serverReach.value = true
        offlineStrikes = 0
        // Un tall de dos segons no és cap notícia: el popup només surt si de
        // debò has estat una estona amb la còpia del mòbil.
        val away = if (offlineSince > 0) System.currentTimeMillis() - offlineSince else 0L
        offlineSince = 0L
        syncAgentLanguage()
        syncJobAlarms()
        loadWinds()
        loadRotllanes()
        _ventsOpen.value?.takeIf { it.startsWith("wind:") }?.let { loadWindChat(it.substringAfter(':')) }
        loadAutomations("")
        reloadOutbox(source)
        val waiting = _outbox.value.size
        flushOutbox()
        if (waiting > 0 || away >= OFFLINE_QUIET_MS) notify(if (waiting > 0) appText("app.offline.backSending", waiting) else appText("app.offline.back"))
        return true
    }

    internal fun GregalViewModel.enqueueOffline(source: Conn, windId: String, text: String, ts: Long) {
        val store = offlineStore(source) ?: return
        val items = OfflineLogic.enqueue(store.outbox(), OutboxItem(windId, text, ts))
        store.saveOutbox(items)
        _outbox.value = items
        _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(_windChat.value[windId].orEmpty(), items, windId))
    }

    /** Treu un missatge de la cua abans que surti. */
    internal fun GregalViewModel.discardQueued(windId: String, ts: Long) {
        val store = offlineStore() ?: return
        val items = store.outbox().filterNot { it.wind == windId && it.ts == ts }
        store.saveOutbox(items)
        _outbox.value = items
        _windChat.value = _windChat.value + (windId to _windChat.value[windId].orEmpty().filterNot { it.kind == "queued" && it.ts == ts })
    }

    /** Envia el primer de la cua de cada vent lliure; en acabar cada torn, el següent. */
    internal fun GregalViewModel.flushOutbox() {
        val source = _conn.value
        if (source.local || _offline.value) return
        val store = offlineStore(source) ?: return
        for (item in OfflineLogic.nextToSend(store.outbox(), _windBusy.value)) {
            val rest = store.outbox().filterNot { it.wind == item.wind && it.ts == item.ts }
            store.saveOutbox(rest)
            _outbox.value = rest
            _windChat.value = _windChat.value + (item.wind to _windChat.value[item.wind].orEmpty().filterNot { it.kind == "queued" && it.ts == item.ts })
            sendWindMessage(item.wind, item.text, item.ts)
        }
    }

    /**
     * Els recordatoris del servidor desat també els vigila el mòbil: si a
     * l'hora el servidor no respon, l'avís surt igualment (VentWatch).
     */
    internal fun GregalViewModel.mirrorReminders(source: Conn, fresh: List<MirroredReminder>, wind: String?) {
        if (source.local) return
        val store = offlineStore(source) ?: return
        if (NotificationOrigins.remote(Prefs(appContext))?.id != NotificationOrigins.of(source).id) return
        val merged = OfflineLogic.mergeReminders(store.reminders(), fresh, wind)
        store.saveReminders(merged)
        VentWatch.expect(appContext, merged.map { it.at })
    }

    internal fun GregalViewModel.forgetMirrored(source: Conn, id: String) {
        val store = offlineStore(source) ?: return
        store.saveReminders(store.reminders().filterNot { it.id == id })
    }

    internal fun GregalViewModel.loadWinds() {
        val source = _conn.value
        val epoch = companionEpoch
        val request = ++windsRequest
        viewModelScope.launch {
            try {
                val raw = withContext(Dispatchers.IO) { source.api().getWindsRaw() }
                val list = Vent.parse(raw)
                if (!isCompanionOrigin(source, epoch) || request != windsRequest) return@launch
                _winds.value = list
                _avatarTheme.value = avatarThemeOf(raw)
                _activeWind.value = list.firstOrNull { it.id == _activeWind.value?.id } ?: list.firstOrNull()
                withContext(Dispatchers.IO) { offlineStore(source)?.saveWinds(raw) }
            } catch (e: Exception) {
                if (!isCompanionOrigin(source, epoch)) return@launch
                if (!source.local && isUnreachable(e)) {
                    val cached = withContext(Dispatchers.IO) { offlineStore(source)?.windsRaw() }
                    if (cached != null && _winds.value.isEmpty()) showCachedWinds(cached)
                    goOffline(source)
                    if (cached != null) return@launch
                }
                companyError(e)
            }
        }
    }

    internal fun GregalViewModel.loadWindLibrary() {
        if (_windLibrary.value.pending != null) return
        val source = _conn.value; val epoch = companionEpoch; val request = ++libraryRequest
        _windLibrary.value = _windLibrary.value.copy(loading = true, error = null)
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

    internal fun GregalViewModel.restoreWindLibrary(item: GregalApi.VentLibraryItem, onDone: (Boolean) -> Unit = {}) =
        mutateWindLibrary(item, null, true, true, onDone)

    internal fun GregalViewModel.assignWindLibrary(item: GregalApi.VentLibraryItem, target: Vent, memory: Boolean,
                          knowledge: Boolean, onDone: (Boolean) -> Unit = {}) =
        mutateWindLibrary(item, target, memory, knowledge, onDone)

    internal fun GregalViewModel.mutateWindLibrary(item: GregalApi.VentLibraryItem, target: Vent?, memory: Boolean,
                                  knowledge: Boolean, onDone: (Boolean) -> Unit) {
        if (_windLibrary.value.pending != null) { onDone(false); return }
        val source = _conn.value; val epoch = companionEpoch; val request = ++libraryRequest
        _windLibrary.value = _windLibrary.value.copy(pending = item.id, loading = false, error = null, success = false)
        viewModelScope.launch {
            try {
                require(if (target == null) item.restorable else target.id != item.wind.id && (memory || knowledge))
                val api = source.api()
                val before = withContext(Dispatchers.IO) { api.getWindLibrary() }
                if (!isCompanionOrigin(source, epoch) || request != libraryRequest) return@launch
                val current = before.singleOrNull { it.id == item.id }
                check(current != null && item.sameInformation(current)) { "libraryChanged" }
                val targetId = target?.id ?: item.wind.id
                val activeBefore = before.singleOrNull { it.kind == "active" && it.wind.id == targetId }
                if (target != null) check(activeBefore?.wind == target) { "libraryChanged" }
                // Restoring after an uncertain response reconciles first: do not duplicate the POST.
                if (target == null && activeBefore != null) {
                    check(libraryRestoreMatches(item, activeBefore)) { "libraryConflict" }
                } else {
                    withContext(Dispatchers.IO) {
                        if (target == null) api.restoreWindLibrary(item.id)
                        else api.assignWindLibrary(item.id, target.id, memory, knowledge)
                    }
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val after = withContext(Dispatchers.IO) { api.getWindLibrary() }
                val active = after.singleOrNull { it.kind == "active" && it.wind.id == targetId }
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
                        e.message == "libraryChanged" -> "app.library.changed"
                        e.message == "libraryConflict" || e.message.orEmpty().contains("HTTP 409") -> "app.library.conflict"
                        else -> "app.library.saveError"
                    }
                    _windLibrary.value = _windLibrary.value.copy(pending = null, error = appText(key))
                    onDone(false)
                }
            }
        }
    }

    internal fun GregalViewModel.libraryRestoreMatches(source: GregalApi.VentLibraryItem, active: GregalApi.VentLibraryItem): Boolean =
        source.wind.copy(kit = "") == active.wind.copy(kit = "") &&
            (source.memory.isBlank() || active.memory.contains(source.memory.trim())) &&
            (source.knowledge.isBlank() || active.knowledge.contains(source.knowledge.trim())) &&
            source.skills.all { sk -> active.skills.any { it == sk } }

    internal fun GregalViewModel.libraryAssignmentMatches(source: GregalApi.VentLibraryItem, before: GregalApi.VentLibraryItem,
                                         after: GregalApi.VentLibraryItem, memory: Boolean, knowledge: Boolean): Boolean {
        fun merge(old: String, incoming: String): String = when {
            incoming.isBlank() -> old
            old.isBlank() -> incoming
            old.contains(incoming.trim()) -> old
            else -> old.trimEnd('\r', '\n') + "\n\n" + incoming
        }
        return before.wind == after.wind &&
            after.memory == (if (memory) merge(before.memory, source.memory) else before.memory) &&
            after.knowledge == (if (knowledge) merge(before.knowledge, source.knowledge) else before.knowledge) &&
            after.skills.sortedBy { it.nom } == (if (knowledge) (before.skills + source.skills).distinctBy { it.nom }
                else before.skills).sortedBy { it.nom }
    }

    internal fun GregalViewModel.loadWindProfile(id: String) {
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

    internal suspend fun GregalViewModel.windCards(windId: String): org.json.JSONObject {
        val source = _conn.value; val epoch = companionEpoch
        val result = withContext(Dispatchers.IO) { source.api().get("/api/winds/cards?wind=" + java.net.URLEncoder.encode(windId, "UTF-8")) }
        if (!isCompanionOrigin(source, epoch)) throw IllegalStateException("Connection changed")
        return result
    }
    internal suspend fun GregalViewModel.windCardAction(windId: String, action: String, id: String = "", title: String = "", prompt: String = ""): org.json.JSONObject {
        val source = _conn.value; val epoch = companionEpoch
        val payload = org.json.JSONObject().put("wind", windId).put("action", action).put("id", id).put("title", title).put("prompt", prompt)
        val result = withContext(Dispatchers.IO) { source.api().post("/api/winds/cards", payload) }
        if (!isCompanionOrigin(source, epoch)) throw IllegalStateException("Connection changed")
        return result
    }

    /** Activa una vigilància de l'ofici: una rutina del vent (POST /api/winds/rutina), com a l'escriptori. */
    internal fun GregalViewModel.activateTradeWatch(windId: String, watch: VentTradeWatch, lang: String, onDone: (Boolean) -> Unit = {}) {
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

    internal fun GregalViewModel.updateWindKnowledge(id: String, text: String, onDone: (Boolean) -> Unit = {}) {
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

    internal fun GregalViewModel.createWind(name: String, color: String, role: String, style: String = "pso", persona: String = "", id: String = "", avatar: String = "", onDone: (Boolean) -> Unit = {}) {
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

    internal fun GregalViewModel.loadRotllanes() {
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

    internal fun GregalViewModel.createRotllana(name: String, members: List<String>, onError: () -> Unit = {}, onDone: () -> Unit = {}, onOpened: (String) -> Unit = {}) {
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

    internal fun GregalViewModel.editRotllana(rot: Rotllana, onDone: (Boolean) -> Unit = {}) {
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

    internal fun GregalViewModel.deleteRotllana(id: String) {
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

    internal fun GregalViewModel.loadRotllanaChat(id: String) {
        val source = _conn.value; val epoch = companionEpoch
        if (_rotllanaBusy.value.contains(id)) { _rotllanaChatLoading.value = _rotllanaChatLoading.value - id; return }
        val request = (rotllanaHistoryRequests[id] ?: 0L) + 1
        rotllanaHistoryRequests[id] = request
        val skeleton = _rotllanaChat.value[id].isNullOrEmpty()
        if (skeleton) _rotllanaChatLoading.value = _rotllanaChatLoading.value + id
        viewModelScope.launch {
            try {
                val msgs = withContext(Dispatchers.IO) { source.api().getRotllanaChat(id) }
                if (isCompanionOrigin(source, epoch) && request == rotllanaHistoryRequests[id] &&
                    !_rotllanaBusy.value.contains(id))
                    _rotllanaChat.value = _rotllanaChat.value + (id to ventsRecency.restore(source, "rot", id, msgs))
            } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
            finally { if (skeleton) _rotllanaChatLoading.value = _rotllanaChatLoading.value - id }
        }
    }

    /** Últim text de vent: de l'historial si en porta, si no el text directe. */
    internal fun GregalViewModel.lastPetText(hist: List<PetMsg>, fallback: String): String =
        hist.lastOrNull { it.from == "pet" }?.text.orEmpty().ifBlank { fallback }

    internal fun GregalViewModel.sendRotllanaMessage(rotllanaId: String, rawMessage: String, wind: String = "") {
        // Com al xat 1:1: sense salts ni espais de més (un Enter de més deixava
        // la bombolla amb una línia buida).
        val message = rawMessage.trim()
        if (message.isEmpty()) return
        // El torn treballa: el missatge hi entra com a steer (sense aturar
        // res); si el servidor ja no té el torn viu, com a missatge nou.
        if (_rotllanaBusy.value.contains(rotllanaId)) {
            steerRotllana(rotllanaId, message)
            return
        }
        val source = _conn.value; val epoch = companionEpoch
        rotllanaHistoryRequests[rotllanaId] = (rotllanaHistoryRequests[rotllanaId] ?: 0L) + 1
        val before = _rotllanaChat.value[rotllanaId].orEmpty()
        _rotllanaBusy.value = _rotllanaBusy.value + rotllanaId
        live(rotllanaId) { VentLive() }
        val sentHistory = before + PetMsg("user", message, ts = System.currentTimeMillis())
        _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to sentHistory)
        viewModelScope.launch {
            var answered = false
            var answer = ""
            var partial = false
            var turnError = ""
            val target = "rot:$rotllanaId"
            val displayName = _rotllanes.value.firstOrNull { it.id == rotllanaId }?.name.orEmpty().ifBlank { if (_idioma.value == "en") "Group" else "Grup" }
            GregalNotifications.workStarted(appContext, target, displayName)
            try {
                try {
                    // Directe primer; el done porta l'historial amb veus.
                    val buf = VentStreamText()
                    var streamSpeaker = ""
                    val (_, replyText, hist) = withContext(Dispatchers.IO) {
                        source.api().rotllanaChatStream(rotllanaId, message, wind) { e ->
                            if (!isCompanionOrigin(source, epoch)) return@rotllanaChatStream
                            when (e) {
                                // Batec del transport: el servidor és viu, no és progrés.
                                is GregalApi.VentStreamEvent.Ping -> live(rotllanaId) { it.copy(lastEventAt = System.currentTimeMillis()) }
                                is GregalApi.VentStreamEvent.Phase -> {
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
                                        commitRotllanaStreamBubble(rotllanaId, buf.take(), streamSpeaker)
                                        live(rotllanaId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                        dropStreamingBubble(rotllanaId, rotllana = true)
                                    }
                                }
                                is GregalApi.VentStreamEvent.Activity -> {
                                    live(rotllanaId) { it.copy(phase = e.phase, tool = e.tool, step = e.step, writing = false) }
                                }
                                is GregalApi.VentStreamEvent.Token -> {
                                    buf.append(e.token)?.let { text ->
                                        live(rotllanaId) { it.copy(writing = true, receivedText = true) }
                                        setStreamingBubble(rotllanaId, text, rotllana = true)
                                    }
                                }
                                is GregalApi.VentStreamEvent.Tempesta -> live(rotllanaId) { it.copy(tempesta = e.agents) }
                                else -> handleWindAskEvent(e, rotllanaId, true)
                            }
                        }
                    }
                    if (!isCompanionOrigin(source, epoch)) return@launch
                    dropStreamingBubble(rotllanaId, rotllana = true)
                    _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to ventsRecency.completed(source, "rot", rotllanaId,
                        hist.ifEmpty { sentHistory + if (replyText.isBlank()) emptyList() else listOf(PetMsg("pet", replyText)) }, System.currentTimeMillis(), sentHistory))
                    partial = hist.lastOrNull { it.from == "pet" }?.parcial == true
                    replyText.let { if (it.isNotBlank()) { answered = true; answer = it } }
                } catch (_: StreamLost) {
                    val hist = awaitDetachedTurn(source, epoch, rotllanaId, true, "", message) ?: throw ApiException(appText("app.chat.turnFailed"))
                    if (!isCompanionOrigin(source, epoch)) return@launch
                    _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to ventsRecency.completed(source, "rot", rotllanaId, hist, System.currentTimeMillis(), sentHistory))
                    val last = hist.lastOrNull { it.from == "pet" }
                    partial = last?.parcial == true
                    if (!last?.text.isNullOrBlank()) { answered = true; answer = last?.text.orEmpty() }
                    detachedNoticeSeen(last, target)
                } catch (_: VentStreamUnavailable) {
                    dropStreamingBubble(rotllanaId, rotllana = true)
                    val (wind, text, hist) = withContext(Dispatchers.IO) { source.api().rotllanaChat(rotllanaId, message, wind) }
                    if (!isCompanionOrigin(source, epoch)) return@launch
                    val speaker = _winds.value.firstOrNull { it.id == wind }
                    _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to ventsRecency.completed(source, "rot", rotllanaId, hist.ifEmpty {
                        sentHistory + PetMsg("pet", text, wind, speaker?.name.orEmpty(), ts = System.currentTimeMillis())
                    }, System.currentTimeMillis(), sentHistory))
                    partial = hist.lastOrNull { it.from == "pet" }?.parcial == true
                    text.let { if (it.isNotBlank()) { answered = true; answer = it } }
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
                    target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "",
                    messageId = _rotllanaChat.value[rotllanaId].orEmpty().lastOrNull { it.from == "pet" }?.id.orEmpty())
            }
        }
    }

    /** Carrega els missatges programats i les estadístiques dels vents. */
    internal fun GregalViewModel.loadProgramats() {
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

    internal fun GregalViewModel.loadAutomations(wind: String = "") {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val got = withContext(Dispatchers.IO) { source.api().getWindAutomations(wind) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _automations.value = _automations.value + (wind to got)
                mirrorReminders(source, OfflineLogic.remindersOf(got.items), wind)
            } catch (e: Exception) {
                if (!isCompanionOrigin(source, epoch)) return@launch
                _automations.value = _automations.value + (wind to VentAutomations(emptyList(), VentAutomationCounts(), e.message ?: "error"))
                notify(appText("act.loadError", e.message.orEmpty()))
            }
        }
    }

    /** Fes-ho ara / pausa / reprèn / esborra; després refresca la llista global i la del vent. */
    internal fun GregalViewModel.automationAction(item: VentAutomation, action: String, wind: String = "") {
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

    internal fun GregalViewModel.showTurnActions(windId: String, r: VentReply) {
        _turnActions.value = _turnActions.value + (windId to r.actions)
        val name = _winds.value.firstOrNull { it.id == windId }?.name.orEmpty()
        mirrorReminders(_conn.value, r.actions.mapNotNull { a ->
            JobSchedule.parseInstant(a.atIso)?.let { MirroredReminder(a.id, windId, name, it, a.text) }
        }, null)
        if (r.actions.isNotEmpty()) refreshAutomations()
        else if (r.reminds.isNotEmpty()) notify(appText("app.vents.remindSet", r.reminds.joinToString(", ")))
    }

    /** Desfà un avís o seguiment des de la seva targeta al xat. */
    internal fun GregalViewModel.undoTurnAction(windId: String, a: VentTurnAction) {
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
    internal fun GregalViewModel.refreshAutomations() { for (w in _automations.value.keys) loadAutomations(w) }

    internal fun GregalViewModel.loadSaved(wind: String = "") {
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

    internal fun GregalViewModel.openWindActivity(wind: String) {
        _windActivity.value = VentActivityFeed(wind)
        go(Screen.Activitat)
        loadWindActivity()
    }

    /** Obre el xat del vent; una novetat, pel seu missatge (com des de l'avís) i llegida a tot arreu. */
    internal fun GregalViewModel.openWindActivityItem(item: VentActivityItem) {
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
                    // Sense xarxa o servidor antic: el xat s'obre pel final i, obert, el fil marca llegides les novetats del vent.
                }
            }
        }
        openVentsChat("wind:" + item.wind)
    }

    /** La primera pàgina de nou o, amb `older`, la següent de més velles (`before` = l'«at» de l'última). */
    internal fun GregalViewModel.loadWindActivity(older: Boolean = false) {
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

