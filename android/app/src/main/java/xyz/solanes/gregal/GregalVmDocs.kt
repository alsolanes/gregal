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

fun GregalViewModel.loadBacklog() {
    viewModelScope.launch {
        try {
            _backlog.value = loadingOf("backlog") {
                withContext(Dispatchers.IO) { BacklogJson.parse(_conn.value.api().get("/api/backlog").toString()) }
            }
        } catch (e: Exception) { notify(BacklogJson.errorText(e.message)) }
    }
}

/** Una acció del backlog; les regles són del servidor i el seu error es mostra tal qual. */
fun GregalViewModel.backlogAct(body: JSONObject, ok: String = "") {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().post("/api/backlog", body) }
            if (ok.isNotBlank()) notify(ok)
            loadBacklog()
        } catch (e: Exception) { notify(BacklogJson.errorText(e.message)) }
    }
}

/** Comença la tasca i la dona a l'agent en la conversa d'aquest dispositiu. */
fun GregalViewModel.workOnBacklog(id: Int) {
    viewModelScope.launch {
        try {
            val r = withContext(Dispatchers.IO) {
                _conn.value.api().post("/api/backlog", JSONObject().put("action", "work").put("id", id).put("session", "android"))
            }
            go(Screen.Chat)
            send(r.optString("task"), forceAgent = true)
            loadBacklog()
        } catch (e: Exception) { notify(BacklogJson.errorText(e.message)) }
    }
}

// --- Gregal Docs: documents vius (Docs.kt, DocScreen.kt) ---

/** L'inici de Gregal Docs, sense cap document obert. */
fun GregalViewModel.openDocsHome() {
    _docOpen.value = null
    go(Screen.Docs)
}

fun GregalViewModel.openDoc(d: DocRef) {
    _docOpen.value = d
    go(Screen.Docs)
}

/** «Els meus documents» i, si [project], els del projecte de la sessió. */
fun GregalViewModel.loadDocs(project: Boolean) {
    docsProject = project
    viewModelScope.launch {
        try {
            val api = _conn.value.api()
            _myDocs.value = withContext(Dispatchers.IO) { DocsJson.list(api.get("/api/docs?scope=mine").toString(), "mine") }
            _docs.value = if (!project) emptyList() else withContext(Dispatchers.IO) { DocsJson.list(api.get("/api/docs").toString()) }
        } catch (e: Exception) { notify(appText("docs.error", e.message.orEmpty())) }
    }
}

/** Un `doc_changed` mentre es mira Gregal Docs: la llista es torna a llegir, i el document nou hi surt. */
internal fun GregalViewModel.docsChanged() {
    if (_screen.value == Screen.Docs) loadDocs(docsProject)
}

/** «Document nou» (o, amb [kind] "sheet" o "deck", «Full de càlcul nou» o «Presentació nova») a «Els meus documents», obert per escriure-hi. */
fun GregalViewModel.newDoc(title: String, kind: String = "doc") {
    viewModelScope.launch {
        try {
            val untitled = appText(when (kind) { "sheet" -> "docs.untitledSheet"; "deck" -> "docs.untitledDeck"; else -> "docs.untitled" })
            val (code, body) = withContext(Dispatchers.IO) { _conn.value.api().sendDoc(docCreateRequest(title.trim().ifEmpty { untitled }, kind)) }
            if (code != 200) {
                notify(appText("docs.createError", runCatching { JSONObject(body).optString("error") }.getOrNull().orEmpty().ifBlank { "HTTP $code" }))
                return@launch
            }
            val d = DocsJson.doc(body)
            openDoc(DocRef(d.id, d.title, d.kind, "mine"))
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) { notify(appText("docs.createError", e.message.orEmpty())) }
    }
}

/**
 * Segueix el document mentre la pantalla el mira: obre el stream, llegeix
 * el document amb les capçaleres ja rebudes (com doc-view.js) i hi aplica
 * els events. Si el stream cau, el servidor el tanca o respon un 5xx mentre
 * es reinicia, torna a començar, i el que es mirava (pestanya, editor) es queda.
 * Un document de text el segueix la pàgina de la web amb el seu stream: aquí només es llegeix.
 */
/** Un document que no es pot obrir (esborrat, sense permís): torna a la llista, amb l'avís del motiu.
 *  Abans es quedava «Obrint el document…» per sempre. */
