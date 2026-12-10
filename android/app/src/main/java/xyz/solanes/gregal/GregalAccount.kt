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

    /** Primer cop en local sense cap clau: el xat demana connectar un proveïdor. */
    internal fun GregalViewModel.hintMissingKey() { loadProviders() }

    internal fun GregalViewModel.loadCatalog() {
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
    internal fun GregalViewModel.connectProvider(name: String, key: String, onOk: () -> Unit = {}) {
        if (name.isBlank() || key.isBlank() || _providerSetupBusy.value) return
        val c = _conn.value
        val usePreset = _catalog.value.any { it.name == name }
        _providerSetupBusy.value = true
        _provMsg.value = ""
        viewModelScope.launch {
            try {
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
    internal fun GregalViewModel.addProvider(nom: String, url: String, key: String, onOk: () -> Unit = {}) {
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

    internal fun GregalViewModel.setConn(c: Conn) {
        if (_conn.value != c) resetServerState()
        _conn.value = c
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
    internal fun GregalViewModel.entra(host: String, port: String, usuari: String, contrasenya: String) {
        if (_signingIn.value) return
        _signingIn.value = true
        viewModelScope.launch {
            try {
                val api = apiDirecte(host, port, "")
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

    /** L'enllaç d'una invitació: l'app es posa a aquell servidor, a punt per crear el compte amb el codi. */
    internal fun GregalViewModel.openInvite(link: InviteLink) { _pendingInvite.value = link }

    /** «Ara no»: es torna on eres (si ja estaves connectat). */
    internal fun GregalViewModel.dismissInvite() { _pendingInvite.value = null }

    /**
     * Respon el servidor abans d'entrar? (GET /api/health sense token, com la
     * finestra Connexió de l'escriptori): «locked» un Gregal amb comptes (401),
     * «open» un Gregal sense comptes, «other» respon però no és un Gregal,
     * «down» no respon.
     */
    internal suspend fun GregalViewModel.probeServer(host: String, port: String): String = withContext(Dispatchers.IO) {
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

    internal fun GregalViewModel.registerAccount(host: String, port: String, code: String, user: String, password: String) {
        if (_registering.value) return
        _registering.value = true
        viewModelScope.launch {
            try {
                val api = apiDirecte(host, port, "")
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
    internal fun GregalViewModel.notify(t: String) { _notice.value = if (rawNetworkError(t)) appText("app.status.unreachable") else t }
    internal fun GregalViewModel.clearNotice() { _notice.value = "" }

    /** Amaga la barra de baixada (en acabar o en sortir de la pantalla). */
    internal fun GregalViewModel.clearTransfer() { _transfer.value = null }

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
                    val page = withContext(Dispatchers.IO) { api.getEvents(cur, 500, sessioApp) }
                    for (e in page.events) if (e.runId == id) {
                        if (e.kind == "run_queued") mine.clear()
                        mine += e
                    }
                    if (page.next <= cur || page.events.size < 500) { cur = maxOf(cur, page.next); break }
                    cur = page.next
                }
                if (cur > eventCursor) eventCursor = cur
                mine.filter { it.id > seen && it.kind !in setOf("run_completed", "run_failed", "run_cancelled") }.forEach { receiveDurable(it) }
                // Només el que el servidor encara espera: una aprovació ja contestada
                // (abans de perdre la xarxa, o des de l'escriptori) no torna a sortir.
                act.pending?.let { dropAnswered(it) }
                ok = followRun(api, id)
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
    internal fun GregalViewModel.connect(retries: Int = 0, onOk: () -> Unit = {}) {
        viewModelScope.launch {
            var left = retries
            // Amb còpia al mòbil, els vents surten de seguida (abans: la portada buida
            // «comença amb una colla» uns segons) i el servidor els posa al dia.
            _conn.value.takeIf { !it.local && _winds.value.isEmpty() }?.let { src ->
                withContext(Dispatchers.IO) { offlineStore(src)?.windsRaw() }?.let { if (_conn.value == src && _winds.value.isEmpty()) showCachedWinds(it) }
            }
            while (true) {
                try {
                    if (_conn.value.local) ensureLocal()
                    // Amb còpia al mòbil, un servidor que no contesta no fa esperar
                    // tres temps d'espera seguits (45 s): una prova curta i, si res, la còpia.
                    val src = _conn.value
                    if (!src.local && offlineStore(src)?.windsRaw() != null &&
                        !withContext(Dispatchers.IO) { serverAnswers(src.host, src.port) }) {
                        enterOffline(src, onOk)
                        return@launch
                    }
                    connectOnce()
                    syncAgentLanguage()
                    onOk()
                    // No bloquegen la portada: els vents es carreguen ja.
                    launch { syncCollective() }
                    launch { syncProfile() }
                    launch { syncAccountLook() }
                    launch { syncUserPhoto() }
                    launch { syncJobAlarms() }
                    _offline.value = false
                    withContext(Dispatchers.IO) { reloadOutbox() }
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
                    // El backend del dispositiu no arrenca: ho diu la pantalla
                    // de connexió amb el log; reintentar no ho arreglarà sol.
                    _connected.value = false
                    notify(appText("app.local.failed", e.message.orEmpty()))
                    return@launch
                } catch (e: Exception) {
                    // Servidor que no respon però amb còpia al mòbil: s'obre amb
                    // la còpia i es reprova sol (abans: pantalla de connexió).
                    val src = _conn.value
                    if (!src.local && isUnreachable(e) && offlineStore(src)?.windsRaw() != null) {
                        enterOffline(src, onOk)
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
    }

    internal suspend fun GregalViewModel.connectOnce() {
        val source = _conn.value
        val api = source.api()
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
        _connected.value = true
        // El servidor ha contestat: un error de xarxa anterior ja no compta.
        serverReached()
        _signInReason.value = ""
        clearNotice()
        // El token de push es registra en connectar, no només quan algú encén
        // el Vigilant: amb l'app tancada l'avís ha d'arribar igual (dots i
        // Duet el donen d'alta a la primera obertura). No bloqueja: obre fil.
        try { VentsPush.ensureRegistered(appContext) } catch (_: Throwable) {}
        attachToRunning()
    }

    /** El teu nom i el color de l'avatar, del perfil del compte: els mateixos que a la web. */
    internal suspend fun GregalViewModel.syncProfile() {
        val c = _conn.value
        try {
            val p = withContext(Dispatchers.IO) { c.api().profile() }
            if (_conn.value == c) showProfile(p)
        } catch (e: Exception) {
            // Un servidor sense /api/profile: es queda el nom del compte.
            if (e is CancellationException) throw e
        }
    }

    internal fun GregalViewModel.showProfile(p: Map<String, String>) {
        _userName.value = p[USER_NAME_KEY].orEmpty()
        _userColor.value = p[USER_COLOR_KEY]?.takeIf { v -> userColors.any { it.color == v } } ?: USER_DEFAULT_COLOR
    }

    /**
     * Desa «Com et dius» i el color al perfil, perquè la web i els altres dispositius
     * els vegin. Només hi van les claus que han canviat: el servidor es queda la més
     * nova de cada clau, i un color vell del mòbil no ha de trepitjar el que s'ha triat a la web.
     */
    internal fun GregalViewModel.saveUserProfile(name: String, color: String, onSaved: () -> Unit) {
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
    internal suspend fun GregalViewModel.syncUserPhoto() {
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
    internal fun GregalViewModel.uploadUserPhoto(uri: Uri) {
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

    internal fun GregalViewModel.uploadUserPhoto(bytes: ByteArray) {
        val c = _conn.value
        changeUserPhoto(c) {
            // Una foto enorme pot no cabre a la memòria en descodificar-la: es diu, no es tanca l'app.
            val ready = try { photoForUpload(bytes) } catch (_: OutOfMemoryError) { null }
            val (body, type) = ready ?: throw ApiException(appText("app.prefs.userPhotoBad"))
            c.api().uploadProfilePhoto(body, type)
        }
    }

    /** «Treu la foto»: tornen les inicials. */
    internal fun GregalViewModel.removeUserPhoto() {
        val c = _conn.value
        changeUserPhoto(c) { c.api().deleteProfilePhoto() }
    }

    internal fun GregalViewModel.changeUserPhoto(c: Conn, call: () -> String) {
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

    internal fun GregalViewModel.refresh() {
        viewModelScope.launch {
            try {
                _state.value = withContext(Dispatchers.IO) { _conn.value.api().getState() }
            } catch (e: Exception) {
                notify(appText("app.status.refresh", e.message.orEmpty()))
            }
        }
    }

    /** Afegeix una imatge (SAF Uri) com a data URL, màxim 3 i 8MB. */
    internal fun GregalViewModel.addImage(uri: Uri) {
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

    internal fun GregalViewModel.removeImage(i: Int) {
        _pendingImgs.value = _pendingImgs.value.filterIndexed { k, _ -> k != i }
    }

    /** Envia al xat (/api/chat) o a l'agent (/api/agent) segons el mode. */
    internal fun GregalViewModel.answerQuestion(key: String, answer: String) {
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

    internal fun GregalViewModel.send(text: String, forceAgent: Boolean = false) {
        val t = text.trim()
        if (t.isEmpty() || _sending.value) return
        // La cua v2 ja serialitza per sessió. Amb la via antiga mantenim el
        // comportament anterior de guardar el text fins que quedi lliure.
        if (_state.value.agentBusy && !_v2Runs.value) {
            queueAfterBusy(t)
            return
        }
        val imgs = _pendingImgs.value.take(3)
        _pendingImgs.value = emptyList()
        push(ChatMsg("user", t))
        if (imgs.isNotEmpty()) push(ChatMsg("user", "🖼️×${imgs.size}"))
        runTurn(t, imgs, forceAgent)
    }

