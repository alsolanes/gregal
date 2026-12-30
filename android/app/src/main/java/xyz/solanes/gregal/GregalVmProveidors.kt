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

/** Primer cop en local sense cap clau: el xat demana connectar un proveïdor. */
private fun GregalViewModel.hintMissingKey() { loadProviders() }

fun GregalViewModel.loadCatalog() {
    val c = _conn.value
    viewModelScope.launch {
        try {
            val entries = parseCatalog(withContext(Dispatchers.IO) { c.api().providersJson() })
            if (_conn.value == c) _catalog.value = entries
        } catch (e: Exception) {
            if (_conn.value == c) _provMsg.value = appText("app.status.providers", e.message.orEmpty())
        }
    }
}

/**
 * Clau + preset en un pas, com el web: la clau es desa (al dispositiu, al
 * magatzem de claus) i tots els rols passen al proveïdor triat.
 */
fun GregalViewModel.connectProvider(name: String, key: String, verify: Boolean = false, onUnverified: () -> Unit = {}, onOk: () -> Unit = {}) {
    if (name.isBlank() || key.isBlank() || _providerSetupBusy.value) return
    val c = _conn.value
    val usePreset = _catalog.value.any { it.name == name }
    _providerSetupBusy.value = true
    _provMsg.value = ""
    viewModelScope.launch {
        try {
            if (verify && c.local && usePreset) {
                val status = withContext(Dispatchers.IO) { c.api().checkProviderKey(name, key) }
                if (_conn.value != c) return@launch
                when (status) {
                    "rejected" -> {
                        _provMsg.value = if (_idioma.value == "ca") "El proveïdor ha rebutjat la clau. Revisa-la i torna-ho a provar."
                            else "The provider rejected the key. Check it and try again."
                        return@launch
                    }
                    "available" -> Unit
                    else -> { onUnverified(); return@launch }
                }
            }
            withContext(Dispatchers.IO) {
                if (_conn.value != c) return@withContext
                val api = c.api()
                api.setProviderKey(name, key)
                if (_conn.value == c && usePreset) api.presetProvider(name)
            }
            if (_conn.value != c) return@launch
            _provMsg.value = appText("app.setup.ready")
            refresh()
            loadProviders()
            loadModels()
            onOk()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (_conn.value == c) _provMsg.value = appText("app.menu.providerSaveError", e.message.orEmpty())
        } finally {
            if (_conn.value == c) _providerSetupBusy.value = false
        }
    }
}

/**
 * Afegeix un proveïdor nou al servidor (nom + URL + clau). En mode
 * servidor el proveïdor viu a la configuració del servidor: aquí només
 * s'hi envia l'ordre i es refresca el que es veu.
 */
fun GregalViewModel.addProvider(nom: String, url: String, key: String, onOk: () -> Unit = {}) {
    if (_providerSetupBusy.value) return
    val problema = problemaProveidor(nom, url)
    if (problema != null) {
        _provMsg.value = appText(problema)
        return
    }
    if (key.isBlank()) {
        _provMsg.value = appText("app.setup.errKey")
        return
    }
    val c = _conn.value
    _providerSetupBusy.value = true
    _provMsg.value = ""
    viewModelScope.launch {
        try {
            val msg = withContext(Dispatchers.IO) {
                if (_conn.value != c) return@withContext ""
                c.api().addProvider(nom, url, key)
            }
            if (_conn.value != c) return@launch
            _provMsg.value = msg.ifBlank { appText("app.setup.ready") }
            refresh()
            loadProviders()
            loadCatalog()
            loadModels()
            onOk()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (_conn.value == c) _provMsg.value = appText("app.menu.providerSaveError", e.message.orEmpty())
        } finally {
            if (_conn.value == c) _providerSetupBusy.value = false
        }
    }
}

fun GregalViewModel.setConn(c: Conn) {
    if (_conn.value != c) resetServerState()
    _conn.value = c
    if (prefsReady) _windAutonomous.value = prefsStore.autonomousFor(c)
}

/**
 * Entra amb usuari i contrasenya (POST /api/login).
 *
 * Aixo es fa ABANS de tenir connexio: no hi ha token encara, i per tant
 * no es pot fer servir la connexio desada. El token que torna es desa i
 * a partir d'aqui tot va com sempre.
 *
 * Amb un servidor sense usuaris configurats aquest cami no serveix (no
 * hi ha comptes): es queda el camp de token de sempre.
 */
fun GregalViewModel.entra(host: String, port: String, usuari: String, contrasenya: String) {
    if (_signingIn.value) return
    _signingIn.value = true
    viewModelScope.launch {
        try {
            val api = GregalApi(baseUrlOf(host, port), "")
            val tok = withContext(Dispatchers.IO) { api.login(usuari, contrasenya) }
            if (tok.isBlank()) {
                notify(appText("app.status.loginNoToken"))
                return@launch
            }
            _usuari.value = usuari.trim()
            // Ja hi ets: la invitació oberta des d'un enllaç (si n'hi havia) ha fet la seva feina.
            _pendingInvite.value = null
            prefsStore?.save(host, port, tok, usuari)
            useRemote(Conn(host, port, tok, usuari.trim()))
            connect { go(Screen.Company) }
        } catch (e: Exception) {
            val m = e.message ?: ""
            notify(if (m.contains("401")) appText("app.status.loginInvalid")
                else appText("app.status.loginFailed", m.take(120)))
        } finally {
            _signingIn.value = false
        }
    }
}