private fun GregalViewModel.docGone(ref: DocRef) {
    if (_docOpen.value?.id == ref.id) _docOpen.value = null
}

suspend fun GregalViewModel.followDoc(ref: DocRef) {
    val job = currentCoroutineContext().job
    val id = ref.id
    _doc.value = null
    while (true) {
        try {
            val web = withContext(Dispatchers.IO) {
                val api = _conn.value.api()
                val read = {
                    val d = DocsJson.doc(api.get(docPath(ref)).toString()).copy(scope = ref.scope)
                    job.ensureActive()
                    _doc.update { it?.kept(d) ?: d }
                }
                // La targeta d'un doc_changed no diu el tipus: cal llegir-lo abans d'obrir el stream.
                if (_doc.value?.id != id) read()
                if (_doc.value?.inWebEditor == true) return@withContext true
                api.streamGet(docPath(ref, "/stream"), onOpen = read) { ev ->
                    job.ensureActive()
                    if (ev.name == "block") DocsJson.change(ev.data)?.let { c -> _doc.update { if (it?.id == id) it.apply(c) else it } }
                }
                false
            }
            if (web) return
        } catch (e: CancellationException) {
            throw e
        } catch (_: java.io.IOException) {
            // La xarxa ha caigut: es torna a connectar.
        } catch (e: ApiException) {
            // Un 502/503 és el servidor que es reinicia: es torna a provar. La resta no es resoldrà sola.
            if (!e.message.orEmpty().startsWith("HTTP 5")) {
                notify(appText("docs.error", e.message.orEmpty()))
                docGone(ref)
                return
            }
        } catch (e: Exception) {
            notify(appText("docs.error", e.message.orEmpty()))
            docGone(ref)
            return
        }
        delay(2000)
    }
}

fun GregalViewModel.editDocBlock(id: String) = leaveEdit { it.open(id) }

fun GregalViewModel.typeDocBlock(text: String) = _doc.update { it?.typed(text) }

fun GregalViewModel.showSheet(id: String) = leaveEdit { it.showSheet(id) }

fun GregalViewModel.editCell(sheet: String, cell: String) = leaveEdit { it.openCell(sheet, cell) }

/**
 * Una altra diapositiva, cel·la o pestanya: el que s'editava es desa abans (sense canvis, només es tanca)
 * i després es va on s'ha tocat. Amb un conflicte a la vista o mentre es desa, no es mou res.
 */
private fun GregalViewModel.leaveEdit(next: (LiveDoc) -> LiveDoc) {
    val d = _doc.value ?: return
    val e = d.edit
    when {
        e == null -> _doc.update { cur -> if (cur?.id == d.id && cur.edit == null) next(cur) else cur }
        e.saving || e.conflict != null -> {}
        d.saveRequest() == null -> _doc.update { cur -> if (cur?.id == d.id && cur.edit == e) next(cur.skipped().doc) else cur }
        else -> sendDocEdit({ cur, _ -> next(cur) }) { it.saveRequest() }
    }
}

fun GregalViewModel.typeSlideField(key: String, value: String) = _doc.update { it?.typedField(key, value) }

fun GregalViewModel.chooseSlideLayout(layout: String) = _doc.update { it?.chooseLayout(layout) }

/** «Full nou» al final del full de càlcul obert. */
fun GregalViewModel.addSheet() {
    val d = _doc.value ?: return
    viewModelScope.launch {
        try {
            val (code, body) = withContext(Dispatchers.IO) { _conn.value.api().sendDoc(d.addSheetRequest(appText("docs.sheetName"))) }
            var out: DocSaved? = null
            _doc.update { cur -> if (cur?.id == d.id) cur.sheetAdded(code, body).also { out = it }.doc else cur }
            out?.error?.let { notify(appText("docs.sheetError", it)) }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) { notify(appText("docs.sheetError", e.message.orEmpty())) }
    }
}

/** Cancel·la el formulari d'una diapositiva sense desar-lo. */
fun GregalViewModel.cancelDocEdit() = _doc.update { if (it?.edit?.saving == false) it.skipped().doc else it }

