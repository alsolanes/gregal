package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.GregalViewModel.PetMsg
import xyz.solanes.gregal.GregalViewModel.TodayBrief
import xyz.solanes.gregal.GregalViewModel.WindLibraryState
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

    internal fun GregalViewModel.localAvailable(): Boolean = LocalServer.available(appContext)

    internal fun GregalViewModel.isCompanionOrigin(source: Conn, epoch: Long) =
        _conn.value == source && companionEpoch == epoch

    internal fun GregalViewModel.resetServerState() {
        companionEpoch++
        expertPolling.values.toList().forEach { it.cancel() }
        expertPolling.clear()
        crewPolling.values.toList().forEach { it.cancel() }
        crewPolling.clear()
        _crewStep.value = emptyMap()
        _crewProgress.value = emptyMap()
        windHistoryRequests.clear()
        selectedWindThreads.clear()
        rotllanaHistoryRequests.clear()
        _winds.value = emptyList()
        _avatarTheme.value = "folk"
        _me.value = MeInfo()
        _userName.value = ""
        _userColor.value = USER_DEFAULT_COLOR
        _userPhoto.value = null
        _offline.value = false
        probeJob?.cancel()
        probeJob = null
        _outbox.value = emptyList()
        _automations.value = emptyMap()
        _saved.value = emptyMap()
        _windActivity.value = WindActivityFeed()
        _notes.value = null
        _openNote.value = null
        _savedNotes.value = null
        notesQuery = NotesQuery()
        _turnActions.value = emptyMap()
        _suggestedNames.value = emptyList()
        _windChat.value = emptyMap()
        _windBusy.value = emptySet()
        _windLive.value = emptyMap()
        _lastWindReply.value = null
        _windNews.value = emptySet()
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
        _modelMeta.value = ModelMeta()
        _imagesSetting.value = null
        _tempestaModels.value = null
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
    internal fun GregalViewModel.onBackgrounded() {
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
    internal fun GregalViewModel.pauseBackgroundPolling() {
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
    internal fun GregalViewModel.onForegrounded() {
        // Un torn que s'ha quedat sense xarxa en segon pla segueix al servidor.
        if (_connected.value && !_sending.value) attachToRunning()
        if (_connected.value && !_conn.value.local) {
            // The look of the winds (theme, pack, face) may have changed on the desktop meanwhile.
            loadWinds()
            loadWindTasks()
            refreshWindNews()
        }
    }

    /** Switching views must not kill an in-flight phone turn or its embedded server. */
    internal fun GregalViewModel.workPreventsOriginSwitch(): Boolean = _sending.value || _windBusy.value.isNotEmpty() ||
        _rotllanaBusy.value.isNotEmpty() || (_conn.value.local && _windTasks.value.orEmpty().any { it.running })

    internal fun GregalViewModel.warnOriginBusy() = notify(if (_idioma.value == "en")
        "A turn is still running here. Finish it before switching where it runs."
        else "Aquí encara hi ha una feina en marxa. Acaba-la abans de canviar on s'executa.")

    /** Fes servir Gregal en aquest dispositiu (el mode per defecte). */
    internal fun GregalViewModel.useThisDevice(retries: Int = 3) {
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
    internal fun GregalViewModel.connectRemote(host: String, port: String, token: String) {
        if (workPreventsOriginSwitch()) { warnOriginBusy(); return }
        // La clau no és de cap compte: el nom d'un compte d'abans no hi pinta res.
        _usuari.value = ""
        prefsStore?.save(host, port, token, "")
        useRemote(Conn(host, port, token, ""))
        connect { go(Screen.Company) }
    }

    /** Reprèn la connexió desada en obrir l'app. */
    internal fun GregalViewModel.startSaved(p: Prefs) {
        when {
            p.target == Prefs.TARGET_LOCAL && localAvailable() -> useThisDevice(retries = 3)
            // Sense token (has sortit o la sessió ha caducat) toca entrar de nou.
            p.host.isNotBlank() && p.token.isNotBlank() -> {
                setConn(Conn(p.host, p.port, p.token, p.usuari))
                WindWatch.schedule(appContext)
                connect(retries = 8) { go(landing()) }
            }
        }
    }

    /** Torna a la pantalla de connexió per triar un altre servidor. */
    internal fun GregalViewModel.switchServer() = disconnect()

    internal fun GregalViewModel.handleWindAskEvent(e: GregalApi.WindStreamEvent, threadId: String = "", rotllana: Boolean = false) {
        when (e) {
            is GregalApi.WindStreamEvent.SteerUnread -> if (threadId.isNotEmpty()) {
                val k = (if (rotllana) "rot:" else "wind:") + threadId
                lateSteer[k] = lateSteer[k].orEmpty() + e.texts
            }
            is GregalApi.WindStreamEvent.Ask -> _windAsks.value = _windAsks.value.filter { it.key != e.ask.key } + e.ask
            is GregalApi.WindStreamEvent.AskResolved -> _windAsks.value = _windAsks.value.filter { it.key != e.key }
            // Una targeta per document, com a Codi; la bombolla en directe ha de quedar l'última.
            is GregalApi.WindStreamEvent.DocChanged -> if (!rotllana) {
                _windChat.update { chats ->
                    val cur = chats[threadId].orEmpty()
                    if (cur.any { it.doc?.id == e.doc.id }) chats else {
                        val at = if (cur.lastOrNull()?.streaming == true) cur.lastIndex else cur.size
                        chats + (threadId to cur.toMutableList().apply { add(at, PetMsg("pet", e.doc.title, kind = "doc", doc = e.doc)) })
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
    internal fun GregalViewModel.loadWindAsks() {
        val c = _conn.value
        if (c.host.isBlank() && !c.local) return // sense servidor: res a preguntar
        viewModelScope.launch {
            try { _windAsks.value = withContext(Dispatchers.IO) { c.api().getWindAsks() } }
            catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    internal fun GregalViewModel.loadEncarrecs(wind: String) {
        val c = _conn.value; val epoch = companionEpoch
        if (c.host.isBlank() && !c.local) return
        viewModelScope.launch {
            try {
                val items = withContext(Dispatchers.IO) { c.api().windEncarrecs(wind) }
                if (isCompanionOrigin(c, epoch)) _encarrecs.value = _encarrecs.value + (wind to items)
            } catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    /** Atura o reprèn un encàrrec i torna a llegir la llista (i el vent, que torna a treballar). */
    internal fun GregalViewModel.encarrecAction(wind: String, id: String, action: String) {
        val c = _conn.value
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) { runCatching { c.api().encarrecAction(id, action) }.isSuccess }
            if (!ok) notify(appText("act.failed"))
            loadEncarrecs(wind)
        }
    }

    /** Respon: aprovar o rebutjar, o triar una opció (o escriure-la). Desbloqueja el torn. */
    internal fun GregalViewModel.answerWindAsk(key: String, approve: Boolean = false, answer: String = "", secret: String = "", remember: Boolean = false) {
        val c = _conn.value
        val wind = _windAsks.value.firstOrNull { it.key == key }?.wind.orEmpty()
        _windAsks.value = _windAsks.value.filter { it.key != key }
        viewModelScope.launch {
            try { withContext(Dispatchers.IO) { c.api().answerWindAsk(key, approve, answer, secret, remember) } }
            catch (e: Exception) { if (e is CancellationException) throw e; notify(e.message.orEmpty()); return@launch }
            if ((approve || answer.isNotBlank()) && wind.isNotBlank() && wind !in _windBusy.value) watchResumedWind(wind)
        }
    }

    /** El torn aparcat continua al servidor, fora d'aquest xat: el fil ensenya que treballa i,
     *  quan arriba el missatge (la resposta o una altra pregunta), el llegeix i deixa de dir-ho. */
    internal fun GregalViewModel.watchResumedWind(windId: String) {
        if (windId in _windResuming.value) return
        _windResuming.value = _windResuming.value + windId
        val before = _windChat.value[windId]?.size ?: 0
        viewModelScope.launch {
            try {
                repeat(360) {
                    delay(2500)
                    if (windId in _windBusy.value) return@launch
                    loadWindChat(windId)
                    val now = _windChat.value[windId].orEmpty()
                    if (now.size > before && now.lastOrNull()?.from != "user") { loadWindAsks(); return@launch }
                }
            } finally { _windResuming.value = _windResuming.value - windId }
        }
    }

    internal fun GregalViewModel.loadWebs() {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val items = withContext(Dispatchers.IO) {
                    val api = c.api()
                    // Cada part per separat: els túnels són només de l'administrador (403 si no).
                    val shares = runCatching { api.get("/api/shares") }.getOrNull()
                    val apps = runCatching { api.get("/api/apps") }.getOrNull()
                    val powers = runCatching { api.get("/api/server/powers") }.getOrNull()
                    if (shares == null && apps == null && powers == null) throw java.io.IOException("no server")
                    parseWebs(api.base, shares, apps, powers)
                }
                _webs.value = WebsState(items, loaded = true)
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                _webs.value = _webs.value.copy(loaded = true, error = e.message.orEmpty())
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

    internal fun GregalViewModel.loadTodayBrief() {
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

