package xyz.solanes.gregal

import xyz.solanes.gregal.GregalViewModel.CapPending
import xyz.solanes.gregal.GregalViewModel.CrewUi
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

fun GregalViewModel.loadCap() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val st = withContext(Dispatchers.IO) { source.api().cap(idioma.value) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val dismissed = capPrefs()?.getLong("dismissed", 0L) ?: 0L
            // Una proposta pendent es refà del fil: es pot acceptar també
            // després de tornar a obrir l'app.
            val pending = if (_cap.value.busy || _cap.value.going) _cap.value.pending
                else capPendingOf(st.history, dismissed)?.let { CapPending(it.first, it.second) }
            _cap.value = _cap.value.copy(state = st, loaded = true, loadError = false, dismissedTs = dismissed, pending = pending)
        } catch (_: Exception) {
            if (isCompanionOrigin(source, epoch)) _cap.value = _cap.value.copy(loaded = true, loadError = true)
        }
    }
}

/** Li diu una cosa a la mascota; amb force, l'usuari tria un altre camí per al mateix missatge. */
fun GregalViewModel.askCap(rawMessage: String, force: String = "") {
    val message = rawMessage.trim()
    if (message.isEmpty() || _cap.value.busy) return
    val source = _conn.value; val epoch = companionEpoch
    // L'hora del toc: la teva bombolla la porta des del primer fotograma,
    // no des que arriba la resposta (abans l'hora saltava en acabar).
    _cap.value = _cap.value.copy(busy = true, asked = message, askedAt = System.currentTimeMillis(),
        pending = null, error = false, failedText = "", live = "")
    viewModelScope.launch {
        try {
            // En directe: la resposta creix a la bombolla mentre s'escriu
            // (abans, 8-10 s de punts i el text sencer de cop). Un servidor
            // sense la ruta respon pel POST de sempre.
            val d = withContext(Dispatchers.IO) {
                val buf = WindStreamText()
                try {
                    source.api().capAskStream(message, idioma.value, force) { t ->
                        buf.append(t)?.let { text ->
                            if (isCompanionOrigin(source, epoch)) _cap.update { if (it.busy) it.copy(live = text) else it }
                        }
                    }
                } catch (_: WindStreamUnavailable) {
                    source.api().capAsk(message, idioma.value, force)
                }
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val st = _cap.value.state.copy(history = d.history, brief = "", briefCount = 0, pet = d.pet ?: _cap.value.state.pet)
            _cap.value = _cap.value.copy(state = st, busy = false, say = "", course = true, live = "",
                pending = if (d.delegates) CapPending(d.message.ifBlank { message }, d) else null)
            // «Endavant»: la proposta d'abans es fa ara, sense un altre botó.
            if (d.delegates && d.confirm) capGo()
        } catch (_: Exception) {
            if (isCompanionOrigin(source, epoch)) _cap.value = _cap.value.copy(busy = false, error = true, live = "",
                failedText = if (force.isBlank()) message else _cap.value.failedText)
        }
    }
}

private fun GregalViewModel.capPrefs(): android.content.SharedPreferences? =
    try { appContext.getSharedPreferences("gregal_cap", android.content.Context.MODE_PRIVATE) } catch (_: Exception) { null }

/** Endavant: fa el que la mascota ha decidit (o l'usuari ha triat). */
fun GregalViewModel.capGo() {
    val ui = _cap.value
    val p = ui.pending ?: return
    if (ui.going) return
    val d = p.decision
    if (d.action == "crew") {
        // «Endavant» ja és la confirmació: la colla es proposa i es convoca
        // sola (la fitxa ensenya qui hi és mentre arrenca).
        _cap.value = ui.copy(pending = null)
        crewFromCap = d.task.ifBlank { p.message }
        openCrew(d.task.ifBlank { p.message }); proposeCrew(d.task.ifBlank { p.message }, autoStart = true)
        return
    }
    val source = _conn.value; val epoch = companionEpoch
    _cap.value = ui.copy(going = true)
    viewModelScope.launch {
        try {
            val r = withContext(Dispatchers.IO) { source.api().capGo(p.message, idioma.value, d.winds, d.create, ui.course) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            // Els vents nous i la rotllana han de ser a la llista abans d'obrir-los:
            // la pantalla tanca un xat que no coneix.
            val ws = withContext(Dispatchers.IO) { source.api().getWinds() }
            val rots = withContext(Dispatchers.IO) { source.api().getRotllanes() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _winds.value = ws; _rotllanes.value = rots
            _cap.value = _cap.value.copy(pending = null, going = false)
            loadCap() // el fil ja porta l'enllaç a la conversa
            if (r.wind.isNotBlank()) { openVentsChat("wind:" + r.wind); sendWindMessage(r.wind, p.message) }
            else if (r.rotllana.isNotBlank()) { openVentsChat("rot:" + r.rotllana); sendRotllanaMessage(r.rotllana, p.message) }
            if (r.studying.isNotEmpty()) {
                val names = r.studying.mapNotNull { id -> ws.firstOrNull { it.id == id }?.name }
                notify(appText("app.cap.studying", capRotllanaName(names, idioma.value)))
            }
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) {
                _cap.value = _cap.value.copy(going = false)
                companyError(e)
            }
        }
    }
}

fun GregalViewModel.capToggleCourse() { _cap.value = _cap.value.copy(course = !_cap.value.course) }

/** Cuidar-la i jugar-hi: l'estat ve del servidor, les animacions són de l'app. */
fun GregalViewModel.capPlay(act: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val (pet, say, unlocked) = withContext(Dispatchers.IO) { source.api().capPlay(act, idioma.value) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val before = _cap.value.state.pet.level
            val now = System.currentTimeMillis()
            _cap.value = _cap.value.copy(state = _cap.value.state.copy(pet = pet), say = say, sayAt = now,
                levelUpAt = if (pet.level > before) now else _cap.value.levelUpAt,
                unlocked = if (unlocked.isNotEmpty()) unlocked else _cap.value.unlocked)
        } catch (_: Exception) { }
    }
}

/** «Ara no»: la proposta queda al fil però no torna a demanar resposta. */
fun GregalViewModel.capDismiss() {
    val ts = _cap.value.state.history.lastOrNull()?.ts ?: 0L
    capPrefs()?.edit()?.putLong("dismissed", ts)?.apply()
    _cap.value = _cap.value.copy(pending = null, dismissedTs = ts)
}

/** Torna a enviar el missatge que no ha arribat. */
fun GregalViewModel.capRetry() {
    val text = _cap.value.failedText.ifBlank { _cap.value.asked }
    if (text.isNotBlank()) askCap(text)
}

// --- Resums de les converses (la llista de Vents) ---

/** Últim missatge de cada conversa: la portada ja no carrega tots els fils. */
fun GregalViewModel.loadSummaries() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val m = withContext(Dispatchers.IO) { source.api().summaries() }
            if (isCompanionOrigin(source, epoch)) _summaries.value = m
        } catch (_: Exception) { }
    }
}

