package xyz.solanes.gregal

import xyz.solanes.gregal.GregalViewModel.StoppedWind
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
import android.net.Uri
import androidx.compose.ui.graphics.ImageBitmap
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

fun GregalViewModel.loadWindSessions(windId: String) {
    val source = _conn.value
    val epoch = companionEpoch
    val revision = windListRevision
    _windSessionsLoading.value = _windSessionsLoading.value + windId
    viewModelScope.launch {
        try {
            val list = withContext(Dispatchers.IO) { source.api().windSessions(windId) }
            if (!isCompanionOrigin(source, epoch) || revision != windListRevision) return@launch
            _windSessions.value = _windSessions.value + (windId to list)
        } catch (_: Exception) {
        } finally {
            if (isCompanionOrigin(source, epoch)) _windSessionsLoading.value = _windSessionsLoading.value - windId
        }
    }
}

fun GregalViewModel.loadWindThreads() {
    val epoch = companionEpoch
    val source = _conn.value
    val revision = windListRevision
    viewModelScope.launch {
        try {
            val list = withContext(Dispatchers.IO) { source.api().windThreads() }
            if (isCompanionOrigin(source, epoch) && revision == windListRevision) _windThreads.value = newestFirst(list)
        } catch (_: Exception) {
            // Sense llista, la portada només ensenya els vents.
        }
    }
}

internal fun GregalViewModel.startingThread(windId: String) = windId in windNewPending

/** A blank conversation must never fall back to the last thread. */
internal fun GregalViewModel.newVentsChat(windId: String) {
    if (startingThread(windId)) return
    if (!_conn.value.local && _offline.value) {
        notify(appText("app.status.unreachable"))
        return
    }
    if (!startWindConversation(windId, null)) notify(appText("app.vents.busyOtherThread"))
}

/**
 * Una conversa nova des de la portada d'inici: el xat s'obre de seguida amb
 * la teva bombolla, i la sessió es crea per darrere, es fa l'activa i s'hi
 * envia el text. La conversa d'abans queda desada i a les recents. El
 * missatge s'envia quan la sessió ja és la seleccionada: si no, la càrrega
 * del fil portaria l'antiga i el missatge podia acabar-hi. Torna false si no
 * s'ha pogut començar (el vent treballa); si falla, [onFailed] torna el text
 * perquè no es perdi.
 */
