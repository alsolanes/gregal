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

/** La llista amb aquests filtres (per defecte, els últims). */
fun GregalViewModel.loadNotes(query: NotesQuery = notesQuery) {
    notesQuery = query
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getNotes(query) }
            if (!isCompanionOrigin(source, epoch) || query != notesQuery) return@launch
            _notes.value = got
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (_notes.value == null) _notes.value = NotesPage(emptyList(), emptyList(), emptyList(), 0)
            notify(appText("notes.loadError", e.message.orEmpty()))
        }
    }
}

fun GregalViewModel.openNote(id: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getNote(id) }
            if (isCompanionOrigin(source, epoch)) _openNote.value = got
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) notify(appText("notes.loadError", e.message.orEmpty()))
        }
    }
}

fun GregalViewModel.closeNote() { _openNote.value = null; loadNotes() }

/** Els desats; `kind` buit = de tots els tipus. */
fun GregalViewModel.loadSavedNotes(q: String, kind: String) {
    val query = NotesQuery(q = q, kind = kind.ifBlank { "*" })
    savedNotesQuery = query
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val got = withContext(Dispatchers.IO) { source.api().getNotes(query) }
            if (isCompanionOrigin(source, epoch) && query == savedNotesQuery) _savedNotes.value = got
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            // Una llista buida en lloc de null: si no, la barra de càrrega de Desat girava per sempre.
            if (_savedNotes.value == null) _savedNotes.value = NotesPage(emptyList(), emptyList(), emptyList(), 0)
            notify(appText("saved.loadError", e.message.orEmpty()))
        }
    }
}

/**
 * Desa una resposta tal com és (amb les targetes, sense la proposta de
 * desar). Llança si falla: qui la desa (el full de compartir o el xip de la
 * proposta, amb el títol i el tipus del vent) diu l'error ell mateix.
 */
suspend fun GregalViewModel.saveReply(text: String, title: String = "", kind: String = "auto"): Note {
    val body = withoutKeep(text)
    _savedReplies.value[body]?.let { return it }
    val source = _conn.value
    val note = withContext(Dispatchers.IO) { source.api().saveReply(body, title, kind) }
    _savedReplies.update { it + (body to note) }
    return note
}

/** Obre un desat a Notes, on es pot llegir, fixar, editar o esborrar. */
fun GregalViewModel.openSavedNote(id: String) {
    openNote(id)
    go(Screen.Notes)
}

/** [[Títol]]: obre la nota amb aquest títol o, si no n'hi ha, en proposa una de nova. */
fun GregalViewModel.openNoteByTitle(title: String, onMissing: (String) -> Unit) {
    val source = _conn.value
    viewModelScope.launch {
        try {
            val hit = withContext(Dispatchers.IO) { source.api().getNotes(NotesQuery(q = title)) }
                .notes.firstOrNull { foldNote(it.title) == foldNote(title) }
            if (hit != null) openNote(hit.id) else onMissing(title)
        } catch (e: Exception) { notify(appText("notes.loadError", e.message.orEmpty())) }
    }
}

/**
 * Desa sense avisos ni obrir res (la nota àgil es desa sola mentre
 * s'escriu). null = la nota ha canviat a fora (409); llança si falla.
 */
suspend fun GregalViewModel.saveNoteQuiet(input: NoteInput): Note? {
    val source = _conn.value
    return withContext(Dispatchers.IO) { source.api().saveNote(input) }
}

/** Desa; onDone(true) desada, (false) la nota ha canviat mentre s'editava, (null) no s'ha pogut desar
 *  (massa llarga, esborrada, sense xarxa): l'editor es queda obert amb el text. Abans es tancava i es perdia. */
fun GregalViewModel.saveNote(input: NoteInput, onDone: (Boolean?) -> Unit = {}) {
    val source = _conn.value
    viewModelScope.launch {
        try {
            val saved = withContext(Dispatchers.IO) { source.api().saveNote(input) }
            if (saved == null) { onDone(false); return@launch }
            onDone(true)
            notify(appText("notes.saved"))
            openNote(saved.id)
            loadNotes()
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            notify(appText("notes.saveError", e.message.orEmpty()))
            onDone(null)
        }
    }
}

fun GregalViewModel.toggleNoteTask(n: Note, index: Int) = setNoteBody(n, toggleNoteTask(n.body, index))