internal fun GregalViewModel.offerPhonePairing(link: PhonePairLink?) {
    if (link != null && workPreventsOriginSwitch()) { warnOriginBusy(); return }
    if (link != null) _pendingInvite.value = null
    _phonePairing.value = link
}

internal fun GregalViewModel.finishPhonePairing(link: PhonePairLink, token: String) {
    if (_phonePairing.value !== link || token.isBlank()) return
    _phonePairing.value = null
    connectRemote(link.host, link.port, token)
}

/** L'enllaç d'una invitació: l'app es posa a aquell servidor, a punt per crear el compte amb el codi. */
fun GregalViewModel.openInvite(link: InviteLink) { _phonePairing.value = null; _pendingInvite.value = link }

/** «Ara no»: es torna on eres (si ja estaves connectat). */
fun GregalViewModel.dismissInvite() { _pendingInvite.value = null }

/**
 * Respon el servidor abans d'entrar? (GET /api/health sense token, com la
 * finestra Connexió de l'escriptori): «locked» un Gregal amb comptes (401),
 * «open» un Gregal sense comptes, «other» respon però no és un Gregal,
 * «down» no respon.
 */
suspend fun GregalViewModel.probeServer(host: String, port: String): String = withContext(Dispatchers.IO) {
    try {
        val c = java.net.URL(baseUrlOf(host, port) + "/api/health").openConnection() as java.net.HttpURLConnection
        c.connectTimeout = 5_000
        c.readTimeout = 5_000
        c.instanceFollowRedirects = false
        try {
            when (c.responseCode) {
                401 -> "locked"
                200 -> {
                    val o = runCatching { JSONObject(c.inputStream.bufferedReader().use { it.readText() }) }.getOrNull()
                    if (o?.optString("status") == "ok" && o.optString("protocol") == "gregal.v1") "open" else "other"
                }
                else -> "other"
            }
        } finally { c.disconnect() }
    } catch (e: Exception) {
        if (e is CancellationException) throw e
        "down"
    }
}

fun GregalViewModel.registerAccount(host: String, port: String, code: String, user: String, password: String) {
    if (_registering.value) return
    _registering.value = true
    viewModelScope.launch {
        try {
            val api = GregalApi(baseUrlOf(host, port), "")
            withContext(Dispatchers.IO) { api.post("/api/register", org.json.JSONObject().put("code", code.trim()).put("name", user.trim()).put("password", password)) }
            notify(if (_idioma.value == "ca") "Compte creat. Entrant…" else "Account created. Signing in…")
            entra(host, port, user, password)
        } catch (e: Exception) {
            val needsNew = e.message.orEmpty().contains("request a new invitation")
            notify(if (needsNew) { if (_idioma.value == "ca") "No s’ha pogut crear el compte. Demana un codi nou a l’administrador." else "Could not create the account. Ask the administrator for a new code." } else { if (_idioma.value == "ca") "No s’ha pogut crear el compte: comprova el codi i les dades." else "Could not create the account: check the invitation and details." })
        } finally { _registering.value = false }
    }
}

internal fun GregalViewModel.appText(key: String, vararg args: Any?): String = tr(_idioma.value, key, *args)

/** Un avís per a la persona: si porta l'excepció crua d'un servidor que no
 *  respon («failed to connect to /10.0.2.2 (port …) after 15000ms»), en
 *  paraules. Unes 60 crides hi passen `e.message`. */
fun GregalViewModel.notify(t: String) {
    if (rawNetworkError(t)) goOffline(_conn.value)
    _notice.value = errorText(_idioma.value, t)
}

fun GregalViewModel.clearNotice() { _notice.value = "" }

/**
 * Si en obrir l'app aquesta sessió ja té un torn corrent (l'havies
 * començat abans o des de l'escriptori), el torna a mostrar en viu.
 */