fun GregalViewModel.startWindConversation(windId: String, text: String?, project: String = "", parentThread: String = "", initialThinking: String = "default", persistent: Boolean = false, onFailed: (String) -> Unit = {}): Boolean {
    if (windId in _windBusy.value || startingThread(windId)) return false
    val source = _conn.value; val epoch = companionEpoch
    // Sense servidor no es pot crear la sessió: el missatge va a la cua del
    // fil de sempre, com abans, i s'envia quan torni.
    if (!source.local && _offline.value) {
        if (project.isNotBlank() || parentThread.isNotBlank()) return false
        if (!text.isNullOrBlank()) sendWindMessage(windId, text)
        openVentsChat("wind:$windId")
        return true
    }
    // Com WhatsApp: el toc ha de fer alguna cosa al mateix fotograma. El
    // xat s'obre amb la teva bombolla ja pintada i la sessió es crea per
    // darrere; abans la pantalla no canviava fins que el servidor responia
    // (tres viatges en sèrie) i això es notava com una web que carrega.
    val pending = text?.trim().orEmpty()
    val alreadyOpen = _ventsOpen.value == "wind:$windId"
    // El fil d'abans, per si la sessió nova no es pot crear: torna tal com era.
    val before = _windChat.value[windId]
    // Sense text, el fil s'obre buit: és una conversa nova, no la d'abans.
    _windChat.value = _windChat.value + (windId to
        if (pending.isEmpty()) emptyList() else listOf(PetMsg("user", pending, ts = System.currentTimeMillis())))
    // Mentre la sessió es crea, el fil no es llegeix del servidor: encara
    // seria el de la sessió vella i el missatge podria acabar-hi.
    windNewPending[windId] = true
    windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
    // El missatge s'ha enviat des de la portada, no des d'aquest xat: sense
    // això el xat no seguia el final i la resposta creixia per sota de la
    // pantalla amb «Latest» (provat amb un model real).
    if (pending.isNotEmpty()) _jumpSent.value = "wind:$windId"
    openVentsChat("wind:$windId")
    viewModelScope.launch {
        try {
            val name = withContext(Dispatchers.IO) { source.api().windSessionNew(windId, project) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            // La sessió nova és buida: el fil passa a ser només el que has
            // escrit, sense l'esquelet ni el fil vell.
            if (initialThinking != "default") {
                val model = _windChatModel.value[windId].orEmpty().ifBlank { windsModel.value.ifBlank { workModel.value } }
                if (initialThinking in modelMeta.value.windThinking[model].orEmpty())
                    WindThinking(appContext, source, windId, name, model).set(initialThinking)
            }
            selectWindThread(windId, name, emptyList())
            if (persistent) persistentChats.update { it + ("$epoch:wind:$windId:$name" to ChatPersistence(inline = true)) }
            if (parentThread.isNotBlank()) consultationParents[windId to name] = parentThread
            windNewPending.remove(windId)
            if (pending.isNotEmpty()) sendWindMessage(windId, pending) else loadWindSessions(windId)
            loadWindThreads()
        } catch (e: Exception) {
            // La bombolla optimista no pot quedar-se com si s'hagués enviat:
            // el fil torna a ser el de la sessió que encara és l'activa.
            if (isCompanionOrigin(source, epoch)) {
                _windChat.value = if (before == null) _windChat.value - windId else _windChat.value + (windId to before)
                if (!alreadyOpen && pending.isEmpty() && _ventsOpen.value == "wind:$windId") openVentsChat(null)
                if (pending.isNotEmpty()) onFailed(pending)
                notify(appText("app.status.sessionNew", e.message.orEmpty()))
            }
        } finally {
            if (isCompanionOrigin(source, epoch)) windNewPending.remove(windId)
        }
    }
    return true
}

/** Reprèn una conversa de les recents: la sessió passa a ser la del fil i després s'obre. */
fun GregalViewModel.resumeWindThread(windId: String, name: String) {
    if (startingThread(windId)) { notify(appText("app.vents.busyOtherThread")); return }
    val alreadyOpen = _ventsOpen.value == "wind:$windId"
    if (windId !in _windBusy.value) {
        if (selectedWindThreads[windId] != name) selectWindThread(windId, name, null)
    }
    else if (shownWindThread(windId) != name) {
        // Mentre respon en un altre fil, aquest no es pot obrir sense barrejar-hi la resposta: es diu, en lloc
        // d'obrir l'altre fil com si fos el que has tocat.
        notify(appText("app.vents.busyOtherThread"))
        return
    }
    openVentsChat("wind:$windId")
    // The screen effect is keyed by wind, so a second tap on the same
    // wind (even a different thread) does not restart it.
    if (alreadyOpen && _connected.value) loadWindChat(windId)
}

/**
 * Tocar un vent a la portada: reprèn el seu fil més recent o, si encara no
 * en té, el seu xat de sempre. Abans cada toc creava una sessió buida.
 */
fun GregalViewModel.openWindFromHome(windId: String) {
    val latest = _windThreads.value.firstOrNull { it.wind == windId }
    if (latest != null) resumeWindThread(windId, latest.name) else openVentsChat("wind:$windId")
}

/** Fa de [name] el fil del vent abans d'obrir-lo; amb [history] null, el fil es buida fins que arriba. */
internal fun GregalViewModel.selectWindThread(windId: String, name: String, history: List<PetMsg>?) {
    windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
    selectedWindThreads[windId] = name
    ventsRecency.clear(_conn.value, "wind", windId)
    _windChat.value = _windChat.value + (windId to history.orEmpty())
}

/** Nova sessió del vent: el fil comença de zero; l'anterior queda desada. */
fun GregalViewModel.newWindSession(windId: String) = newVentsChat(windId)

/** Obre una sessió del vent: passa a ser l'activa i el fil es repinta. */
fun GregalViewModel.openWindSession(windId: String, name: String) {
    if (windId in _windBusy.value || startingThread(windId)) return
    val source = _conn.value; val epoch = companionEpoch
    windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
    _windChatLoading.value = _windChatLoading.value + windId
    viewModelScope.launch {
        try {
            val history = withContext(Dispatchers.IO) { source.api().windSessionOpen(windId, name) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            selectedWindThreads[windId] = name
            ventsRecency.clear(source, "wind", windId)
            _windChat.value = _windChat.value + (windId to history)
            cacheChat(source, windId)
            loadWindSessions(windId)
        } catch (e: Exception) {
            notify(appText("app.status.sessionResume", e.message.orEmpty()))
        } finally {
            _windChatLoading.value = _windChatLoading.value - windId
        }
    }
}

/** Forget only the confirmed thread, after the server acknowledges deletion. */
internal fun GregalViewModel.deleteWindSession(windId: String, name: String, done: (String?) -> Unit) {
    val source = _conn.value; val epoch = companionEpoch
    val en = _idioma.value == "en"
    val busy = if (en) "Wait for this assistant to finish and try again." else "Espera que el vent acabi i torna-ho a provar."
    if (!source.local && _offline.value) return done(appText("app.status.unreachable"))
    if (_outbox.value.any { it.wind == windId && (it.session == name || it.session.isBlank()) })
        return done(if (en) "Send or discard queued messages first." else "Envia o descarta primer els missatges pendents.")
    if (windId in _windBusy.value || startingThread(windId) || !deletingWindSessions.add(windId)) return done(busy)
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) {
                source.api().windSessionDelete(windId, name)
                WindThinking(appContext, source, windId, name).clearThread()
                offlineStore(source)?.forgetChat(windId, name)
                NoticePage.forget(appContext.cacheDir, source.notificationOrigin().id, name)
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            // Invalidate list requests started before DELETE, including foreground refreshes.
            windListRevision++
            if (shownWindThread(windId) == name) {
                windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
                selectedWindThreads.remove(windId)
                _windChat.value = _windChat.value - windId
                _windChatLoading.value = _windChatLoading.value - windId
                ventsRecency.clear(source, "wind", windId)
                if (_ventsOpen.value == "wind:$windId") openVentsChat(null)
            }
            _windThreads.value = _windThreads.value.filterNot { it.wind == windId && it.name == name }
            val remaining = _windSessions.value[windId].orEmpty().filterNot { it.name == name }
            _windSessions.value = _windSessions.value + (windId to remaining)
            windDrafts.remove(windId, name)
            consultationParents.remove(windId to name)
            if (_stoppedWind.value?.let { it.id == windId && it.thread == name } == true) _stoppedWind.value = null
            markWindNewsSeen(_windPending.value.filter { it.wind == windId && it.session == name })
            loadWindSessions(windId)
            loadWindThreads()
            done(null)
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) done(when {
                isUnreachable(e) -> appText("app.status.unreachable")
                e.message.orEmpty().contains("cannot delete the active session") ->
                    if (en) "Update the server to delete the active chat." else "Actualitza el servidor per esborrar la conversa activa."
                e.message.orEmpty().startsWith("HTTP 409") -> busy
                else -> if (en) "Couldn’t delete this conversation." else "No s’ha pogut esborrar aquesta conversa."
            })
        } finally {
            if (isCompanionOrigin(source, epoch)) deletingWindSessions.remove(windId)
        }
    }
}

fun GregalViewModel.loadWindChat(windId: String, full: Boolean = false) {
    val source = _conn.value; val epoch = companionEpoch
    if (_windBusy.value.contains(windId)) { _windChatLoading.value = _windChatLoading.value - windId; return }
    // La sessió nova encara s'està creant: el fil del servidor és el de la
    // sessió vella i llegir-lo aquí tornaria a pintar la conversa d'abans.
    if (windNewPending.contains(windId)) { _windChatLoading.value = _windChatLoading.value - windId; return }
    val request = (windHistoryRequests[windId] ?: 0L) + 1
    windHistoryRequests[windId] = request
    val selected = selectedWindThreads[windId].orEmpty()
    fun current() = isCompanionOrigin(source, epoch) && request == windHistoryRequests[windId]
    val skeleton = _windChat.value[windId].isNullOrEmpty()
    // Un avís pot tenir una pàgina precisa encara que la connexió s'hagi perdut.
    val notice = MessageFocus.request.value?.takeIf { it.target == "wind:$windId" }
    // Start the server request and the private copy together. The server
    // wins on success. A fast connection error must still allow the copy.
    _windChatLoading.value = _windChatLoading.value + windId
    viewModelScope.launch {
        val previewLoad = if (!source.local && (skeleton || notice != null)) launch cached@{
            val page = if (notice != null && selected.isNotBlank())
                NoticePage.forTap(appContext.cacheDir, source.notificationOrigin().id, selected, notice.messageId)
            else null
            val (thread, cached) = if (page != null) selected to page else
                withContext(Dispatchers.IO) { offlineStore(source)?.chatPage(windId) } ?: return@cached
            if (!current() || windId in _windBusy.value || selectedWindThreads[windId].orEmpty() != selected ||
                (selected.isNotEmpty() && thread != selected) || cached.isEmpty()) return@cached
            val previous = _windChat.value[windId].orEmpty()
            val preview = when {
                notice != null && MessageFocus.request.value === notice && thread == selected &&
                    cached.any { it.id == notice.messageId } -> NoticePage.preview(previous, cached, notice.messageId)
                notice == null && previous.isEmpty() -> cached
                else -> null
            } ?: return@cached
            if (thread.isNotBlank()) selectedWindThreads[windId] = thread
            _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(preview, _outbox.value, windId, thread))
            _windChatLoading.value = _windChatLoading.value - windId
        } else null
        try {
            if (!source.local && _offline.value) {
                previewLoad?.join()
                return@launch
            }
            val (thread, history) = noticeHistory("wind:$windId", full, ::current) { all ->
                withContext(Dispatchers.IO) {
                    if (all) source.api().getWindThread(windId, selected)
                    else source.api().chatPage(false, windId, selected)
                }
            }
            previewLoad?.cancel()
            if (current() && windId !in _windBusy.value) {
                if (thread.isNotEmpty()) selectedWindThreads[windId] = thread
                windNew.fromServer(windId, history.size + (history.firstOrNull()?.pageStart ?: 0))
                val refreshed = ventsRecency.restore(source, "wind", windId, history)
                val merged = if (thread == selected) mergeChatPage(_windChat.value[windId].orEmpty(), refreshed) else refreshed
                _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(OfflineLogic.withDocCards(
                    _windChat.value[windId].orEmpty(), merged), _outbox.value, windId, selectedWindThreads[windId].orEmpty()))
                cacheChat(source, windId)
            }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            if (!current()) return@launch
            if (!source.local && isUnreachable(e)) {
                goOffline(source)
                previewLoad?.join()
            } else {
                previewLoad?.cancel()
                companyError(e)
            }
        }
        finally { if (current()) { windNew.settle(windId); _windChatLoading.value = _windChatLoading.value - windId } }
    }
}