/**
 * Canvia el cos d'una nota oberta i el desa pel camí de sempre, amb la
 * versió que es veia com a base: si ha canviat mentre tant, es torna a
 * obrir la nova (el projecte i la resta no es toquen).
 */
fun GregalViewModel.setNoteBody(n: Note, body: String) {
    _openNote.value = _openNote.value?.let { d -> if (d.note.id == n.id) d.copy(note = d.note.copy(body = body)) else d }
    saveNote(NoteInput(n.id, n.title, body, n.notebook, n.tags, n.private, n.locked, n.updated, n.noRemind)) { ok ->
        if (ok == false) { notify(appText("notes.changed")); openNote(n.id) }
    }
}

/**
 * Demana a la IA una versió nova de la nota (/api/notes/ai): onDone amb
 * la proposta, o null si no hi ha res a canviar o ha fallat (ja avisat).
 * No desa res.
 */
fun GregalViewModel.noteAI(action: String, instruction: String, title: String, body: String, onDone: (String?) -> Unit) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        val proposal = try {
            val r = withContext(Dispatchers.IO) { source.api().noteAI(action, instruction, title, body) }
            if (!r.changed || r.body.isBlank()) { notify(appText("notes.ai.same")); null } else r.body
        } catch (e: Exception) {
            val msg = e.message.orEmpty()
            notify(if (noteAINeedsModel(msg)) appText("notes.ai.noModel") else appText("notes.ai.error", msg))
            null
        }
        onDone(if (isCompanionOrigin(source, epoch)) proposal else null)
    }
}

fun GregalViewModel.startNoteCapture(text: String) {
    _noteCapture.value = text
    go(Screen.Notes)
}

fun GregalViewModel.takeNoteCapture(): String? = _noteCapture.value.also { _noteCapture.value = null }

/** Captura ràpida: una nota sense obrir l'editor (la primera línia fa de títol). */
fun GregalViewModel.quickNote(text: String) {
    val source = _conn.value
    val q = notesQuery
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) {
                source.api().saveNote(NoteInput("", "", text, q.notebook, listOfNotNull(q.tag.ifBlank { null }), false, false, "", project = q.newProject))
            }
            notify(appText("notes.noted"))
            loadNotes()
        } catch (e: Exception) { notify(appText("notes.saveError", e.message.orEmpty())) }
    }
}

/** Marca feta una tasca de l'agenda dins de la seva nota. */
fun GregalViewModel.tickAgenda(item: AgendaItem) {
    val source = _conn.value
    viewModelScope.launch {
        try {
            val ok = withContext(Dispatchers.IO) {
                val n = source.api().getNote(item.noteId).note
                source.api().saveNote(NoteInput(n.id, n.title, toggleNoteTask(n.body, item.index), n.notebook, n.tags, n.private, n.locked, n.updated, n.noRemind)) != null
            }
            notify(appText(if (ok) "notes.done" else "notes.changed"))
            loadNotes()
        } catch (e: Exception) { notify(appText("notes.saveError", e.message.orEmpty())) }
    }
}

fun GregalViewModel.pinNote(n: Note, pinned: Boolean) {
    val source = _conn.value
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().pinNote(n.id, pinned) }
            _openNote.value = _openNote.value?.let { d -> if (d.note.id == n.id) d.copy(note = d.note.copy(pinned = pinned)) else d }
            loadNotes()
        } catch (e: Exception) { notify(appText("notes.saveError", e.message.orEmpty())) }
    }
}

fun GregalViewModel.deleteNote(id: String) {
    val source = _conn.value
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().deleteNote(id) }
            _openNote.value = null
            notify(appText("notes.deleted"))
            loadNotes()
        } catch (e: Exception) { notify(appText("notes.saveError", e.message.orEmpty())) }
    }
}

/** Seguiments proactius d'un vent: encès o apagat. */
fun GregalViewModel.setWindFollowups(wind: Wind, on: Boolean) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().setWindFollowups(wind, on) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _winds.value = _winds.value.map { if (it.id == wind.id) it.copy(followups = if (on) "on" else "off") else it }
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) notify(appText("act.failedWhy", e.message.orEmpty()))
        }
    }
}