internal fun GregalViewModel.attachToRunning() {
    if (!_v2Runs.value || _sending.value) return
    viewModelScope.launch {
        val api = _conn.value.api()
        val act = try { withContext(Dispatchers.IO) { api.getActive() } } catch (_: Exception) { null } ?: return@launch
        if (_sending.value || act.id <= 0) return@launch
        val lastUser = _msgs.value.lastOrNull { it.role == "user" }?.text?.trim()
        if (act.task.isNotBlank() && lastUser != act.task.trim()) push(ChatMsg("user", act.task))
        val started = try { java.time.Instant.parse(act.startedAt).toEpochMilli() } catch (_: Exception) { System.currentTimeMillis() }
        _sending.value = true
        _turnStart.value = started
        turnErrorShown = false
        answerId = 0L
        beginTurn()
        updateWork { it.copy(started = started) }
        var ok = false
        try {
            // Posa't al dia: només els events posteriors a l'últim
            // run_queued d'aquest id (registres antics reutilitzaven ids).
            val id = act.id.toLong()
            // El que aquest ViewModel ja ha pintat (un torn que s'ha
            // quedat sense xarxa) no es torna a pintar.
            val seen = eventCursor
            val mine = mutableListOf<DurableEvent>()
            var cur = 0L
            while (true) {
                val page = withContext(Dispatchers.IO) { api.getEvents(cur, 500, sessioApp, runId = id) }
                for (e in page.events) if (e.runId == id) {
                    if (e.kind == "run_queued") mine.clear()
                    mine += e
                }
                if (page.next <= cur || page.events.size < 500) { cur = maxOf(cur, page.next); break }
                cur = page.next
            }
            if (cur > eventCursor) eventCursor = cur
            mine.filter { it.id > seen && it.kind !in setOf("run_completed", "run_failed", "run_cancelled") }.forEach { receiveDurable(it, mine) }
            // Només el que el servidor encara espera: una aprovació ja contestada
            // (abans de perdre la xarxa, o des de l'escriptori) no torna a sortir.
            act.pending?.let { dropAnswered(it) }
            ok = followRun(api, RunV2(id = id, startedAt = act.startedAt), mine)
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            showError(requestMessage(e))
        }
        endTurn(!ok)
        _sending.value = false
        _turnStart.value = 0L
        _statusLine.value = ""
        refresh()
    }
}

internal fun GregalViewModel.dropAnswered(pending: List<String>) {
    if (_approve.value?.key?.let { it !in pending } == true) _approve.value = null
    if (_question.value?.key?.let { it !in pending } == true) _question.value = null
    needsYouSettled()
}

/** Ja no hi ha cap aprovació ni pregunta per contestar: fora l'avís «et necessita». */
internal fun GregalViewModel.needsYouSettled() {
    if (_approve.value == null && _question.value == null) GregalNotifications.needsYouDone(appContext)
}

/** Prova la connexió i carrega l'estat; `retries` per a l'arrencada (servidor que encara s'engega). */
fun GregalViewModel.connect(retries: Int = 0, onOk: () -> Unit = {}) {
    val epoch = companionEpoch
    val attempt = viewModelScope.launch {
        var left = retries
        // Amb còpia al mòbil, els vents surten de seguida (abans: la portada buida
        // «comença amb una colla» uns segons) i el servidor els posa al dia.
        val source = _conn.value
        val cached = if (!source.local) cachedRoster(source) else null
        if (!isCompanionOrigin(source, epoch)) return@launch
        if (cached != null && _winds.value.isEmpty()) showRoster(cached)
        while (epoch == companionEpoch) {
            try {
                if (_conn.value.local) ensureLocal()
                if (epoch != companionEpoch) return@launch
                // Amb còpia al mòbil, un servidor que no contesta no fa esperar
                // tres temps d'espera seguits (45 s): una prova curta i, si res, la còpia.
                val src = _conn.value
                if (cached != null &&
                    !withContext(Dispatchers.IO) { src.api().forProbe().serverAnswers() }) {
                    if (!isCompanionOrigin(src, epoch)) return@launch
                    enterOffline(src, cached, onOk)
                    return@launch
                }
                if (!isCompanionOrigin(src, epoch)) return@launch
                connectOnce()
                syncAgentLanguage()
                if (!isCompanionOrigin(src, epoch)) return@launch
                onOk()
                // No bloquegen la portada: els vents es carreguen ja.
                launch { syncCollective() }
                launch { syncProfile() }
                launch { syncAccountLook() }
                launch { syncUserPhoto() }
                launch { syncJobAlarms() }
                _offline.value = false
                val items = withContext(Dispatchers.IO) { offlineStore(src)?.outbox().orEmpty() }
                if (!isCompanionOrigin(src, epoch)) return@launch
                _outbox.value = items
                loadWinds()
                loadRotllanes()
                _ventsOpen.value?.takeIf { it.startsWith("rot:") }?.let { followCrew(it.substringAfter(':')) }
                if (!_conn.value.local) { loadAutomations(""); flushOutbox() }
                hintMissingKey()
                restoreLocalSession()
                return@launch
            } catch (e: CancellationException) {
                throw e
            } catch (e: LocalServerException) {
                if (epoch != companionEpoch) return@launch
                // El backend del dispositiu no arrenca: ho diu la pantalla
                // de connexió amb el log; reintentar no ho arreglarà sol.
                _connected.value = false
                notify(appText("app.local.failed", e.message.orEmpty()))
                return@launch
            } catch (e: Exception) {
                if (epoch != companionEpoch) return@launch
                // Servidor que no respon però amb còpia al mòbil: s'obre amb
                // la còpia i es reprova sol (abans: pantalla de connexió).
                val src = _conn.value
                if (cached != null && isUnreachable(e)) {
                    enterOffline(src, cached, onOk)
                    return@launch
                }
                val offline = (e.message ?: "").let { it.contains("failed to connect", true) || it.contains("timed out", true) || it.contains("refused", true) }
                if (left-- > 0 && offline) {
                    notify(appText("app.work.reconnecting"))
                    delay(2500)
                    continue
                }
                _connected.value = false
                // La sessió desada ja no val (compte esborrat, contrasenya canviada):
                // cap a entrar, amb el motiu a la vista i sense el token mort.
                // Amb una clau (sense usuari) també: abans sortia un avís que la
                // benvinguda de primer cop tapava, i no sabies per què.
                if (isUnauthorized(e.message) && !_conn.value.local) {
                    prefsStore?.save(_conn.value.host, _conn.value.port, "", _conn.value.user)
                    _signInReason.value = appText(if (_conn.value.user.isBlank()) "app.server.keyRejected" else "app.server.sessionExpired")
                    go(Screen.Pairing)
                    return@launch
                }
                notify(connectionMessage(e))
                return@launch
            }
        }
    }
    connectionAttempt = attempt
    attempt.invokeOnCompletion {
        if (connectionAttempt === attempt) {
            openingNotice.value = null
            restoringSession.value = false
        }
    }
}