/**
 * Bombolla de directe: crea o actualitza l'últim missatge en streaming
 * del torn (fase o text parcial). El done la substitueix per la final.
 */
internal fun GregalViewModel.setStreamingBubble(windId: String, text: String, rotllana: Boolean = false, speakerId: String = "") {
    val bubble = if (rotllana) streamingReply(text, speakerId, _winds.value) else PetMsg("pet", text, streaming = true)
    val histories = if (rotllana) _rotllanaChat else _windChat
    histories.update { current ->
        val cur = current[windId].orEmpty()
        val next = if (cur.lastOrNull()?.streaming == true) {
            cur.toMutableList().apply { this[lastIndex] = bubble }
        } else cur + bubble
        current + (windId to next)
    }
}

/** Tanca la bombolla en directe com a missatge del vent que parlava. */
internal fun GregalViewModel.commitRotllanaStreamBubble(rotllanaId: String, buf: String, speakerId: String) {
    if (buf.isBlank()) return
    val speaker = _winds.value.firstOrNull { it.id == speakerId }
    val cur = _rotllanaChat.value[rotllanaId].orEmpty().filterNot { it.streaming }
    _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to
        (cur + PetMsg("pet", buf, speakerId, speaker?.name.orEmpty(), ts = System.currentTimeMillis())))
}

/**
 * Tanca la bombolla en directe com a missatge del vent (una sola veu).
 * Serveix a les fites del torn: una eina pel mig no esborra el que ja
 * s'ha llegit, que és el que passava abans («tokens were speculative»).
 */
private fun GregalViewModel.commitWindStreamBubble(windId: String, buf: String) {
    if (buf.isBlank()) return
    val w = _winds.value.firstOrNull { it.id == windId }
    val cur = _windChat.value[windId].orEmpty().filterNot { it.streaming }
    // Sense segell: l'historial del servidor tampoc no en porta, i el rebut
    // del torn el posa qui tanca el fil (ventsRecency).
    _windChat.value = _windChat.value + (windId to
        (cur + PetMsg("pet", buf, windId, w?.name.orEmpty(), kind = "progress")))
}

internal fun GregalViewModel.dropStreamingBubble(windId: String, rotllana: Boolean = false) {
    if (rotllana) {
        val cur = _rotllanaChat.value[windId].orEmpty()
        if (cur.lastOrNull()?.streaming == true)
            _rotllanaChat.value = _rotllanaChat.value + (windId to cur.dropLast(1))
    } else {
        val cur = _windChat.value[windId].orEmpty()
        if (cur.lastOrNull()?.streaming == true)
            _windChat.value = _windChat.value + (windId to cur.dropLast(1))
    }
}

/** Atura el torn en curs d'un vent (POST /api/winds/cancel). */
fun GregalViewModel.cancelWindTurn(windId: String) = cancelTurn("wind", windId)

/** Atura el torn en curs d'una rotllana. */
fun GregalViewModel.cancelRotllanaTurn(rotllanaId: String) = cancelTurn("rotllana", rotllanaId)

/** aturat diu si aquest id l'ha aturat la persona (i ho consumeix). */
private fun GregalViewModel.aturatAra(id: String): Boolean = aturats.remove(id)

private fun GregalViewModel.cancelTurn(kind: String, id: String) {
    val source = _conn.value
    val epoch = companionEpoch
    val turn = _windLive.value[id]?.startedAt
    val thread = if (kind == "wind") shownWindThread(id) else ""
    val pending = if (kind == "wind") _windChat.value[id]?.lastOrNull { it.from == "user" && it.kind != "steer" }
        ?.let { StoppedWind(id, shownWindThread(id), it) } else null
    aturats.add(id)
    viewModelScope.launch {
        // Només és «aturat» si el servidor ho diu: un error (401, xarxa) o
        // un aturat:false (torn encuat, xat compartit) no atura res.
        val aturat = withContext(Dispatchers.IO) {
            runCatching {
                source.api().cancelTurn(
                    windId = if (kind == "wind") id else "", rotllanaId = if (kind == "rotllana") id else "", session = thread,
                )
            }.getOrDefault(false)
        }
        if (!isCompanionOrigin(source, epoch)) return@launch
        // A late cancellation acknowledgement cannot end a newer turn.
        if (_windLive.value[id]?.startedAt?.let { it != turn } == true) return@launch
        if (!aturat) {
            // El torn segueix: la targeta d'error que vingui s'ha de veure
            // i el vent continua ocupat perquè es pugui tornar a provar.
            aturats.remove(id)
            if (isCompanionOrigin(source, companionEpoch)) notify(appText("app.vents.notStopped"))
            return@launch
        }
        if (isCompanionOrigin(source, companionEpoch)) {
            if (kind == "wind") {
                if (pending != null && pending.thread == shownWindThread(id)) _stoppedWind.value = pending
                dropStreamingBubble(id)
                _windBusy.value = _windBusy.value - id
                endLive(id)
            }
            else { _rotllanaBusy.value = _rotllanaBusy.value - id; endLive(id) }
            // The chat already has the stopped state and a recovery action.
            if (pending == null || _stoppedWind.value != pending) notify(appText("app.vents.stopped"))
        }
    }
}