/** Treu una feina acabada, fallada o interrompuda del tauler i el torna a llegir. */
fun GregalViewModel.removeWindTask(t: WindTask) {
    if (t.running) return
    val source = _conn.value; val epoch = companionEpoch
    _windTasks.value = _windTasks.value?.filterNot { it.id == t.id }
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { source.api().deleteWindTask(t.id) }
            if (isCompanionOrigin(source, epoch)) notify(appText("app.feines.removed"))
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            if (isCompanionOrigin(source, epoch)) notify(appText("app.feines.removeFailed", e.message.orEmpty().take(120)))
        }
        loadWindTasks()
    }
}

/**
 * Llegeix les feines. Si una que anava en marxa acaba, ho diu: el mateix
 * avís que el vigilant dona amb l'app tancada.
 */
fun GregalViewModel.loadWindTasks() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val tasks = withContext(Dispatchers.IO) { source.api().windTasks() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val before = _windTasks.value.orEmpty()
            _windTasks.value = tasks
            _windTasksError.value = ""
            feinesAcabades(before, tasks).firstOrNull()?.let { t ->
                notify(appText(TaskWatchLogic.noticeKey(t), oneLine(t.task, 60)))
            }
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            if (isCompanionOrigin(source, epoch)) {
                _windTasksError.value = e.message.orEmpty().ifBlank { "error" }.take(160)
                if (_windTasks.value == null) _windTasks.value = emptyList()
            }
        }
    }
}

/**
 * Carrega la carpeta actual i els projectes recents (/api/workspaces).
 * Surt de la pantalla del selector i també la fa servir Preferències per
 * ensenyar on s'està treballant.
 */
fun GregalViewModel.loadWorkspaces() {
    val source = _conn.value
    viewModelScope.launch {
        try {
            val info = withContext(Dispatchers.IO) { source.api().workspaces() }
            if (_conn.value != source) return@launch
            _workspaces.value = info
            _carpetaError.value = null
        } catch (e: Exception) {
            if (_conn.value == source) _carpetaError.value = e.message ?: ""
        }
    }
}

// --- Previsualització: la web que el vent acaba de fer ---
// El servidor publica la carpeta de treball en lectura; aquí només es
// munta la URL del servidor on ja s'està connectat (el mateix host que
// fa servir l'API), així funciona igual a casa i al servidor.

/** URL completa (servidor + clau + fitxer) d'una web de la carpeta. */
fun GregalViewModel.previewUrlOf(path: String): String {
    val c = _conn.value
    val base = _webInfo.value.base
    // Sense clau encara no hi ha res a obrir: millor buit que l'arrel del
    // servidor, que ensenyaria la pàgina d'entrada de Gregal.
    if (base.isBlank()) return ""
    return baseUrlOf(c.host, c.port).trimEnd('/') + base + path.trimStart('/')
}

/** Demana al servidor quines webs hi ha a la carpeta de treball. */
fun GregalViewModel.loadPreview() {
    val source = _conn.value
    viewModelScope.launch {
        try {
            val info = withContext(Dispatchers.IO) { source.api().preview() }
            if (_conn.value != source) return@launch
            _webInfo.value = info
            _webError.value = ""
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            if (_conn.value == source) _webError.value = e.message ?: ""
        }
    }
}

/** Obre la previsualització d'un fitxer (sense path, l'índex de la carpeta). */
fun GregalViewModel.openPreview(path: String = "", title: String = "") {
    _webUrl.value = previewUrlOf(path)
    _webTitle.value = title.ifBlank {
        path.substringAfterLast('/').ifBlank { appText("app.preview.title") }
    }
    go(Screen.Preview)
    if (_webInfo.value.base.isNotBlank()) return
    // La clau encara no la tenim: es demana i, quan arriba, s'omple la URL.
    val source = _conn.value
    viewModelScope.launch {
        runCatching { withContext(Dispatchers.IO) { source.api().preview() } }
            .onSuccess { info ->
                if (_conn.value != source) return@onSuccess
                _webInfo.value = info
                _webError.value = ""
                _webUrl.value = previewUrlOf(path)
            }
            .onFailure { if (_conn.value == source) _webError.value = it.message ?: "" }
    }
}

/**
 * Obre una carpeta al navegador (/api/dirs). Sense path obre la que ja
 * tens triada; és el que fa la pantalla en entrar-hi.
 */