/** «Diapositiva nova» del [layout] després de l'actual; se n'obre el formulari, com a deck-view.js. */
fun GregalViewModel.addSlide(layout: String) {
    val d = _doc.value ?: return
    if (d.edit?.saving == true) return
    val after = d.slideAfter
    viewModelScope.launch {
        try {
            val (code, body) = withContext(Dispatchers.IO) { _conn.value.api().sendDoc(d.addSlideRequest(after, layout)) }
            var out: DocSaved? = null
            _doc.update { cur -> if (cur?.id == d.id && cur.edit?.saving != true) cur.skipped().doc.slideAdded(after, code, body).also { out = it }.doc else cur }
            out?.error?.let { notify(appText("docs.slideError", it)) }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) { notify(appText("docs.slideError", e.message.orEmpty())) }
    }
}

/** «Esborra la diapositiva» oberta, amb el mateix 409 que en desar. */
fun GregalViewModel.deleteSlide() = sendDocEdit(null) { it.deleteRequest() }

/** Desa l'editor obert (doc-view.js); amb [addBelow], si es desa, n'obre un de nou a sota. */
fun GregalViewModel.saveDocBlock(addBelow: Boolean) = sendDocEdit(if (addBelow) { cur, at -> cur.openNew(at) } else null) { it.saveRequest() }

/** Envia [request]; si es desa, [then] rep el document amb l'editor tancat i el bloc desat. */
private fun GregalViewModel.sendDocEdit(then: ((LiveDoc, String) -> LiveDoc)?, request: (LiveDoc) -> DocRequest?) {
    val d = _doc.value ?: return
    if (d.edit?.saving != false) return
    val req = request(d)
    val failed = when {
        d.edit?.slide != null -> "docs.slideError"
        d.edit?.cell.isNullOrEmpty() -> "docs.saveError"
        else -> "docs.cellError"
    }
    viewModelScope.launch {
        var out: DocSaved? = null
        if (req == null) {
            _doc.update { cur -> if (cur?.id == d.id) cur.skipped().also { out = it }.doc else cur }
        } else {
            _doc.update { cur -> if (cur?.id == d.id) cur.copy(edit = cur.edit?.copy(saving = true)) else cur }
            try {
                val (code, body) = withContext(Dispatchers.IO) { _conn.value.api().sendDoc(req) }
                _doc.update { cur -> if (cur?.id == d.id) cur.saved(code, body).also { out = it }.doc else cur }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                // El text es queda a l'editor per tornar-ho a provar.
                _doc.update { cur -> if (cur?.id == d.id) cur.copy(edit = cur.edit?.copy(saving = false)) else cur }
                notify(appText(failed, e.message.orEmpty()))
            }
        }
        val s = out ?: return@launch
        s.error?.let { notify(appText(failed, it)) }
        val at = s.at
        if (then != null && at != null) _doc.update { cur -> if (cur?.id == d.id && cur.edit == null) then(cur, at) else cur }
    }
}

// --- jobs programats ---

fun GregalViewModel.loadJobs() {
    val source = _conn.value; val epoch = companionEpoch
    // Els jobs del servidor són de l'administrador: un altre compte rep 403.
    if (!source.local && !_isAdmin.value) { _jobs.value = emptyList(); return }
    viewModelScope.launch {
        try {
            val jobs = loadingOf("jobs") { withContext(Dispatchers.IO) { source.api().getJobs() } }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _jobs.value = jobs
            if (source.local) JobAlarms.sync(appContext, jobs)
            _bgHealth.value = if (source.local) JobAlarms.health(appContext) else null
        } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) notify(appText("app.status.jobs", e.message.orEmpty())) }
    }
}

/**
 * En local, l'alarma del sistema és qui dispara els jobs: cada cop que
 * l'app es connecta posa al dia la programació (i, si se n'ha perdut
 * alguna franja, l'alarma sona de seguida).
 */
internal suspend fun GregalViewModel.syncJobAlarms() {
    if (!_conn.value.local) return
    try {
        val list = withContext(Dispatchers.IO) { _conn.value.api().getJobs() }
        JobAlarms.sync(appContext, list)
    } catch (_: Exception) {
    }
}

/**
 * Obre la pantalla que demana una notificació («chat», «office», «jobs»,
 * «vents»). Si l'app encara no està connectada, es recorda i s'aplica en
 * connectar: l'avís no es perd.
 */
fun GregalViewModel.openScreenFromNotification(name: String) {
    val screen = pantallaDeNotificacio(name) ?: return
    if (_connected.value) go(screen) else _openScreen.value = name
}

private fun GregalViewModel.pantallaDeNotificacio(name: String): Screen? = when (name) {
    "chat" -> Screen.Chat
    "office" -> Screen.Office
    "jobs" -> Screen.Jobs
    "vents", "company" -> Screen.Company
    "feina" -> Screen.Feina
    else -> null
}