// Steer: missatge lliurat al torn que treballa (POST /api/winds/steer).
// La bombolla surt al xat com a missatge d'usuari normal; si el torn
// ja s'ha acabat al servidor (409), només els afegits s'envien com a
// missatges nous. Les rectificacions tornen a l'esborrany del fil.
internal fun GregalViewModel.sendSteer(id: String, msg: String, rotllana: Boolean, queuedTs: Long = 0L, interrupt: Boolean = false) {
    val source = _conn.value
    val epoch = companionEpoch
    val store = if (rotllana) _rotllanaChat else _windChat
    val thread = if (rotllana) "" else shownWindThread(id)
    val drafts = windDrafts
    val redirect = if (interrupt && !rotllana) drafts.beginRedirect(id, thread, msg) ?: return else null
    val item = PetMsg("user", msg, kind = "steer_sending", ts = if (queuedTs > 0) queuedTs else System.currentTimeMillis())
    store.update { chats -> chats + (id to chats[id].orEmpty().beforeLiveAnswer(item)) }
    viewModelScope.launch {
        val delivered = try {
            withContext(Dispatchers.IO) {
                if (rotllana) source.api().steerTurn(rotllanaId = id, text = msg)
                else source.api().steerTurn(windId = id, text = msg, session = thread, interrupt = interrupt)
            }
        } catch (e: kotlinx.coroutines.CancellationException) {
            throw e
        } catch (_: Exception) {
            // Only an explicit 409 proves that no turn took the message.
            // A lost response could follow an already executed instruction.
            null
        }
        if (!isCompanionOrigin(source, epoch) || windDrafts !== drafts) return@launch
        if (redirect != null) drafts.finishRedirect(redirect, rejected = delivered == false)
        if (!rotllana && shownWindThread(id) != thread) return@launch
        if (redirect != null && delivered == false) {
            store.update { chats ->
                val old = chats[id] ?: return@update chats
                chats + (id to old.filterNot { it === item })
            }
            return@launch
        }
        val kind = when (delivered) {
            true -> "steer"
            false -> "steer_waiting"
            null -> "steer_uncertain"
        }
        store.update { chats ->
            val old = chats[id].orEmpty()
            val at = old.indexOfFirst { it === item }
            if (at < 0) chats else chats + (id to old.toMutableList().apply { set(at, item.copy(kind = kind)) })
        }
        if (delivered == false) steerNotTaken(id, msg, rotllana) {
            if (rotllana) sendRotllanaMessage(id, msg) else sendWindMessage(id, msg, queuedTs)
        }
    }
}

/**
 * El servidor no té cap torn viu que pugui llegir el missatge (encara no
 * ha començat, o ja ha acabat i el mòbil no ho sap). Si el torn encara
 * corre aquí, el missatge espera que acabi i surt com a missatge nou
 * (flushLateSteer); abans es tornava a enviar com a steer, rebia un altre
 * 409 i el bucle afegia bombolles i avisos fins que el torn acabava.
 */
internal fun GregalViewModel.steerNotTaken(id: String, msg: String, rotllana: Boolean, sendNow: () -> Unit) {
    val busy = if (rotllana) _rotllanaBusy.value else _windBusy.value
    if (id in busy) {
        val k = (if (rotllana) "rot:" else "wind:") + id
        lateSteer[k] = lateSteer[k].orEmpty() + msg
        return
    }
    // Ja ha acabat: surt ara com a missatge nou, sense la bombolla del steer
    // (el missatge nou en posa una altra).
    val store = if (rotllana) _rotllanaChat else _windChat
    val cur = store.value[id].orEmpty()
    val i = cur.indexOfLast { it.from == "user" && it.kind == "steer_waiting" && it.text == msg }
    if (i >= 0) store.value = store.value + (id to cur.filterIndexed { j, _ -> j != i })
    sendNow()
}

/**
 * Tanca un torn que ha acabat amb error i torna l'error per a la
 * notificació. Si l'ha aturat la persona no és cap error: ni targeta de
 * «torn interromput», ni avís, ni notificació de «ha fallat».
 */
internal fun GregalViewModel.turnFailed(source: Conn, epoch: Long, id: String, rotllana: Boolean, e: Exception): String {
    val stopped = aturatAra(id)
    if (stopped) {
        if (isCompanionOrigin(source, epoch)) dropStreamingBubble(id, rotllana)
        return ""
    }
    if (isCompanionOrigin(source, epoch)) {
        interruptedCompanion(id, rotllana, turnFailureText(_idioma.value, e.message.orEmpty()))
        companyError(e)
    }
    return e.message.orEmpty().ifBlank { "interrupted" }
}

/** Close transient UI honestly; never replay a possibly executed operation. */
private fun GregalViewModel.interruptedCompanion(id: String, rotllana: Boolean, reason: String = "") {
    val state = _windLive.value[id]
    val store = if (rotllana) _rotllanaChat else _windChat
    val history = store.value[id].orEmpty()
    val kept = if (history.lastOrNull()?.streaming == true) {
        if (state?.receivedText == true) history.dropLast(1) + history.last().copy(streaming = false)
        else history.dropLast(1)
    } else history
    val explanation = reason.ifBlank {
        if (_idioma.value == "en") "Turn interrupted. It has not been submitted again. Check the saved work before retrying."
        else "Torn interromput. No l'he repetit automàticament. Revisa la feina desada abans de tornar-ho a provar."
    }
    store.value = store.value + (id to (kept + PetMsg("system", explanation, kind = "error")))
}

/**
 * Continua llegint el fil mentre el torn corre al servidor. Si no en
 * coneixem el resultat deixem el seguiment al vigilant i a la propera
 * sincronització. Només un error confirmat és una fallada.
 */
internal suspend fun GregalViewModel.awaitDetachedTurn(source: Conn, epoch: Long, id: String, rotllana: Boolean, thread: String, sent: String): DetachedTurn.Result? {
    if (!isCompanionOrigin(source, epoch)) return null
    val known = (if (rotllana) _rotllanaChat else _windChat).value[id].orEmpty().filterNot { it.streaming }
    dropStreamingBubble(id, rotllana = rotllana)
    live(id) { it.copy(phase = "detached", writing = false, tool = "") }
    if (!source.local) WindWatch.schedule(appContext, WindWatch.SOON_MS)
    val start = android.os.SystemClock.elapsedRealtime()
    var polls = 0
    var misses = 0
    var idle = 0
    var needFull = false
    fun current() = isCompanionOrigin(source, epoch) && (rotllana || selectedWindThreads[id].orEmpty() == thread)
    while (android.os.SystemClock.elapsedRealtime() - start < DetachedTurn.WAIT_MS) {
        delay(DetachedTurn.delayMs(polls++, misses))
        if (!current()) return null
        val (hist, busy) = try {
            withContext(Dispatchers.IO) {
                if (rotllana) source.api().rotllanaTurnState(id, needFull)
                else source.api().windTurnState(id, thread, needFull)
            }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            idle = 0
            if (++misses >= DetachedTurn.MAX_MISSES) break
            continue
        }
        if (!current()) return null
        misses = 0
        DetachedTurn.result(hist, known, sent)?.let { return it.copy(history = mergeChatPage(known, hist)) }
        // A very long turn can push its user message off the last page.
        // Only fetch the entire thread on the last idle check in that case.
        needFull = !busy && (hist.firstOrNull()?.pageStart ?: 0) > 0 && sent.isNotBlank() &&
            hist.none { it.from == "user" && it.text.trim() == sent.trim() }
        if (busy) idle = 0 else if (++idle >= DetachedTurn.IDLE_POLLS) break
    }
    if (current() && id !in aturats) unconfirmedWindTurn(source)
    return null
}