fun GregalViewModel.obrirCarpeta(path: String? = null) {
    val source = _conn.value
    ultimaCarpeta = path
    _carpetaBusy.value = true
    viewModelScope.launch {
        try {
            val info = withContext(Dispatchers.IO) { source.api().dirs(path) }
            if (_conn.value != source) return@launch
            _carpeta.value = info
            _carpetaError.value = null
        } catch (e: Exception) {
            if (_conn.value == source) _carpetaError.value = e.message ?: ""
        } finally {
            if (_conn.value == source) _carpetaBusy.value = false
        }
    }
}

fun GregalViewModel.createProjectFolder(parent: String, name: String, wind: String?, result: (String?) -> Unit) {
    if (_carpeta.value?.path != parent || !_carpetaBusy.compareAndSet(false, true)) return
    val source = _conn.value
    val epoch = companionEpoch
    viewModelScope.launch {
        var created: String? = null
        var selected = false
        try {
            val api = source.api()
            val path = withContext(Dispatchers.IO) { api.createFolder(parent, name) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            created = path
            result(null)
            if (_screen.value != Screen.Carpeta) return@launch
            val info = withContext(Dispatchers.IO) { api.setWorkspace(path) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _workspaces.value = info
            selected = true
            _carpetaError.value = null
            refresh()
            notify(appText("app.carpeta.changed", info.project.ifBlank { info.current }))
            if (wind != null && _screen.value == Screen.Carpeta && wind !in _windBusy.value && wind !in windNewPending) {
                val thread = withContext(Dispatchers.IO) { api.windSessionNew(wind) }
                if (!isCompanionOrigin(source, epoch) || _screen.value != Screen.Carpeta) return@launch
                selectWindThread(wind, thread, emptyList())
                openVentsChat("wind:$wind")
                loadWindThreads()
            }
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            if (!isCompanionOrigin(source, epoch)) return@launch
            val error = e.message.orEmpty()
            if (created == null) result(error) else {
                val en = idioma.value == "en"
                val message = when {
                    selected && en -> "Folder selected. Could not open a new chat."
                    selected -> "Carpeta seleccionada. No s’ha pogut obrir un xat nou."
                    en -> "Folder created. Select it when the current task is finished."
                    else -> "Carpeta creada. Tria-la quan acabi la tasca actual."
                }
                notify(message + " " + error)
            }
        } finally {
            if (_conn.value == source) {
                _carpetaBusy.value = false
                if (created != null && _screen.value == Screen.Carpeta) obrirCarpeta(created)
            }
        }
    }
}

/** Tria la carpeta on han de treballar els vents (POST /api/workspaces). */
fun GregalViewModel.triarCarpeta(path: String) {
    val source = _conn.value
    _carpetaBusy.value = true
    viewModelScope.launch {
        try {
            val info = withContext(Dispatchers.IO) { source.api().setWorkspace(path) }
            if (_conn.value != source) return@launch
            _workspaces.value = info
            _carpetaError.value = null
            // El servidor mana: si ha normalitzat el camí, el navegador
            // ha d'ensenyar el de debò i no el que s'ha escrit.
            obrirCarpeta(info.current)
            notify(appText("app.carpeta.changed", info.project.ifBlank { info.current }))
            refresh()
        } catch (e: Exception) {
            if (_conn.value == source) {
                // L'error del servidor sol ser català; si és el del torn en
                // curs, s'explica què cal fer en lloc de deixar-lo cru.
                val msg = (e.message ?: "").removePrefix("HTTP 400: ")
                _carpetaError.value = msg
                // Des de la portada de Codi no es veu la pàgina de carpetes: el motiu va a l'avís.
                if (_screen.value == Screen.Chat) notify(missatgeCarpeta(msg, idioma.value))
            }
        } finally {
            if (_conn.value == source) _carpetaBusy.value = false
        }
    }
}

/** Reintenta l'última acció de carpeta que ha fallat. */
fun GregalViewModel.reintentarCarpeta() {
    _carpetaError.value = null
    obrirCarpeta(ultimaCarpeta)
}

fun GregalViewModel.readTaskFile(path: String, done: (String?, String?) -> Unit) {
    val source = _conn.value
    viewModelScope.launch {
        try {
            val (text, why) = withContext(Dispatchers.IO) { source.api().readTextFile(path) }
            done(text, when (why) {
                null -> null
                "binary" -> appText("app.feines.binary")
                else -> appText("app.feines.tooBig")
            })
        } catch (e: Exception) {
            done(null, e.message ?: "error")
        }
    }
}

fun GregalViewModel.loadWiki() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val pages = withContext(Dispatchers.IO) { source.api().getWikiPages() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _wikiError.value = null
            _wikiPages.value = pages
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            // Mai spinner etern: si la càrrega falla, la pantalla ha de poder
            // sortir i tornar-hi. Guardem el missatge i aixequem el null.
            _wikiError.value = e.message ?: "error"
            if (_wikiPages.value == null) _wikiPages.value = emptyList()
        }
    }
}