fun GregalViewModel.openRunFromNotification(id: String) {
    _openRun.value = id
    if (_connected.value) go(Screen.Jobs)
}

/**
 * Tocar un avís obre la conversa a la instància que la va provocar
 * (aquest mòbil o el servidor desat). Un origen desconegut o que ja no
 * està desat no s'obre enlloc: s'avisa i prou, mai sota la instància
 * actual. Canviar d'instància amb feina en marxa s'avisa i s'espera.
 */
fun GregalViewModel.dismissNotice(d: NotificationDestination) {
    _deferredNotices.value = _deferredNotices.value - d
}

private fun GregalViewModel.deferNotice(d: NotificationDestination) {
    MessageFocus.request.value = null
    _deferredNotices.value = (listOf(d) + _deferredNotices.value).distinct().take(30)
    notify(if (_idioma.value == "en") "Could not open this conversation. Retry in Work."
        else "No s’ha pogut obrir aquest fil. Torna-ho a provar a Feines.")
}

private fun GregalViewModel.openWindNotice(d: NotificationDestination) {
    val wind = d.target.removePrefix("wind:")
    val known = _windThreads.value.filter { it.wind == wind }.map { it.name } +
        _windSessions.value[wind].orEmpty().map { it.name } + selectedWindThreads[wind].orEmpty()
    val session = noticeSession(wind, d.session, known)
    if (session == null) {
        MessageFocus.request.value = null
        openTab(NavDest.Chats)
        notify(if (_idioma.value == "en") "Choose the conversation for this alert."
            else "Tria la conversa d’aquest avís.")
        return
    }
    if (startingThread(wind) || (wind in _windBusy.value && shownWindThread(wind) != session)) {
        deferNotice(d)
        return
    }
    val source = _conn.value
    if (!_offline.value || source.local) {
        MessageFocus.open(d.target, d.messageId)
        if (!source.local && !_connected.value && connectionAttempt?.isActive == true &&
            d.session == session && d.messageId.isNotBlank()) openingNotice.value = d
        resumeWindThread(wind, session)
        return
    }
    // Offline, never substitute the last conversation of the same wind.
    // Only navigate once we have the exact message in the requested thread.
    if (d.session.isBlank() || d.messageId.isBlank()) return deferNotice(d)
    val epoch = companionEpoch
    val previous = selectedWindThreads[wind]
    val open = _ventsOpen.value
    val screen = _screen.value
    MessageFocus.open(d.target, d.messageId)
    val focus = MessageFocus.request.value
    viewModelScope.launch {
        val page = NoticePage.forTap(appContext.cacheDir, d.originId, session, d.messageId)
            ?: withContext(Dispatchers.IO) {
                offlineStore(source)?.chatPage(wind)?.takeIf { (thread, chat) ->
                    session == thread && chat.any { it.id == d.messageId }
                }?.second
            }
        if (!isCompanionOrigin(source, epoch) || MessageFocus.request.value !== focus ||
            selectedWindThreads[wind] != previous || _ventsOpen.value != open || _screen.value != screen) return@launch
        if (startingThread(wind) || wind in _windBusy.value) return@launch deferNotice(d)
        val existing = if (previous == session) _windChat.value[wind].orEmpty() else emptyList()
        if (_offline.value && existing.none { it.id == d.messageId }) {
            val preview = page?.let { NoticePage.preview(existing, it, d.messageId) } ?: return@launch deferNotice(d)
            selectWindThread(wind, session, OfflineLogic.withQueued(preview, _outbox.value, wind, session))
        }
        resumeWindThread(wind, session)
    }
}

fun GregalViewModel.openConversationFromNotification(originId: String, target: String, session: String = "", messageId: String = "") {
    val dest = NotificationDestination(originId, target, messageId, session)
    openingNotice.value = null
    val p = prefsOrNull
    val conn = p?.let { NotificationOrigins.resolve(it, originId) }
    if (conn == null) {
        deferNotice(dest)
        return
    }
    val same = conn.local == _conn.value.local && (conn.local || conn == _conn.value)
    if (!same) {
        if (workPreventsOriginSwitch()) { deferNotice(dest); return }
        if (conn.local) useThisDevice() else {
            useRemote(conn)
            _connected.value = false
        }
    }
    if (!conn.local && !_connected.value && connectionAttempt?.isActive != true) connect { go(landing()) }
    dismissNotice(dest)
    MessageFocus.open(target, messageId)
    openNoticeTarget(target, session)
}