// A final reply can be committed after detached polling stops. Read the
// same thread again on foreground or manual refresh, never repeat the POST.
internal suspend fun GregalViewModel.checkMissingReply(id: String, prompt: PetMsg): Boolean {
    val source = _conn.value
    val epoch = companionEpoch
    val thread = openWindThread(id)
    val revision = windHistoryRequests[id]
    fun current() = isCompanionOrigin(source, epoch) && openWindThread(id) == thread &&
        revision == windHistoryRequests[id] && id !in _windBusy.value &&
        DetachedTurn.unanswered(_windChat.value[id].orEmpty()) == prompt
    if (!current()) return false
    val (history, busy) = try {
        withContext(Dispatchers.IO) {
            val api = source.api()
            val page = api.windTurnState(id, thread)
            if (!page.second && (page.first.firstOrNull()?.pageStart ?: 0) > 0 &&
                page.first.none { it.from == "user" && it.text.trim() == prompt.text.trim() })
                api.windTurnState(id, thread, full = true)
            else page
        }
    } catch (e: CancellationException) {
        throw e
    } catch (_: Exception) {
        return false
    }
    if (!current()) return false
    val known = _windChat.value[id].orEmpty()
    val found = DetachedTurn.result(history, known, prompt.text) ?: return busy
    val merged = mergeChatPage(known, found.history)
    _windChat.value = _windChat.value + (id to ventsRecency.completed(source, "wind", id,
        OfflineLogic.withDocCards(known, merged), System.currentTimeMillis()))
    cacheChat(source, id)
    return false
}

internal fun GregalViewModel.unconfirmedWindTurn(source: Conn) {
    if (!source.local) WindWatch.schedule(appContext, WindWatch.SOON_MS)
    notify(if (_idioma.value == "en") "I couldn't confirm the result. The request hasn't been sent again."
        else "No he pogut confirmar el resultat. No he tornat a enviar la petició.")
}

fun GregalViewModel.toggleTempesta() { _tempesta.value = !_tempesta.value }

fun GregalViewModel.sendWindMessage(windId: String, text: String) = sendWindMessage(windId, text, 0L)

internal fun GregalViewModel.runMaintenance(source: Conn, windId: String, thread: String, request: String): Boolean {
    if (source != _conn.value || source.local || !_isAdmin.value || _offline.value || !_connected.value ||
        startingThread(windId) || shownWindThread(windId) != thread || windId in _windBusy.value ||
        windId in _remoteWorking.value.winds || request.isBlank()) {
        notify(if (_idioma.value == "en") "Check the connection and wait for an idle chat."
            else "Comprova la connexió i espera que el xat estigui lliure.")
        return false
    }
    sendWindMessage(windId, request, 0L, maintenance = true)
    return true
}