/** Llegeix una pàgina sencera (el cos no ve a la llista). */
suspend fun GregalViewModel.lecturaDePagina(nom: String): GregalApi.WikiPage? {
    val source = _conn.value
    return withContext(Dispatchers.IO) { runCatching { source.api().getWikiPage(nom) }.getOrNull() }
}

/** Desa una pàgina editada. */
fun GregalViewModel.saveWikiPage(p: GregalApi.WikiPage, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        val ok = withContext(Dispatchers.IO) { runCatching { source.api().saveWikiPage(p) }.getOrDefault(false) }
        if (isCompanionOrigin(source, epoch)) { _wikiBusy.value = false; onDone(ok) }
        if (ok) loadWiki()
    }
}

fun GregalViewModel.deleteWikiPage(nom: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        withContext(Dispatchers.IO) { runCatching { source.api().deleteWikiPage(nom) } }
        if (isCompanionOrigin(source, epoch)) loadWiki()
    }
}

fun GregalViewModel.loadRutines() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val rs = withContext(Dispatchers.IO) { source.api().getWindRutines() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _rutinesError.value = null
            _rutines.value = rs
        } catch (e: Exception) {
            if (!isCompanionOrigin(source, epoch)) return@launch
            // Cap spinner etern: error visible i «Torna-hi».
            _rutinesError.value = e.message ?: "error"
            if (_rutines.value == null) _rutines.value = emptyList()
        }
    }
}

fun GregalViewModel.createRutina(windId: String, kind: String, time: String, intervalH: Double, prompt: String, name: String, onDone: (Boolean) -> Unit) {
    val source = _conn.value; val epoch = companionEpoch
    _rutinaBusy.value = true
    viewModelScope.launch {
        val ok = withContext(Dispatchers.IO) { runCatching { source.api().createWindRutina(windId, kind, time, intervalH, prompt, name) }.getOrDefault(false) }
        if (isCompanionOrigin(source, epoch)) {
            _rutinaBusy.value = false
            if (ok) { loadRutines(); refreshAutomations() } else notify(appText("app.rutines.createFail", ""))
            onDone(ok)
        }
    }
}

fun GregalViewModel.deleteRutina(id: String) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        withContext(Dispatchers.IO) { runCatching { source.api().deleteWindRutina(id) } }
        if (isCompanionOrigin(source, epoch)) loadRutines()
    }
}

fun GregalViewModel.loadPlugins() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        val m = withContext(Dispatchers.IO) { runCatching { source.api().getPlugins() }.getOrNull() }
        if (m != null && isCompanionOrigin(source, epoch)) _plugins.value = m
    }
}

fun GregalViewModel.loadWindsMeta() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val m = withContext(Dispatchers.IO) { source.api().getWindsMeta() }
            if (isCompanionOrigin(source, epoch)) _windsMeta.value = m
        } catch (_: Exception) { /* keep the last acknowledged organization; the UI can retry */ }
    }
}

/** Desa la meta sencera; si el servidor no respon, no toca l'estat local. */
private fun GregalViewModel.pushWindsMeta(m: GregalApi.WindsMeta, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        val ok = withContext(Dispatchers.IO) { runCatching { source.api().saveWindsMeta(m) }.getOrDefault(false) }
        if (isCompanionOrigin(source, epoch)) {
            if (ok) _windsMeta.value = m
            onDone(ok)
        }
    }
}

/** Marca o desmarca una conversa com a favorita (clau «wind:<id>»/«rot:<id>»). */
fun GregalViewModel.toggleFavorite(key: String) {
    val m = _windsMeta.value
    val favs = if (key in m.favorites) m.favorites - key else m.favorites + key
    pushWindsMeta(GregalApi.WindsMeta(favs, m.sections))
}