internal suspend fun GregalViewModel.connectOnce(reconnecting: Boolean = false) {
    val source = _conn.value
    val epoch = companionEpoch
    val api = source.api().let { if (reconnecting) it.forProbe() else it }
    // Health és només descoberta: un servidor antic pot no tenir
    // l'endpoint i això no ha d'impedir connectar per la via v1.
    // Les tres peticions són independents: en paral·lel, l'arrencada
    // espera la més lenta en lloc de la suma de les tres.
    val (health, me, st) = coroutineScope {
        val health = async(Dispatchers.IO) { try { api.health() } catch (_: Exception) { null } }
        // Qui ets en aquest servidor: un compte que no és admin no pot veure
        // els jobs ni GitHub, i l'app no els ha de demanar (sortia un error).
        // Un servidor antic sense /api/me és d'un sol usuari: admin.
        val me = async(Dispatchers.IO) { try { api.me() } catch (_: Exception) { null } }
        val st = async(Dispatchers.IO) { api.getState() }
        Triple(health.await(), me.await(), st.await())
    }
    if (!isCompanionOrigin(source, epoch)) throw CancellationException("Connection changed")
    // El servidor diu com se'l pot trobar. Es desa per a la propera
    // arrencada i per quan siguem fora de casa.
    health?.net?.let { n ->
        val lan = n.lanIps.firstOrNull { it == ServerPick.lanIpOf(_conn.value.host) }
            ?: n.lanIps.firstOrNull().orEmpty()
        if (lan.isNotBlank() || n.publicHost.isNotBlank()) {
            ServerNet.hydrate(lan, n.publicHost)
            prefsOrNull?.let { pr ->
                if (lan.isNotBlank()) pr.lanIp = lan
                if (n.publicHost.isNotBlank()) pr.hostExterior = n.publicHost
            }
        }
    }
    _v2Runs.value = health?.supportsV2Interactive() == true
    _isAdmin.value = me?.admin ?: true
    if (_conn.value == source) _me.value = me ?: MeInfo()
    _state.value = st
    // Obrir l'app ha de mostrar la conversa on eres, no un xat buit.
    if (_msgs.value.isEmpty() && st.transcript.isNotEmpty()) _msgs.value = st.transcript
    choosingServer = false
    _connected.value = true
    _signInReason.value = ""
    clearNotice()
    // El token de push es registra en connectar, no només quan algú encén
    // el Vigilant: amb l'app tancada l'avís ha d'arribar igual (dots i
    // Duet el donen d'alta a la primera obertura). No bloqueja: obre fil.
    try { VentsPush.ensureRegistered(appContext) } catch (_: Throwable) {}
    attachToRunning()
}

/** El teu nom i el color de l'avatar, del perfil del compte: els mateixos que a la web. */
private suspend fun GregalViewModel.syncProfile() {
    val c = _conn.value
    try {
        val p = withContext(Dispatchers.IO) { c.api().profile() }
        if (_conn.value == c) showProfile(p)
    } catch (e: Exception) {
        // Un servidor sense /api/profile: es queda el nom del compte.
        if (e is CancellationException) throw e
    }
}

private fun GregalViewModel.showProfile(p: Map<String, String>) {
    _userName.value = p[USER_NAME_KEY].orEmpty()
    _userColor.value = p[USER_COLOR_KEY]?.takeIf { v -> userColors.any { it.color == v } } ?: USER_DEFAULT_COLOR
}

/**
 * Desa «Com et dius» i el color al perfil, perquè la web i els altres dispositius
 * els vegin. Només hi van les claus que han canviat: el servidor es queda la més
 * nova de cada clau, i un color vell del mòbil no ha de trepitjar el que s'ha triat a la web.
 */
fun GregalViewModel.saveUserProfile(name: String, color: String, onSaved: () -> Unit) {
    val c = _conn.value
    val changes = buildMap {
        name.trim().let { if (it != _userName.value) put(USER_NAME_KEY, it) }
        if (color != _userColor.value) put(USER_COLOR_KEY, color)
    }
    if (changes.isEmpty()) { onSaved(); return }
    viewModelScope.launch {
        try {
            val merged = withContext(Dispatchers.IO) { c.api().saveProfile(changes, System.currentTimeMillis()) }
            if (_conn.value == c) { showProfile(merged); onSaved() }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            notify(appText("app.prefs.userSaveFailed", e.message.orEmpty().take(120)))
        }
    }
}