internal fun GregalViewModel.sendWindMessage(windId: String, text: String, queuedTs: Long, maintenance: Boolean = false) {
    val msg = text.trim()
    if (msg.isEmpty()) return
    // El torn treballa: el missatge hi entra com a steer (sense aturar
    // res); si el servidor ja no té el torn viu, com a missatge nou.
    if (_windBusy.value.contains(windId)) {
        sendSteer(windId, msg, rotllana = false, queuedTs = queuedTs)
        return
    }
    val source = _conn.value; val epoch = companionEpoch
    // Sense servidor: a la cua, i surt sol quan torni (en l'ordre en què l'has escrit).
    if (!source.local && (_offline.value || windId in outboxElsewhere)) {
        enqueueOffline(source, windId, msg, if (queuedTs > 0) queuedTs else System.currentTimeMillis())
        if (_offline.value && queuedTs == 0L) viewModelScope.launch {
            // Coalesce messages typed together. Never wake another account's queue.
            delay(500)
            if (isCompanionOrigin(source, epoch) && _offline.value && _outbox.value.isNotEmpty()) retryServerNow()
        }
        return
    }
    var reached = false
    var requeued = false
    val thread = selectedWindThreads[windId].orEmpty()
    val notificationThread = shownWindThread(windId)
    val persistent = !maintenance && inlineMode("wind:$windId:$notificationThread")
    var replyThread = notificationThread
    val automatic = maintenance || windId in _windAutonomous.value
    val model = _windChatModel.value[windId].orEmpty()
    val think = turnThinking(source, windId, notificationThread, model)
    _stoppedWind.value?.takeIf { it.id == windId && it.thread == notificationThread }?.let(::dismissStoppedWind)
    windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
    val before = windBeforeSend(_windChat.value[windId].orEmpty(), msg)
    _windChat.value = _windChat.value + (windId to (before + PetMsg("user", msg, ts = System.currentTimeMillis())))
    _windBusy.value = _windBusy.value + windId
    live(windId) { WindLive() }
    traceStart(windId)
    viewModelScope.launch {
        var answered = false
        var answer = ""
        var answerId = ""
        var partial = false
        var turnError = ""
        val target = "wind:$windId"
        val displayName = _winds.value.firstOrNull { it.id == windId }?.name.orEmpty().ifBlank { "Vent" }
        val notificationOrigin = source.notificationOrigin().id
        GregalNotifications.workStarted(appContext, target, displayName, notificationOrigin, notificationThread)
        try {
            try {
                // El client gestiona la compatibilitat amb servidors sense flux.
                val buf = WindStreamText()
                val r = withContext(Dispatchers.IO) {
                    source.api(_idioma.value).windChatStream(windId, msg, session = thread, tempesta = !maintenance && _tempesta.value, autonomous = automatic, model = model, think = think, persistent = persistent) { e ->
                        reached = true
                        if (!isCompanionOrigin(source, epoch)) return@windChatStream
                        when (e) {
                            // Batec del transport: el servidor és viu, no és progrés.
                            is GregalApi.WindStreamEvent.Ping -> live(windId) { it }
                            is GregalApi.WindStreamEvent.Phase -> {
                                traceEvent(windId, e)
                                // Una eina pel mig no esborra el que ja s'ha llegit.
                                val text = buf.take()
                                if (e.phase != "refocusing") commitWindStreamBubble(windId, text)
                                live(windId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                dropStreamingBubble(windId)
                            }
                            is GregalApi.WindStreamEvent.Activity -> {
                                traceEvent(windId, e)
                                val asking = e.winds.mapNotNull { id -> _winds.value.firstOrNull { it.id == id } }
                                live(windId) { it.copy(phase = e.phase, tool = e.tool, step = e.step, draftChars = e.draftChars, writing = false, asking = asking) }
                            }
                            is GregalApi.WindStreamEvent.Trace -> traceEvent(windId, e)
                            is GregalApi.WindStreamEvent.Token -> {
                                traceEvent(windId, e)
                                buf.append(e.token)?.let { text ->
                                    live(windId) { it.copy(writing = true, receivedText = true) }
                                    setStreamingBubble(windId, text)
                                }
                            }
                            is GregalApi.WindStreamEvent.Tempesta -> live(windId) { it.copy(tempesta = e.agents) }
                            else -> handleWindAskEvent(e, windId, false)
                        }
                    }.also { reply ->
                        if (!source.local && isCompanionOrigin(source, epoch))
                            NoticePage.rememberReply(appContext, notificationOrigin, windId, thread, reply)
                    }
                }
                if (isCompanionOrigin(source, epoch)) {
                    replyThread = r.confirmedThread(windId, thread) ?: notificationThread
                    traceDone(windId, r.text)
                    dropStreamingBubble(windId)
                    _windChat.value = _windChat.value + (windId to ventsRecency.completed(source, "wind", windId,
                        _windChat.value[windId].orEmpty() + PetMsg("pet", r.text, id = r.messageId, kind = if (r.pending) "pending" else "", parcial = r.parcial, ts = System.currentTimeMillis()), System.currentTimeMillis()))
                    skillOffers.value = if (r.skillBrief.isNotBlank() && r.messageId.isNotBlank() && !maintenance)
                        skillOffers.value + (windId to (r.messageId to r.skillBrief))
                    else skillOffers.value - windId
                    answerId = r.messageId
                    partial = r.parcial && !r.pending
                    answered = r.text.isNotBlank() && !r.pending
                    answer = r.text
                    // Prova visible que el vent ha actuat de debò: només sona
                    // quan l'eina remind s'ha cridat (mai d'una promesa buida).
                    showTurnActions(windId, r)
                    WindWatch.reminded(appContext, r.remindAt, remote = !source.local) // B7: permís en context
                }
            } catch (_: StreamLost) {
                // Has sortit de l'app: el torn segueix al servidor.
                val recovered = awaitDetachedTurn(source, epoch, windId, false, thread, msg) ?: return@launch
                val hist = recovered.history
                if (isCompanionOrigin(source, epoch)) {
                    _windChat.value = _windChat.value + (windId to ventsRecency.completed(source, "wind", windId, hist, System.currentTimeMillis()))
                    val last = recovered.message
                    answerId = last.id
                    traceDone(windId, last.text)
                    partial = last.parcial && recovered.answered
                    if (recovered.failed) turnError = last.text else if (recovered.answered) {
                        answered = true
                        answer = last.text
                    }
                }
            }
            // El vent pot haver programat un avís (remind): posa al dia
            // els jobs perquè l'alarma soni encara que tanquis l'app.
            if (isCompanionOrigin(source, epoch)) loadJobs()
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            if (!maintenance && !source.local && !reached && neverSent(e) && isCompanionOrigin(source, epoch)) {
                // No ha arribat mai al servidor: res a repetir, va a la cua.
                val cur = _windChat.value[windId].orEmpty().filterNot { it.streaming }
                val i = cur.indexOfLast { it.from == "user" && it.text == msg }
                _windChat.value = _windChat.value + (windId to (if (i >= 0) cur.take(i) + cur.drop(i + 1) else cur))
                // Only the reachability check or a reconnect may retry this.
                requeued = true
                enqueueOffline(source, windId, msg, if (queuedTs > 0) queuedTs else System.currentTimeMillis(), notificationThread)
                goOffline(source)
            } else turnError = turnFailed(source, epoch, windId, false, e)
        } finally {
            aturats.remove(windId) // un «atura» que arriba tard no amaga el proper error
            traceEnd(windId)
            if (isCompanionOrigin(source, epoch)) endWindReply(windId, answered && !partial && turnError.isEmpty())
            if (answered && isCompanionOrigin(source, epoch)) cacheChat(source, windId)
            if (!requeued && isCompanionOrigin(source, epoch) && !_offline.value) flushOutbox()
            GregalNotifications.workFinished(appContext, answered && isCompanionOrigin(source, epoch), msg, answer,
                target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "",
                origin = notificationOrigin, session = replyThread,
                messageId = answerId)
        }
    }
}

/**
 * «Continua»: reprèn l'última resposta parcial del vent pel mateix fil.
 * No afegeix cap missatge d'usuari: el servidor reprèn l'historial amb
 * pressupost nou. Si la continuació arriba sencera, el flag cau sol.
 */
fun GregalViewModel.sendWindContinue(windId: String) {
    if (_windBusy.value.contains(windId)) return
    val source = _conn.value; val epoch = companionEpoch
    val thread = selectedWindThreads[windId].orEmpty()
    val notificationThread = shownWindThread(windId)
    var replyThread = notificationThread
    val model = _windChatModel.value[windId].orEmpty()
    val think = turnThinking(source, windId, notificationThread, model)
    windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
    _windBusy.value = _windBusy.value + windId
    live(windId) { WindLive() }
    traceStart(windId)
    viewModelScope.launch {
        var answered = false
        var answer = ""
        var answerId = ""
        var partial = false
        var turnError = ""
        val target = "wind:$windId"
        val displayName = _winds.value.firstOrNull { it.id == windId }?.name.orEmpty().ifBlank { "Vent" }
        val notificationOrigin = source.notificationOrigin().id
        GregalNotifications.workStarted(appContext, target, displayName, notificationOrigin, notificationThread)
        try {
            try {
                val buf = WindStreamText()
                val r = withContext(Dispatchers.IO) {
                    source.api(_idioma.value).windChatStream(windId, "", cont = true, session = thread, autonomous = windId in _windAutonomous.value, model = model, think = think) { e ->
                        if (!isCompanionOrigin(source, epoch)) return@windChatStream
                        when (e) {
                            // Batec del transport: el servidor és viu, no és progrés.
                            is GregalApi.WindStreamEvent.Ping -> live(windId) { it }
                            is GregalApi.WindStreamEvent.Phase -> {
                                traceEvent(windId, e)
                                // Una eina pel mig no esborra el que ja s'ha llegit.
                                val text = buf.take()
                                if (e.phase != "refocusing") commitWindStreamBubble(windId, text)
                                live(windId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                dropStreamingBubble(windId)
                            }
                            is GregalApi.WindStreamEvent.Activity -> {
                                traceEvent(windId, e)
                                val asking = e.winds.mapNotNull { id -> _winds.value.firstOrNull { it.id == id } }
                                live(windId) { it.copy(phase = e.phase, tool = e.tool, step = e.step, draftChars = e.draftChars, writing = false, asking = asking) }
                            }
                            is GregalApi.WindStreamEvent.Trace -> traceEvent(windId, e)
                            is GregalApi.WindStreamEvent.Token -> {
                                traceEvent(windId, e)
                                buf.append(e.token)?.let { text ->
                                    live(windId) { it.copy(writing = true, receivedText = true) }
                                    setStreamingBubble(windId, text)
                                }
                            }
                            else -> handleWindAskEvent(e, windId, false)
                        }
                    }.also { reply ->
                        if (!source.local && isCompanionOrigin(source, epoch))
                            NoticePage.rememberReply(appContext, notificationOrigin, windId, thread, reply)
                    }
                }
                if (isCompanionOrigin(source, epoch)) {
                    replyThread = r.confirmedThread(windId, thread) ?: notificationThread
                    dropStreamingBubble(windId)
                    // La parcial es fusiona amb l'anterior: un sol missatge.
                    val cur = _windChat.value[windId].orEmpty()
                    val idx = if (r.pending) -1 else cur.indexOfLast { it.isReply && !it.streaming && it.kind !in setOf("doc", "progress", "pending", "error") }
                    val merged = if (idx >= 0) {
                        cur.toMutableList().also { it[idx] = it[idx].copy(text = it[idx].text + r.text, id = r.messageId.ifBlank { it[idx].id }, parcial = r.parcial) }
                    } else cur + PetMsg("pet", r.text, id = r.messageId, kind = if (r.pending) "pending" else "", parcial = r.parcial)
                    if (r.text.isNotBlank()) traceDone(windId, merged.lastOrNull { it.from == "pet" && !it.streaming && it.kind != "doc" }?.text.orEmpty())
                    _windChat.value = _windChat.value + (windId to if (r.text.isBlank()) merged else
                        ventsRecency.completed(source, "wind", windId, merged, System.currentTimeMillis()))
                    answerId = r.messageId
                    partial = r.parcial && !r.pending
                    if (r.text.isNotBlank() && !r.pending) { answered = true; answer = r.text }
                    showTurnActions(windId, r)
                    WindWatch.reminded(appContext, r.remindAt, remote = !source.local) // B7: permís en context
                }
            } catch (_: StreamLost) {
                val recovered = awaitDetachedTurn(source, epoch, windId, false, thread, "") ?: return@launch
                val hist = recovered.history
                if (isCompanionOrigin(source, epoch)) {
                    _windChat.value = _windChat.value + (windId to ventsRecency.completed(source, "wind", windId, hist, System.currentTimeMillis()))
                    val last = recovered.message
                    answerId = last.id
                    traceDone(windId, last.text)
                    partial = last.parcial && recovered.answered
                    if (recovered.failed) turnError = last.text else if (recovered.answered) {
                        answered = true
                        answer = last.text
                    }
                }
            }
            if (isCompanionOrigin(source, epoch)) loadJobs()
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            turnError = turnFailed(source, epoch, windId, false, e)
        } finally {
            aturats.remove(windId) // un «atura» que arriba tard no amaga el proper error
            traceEnd(windId)
            if (isCompanionOrigin(source, epoch)) endWindReply(windId, answered && !partial && turnError.isEmpty())
            if (answered && isCompanionOrigin(source, epoch)) cacheChat(source, windId)
            GregalNotifications.workFinished(appContext, answered && isCompanionOrigin(source, epoch), "", answer,
                target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "",
                origin = notificationOrigin, session = replyThread,
                messageId = answerId)
        }
    }
}

/**
 * «Continua» a la rotllana: reprèn l'última resposta del vent que la
 * va deixar a mitges (speakerId de la parcial). El servidor retorna
 * l'historial sencer amb el flag posat al dia.
 */
fun GregalViewModel.sendRotllanaContinue(rotllanaId: String, wind: String = "") {
    if (_rotllanaBusy.value.contains(rotllanaId)) return
    val source = _conn.value; val epoch = companionEpoch
    val before = _rotllanaChat.value[rotllanaId].orEmpty()
    rotllanaHistoryRequests[rotllanaId] = (rotllanaHistoryRequests[rotllanaId] ?: 0L) + 1
    _rotllanaBusy.value = _rotllanaBusy.value + rotllanaId
    live(rotllanaId) { WindLive() }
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
                val buf = WindStreamText()
                val (_, replyText, hist) = withContext(Dispatchers.IO) {
                    source.api(_idioma.value).rotllanaChatStream(rotllanaId, "", wind, cont = true) { e ->
                        if (!isCompanionOrigin(source, epoch)) return@rotllanaChatStream
                        when (e) {
                            // Batec del transport: el servidor és viu, no és progrés.
                            is GregalApi.WindStreamEvent.Ping -> live(rotllanaId) { it }
                            is GregalApi.WindStreamEvent.Phase -> {
                                // Una eina pel mig no esborra el que ja s'ha llegit.
                                val text = buf.take()
                                if (e.phase != "refocusing") commitRotllanaStreamBubble(rotllanaId, text, wind)
                                live(rotllanaId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                dropStreamingBubble(rotllanaId, rotllana = true)
                            }
                            is GregalApi.WindStreamEvent.Activity -> {
                                live(rotllanaId) { it.copy(phase = e.phase, tool = e.tool, step = e.step, draftChars = e.draftChars, writing = false) }
                            }
                            is GregalApi.WindStreamEvent.Token -> {
                                buf.append(e.token)?.let { text ->
                                    live(rotllanaId) { it.copy(writing = true, receivedText = true) }
                                    setStreamingBubble(rotllanaId, text, rotllana = true, speakerId = wind)
                                }
                            }
                            else -> handleWindAskEvent(e, rotllanaId, true)
                        }
                    }
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                dropStreamingBubble(rotllanaId, rotllana = true)
                _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to if (hist.isEmpty()) _rotllanaChat.value[rotllanaId].orEmpty() else
                        ventsRecency.completed(source, "rot", rotllanaId, hist, System.currentTimeMillis(), before))
                val speakerReply = hist.lastOrNull { it.isReply && it.kind !in setOf("progress", "error", "doc") }
                partial = speakerReply?.parcial == true
                answerId = speakerReply?.takeIf { replyText.isNotBlank() && it.text.endsWith(replyText) }?.id.orEmpty()
                if (replyText.isNotBlank()) { answered = true; answer = replyText }
            } catch (_: StreamLost) {
                val recovered = awaitDetachedTurn(source, epoch, rotllanaId, true, "", "") ?: return@launch
                val hist = recovered.history
                if (isCompanionOrigin(source, epoch)) {
                    _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to ventsRecency.completed(source, "rot", rotllanaId, hist, System.currentTimeMillis(), before))
                    val last = recovered.message
                    answerId = last.id
                    partial = last.parcial && recovered.answered
                    if (recovered.failed) turnError = last.text else if (recovered.answered) {
                        answered = true
                        answer = last.text
                    }
                }
            }
            if (isCompanionOrigin(source, epoch)) loadJobs()
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            turnError = turnFailed(source, epoch, rotllanaId, true, e)
        } finally {
            aturats.remove(rotllanaId) // un «atura» que arriba tard no amaga el proper error
            if (isCompanionOrigin(source, epoch)) { _rotllanaBusy.value = _rotllanaBusy.value - rotllanaId; endLive(rotllanaId); flushLateSteer(rotllanaId, rotllana = true) }
            GregalNotifications.workFinished(appContext, answered && isCompanionOrigin(source, epoch), "", answer,
                target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "", origin = notificationOrigin,
                messageId = answerId)
        }
    }
}