/** Afegeix una conversa a una secció; si ja hi era, la treu. */
fun GregalViewModel.toggleSectionItem(sectionId: String, key: String) {
    val m = _windsMeta.value
    val sections = m.sections.map { s ->
        if (s.id != sectionId) s
        else GregalApi.WindSection(s.id, s.name, if (key in s.items) s.items - key else s.items + key)
    }
    pushWindsMeta(GregalApi.WindsMeta(m.favorites, sections))
}

/** Crea una secció nova (id curt a partir del nom) i hi posa la conversa. */
fun GregalViewModel.createSection(name: String, firstItem: String? = null, onDone: (Boolean) -> Unit = {}) {
    val m = _windsMeta.value
    val id = name.trim().lowercase().replace(Regex("[^a-z0-9àèéíòóúçñïü-]+"), "-").trim('-').take(40).ifBlank { "seccio" }
    if (m.sections.any { it.id == id }) { onDone(false); return }
    val items = if (firstItem != null) listOf(firstItem) else emptyList()
    pushWindsMeta(GregalApi.WindsMeta(m.favorites, m.sections + GregalApi.WindSection(id, name.trim(), items)), onDone)
}

/** Resumeix l'última conversa (vent o rotllana) a una pàgina de wiki. */
fun GregalViewModel.summarizeToWiki(wind: String? = null, rotllana: String? = null, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    _wikiBusy.value = true
    viewModelScope.launch {
        val page = withContext(Dispatchers.IO) { runCatching { source.api().summarizeToWiki(wind, rotllana) }.getOrNull() }
        if (isCompanionOrigin(source, epoch)) {
            _wikiBusy.value = false
            if (page != null) { loadWiki(); onDone(true) } else { notify(appText("app.wiki.summarizeFail", "")); onDone(false) }
        }
    }
}

fun GregalViewModel.startWindExpert(windId: String, tema: String, onError: () -> Unit = {}) {
    if (_windExpert.value[windId]?.actiu == true) return
    val starting = GregalApi.WindExpert(windId, tema, "starting", 0, 0, 0, 0)
    _windExpert.update { it + (windId to starting) }
    val source = _conn.value
    val epoch = companionEpoch
    viewModelScope.launch {
        val ok = runCatching { withContext(Dispatchers.IO) { source.api().startWindExpert(windId, tema) } }
            .getOrElse { it.message?.startsWith("HTTP 409") == true }
        if (!isCompanionOrigin(source, epoch)) return@launch
        if (ok) { expertPolling[windId]?.cancel(); expertPolling[windId] = pollWindExpert(windId, source, epoch) }
        else {
            _windExpert.update { it + (windId to starting.copy(fase = "error")) }
            onError()
        }
    }
}

private fun GregalViewModel.pollWindExpert(windId: String, source: Conn, epoch: Long): Job = viewModelScope.launch {
    var failures = 0
    while (isCompanionOrigin(source, epoch)) {
        val est = runCatching { withContext(Dispatchers.IO) { source.api().getWindExpert(windId) } }.getOrNull()
        if (est != null) {
            failures = 0
            if (!isCompanionOrigin(source, epoch)) break
            val current = if (est.fase.isBlank()) {
                _windExpert.value[windId]?.copy(fase = "error") ?: est.copy(fase = "error")
            } else est
            _windExpert.update { it + (windId to current) }
            if (est.actiu) {
                delay(2000)
            } else {
                expertPolling.remove(windId)
                if (est.exit) {
                    // Ja és expert: refresca coneixements i marcador de novetats.
                    loadVentDetall(windId)
                    refreshWindNews()
                    val profile = _windProfile.value
                    if (profile?.wind?.id == windId) {
                        val fresh = runCatching { withContext(Dispatchers.IO) { source.api().getWindProfile(windId) } }.getOrNull()
                        if (fresh != null && isCompanionOrigin(source, epoch) && fresh.wind.id == windId) {
                            _windProfile.compareAndSet(profile, fresh)
                        }
                    }
                }
                break
            }
        } else {
            currentCoroutineContext().ensureActive()
            if (!isCompanionOrigin(source, epoch)) break
            val stop = ++failures >= 5
            _windExpert.value[windId]?.let { previous ->
                _windExpert.update { it + (windId to previous.copy(fase = if (stop) "error" else "reconnecting")) }
            }
            if (stop) { expertPolling.remove(windId); break }
            delay(3000)
        }
    }
}

