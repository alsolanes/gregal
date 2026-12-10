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

    /** L'inici de Gregal Docs, sense cap document obert. */
    internal fun GregalViewModel.openDocsHome() {
        _docOpen.value = null
        go(Screen.Docs)
    }

    internal fun GregalViewModel.openDoc(d: DocRef) {
        _docOpen.value = d
        go(Screen.Docs)
    }

    /** «Els meus documents» i, si [project], els del projecte de la sessió. */
    internal fun GregalViewModel.loadDocs(project: Boolean) {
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
    internal fun GregalViewModel.newDoc(title: String, kind: String = "doc") {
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
    internal suspend fun GregalViewModel.followDoc(ref: DocRef) {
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
                    return
                }
            } catch (e: Exception) {
                notify(appText("docs.error", e.message.orEmpty()))
                return
            }
            delay(2000)
        }
    }

    internal fun GregalViewModel.editDocBlock(id: String) = leaveEdit { it.open(id) }

    internal fun GregalViewModel.typeDocBlock(text: String) = _doc.update { it?.typed(text) }

    internal fun GregalViewModel.showSheet(id: String) = leaveEdit { it.showSheet(id) }

    internal fun GregalViewModel.editCell(sheet: String, cell: String) = leaveEdit { it.openCell(sheet, cell) }

    /**
     * Una altra diapositiva, cel·la o pestanya: el que s'editava es desa abans (sense canvis, només es tanca)
     * i després es va on s'ha tocat. Amb un conflicte a la vista o mentre es desa, no es mou res.
     */
    internal fun GregalViewModel.leaveEdit(next: (LiveDoc) -> LiveDoc) {
        val d = _doc.value ?: return
        val e = d.edit
        when {
            e == null -> _doc.update { cur -> if (cur?.id == d.id && cur.edit == null) next(cur) else cur }
            e.saving || e.conflict != null -> {}
            d.saveRequest() == null -> _doc.update { cur -> if (cur?.id == d.id && cur.edit == e) next(cur.skipped().doc) else cur }
            else -> sendDocEdit({ cur, _ -> next(cur) }) { it.saveRequest() }
        }
    }

    internal fun GregalViewModel.typeSlideField(key: String, value: String) = _doc.update { it?.typedField(key, value) }

    internal fun GregalViewModel.chooseSlideLayout(layout: String) = _doc.update { it?.chooseLayout(layout) }

    /** «Full nou» al final del full de càlcul obert. */
    internal fun GregalViewModel.addSheet() {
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
    internal fun GregalViewModel.cancelDocEdit() = _doc.update { if (it?.edit?.saving == false) it.skipped().doc else it }

    /** «Diapositiva nova» del [layout] després de l'actual; se n'obre el formulari, com a deck-view.js. */
    internal fun GregalViewModel.addSlide(layout: String) {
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
    internal fun GregalViewModel.deleteSlide() = sendDocEdit(null) { it.deleteRequest() }

    /** Desa l'editor obert (doc-view.js); amb [addBelow], si es desa, n'obre un de nou a sota. */
    internal fun GregalViewModel.saveDocBlock(addBelow: Boolean) = sendDocEdit(if (addBelow) { cur, at -> cur.openNew(at) } else null) { it.saveRequest() }

    /** Envia [request]; si es desa, [then] rep el document amb l'editor tancat i el bloc desat. */
    internal fun GregalViewModel.sendDocEdit(then: ((LiveDoc, String) -> LiveDoc)?, request: (LiveDoc) -> DocRequest?) {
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