/**
 * Segueix qui treballa mentre la pantalla de Vents és visible (la crida ve d'un repeatOnLifecycle i s'atura
 * sola en segon pla). Quan una conversa acaba, en torna a llegir el resum i, si és oberta, el fil.
 */
suspend fun GregalViewModel.followRemoteWorking() {
    val source = _conn.value; val epoch = companionEpoch
    while (true) {
        val now = try { withContext(Dispatchers.IO) { source.api().windsWorking() } }
            catch (e: CancellationException) { throw e } catch (_: Exception) { null }
        if (now != null && isCompanionOrigin(source, epoch)) {
            val ended = RemoteWorkingLogic.finished(_remoteWorking.value, now)
            _remoteWorking.value = now
            if (ended.isNotEmpty()) loadSummaries()
            _ventsOpen.value?.takeIf { it in ended }?.let { key ->
                val id = key.substringAfter(':')
                if (key.startsWith("rot:")) { if (id !in _rotllanaBusy.value) loadRotllanaChat(id) }
                else if (id !in _windBusy.value) loadWindChat(id)
            }
        }
        delay(RemoteWorkingLogic.delayMs(now))
    }
}

fun GregalViewModel.renameCap(name: String) {
    val n = name.trim()
    if (n.isEmpty()) return
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val st = withContext(Dispatchers.IO) { source.api().capRename(n) }
            if (isCompanionOrigin(source, epoch)) _cap.value = _cap.value.copy(state = _cap.value.state.copy(name = st.name))
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
    }
}