/**
 * «Torna-ho a provar» de la targeta d'error: reenvia l'últim text de
 * l'usuari pel send actual (mateix fil, sense escriure res de nou).
 */
fun GregalViewModel.retryLastMainTurn() {
    val last = _msgs.value.lastOrNull { it.role == "user" && it.text.isNotBlank() }?.text.orEmpty()
    if (last.isNotBlank()) submit(last)
}

fun GregalViewModel.retryLastWindTurn(windId: String) {
    val last = _windChat.value[windId]?.lastOrNull { it.from == "user" }?.text.orEmpty()
    if (last.isNotBlank()) sendWindMessage(windId, last)
}

/** El mateix per a la rotllana: reenvia l'últim text pel send actual. */
fun GregalViewModel.retryLastRotllanaTurn(rotllanaId: String, wind: String = "") {
    val last = _rotllanaChat.value[rotllanaId]?.lastOrNull { it.from == "user" }?.text.orEmpty()
    if (last.isNotBlank()) sendRotllanaMessage(rotllanaId, last, wind)
}

/**
 * Hi ha una altra instància on continuar: ets al mòbil i hi ha un
 * servidor desat amb credencials. Al servidor no hi ha on delegar.
 */
fun GregalViewModel.canTransferToServer(): Boolean = _conn.value.local && hasSavedServer()