fun GregalViewModel.loadWindExpertOnce(windId: String) {
    if (windId in expertPolling || _windExpert.value[windId]?.fase == "starting") return
    val previous = _windExpert.value[windId]
    val source = _conn.value
    val epoch = companionEpoch
    viewModelScope.launch {
        val est = runCatching { withContext(Dispatchers.IO) { source.api().getWindExpert(windId) } }.getOrNull() ?: return@launch
        if (!isCompanionOrigin(source, epoch) || _windExpert.value[windId] !== previous) return@launch
        _windExpert.update { it + (windId to est) }
        if (est.actiu && windId !in expertPolling) expertPolling[windId] = pollWindExpert(windId, source, epoch)
    }
}

/** Encén el cor d'un vent: un job que vigila el seu tema amb cerques web
 *  i parla només si troba novetats que valguin la pena. El vent es
 *  reprograma ell sol per quan acabi el proper esdeveniment del seu
 *  tema (partit, llançament…): el primer cop corre ara i ell decideix
 *  quan mirar altra vegada. L'id el tria el backend (amb comptes, un cor
 *  per compte): aquí es fa servir el que torna. */
fun GregalViewModel.ensureWindHeartbeat(wind: Wind, on: Boolean, onDone: (Boolean) -> Unit = {}) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val api = source.api()
            val jobs = withContext(Dispatchers.IO) { api.getJobs() }
            val existing = jobs.firstOrNull { it.isHeartbeatOf(wind.id) }
            if (on && existing == null) {
                withContext(Dispatchers.IO) {
                    val saved = api.saveJob(JobItem(
                        id = "", wind = wind.id,
                        name = appText("app.company.windHeartbeatName", wind.name),
                        prompt = "Cor de " + wind.name + ": vigila el tema «" + wind.role + "» i parla només si trobes novetats que valguin la pena.",
                        kind = "event", time = "",
                        enabled = true, notify = true,
                    ))
                    // Primera mirada ara: el mateix vent programa la següent.
                    api.runJob(saved.id)
                }
            } else if (on && existing != null && !existing.enabled) {
                withContext(Dispatchers.IO) { api.saveJob(existing.copy(enabled = true)) }
            } else if (!on && existing != null) {
                withContext(Dispatchers.IO) { api.deleteJob(existing.id) }
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            val current = withContext(Dispatchers.IO) { api.getJobs() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            check(if (on) current.any { it.isHeartbeatOf(wind.id) && it.enabled } else current.none { it.isHeartbeatOf(wind.id) }) {
                "Heartbeat state could not be verified"
            }
            _jobs.value = current
            if (source.local) JobAlarms.sync(appContext, current)
            refreshAutomations(); onDone(true)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) { companyError(e); onDone(false) }
        }
    }
}

/** A failed suggestion must also finish the creator's pending state. */
fun GregalViewModel.suggestWind(name: String, role: String, onError: () -> Unit = {}, onDone: (persona: String, style: String) -> Unit) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val (persona, style) = withContext(Dispatchers.IO) { source.api().suggestWind(name, role) }
            if (isCompanionOrigin(source, epoch)) onDone(persona, style)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) { companyError(e); onError() }
        }
    }
}

internal fun GregalViewModel.describeWind(description: String, onError: () -> Unit, onDone: (SuggestDto) -> Unit) {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val wind = withContext(Dispatchers.IO) { source.api().describeWind(description) }
            if (isCompanionOrigin(source, epoch)) onDone(wind)
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) { companyError(e); onError() }
        }
    }
}

fun GregalViewModel.loadWindsResum() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val resum = withContext(Dispatchers.IO) { source.api().getWindsResum() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _windsResum.value = resum.associateBy { it.id }
        } catch (_: Exception) { }
    }
}

fun GregalViewModel.loadSquads() {
    val source = _conn.value; val epoch = companionEpoch
    viewModelScope.launch {
        try {
            val sq = withContext(Dispatchers.IO) { source.api().getSquads() }
            if (!isCompanionOrigin(source, epoch)) return@launch
            _squads.value = sq
        } catch (_: Exception) { }
    }
}

// --- La mascota, cap de gabinet ---