fun GregalViewModel.openCrew(task: String = "") { _crew.value = CrewUi(task) }

fun GregalViewModel.closeCrew() { _crew.value = null }

/** L'error en paraules curtes: el codi i el que diu el servidor, o la xarxa. */
private fun GregalViewModel.crewErrorText(e: Exception): String {
    val m = (e.message ?: e.javaClass.simpleName).replace(Regex("\\s+"), " ").trim()
    return when (e) {
        is java.net.SocketTimeoutException -> appText("app.crew.errTimeout")
        is java.net.UnknownHostException, is java.net.ConnectException -> appText("app.crew.errNetwork")
        else -> m.take(180)
    }
}

fun GregalViewModel.proposeCrew(task: String, autoStart: Boolean = false) {
    if (task.isBlank()) return
    val source = _conn.value; val epoch = companionEpoch
    _crew.value = CrewUi(task, loading = true)
    viewModelScope.launch {
        try {
            val p = withContext(Dispatchers.IO) { source.api().crewPropose(task.trim(), idioma.value) }
            if (isCompanionOrigin(source, epoch) && _crew.value?.task == task) {
                _crew.value = CrewUi(task, proposal = p)
                if (autoStart) startCrew()
            }
        } catch (e: Exception) {
            if (_crew.value?.task == task) _crew.value = CrewUi(task, error = true, errorText = crewErrorText(e))
        }
    }
}

fun GregalViewModel.startCrew() {
    val ui = _crew.value ?: return
    val p = ui.proposal ?: return
    val source = _conn.value; val epoch = companionEpoch
    _crew.value = ui.copy(starting = true, error = false, errorText = "")
    viewModelScope.launch {
        val id = try {
            withContext(Dispatchers.IO) { source.api().crewStart(ui.task.trim(), idioma.value, p) }
        } catch (e: Exception) {
            _crew.value = ui.copy(starting = false, error = true, errorText = crewErrorText(e))
            return@launch
        }
        if (!isCompanionOrigin(source, epoch)) return@launch
        if (id.isBlank()) {
            _crew.value = ui.copy(starting = false, error = true, errorText = "no rotllana id")
            return@launch
        }
        // Ja ha començat al servidor: a partir d'aquí res no és «no s'ha
        // pogut fer» (tornar-hi crearia els vents nous dues vegades).
        _crew.value = null
        followCrew(id)
        crewFromCap?.let { task ->
            crewFromCap = null
            viewModelScope.launch {
                try {
                    withContext(Dispatchers.IO) { source.api().capLink("rot:$id", appText("app.cap.crewLink", oneLine(task, 60))) }
                    loadCap()
                } catch (_: Exception) { }
            }
        }
        // El fil ha de ser a la llista abans d'obrir-lo: la pantalla de
        // Vents tanca un id que no coneix.
        val list = try { withContext(Dispatchers.IO) { source.api().getRotllanes() } } catch (_: Exception) { null }
        if (!isCompanionOrigin(source, epoch)) return@launch
        loadWinds()
        if (list != null && list.any { it.id == id }) {
            _rotllanes.value = list
            loadRotllanaChat(id)
            openVentsChat("rot:$id")
        } else {
            loadRotllanes()
            notify(appText("app.crew.startedElsewhere"))
        }
    }
}