internal fun GregalViewModel.openNoticeTarget(target: String, session: String) {
    val dest = NotificationDestination(_conn.value.notificationOrigin().id, target, MessageFocus.request.value?.takeIf { it.target == target }?.messageId.orEmpty(), session)
    monitoredKey(target)?.let { openProjectAlert(it); return }
    when {
        // L'avís d'un vent porta el fil on és el missatge: s'obre aquell. Abans s'obria el fil que el mòbil
        // tenia triat del vent, i sovint era una altra conversa.
        target.startsWith("wind:") -> openWindNotice(dest)
        target.startsWith("rot:") -> openVentsChat(target)
        target.startsWith("run:") -> openRunFromNotification(target.removePrefix("run:"))
        target.startsWith("screen:") -> openScreenFromNotification(target.removePrefix("screen:"))
        target.startsWith("code:") -> openCodeConversationFromNotification(target.removePrefix("code:"))
    }
}

/**
 * Avís d'un torn de Codi (acabat, o que espera el teu permís o la teva
 * resposta): obre AQUELLA conversa. Abans portava al xat que hi hagués
 * obert, o al del vent Gregal quan l'avís venia del servidor.
 */
fun GregalViewModel.openCodeConversationFromNotification(name: String) {
    if (name.isBlank()) { openScreenFromNotification("chat"); return }
    if (!_connected.value) { _openCode.value = name; return }
    // Una altra conversa es reprèn primer: si no es pot obrir (esborrada,
    // sense xarxa) et quedes on eres. Enrere torna on eres abans.
    if (isCurrentCodeConversation(name)) go(Screen.Chat) else resumeSession(name)
}

/** La conversa de Codi que es veu ara és [name]? */
internal fun GregalViewModel.isCurrentCodeConversation(name: String): Boolean =
    name.isNotBlank() && (name == codiConversa || _codeChat.value == "code:$name")

fun GregalViewModel.openRunShown() { _openRun.value = null }

/** Després de connectar: la pantalla de la notificació tocada o, per
 *  defecte, la portada (Inici). */
internal fun GregalViewModel.landing(): Screen {
    // Avís d'una conversa de Codi tocat amb l'app tancada: un cop connectat, aquella.
    _openCode.value?.let { name ->
        _openCode.value = null
        _openScreen.value = null
        if (!isCurrentCodeConversation(name)) resumeSession(name, navigate = false)
        return Screen.Chat
    }
    val screen = when {
        _openRun.value != null -> Screen.Jobs
        // Avís d'un vent o d'una rotllana tocat amb l'app tancada: la
        // conversa ja és a _ventsOpen, però sense això es quedava a la portada.
        _ventsOpen.value?.let { it.startsWith("wind:") || it.startsWith("rot:") } == true -> Screen.Company
        _openScreen.value != null -> pantallaDeNotificacio(_openScreen.value!!) ?: home
        else -> home
    }
    _openScreen.value = null
    return screen
}

fun GregalViewModel.saveJob(j: JobItem) {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().saveJob(j) }
            loadJobs()
        } catch (e: Exception) { notify(appText("app.status.job", e.message.orEmpty())) }
    }
}

fun GregalViewModel.toggleJob(j: JobItem) = saveJob(j.copy(enabled = !j.enabled))

fun GregalViewModel.deleteJob(id: String) {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().deleteJob(id) }
            loadJobs()
        } catch (e: Exception) { notify(appText("app.status.job", e.message.orEmpty())) }
    }
}

fun GregalViewModel.runJobNow(id: String, onDone: (ok: Boolean, message: String?) -> Unit = { _, _ -> }) {
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { _conn.value.api().runJob(id) }
            notify(appText("app.status.jobStarted"))
            onDone(true, null)
        } catch (e: Exception) {
            notify(appText("app.status.job", e.message.orEmpty()))
            onDone(false, e.message)
        }
    }
}

fun GregalViewModel.loadRuns(jobId: String = "") {
    viewModelScope.launch {
        try {
            _runs.value = loadingOf("runs") { withContext(Dispatchers.IO) { _conn.value.api().getRuns(jobId) } }
        } catch (e: Exception) { notify(appText("app.status.runs", e.message.orEmpty())) }
    }
}
