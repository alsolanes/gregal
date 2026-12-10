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

    /** La llista amb aquests filtres (per defecte, els últims). */
    internal fun GregalViewModel.loadNotes(query: NotesQuery = notesQuery) {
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

    internal fun GregalViewModel.openNote(id: String) {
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

    internal fun GregalViewModel.closeNote() { _openNote.value = null; loadNotes() }

    /** Els desats; `kind` buit = de tots els tipus. */
    internal fun GregalViewModel.loadSavedNotes(q: String, kind: String) {
        val query = NotesQuery(q = q, kind = kind.ifBlank { "*" })
        savedNotesQuery = query
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val got = withContext(Dispatchers.IO) { source.api().getNotes(query) }
                if (isCompanionOrigin(source, epoch) && query == savedNotesQuery) _savedNotes.value = got
            } catch (e: Exception) {
                if (isCompanionOrigin(source, epoch)) notify(appText("saved.loadError", e.message.orEmpty()))
            }
        }
    }

    /**
     * Desa una resposta tal com és (amb les targetes, sense la proposta de
     * desar). Llança si falla: qui la desa (el full de compartir o el xip de la
     * proposta, amb el títol i el tipus del vent) diu l'error ell mateix.
     */
    internal suspend fun GregalViewModel.saveReply(text: String, title: String = "", kind: String = "auto"): Note {
        val body = withoutKeep(text)
        _savedReplies.value[body]?.let { return it }
        val source = _conn.value
        val note = withContext(Dispatchers.IO) { source.api().saveReply(body, title, kind) }
        _savedReplies.update { it + (body to note) }
        return note
    }

    /** Obre un desat a Notes, on es pot llegir, fixar, editar o esborrar. */
    internal fun GregalViewModel.openSavedNote(id: String) {
        openNote(id)
        go(Screen.Notes)
    }

    /** [[Títol]]: obre la nota amb aquest títol o, si no n'hi ha, en proposa una de nova. */
    internal fun GregalViewModel.openNoteByTitle(title: String, onMissing: (String) -> Unit) {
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
    internal suspend fun GregalViewModel.saveNoteQuiet(input: NoteInput): Note? {
        val source = _conn.value
        return withContext(Dispatchers.IO) { source.api().saveNote(input) }
    }

    /** Desa; onDone(false) si la nota ha canviat mentre s'editava. */
    internal fun GregalViewModel.saveNote(input: NoteInput, onDone: (Boolean) -> Unit = {}) {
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
                notify(appText("notes.saveError", e.message.orEmpty()))
                onDone(true)
            }
        }
    }

    internal fun GregalViewModel.toggleNoteTask(n: Note, index: Int) = setNoteBody(n, toggleNoteTask(n.body, index))

    /**
     * Canvia el cos d'una nota oberta i el desa pel camí de sempre, amb la
     * versió que es veia com a base: si ha canviat mentre tant, es torna a
     * obrir la nova (el projecte i la resta no es toquen).
     */
    internal fun GregalViewModel.setNoteBody(n: Note, body: String) {
        _openNote.value = _openNote.value?.let { d -> if (d.note.id == n.id) d.copy(note = d.note.copy(body = body)) else d }
        saveNote(NoteInput(n.id, n.title, body, n.notebook, n.tags, n.private, n.locked, n.updated, n.noRemind)) { ok ->
            if (!ok) { notify(appText("notes.changed")); openNote(n.id) }
        }
    }

    /**
     * Demana a la IA una versió nova de la nota (/api/notes/ai): onDone amb
     * la proposta, o null si no hi ha res a canviar o ha fallat (ja avisat).
     * No desa res.
     */
    internal fun GregalViewModel.noteAI(action: String, instruction: String, title: String, body: String, onDone: (String?) -> Unit) {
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

    internal fun GregalViewModel.startNoteCapture(text: String) {
        _noteCapture.value = text
        go(Screen.Notes)
    }

    internal fun GregalViewModel.takeNoteCapture(): String? = _noteCapture.value.also { _noteCapture.value = null }

    /** Captura ràpida: una nota sense obrir l'editor (la primera línia fa de títol). */
    internal fun GregalViewModel.quickNote(text: String) {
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
    internal fun GregalViewModel.tickAgenda(item: AgendaItem) {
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

    internal fun GregalViewModel.pinNote(n: Note, pinned: Boolean) {
        val source = _conn.value
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().pinNote(n.id, pinned) }
                _openNote.value = _openNote.value?.let { d -> if (d.note.id == n.id) d.copy(note = d.note.copy(pinned = pinned)) else d }
                loadNotes()
            } catch (e: Exception) { notify(appText("notes.saveError", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.deleteNote(id: String) {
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
    internal fun GregalViewModel.setWindFollowups(wind: Wind, on: Boolean) {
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