/** Follow only server-reported progress; retry transient failures without clearing it. */
fun GregalViewModel.followCrew(id: String) {
    if (id.isBlank() || crewPolling[id]?.isActive == true) return
    val source = _conn.value; val epoch = companionEpoch
    val job = viewModelScope.launch(start = kotlinx.coroutines.CoroutineStart.LAZY) {
        try {
            while (true) {
                val status = try {
                    withContext(Dispatchers.IO) { source.api().crewStatus(id) }
                } catch (e: CancellationException) { throw e } catch (_: Exception) { null }
                if (!isCompanionOrigin(source, epoch)) return@launch
                if (status != null) {
                    val step = status.step
                    // Mentre la colla treballa el pas no s'esborra: si el
                    // servidor en diu un sense text propi (o encara no en
                    // diu cap) es queda l'últim conegut. Esborrar-lo feia
                    // caure la capçalera a «hi pensa» i tornar al pas, un
                    // flaix cada pols.
                    _crewStep.value = when {
                        !status.running -> _crewStep.value - id
                        step in setOf("discussing", "waiting", "working") -> _crewStep.value + (id to step)
                        else -> _crewStep.value
                    }
                    _crewProgress.value = if (status.running)
                        _crewProgress.value + (id to CrewProgress(status.round, status.maxRounds, status.elapsedS, status.idleS, status.agents, status.files))
                    else _crewProgress.value - id
                    loadRotllanaChat(id)
                    if (!status.running) return@launch
                }
                delay(4000)
            }
        } finally {
            if (crewPolling[id] === kotlinx.coroutines.currentCoroutineContext()[Job]) crewPolling.remove(id)
        }
    }
    crewPolling[id] = job
    job.start()
}

fun GregalViewModel.loadCalaix(windId: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getCalaix(windId) }
            if (isCompanionOrigin(source, epoch)) _calaix.update { it + (windId to got) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
        }
    }
}

/** remove / clear / primary / add. Afegir un lloc el fa principal i torna a llegir el temps. */
fun GregalViewModel.calaixAction(windId: String, shelf: String, action: String, key: String? = null, item: Map<String, Any?>? = null) {
    val source = _conn.value; val epoch = companionEpoch
    // Treure una fila es veu al moment.
    if (action == "remove" && key != null) _calaix.update { m ->
        m + (windId to m[windId].orEmpty().map { sh -> if (sh.name == shelf) sh.copy(items = sh.items.filterNot { CalaixJson.rowKey(it) == key }) else sh })
    }
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) {
                val api = source.api()
                var d = api.calaixAction(windId, shelf, action, key, item)
                if (action == "add" && item?.get("primary") == true) d = api.calaixAction(windId, shelf, "primary", key, null)
                d
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _calaix.update { it + (windId to got) }
            if (got.any { it.kind == "places" }) loadWeather(windId)
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (isCompanionOrigin(source, epoch)) { companyError(e); loadCalaix(windId) }
        }
    }
}

fun GregalViewModel.loadWeather(windId: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getWeather(windId) }
            if (isCompanionOrigin(source, epoch)) _weather.update { if (got.place == null) it - windId else it + (windId to got) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
        }
    }
}

suspend fun GregalViewModel.searchWeatherPlaces(q: String): List<WeatherPlace> {
    val source = _conn.value
    return withContext(Dispatchers.IO) { source.api().searchWeatherPlaces(q) }
}

fun GregalViewModel.activateSquad(id: String, lang: String, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().activateSquad(id, lang) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            loadWinds(); loadWindsResum()
            onDone(true)
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (isCompanionOrigin(source, epoch)) { companyError(e); onDone(false) }
        }
    }
}