/**
 * «Continua al servidor»: COPIA la conversa (vent o rotllana) al servidor
 * desat — historial, perfil, memòria/coneixements/skills si es marquen — i
 * obre la conversa clonada allà. L'original d'aquí no es toca ni s'esborra.
 * Si res falla (export, import, verificació), no canvia ni de mode ni de
 * conversa: avisa i et quedes on eres.
 */
/**
 * El vent del servidor que es diu igual que aquest del mòbil (sense
 * distingir majúscules ni espais), per oferir d'afegir-hi la conversa en
 * lloc de crear-ne un segon. Null si no n'hi ha o el servidor no respon.
 */
suspend fun GregalViewModel.serverNamesake(kind: String, id: String): Wind? {
    if (kind != "wind") return null
    val name = _winds.value.firstOrNull { it.id == id }?.name?.trim()?.lowercase().orEmpty()
    val prefs = prefsOrNull ?: return null
    if (name.isEmpty() || !canTransferToServer()) return null
    val dest = Conn(prefs.host, prefs.port, prefs.token, prefs.usuari)
    return try {
        withContext(Dispatchers.IO) { dest.api().getWinds() }.firstOrNull { it.name.trim().lowercase() == name }
    } catch (e: Exception) { if (e is CancellationException) throw e; null }
}

fun GregalViewModel.transferConversationToServer(kind: String, id: String, memory: Boolean, knowledge: Boolean, skills: Boolean, into: String = "") {
    if (_transferBusy.value) return
    if (!canTransferToServer()) return
    if (workPreventsOriginSwitch()) { warnOriginBusy(); return }
    val prefs = prefsOrNull ?: return
    val source = _conn.value
    val dest = Conn(prefs.host, prefs.port, prefs.token, prefs.usuari)
    _transferBusy.value = true
    notify(appText("app.vents.transferWorking"))
    viewModelScope.launch {
        try {
            val bundle = withContext(Dispatchers.IO) {
                source.api().exportWindsTransfer(kind, id, memory, knowledge, skills).toString()
            }
            val key = "$kind:$id:$into"
            val transferId = transferAttempts[key]
                ?.takeIf { it.second == bundle }?.first
                ?: UUID.randomUUID().toString().replace("-", "")
            if (transferAttempts[key]?.second != bundle) transferAttempts[key] = transferId to bundle
            val result = withContext(Dispatchers.IO) {
                dest.api().importWindsTransfer(transferId, org.json.JSONObject(bundle), into)
            }
            val newId = result.optString("id")
            val verifyPath = result.optString("verifyPath")
            if (newId.isBlank() || verifyPath.isBlank()) throw ApiException("empty transfer result")
            val check = withContext(Dispatchers.IO) { dest.api().getTransferVerify(verifyPath).toString() }
            if (!check.contains(newId)) throw ApiException("destination has no $newId yet")
            withContext(Dispatchers.IO) { dest.api().getWinds() }
            useRemote(dest)
            connect(retries = 2) { go(Screen.Company) }
            loadWinds(); loadRotllanes()
            openVentsChat((if (kind == "rot") "rot:" else "wind:") + newId)
            notify(if (into.isNotBlank()) appText("app.vents.transferJoined") else appText("app.vents.transferDone"))
        } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            notify(appText("app.vents.transferFailed", friendlyRunError(e.message.orEmpty()).ifBlank { e.message.orEmpty() }))
        } finally {
            _transferBusy.value = false
        }
    }
}

fun GregalViewModel.sendPetMessage(petId: String, text: String) {
    val msg = text.trim()
    if (msg.isEmpty()) return
    viewModelScope.launch {
        _petChat.value = _petChat.value + (petId to (_petChat.value[petId].orEmpty() + PetMsg("user", msg, ts = System.currentTimeMillis())))
        _petChatBusy.value = _petChatBusy.value + petId
        try {
            val reply = withContext(Dispatchers.IO) { _conn.value.api().petChat(petId, msg) }
            _petChat.value = _petChat.value + (petId to (_petChat.value[petId].orEmpty() + PetMsg("pet", reply)))
        } catch (e: Exception) {
            _petChat.value = _petChat.value + (petId to (_petChat.value[petId].orEmpty() + PetMsg("pet", appText("app.status.company", e.message.orEmpty()))))
        } finally {
            _petChatBusy.value = _petChatBusy.value - petId
        }
    }
}

// --- backlog del projecte (Backlog.kt, BacklogScreen.kt) ---