/** Baixa la foto de /api/me amb la clau; si no carrega, es queden les inicials. */
private suspend fun GregalViewModel.syncUserPhoto() {
    val c = _conn.value
    val path = _me.value.photo
    val img = if (path.isEmpty()) null else try {
        withContext(Dispatchers.IO) { decodeChatBytes(c.api().profilePhoto(path)) }
    } catch (e: Exception) {
        if (e is CancellationException) throw e
        null
    }
    if (_conn.value == c && _me.value.photo == path) _userPhoto.value = img
}

/** «Puja una foto»: els bytes de la imatge triada al selector de fotos. */
fun GregalViewModel.uploadUserPhoto(uri: Uri) {
    val max = 40L * 1024 * 1024
    viewModelScope.launch {
        val size = withContext(Dispatchers.IO) { uriSize(appContext, uri) }
        if (size > max) { notify(appText("app.off.fileTooLarge", 40, size / 1024 / 1024)); return@launch }
        val raw = withContext(Dispatchers.IO) {
            try {
                appContext.contentResolver.openInputStream(uri)?.use { readCapped(it, max) }
            } catch (_: Exception) { null } catch (_: OutOfMemoryError) { null }
        }
        if (raw == null) notify(appText("app.off.fileReadError")) else uploadUserPhoto(raw)
    }
}

fun GregalViewModel.uploadUserPhoto(bytes: ByteArray) {
    val c = _conn.value
    changeUserPhoto(c) {
        // Una foto enorme pot no cabre a la memòria en descodificar-la: es diu, no es tanca l'app.
        val ready = try { photoForUpload(bytes) } catch (_: OutOfMemoryError) { null }
        val (body, type) = ready ?: throw ApiException(appText("app.prefs.userPhotoBad"))
        c.api().uploadProfilePhoto(body, type)
    }
}

/** «Treu la foto»: tornen les inicials. */
fun GregalViewModel.removeUserPhoto() {
    val c = _conn.value
    changeUserPhoto(c) { c.api().deleteProfilePhoto() }
}

private fun GregalViewModel.changeUserPhoto(c: Conn, call: () -> String) {
    viewModelScope.launch {
        try {
            val path = withContext(Dispatchers.IO) { call() }
            if (_conn.value != c) return@launch
            _me.value = _me.value.copy(photo = path)
            syncUserPhoto()
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            notify(appText("app.prefs.userPhotoFailed", e.message.orEmpty().take(120)))
        }
    }
}

fun GregalViewModel.refresh() {
    viewModelScope.launch {
        try {
            _state.value = withContext(Dispatchers.IO) { _conn.value.api().getState() }
        } catch (e: Exception) {
            notify(appText("app.status.refresh", e.message.orEmpty()))
        }
    }
}

/** Afegeix una imatge (SAF Uri) com a data URL, màxim 3 i 8MB. */
fun GregalViewModel.addImage(uri: Uri) {
    if (_pendingImgs.value.size >= 3) { notify(appText("app.status.imageLimit")); return }
    val mime = try { appContext.contentResolver.getType(uri) ?: "" } catch (_: Exception) { "" }
    if (!mime.startsWith("image/")) { notify(appText("app.status.imageType")); return }
    // Mida primer, lectura i base64 a IO: una foto gran no ha de penjar la UI.
    viewModelScope.launch {
        when (val r = readUriBase64(appContext, uri, 8L * 1024 * 1024)) {
            is UriRead.Ok ->
                if (_pendingImgs.value.size >= 3) notify(appText("app.status.imageLimit"))
                else _pendingImgs.value = _pendingImgs.value + "data:$mime;base64,${r.base64}"
            is UriRead.TooLarge -> notify(appText("app.status.imageLarge"))
            UriRead.Unreadable -> notify(appText("app.status.imageRead"))
            is UriRead.Failed -> notify(appText("app.status.imageError", r.message))
        }
    }
}

fun GregalViewModel.removeImage(i: Int) {
    _pendingImgs.value = _pendingImgs.value.filterIndexed { k, _ -> k != i }
}

/** Envia al xat (/api/chat) o a l'agent (/api/agent) segons el mode. */
fun GregalViewModel.answerQuestion(key: String, answer: String) {
    val q = _question.value ?: return
    _question.value = null
    val label = appText("app.chat.questionAnswer", answer.ifBlank { appText("app.chat.questionEmpty") })
    if (workId != 0L) step(StepKind.Info, label) else push(ChatMsg("assistant", label, "activity"))
    setActivity("model", appText("app.work.thinking"))
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().answerQuestion(key, answer) }
        } catch (e: Exception) {
            // Si el servidor ja l'ha donada per caducada (404) no és cap
            // error de l'usuari: l'agent continua sol.
            if (!(e.message ?: "").contains("404")) {
                notify(appText("app.status.questionSend", e.message.orEmpty()))
            }
        }
    }
    if (q.callId.isEmpty()) _statusLine.value = ""
}