fun GregalViewModel.loadVentDetall(windId: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val mem = withContext(Dispatchers.IO) { source.api().getWindMemoria(windId) }
            val coneix = withContext(Dispatchers.IO) { source.api().listConeixements(windId) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _ventDetall.value = _ventDetall.value + (windId to (mem to coneix))
        } catch (_: Exception) { }
    }
}

fun GregalViewModel.saveVentMemoria(windId: String, memoria: String, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val readback = withContext(Dispatchers.IO) {
                val api = source.api()
                api.saveWindMemoria(windId, memoria)
                api.getWindMemoria(windId)
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            check(readback == memoria) { "Memory readback does not match" }
            val (_, coneix) = _ventDetall.value[windId] ?: ("" to emptyList())
            _ventDetall.value = _ventDetall.value + (windId to (readback to coneix))
            onDone(true)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) {
                companyError(e)
                onDone(false)
            }
        }
    }
}

fun GregalViewModel.saveConeixement(windId: String, c: GregalApi.Coneixement, onDone: () -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val nom = withContext(Dispatchers.IO) { source.api().saveConeixement(windId, c) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val (mem, coneix) = _ventDetall.value[windId] ?: ("" to emptyList())
            val nou = c.copy(nom = nom)
            _ventDetall.value = _ventDetall.value + (windId to (mem to (coneix.filterNot { it.nom == nom } + nou)))
            onDone()
        } catch (_: Exception) { }
    }
}

/** Llegeix un coneixement sencer (per a l'editor del perfil). */
suspend fun GregalViewModel.apiConeixement(windId: String, nom: String): GregalApi.Coneixement =
    withContext(Dispatchers.IO) { _conn.value.api().getConeixement(windId, nom) }

fun GregalViewModel.deleteConeixement(windId: String, nom: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().deleteConeixement(windId, nom) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val (mem, coneix) = _ventDetall.value[windId] ?: ("" to emptyList())
            _ventDetall.value = _ventDetall.value + (windId to (mem to coneix.filterNot { it.nom == nom }))
        } catch (_: Exception) { }
    }
}

/** Buida el xat amb un vent (DELETE /api/winds/chat): el vent es queda. */
fun GregalViewModel.clearWindChat(id: String) {
    val source = _conn.value; val epoch = companionEpoch
    val thread = selectedWindThreads[id].orEmpty()
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().clearWindChat(id, thread) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _windChat.value = _windChat.value + (id to emptyList())
            ventsRecency.clear(source, "wind", id)
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
    }
}

/** Canvia el nom d'un vent (el xat es queda amb el mateix id). */
fun GregalViewModel.renameWind(wind: Wind, name: String) {
    val clean = name.trim()
    if (clean.isEmpty() || clean == wind.name) return
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) {
                source.api().saveWind(clean, wind.color, wind.role, wind.style, wind.persona, id = wind.id)
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _winds.value = _winds.value.map { if (it.id == wind.id) it.copy(name = clean) else it }
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
    }
}

/** Canvia el títol d'una rotllana (mateix id i membres). */
fun GregalViewModel.renameRotllana(rot: Rotllana, name: String) {
    val clean = name.trim()
    if (clean.isEmpty() || clean == rot.name) return
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().saveRotllana(clean, rot.members, id = rot.id) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _rotllanes.value = _rotllanes.value.map { if (it.id == rot.id) it.copy(name = clean) else it }
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
    }
}

fun GregalViewModel.deleteWind(id: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().deleteWind(id) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (_activeWind.value?.id == id) _activeWind.value = null
            _windChat.value = _windChat.value - id
            ventsRecency.clear(source, "wind", id)
            if (_ventsOpen.value == "wind:$id") _ventsOpen.value = null
            loadWinds(); loadRotllanes()
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
    }
}

fun GregalViewModel.setActiveWind(w: Wind?) { _activeWind.value = w }

fun GregalViewModel.showWindCreator(show: Boolean, wind: Wind? = null) { _windCreator.value = show to wind }

// --- sessions d'un vent: fils separats d'un mateix vent ---