fun GregalViewModel.send(text: String, forceAgent: Boolean = false, persistent: Boolean = false) {
    val t = text.trim()
    if (t.isEmpty() || _sending.value) return
    // La cua v2 ja serialitza per sessió. Amb la via antiga mantenim el
    // comportament anterior de guardar el text fins que quedi lliure.
    if (_state.value.agentBusy && !_v2Runs.value) {
        queueAfterBusy(t, persistent = persistent)
        return
    }
    val imgs = _pendingImgs.value.take(3)
    _pendingImgs.value = emptyList()
    push(ChatMsg("user", t))
    if (imgs.isNotEmpty()) push(ChatMsg("user", "🖼️×${imgs.size}"))
    runTurn(t, imgs, forceAgent, persistent)
}

// --- #retro ---

/** Obre el #retro d'un torn (0 = l'últim acabat) i, si encara no té xat, l'engega. */
fun GregalViewModel.openRetro(runId: Long = 0L) {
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
fun GregalViewModel.sendRetro(text: String, thread: String = "") {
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

fun GregalViewModel.setRetroMood(persona: String) {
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
fun GregalViewModel.fixRetro(messageId: String) {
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

fun GregalViewModel.reactRetro(messageId: String, emoji: String) {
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
private fun GregalViewModel.isAgentMode(m: String) = m in setOf("code", "inspect", "goal", "autonomous", "debug")

/**
 * Un torn sencer: obre el treball plegable, consumeix els events en ordre
 * (un sol fil, el principal) i el tanca. Els events no es llancen en
 * corrutines soltes: abans el torn es donava per acabat abans de pintar
 * la resposta final.
 */
internal fun GregalViewModel.runTurn(t: String, imgs: List<String>, forceAgent: Boolean = false, persistent: Boolean = false) {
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
                answered = runV2Turn(t, mode, if (agentMode) imgs else emptyList(), persistent)
                failed = !answered
            } else {
                val path = if (agentMode) "/api/agent" else "/api/chat"
                val payload = JSONObject().put(if (agentMode) "task" else "message", t)
                if (persistent) payload.put("persistent", true)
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
                queueAfterBusy(t, alreadyShown = true, persistent = persistent)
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
            send(next.text, persistent = next.persistent)
        } else if (stopRequested) _queue.value = emptyList()
    }
}

/** Compara els models (operació explícita; no duplica el cost dels torns normals). */
fun GregalViewModel.parallel(text: String) {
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

fun GregalViewModel.github(tool: String, action: String, number: Int = 0, query: String = "", repo: String = "") {
    viewModelScope.launch {
        _github.value = withContext(Dispatchers.IO) { _conn.value.api().github(tool, action, number, query, repo) }
    }
}

// --- office: puja, llegeix, edita, baixa (el fitxer viu al mòbil) ---

fun GregalViewModel.officeUpload(name: String, dataB64: String) {
    _office.value = OfficeDoc(name = name, result = appText("app.off.uploading"))
    viewModelScope.launch {
        val up = withContext(Dispatchers.IO) { _conn.value.api().officeUpload(name, dataB64) }
        if (up.error.isNotBlank() || up.id.isBlank()) { _office.value = up; return@launch }
        val read = withContext(Dispatchers.IO) { _conn.value.api().officeRead(up.id) }
        _office.value = read.copy(path = up.path, kind = read.kind.ifBlank { up.kind })
    }
}

/** Adjunta un document (PDF o Office) al xat: el puja i torna la ruta
 *  perquè el compositor hi posi «@ruta». El servidor n'afegeix el text en
 *  enviar i l'agent el pot llegir sencer (pdf_read) o editar (pdf_edit). */
fun GregalViewModel.attachDocument(uri: Uri, onReady: (String) -> Unit) {
    uploadForDraft(uri, false) { path ->
        if (path != null) {
            notify(appText("app.composer.docAdded", _office.value.name))
            onReady(path)
        }
    }
}

fun GregalViewModel.attachImage(uri: Uri, onReady: (String) -> Unit) {
    uploadForDraft(uri, true) { it?.let(onReady) }
}

/** Read the metadata off the UI thread, and always upload to the connection
 * that owned the file picker. An upload cannot follow a later sign-in. */
internal fun GregalViewModel.uploadForDraft(uri: Uri, image: Boolean, done: (String?) -> Unit): Job {
    val conn = _conn.value
    val owner = windDrafts
    fun current() = owner === windDrafts && _conn.value == conn
    return viewModelScope.launch {
        var result: String? = null
        // Base64 plus a decoded image can consume much of the Android heap.
        // Keep only one file open at a time, even across different threads.
        owner.uploadGate.lock()
        try {
            if (!current()) return@launch
            var name = withContext(Dispatchers.IO) {
                val column = android.provider.OpenableColumns.DISPLAY_NAME
                runCatching {
                    appContext.contentResolver.query(uri, arrayOf(column), null, null, null)?.use { c ->
                        if (c.moveToFirst()) c.getString(c.getColumnIndexOrThrow(column)) else null
                    }
                }.getOrNull().orEmpty()
            }
            if (!current()) return@launch
            if (image && !isImageName(name)) name = "imatge-" + System.currentTimeMillis() + ".jpg"
            if (!image && !isOfficeName(name)) {
                notify(appText("app.off.fileTypeError", name))
                return@launch
            }
            val limit = if (image) 20 else 25
            val read = readUriBase64(appContext, uri, limit * 1024L * 1024L)
            if (!current()) return@launch
            when (read) {
                is UriRead.Ok -> {
                    val jpeg = if (image) withContext(Dispatchers.Default) { heicToJpegBase64(read.base64) } else null
                    if (!current()) return@launch
                    if (jpeg != null) name = name.substringBeforeLast('.') + ".jpg"
                    val up = withContext(Dispatchers.IO) { conn.api().officeUpload(name, jpeg ?: read.base64) }
                    if (!current()) return@launch
                    if (up.error.isNotBlank() || up.path.isBlank() || image && up.id.isBlank()) {
                        notify(appText("app.composer.docError", up.error.ifBlank { name }))
                        return@launch
                    }
                    result = if (image) {
                        val label = up.name.ifBlank { name }.filterNot { it in "[]\r\n" }
                        "![$label](gregal-image:" + up.id + ") " + appendDocMention("", up.path).trim()
                    } else {
                        _office.value = up.copy(result = "")
                        up.path
                    }
                }
                is UriRead.TooLarge -> notify(appText("app.off.fileTooLarge", limit,
                    if (read.size > 0) read.size / 1024 / 1024 else limit))
                UriRead.Unreadable -> notify(appText("app.off.fileReadError"))
                is UriRead.Failed -> notify(appText("app.off.fileOpenError", read.message))
            }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (current()) notify(appText("app.off.fileReadError"))
        } finally {
            owner.uploadGate.unlock()
            done(result.takeIf { current() })
        }
    }
}

fun GregalViewModel.officeEdit(op: String, sheet: String = "", cell: String = "",
               value: String = "", find: String = "", replace: String = "") {
    val id = _office.value.id
    if (id.isBlank()) return
    _office.value = _office.value.copy(result = appText("app.off.applying"), error = "")
    viewModelScope.launch {
        val r = withContext(Dispatchers.IO) {
            _conn.value.api().officeEdit(id, op, sheet, cell, value, find, replace)
        }
        _office.value = _office.value.copy(
            text = r.text.ifBlank { _office.value.text },
            result = r.result, error = r.error)
    }
}

/** Baixa el fitxer editat (per desar-lo al mòbil des de Screens). */
suspend fun GregalViewModel.officeDownloadBytes(): ByteArray? {
    val id = _office.value.id
    if (id.isBlank()) return null
    return try {
        withContext(Dispatchers.IO) { _conn.value.api().officeDownload(id) }
    } catch (_: Exception) { null }
}

fun GregalViewModel.officeClear() { _office.value = OfficeDoc() }

/** Un enllaç de document d'una resposta (el PDF que ha fet un vent): es baixa i s'obre. */
fun GregalViewModel.downloadServerDoc(url: String, label: String = "") = downloadFile(url, label)

/** L'enllaç és un fitxer per baixar aquí (send_file, un fitxer publicat, un document), no una web. */
fun GregalViewModel.isDeliveredFile(url: String): Boolean = serverFileLink(url) != null

/**
 * Un fitxer que l'agent t'ha enviat: es baixa en streaming a la memòria cau,
 * sempre del servidor connectat i amb la seva clau, i, si és un APK, s'obre
 * l'instal·lador; si no, es desa a Descàrregues i s'obre amb el visor.
 */
fun GregalViewModel.downloadFile(url: String, label: String = "") {
    val api = _conn.value.api()
    val base = api.base
    // L'enllaç pot dur una altra adreça del mateix servidor (la de casa,
    // tocat des de fora): sempre es demana a la base connectada. El d'una
    // altra web no es baixa aquí.
    val path = serverFileLink(url)
    if (path == null) { notify(appText("app.files.downloadFailed", url)); return }
    val abs = base.trimEnd('/') + path
    val token = if (FileLinks.sameServer(abs, base)) api.token else ""
    val fallback = label.ifBlank { if (isServerDocLink(path)) serverDocName(path, "document") else "fitxer" }
    val shown = FileLinks.fileName(abs, null, fallback)
    val ctx = appContext
    // Un segon toc mentre es baixa no en comença una altra.
    if (!FileDelivery.begin(abs)) return
    notify(appText("app.composer.docDownloading", shown))
    viewModelScope.launch {
        val msg = try {
            val d = withContext(Dispatchers.IO) {
                FileDelivery.download(ctx, abs, token, if (token.isNotBlank()) sessioApp else "", fallback) { pct ->
                    if (pct in 1..99 && pct % 10 == 0) notify(appText("app.files.progress", shown, pct))
                }
            }
            val saved = !FileLinks.isApk(d.name, d.mime) && withContext(Dispatchers.IO) { FileDelivery.copyToDownloads(ctx, d) }
            if (AppVisibility.foreground) openDelivered(ctx, d, saved) else {
                // En segon pla Android no deixa obrir l'instal·lador ni el
                // visor: s'obre en tornar a l'app (resumePendingInstall).
                pendingOpen = PendingOpen(d, asked = false, saved = saved)
                appText("app.files.onReturn", d.name)
            }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            appText("app.files.downloadFailed", e.message.orEmpty())
        } finally {
            FileDelivery.end(abs)
        }
        notify(msg)
    }
}

/** Obre el fitxer baixat (un APK, amb l'instal·lador) i torna l'avís que toca. */
private fun GregalViewModel.openDelivered(ctx: android.content.Context, d: Delivered, saved: Boolean): String = when {
    !FileLinks.isApk(d.name, d.mime) -> {
        FileDelivery.open(ctx, d)
        if (saved) appText("app.off.downloadSaved", d.name) else appText("app.files.opened", d.name)
    }
    FileDelivery.open(ctx, d) -> appText("app.files.installing", d.name)
    else -> { pendingOpen = PendingOpen(d, asked = true); appText("app.files.allowInstall", d.name) }
}

/** Un fitxer del servidor connectat (send_file, un fitxer publicat, un
 *  document): el camí relatiu, o null si és d'una altra web o no és un fitxer. */
fun GregalViewModel.serverFileLink(url: String): String? {
    val c = _conn.value
    val hosts = buildSet {
        if (c.host.isNotBlank()) { add(c.host.trim().lowercase()); add(ServerPick.lanIpOf(c.host).lowercase()) }
        if (ServerNet.lanIp.isNotBlank()) add(ServerNet.lanIp.lowercase())
        if (ServerNet.exteriorHost.isNotBlank()) add(ServerNet.exteriorHost.lowercase())
        runCatching { java.net.URI(c.api().base).host }.getOrNull()?.let { add(it.lowercase()) }
    }
    return FileLinks.deliveredPath(url, hosts)
}

/** Tornes a l'app: el fitxer que s'ha acabat de baixar en segon pla s'obre
 *  ara, i l'APK que esperava el permís d'instal·lar s'instal·la. */
fun GregalViewModel.resumePendingInstall(ctx: android.content.Context) {
    val p = pendingOpen ?: return
    if (!FileDelivery.opensOnReturn(p, potInstalar(ctx))) return
    pendingOpen = null
    if (p.file.file.exists()) notify(openDelivered(ctx, p.file, p.saved))
}

// --- proveïdors: claus api ---

fun GregalViewModel.loadProviders() {
    val c = _conn.value; val epoch = companionEpoch; val request = ++providerRead
    viewModelScope.launch {
        try {
            val (entries, images) = withContext(Dispatchers.IO) { c.api().getProvidersAndImages() }
            if (isCompanionOrigin(c, epoch) && request == providerRead) {
                _providers.value = entries
                _imagesSetting.value = images
                _needsProvider.value = entries.none { it.canListModels() }
            }
        } catch (e: CancellationException) { throw e } catch (e: Exception) {
            if (isCompanionOrigin(c, epoch) && request == providerRead) _provMsg.value = appText("app.status.providers", e.message.orEmpty())
        }
    }
}

fun GregalViewModel.setProviderKey(name: String, key: String) {
    val c = _conn.value
    _provMsg.value = appText("app.status.providerSaving")
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { if (_conn.value == c) c.api().setProviderKey(name, key) }
            if (_conn.value != c) return@launch
            _provMsg.value = appText("app.menu.keySaved")
            loadProviders()
            loadModels()
        } catch (e: Exception) {
            if (_conn.value == c) _provMsg.value = appText("app.menu.providerSaveError", e.message.orEmpty())
        }
    }
}

/**
 * Tria d'on surten les imatges: "" = automàtic (treu el rol), "off" =
 * desactivades, o «proveïdor/model» d'un model d'imatges.
 */
fun GregalViewModel.setImageModel(ref: String) {
    val c = _conn.value
    val (provider, model) = when (ref) {
        "" -> "" to ""
        // «off» no necessita proveïdor, però se n'envia un de conegut per si el servidor el demana.
        "off" -> (_imagesSetting.value?.provider?.ifBlank { null }
            ?: _providers.value.firstOrNull()?.name.orEmpty()) to "off"
        else -> ref.substringBefore('/') to ref.substringAfter('/')
    }
    // Optimista: la fila canvia de seguida; la recàrrega diu la veritat.
    _imagesSetting.value?.let { prev ->
        _imagesSetting.value = when (ref) {
            "" -> ImagesSetting("auto")
            "off" -> ImagesSetting("off")
            else -> prev.copy(mode = "model", provider = provider, model = model)
        }
    }
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { if (_conn.value == c) c.api().setImageModel(provider, model) }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (_conn.value == c) notify(appText("app.images.saveError", e.message.orEmpty()))
        }
        if (_conn.value == c) loadProviders()
    }
}

fun GregalViewModel.testProvider(name: String) {
    val c = _conn.value
    _provMsg.value = appText("app.status.providerTesting")
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { if (_conn.value == c) c.api().testProvider(name) }
            if (_conn.value == c) _provMsg.value = appText("app.menu.providerTested")
        } catch (e: Exception) {
            if (_conn.value == c) _provMsg.value = appText("app.menu.providerTestError", e.message.orEmpty())
        }
    }
}

// --- Torn en curs: treball plegable, text en viu, activitat ---
