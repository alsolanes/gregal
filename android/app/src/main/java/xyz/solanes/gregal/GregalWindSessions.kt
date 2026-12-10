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

    // --- sessions d'un vent: fils separats d'un mateix vent ---

    /**
     * Vents amb una sessió nova en curs (enviament optimista des de la portada):
     * mentre hi són, obrir el xat no llegeix el fil del servidor, que encara és
     * el de la sessió vella.
     */
    internal val windNewPending = mutableSetOf<String>()

    internal fun GregalViewModel.loadWindSessions(windId: String) {
        val source = _conn.value
        _windSessionsLoading.value = _windSessionsLoading.value + windId
        viewModelScope.launch {
            try {
                val list = withContext(Dispatchers.IO) { source.api().windSessions(windId) }
                _windSessions.value = _windSessions.value + (windId to list)
            } catch (_: Exception) {
            } finally {
                _windSessionsLoading.value = _windSessionsLoading.value - windId
            }
        }
    }

    internal fun GregalViewModel.loadWindThreads() {
        val source = _conn.value
        viewModelScope.launch {
            try {
                val list = withContext(Dispatchers.IO) { source.api().windThreads() }
                if (_conn.value == source) _windThreads.value = newestFirst(list)
            } catch (_: Exception) {
                // Sense llista, la portada només ensenya els vents.
            }
        }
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
    internal fun GregalViewModel.startWindConversation(windId: String, text: String?, onFailed: (String) -> Unit = {}): Boolean {
        if (windId in _windBusy.value) return false
        val source = _conn.value; val epoch = companionEpoch
        // Sense servidor no es pot crear la sessió: el missatge va a la cua del
        // fil de sempre, com abans, i s'envia quan torni.
        if (!source.local && _offline.value) {
            if (!text.isNullOrBlank()) sendWindMessage(windId, text)
            openVentsChat("wind:$windId")
            return true
        }
        // Com WhatsApp: el toc ha de fer alguna cosa al mateix fotograma. El
        // xat s'obre amb la teva bombolla ja pintada i la sessió es crea per
        // darrere; abans la pantalla no canviava fins que el servidor responia
        // (tres viatges en sèrie) i això es notava com una web que carrega.
        val pending = text?.trim().orEmpty()
        if (pending.isNotEmpty()) {
            _windChat.value = _windChat.value + (windId to listOf(PetMsg("user", pending, ts = System.currentTimeMillis())))
        }
        // Mentre la sessió es crea, el fil no es llegeix del servidor: encara
        // seria el de la sessió vella i el missatge podria acabar-hi.
        windNewPending += windId
        openVentsChat("wind:$windId")
        viewModelScope.launch {
            try {
                val name = withContext(Dispatchers.IO) { source.api().windSessionNew(windId) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                // La sessió nova és buida: el fil passa a ser només el que has
                // escrit, sense l'esquelet ni el fil vell.
                selectWindThread(windId, name, emptyList())
                if (pending.isNotEmpty()) sendWindMessage(windId, pending)
                loadWindThreads()
            } catch (e: Exception) {
                // La bombolla optimista no pot quedar-se com si s'hagués enviat.
                _windChat.value = _windChat.value + (windId to _windChat.value[windId].orEmpty()
                    .filterNot { it.from == "user" && it.text == pending && it.kind.isBlank() })
                if (pending.isNotEmpty()) onFailed(pending)
                notify(appText("app.status.sessionNew", e.message.orEmpty()))
            } finally {
                windNewPending -= windId
            }
        }
        return true
    }

    /** Reprèn una conversa de les recents: la sessió passa a ser la del fil i després s'obre. */
    internal fun GregalViewModel.resumeWindThread(windId: String, name: String) {
        if (windId !in _windBusy.value) selectWindThread(windId, name, null)
        openVentsChat("wind:$windId")
    }

    /**
     * Tocar un vent a la portada: reprèn el seu fil més recent o, si encara no
     * en té, el seu xat de sempre. Abans cada toc creava una sessió buida.
     */
    internal fun GregalViewModel.openWindFromHome(windId: String) {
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
    internal fun GregalViewModel.newWindSession(windId: String) {
        if (windId in _windBusy.value) return
        val source = _conn.value; val epoch = companionEpoch
        windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
        viewModelScope.launch {
            try {
                val name = withContext(Dispatchers.IO) { source.api().windSessionNew(windId) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                selectedWindThreads[windId] = name
                ventsRecency.clear(source, "wind", windId)
                // El fil obert passa a ser el nou (buit): fora la còpia vella
                // i l'esquelet, com en obrir una conversa per primer cop.
                _windChat.value = _windChat.value + (windId to emptyList())
                loadWindSessions(windId)
            } catch (e: Exception) { notify(appText("app.status.sessionNew", e.message.orEmpty())) }
        }
    }

    /** Obre una sessió del vent: passa a ser l'activa i el fil es repinta. */
    internal fun GregalViewModel.openWindSession(windId: String, name: String) {
        if (windId in _windBusy.value) return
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

    /** Esborra una sessió del vent (no l'activa). */
    internal fun GregalViewModel.deleteWindSession(windId: String, name: String) {
        val source = _conn.value
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().windSessionDelete(windId, name) }
                loadWindSessions(windId)
            } catch (e: Exception) { notify(appText("app.status.sessionResume", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.loadWindChat(windId: String) {
        val source = _conn.value; val epoch = companionEpoch
        if (_windBusy.value.contains(windId)) { _windChatLoading.value = _windChatLoading.value - windId; return }
        // La sessió nova encara s'està creant: el fil del servidor és el de la
        // sessió vella i llegir-lo aquí tornaria a pintar la conversa d'abans.
        if (windNewPending.contains(windId)) { _windChatLoading.value = _windChatLoading.value - windId; return }
        val request = (windHistoryRequests[windId] ?: 0L) + 1
        windHistoryRequests[windId] = request
        val skeleton = _windChat.value[windId].isNullOrEmpty()
        // Sense servidor no s'espera cap temps d'espera: la còpia, de seguida.
        // Quan torni, backOnline() torna a llegir el xat obert.
        if (!source.local && _offline.value) {
            viewModelScope.launch {
                val cached = withContext(Dispatchers.IO) { offlineStore(source)?.chat(windId) }
                if (isCompanionOrigin(source, epoch) && _windChat.value[windId].isNullOrEmpty())
                    _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(cached.orEmpty(), _outbox.value, windId))
                _windChatLoading.value = _windChatLoading.value - windId
            }
            return
        }
        // Amb fil a la mà no es pinta l'esquelet, però el fil sap que encara no té les novetats.
        _windChatLoading.value = _windChatLoading.value + windId
        viewModelScope.launch {
            // La còpia primer (sense esquelet), en paral·lel: la petició al servidor
            // surt igual de seguida i, quan arriba, la substitueix.
            if (skeleton && !source.local) launch {
                val cached = withContext(Dispatchers.IO) { offlineStore(source)?.chat(windId) }
                if (!cached.isNullOrEmpty() && isCompanionOrigin(source, epoch) && request == windHistoryRequests[windId] &&
                    _windChat.value[windId].isNullOrEmpty()) {
                    _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(cached, _outbox.value, windId))
                    _windChatLoading.value = _windChatLoading.value - windId
                }
            }
            try {
                val selected = selectedWindThreads[windId].orEmpty()
                val (thread, history) = withContext(Dispatchers.IO) { source.api().getWindThread(windId, selected) }
                if (isCompanionOrigin(source, epoch) && request == windHistoryRequests[windId] &&
                    !_windBusy.value.contains(windId)) {
                    if (thread.isNotEmpty()) selectedWindThreads[windId] = thread
                    windNew.fromServer(windId, history.size)
                    _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(OfflineLogic.withDocCards(
                        _windChat.value[windId].orEmpty(), ventsRecency.restore(source, "wind", windId, history)), _outbox.value, windId))
                    cacheChat(source, windId)
                }
            } catch (e: Exception) {
                if (!isCompanionOrigin(source, epoch)) return@launch
                if (!source.local && isUnreachable(e)) {
                    // Sense servidor: la còpia del mòbil, amb el que espera a sortir al final.
                    val cached = withContext(Dispatchers.IO) { offlineStore(source)?.chat(windId) }
                    if (_windChat.value[windId].isNullOrEmpty() && !_windBusy.value.contains(windId))
                        _windChat.value = _windChat.value + (windId to OfflineLogic.withQueued(cached.orEmpty(), _outbox.value, windId))
                    goOffline(source)
                } else companyError(e)
            }
            finally { windNew.settle(windId); _windChatLoading.value = _windChatLoading.value - windId }
        }
    }

    /**
     * Bombolla de directe: crea o actualitza l'últim missatge en streaming
     * del torn (fase o text parcial). El done la substitueix per la final.
     */
    internal fun GregalViewModel.setStreamingBubble(windId: String, text: String, rotllana: Boolean = false) {
        val bubble = PetMsg("pet", text, streaming = true)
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
    internal fun GregalViewModel.commitWindStreamBubble(windId: String, buf: String) {
        if (buf.isBlank()) return
        val w = _winds.value.firstOrNull { it.id == windId }
        val cur = _windChat.value[windId].orEmpty().filterNot { it.streaming }
        // Sense segell: l'historial del servidor tampoc no en porta, i el rebut
        // del torn el posa qui tanca el fil (ventsRecency).
        _windChat.value = _windChat.value + (windId to
            (cur + PetMsg("pet", buf, windId, w?.name.orEmpty())))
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
    internal fun GregalViewModel.cancelWindTurn(windId: String) = cancelTurn("wind", windId)

    /** Atura el torn en curs d'una rotllana. */
    internal fun GregalViewModel.cancelRotllanaTurn(rotllanaId: String) = cancelTurn("rotllana", rotllanaId)

    /** aturat diu si aquest id l'ha aturat la persona (i ho consumeix). */
    internal fun GregalViewModel.aturatAra(id: String): Boolean = aturats.remove(id)

    internal fun GregalViewModel.cancelTurn(kind: String, id: String) {
        val source = _conn.value
        aturats.add(id)
        viewModelScope.launch {
            runCatching {
                source.api().cancelTurn(
                    windId = if (kind == "wind") id else "", rotllanaId = if (kind == "rotllana") id else "",
                )
            }
            if (isCompanionOrigin(source, companionEpoch)) {
                if (kind == "wind") { _windBusy.value = _windBusy.value - id; endLive(id) }
                else { _rotllanaBusy.value = _rotllanaBusy.value - id; endLive(id) }
                notify(appText("app.vents.stopped"))
            }
        }
    }

    // Steer: missatge lliurat al torn que treballa (POST /api/winds/steer).
    // La bombolla surt al xat com a missatge d'usuari normal; si el torn
    // ja s'ha acabat al servidor (409), es reenvia com a missatge nou.
    internal fun GregalViewModel.steerWind(windId: String, msg: String, queuedTs: Long = 0L) {
        val source = _conn.value
        _windChat.value = _windChat.value + (windId to (_windChat.value[windId].orEmpty() + PetMsg("user", msg, kind = "steer", ts = if (queuedTs > 0) queuedTs else System.currentTimeMillis())))
        viewModelScope.launch {
            val delivered = withContext(Dispatchers.IO) {
                runCatching { source.api().steerTurn(windId = windId, text = msg) }.getOrDefault(false)
            }
            if (!isCompanionOrigin(source, companionEpoch)) return@launch
            if (delivered) notify(appText("app.vents.steerSent"))
            else steerNotTaken(windId, msg, rotllana = false) { sendWindMessage(windId, msg, queuedTs) }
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
        val i = cur.indexOfLast { it.from == "user" && it.kind == "steer" && it.text == msg }
        if (i >= 0) store.value = store.value + (id to cur.filterIndexed { j, _ -> j != i })
        sendNow()
    }

    internal fun GregalViewModel.steerRotllana(rotllanaId: String, msg: String) {
        val source = _conn.value
        _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to (_rotllanaChat.value[rotllanaId].orEmpty() + PetMsg("user", msg, kind = "steer", ts = System.currentTimeMillis())))
        viewModelScope.launch {
            val delivered = withContext(Dispatchers.IO) {
                runCatching { source.api().steerTurn(rotllanaId = rotllanaId, text = msg) }.getOrDefault(false)
            }
            if (!isCompanionOrigin(source, companionEpoch)) return@launch
            if (delivered) notify(appText("app.vents.steerSent"))
            else steerNotTaken(rotllanaId, msg, rotllana = true) { sendRotllanaMessage(rotllanaId, msg) }
        }
    }

    /**
     * Tanca un torn que ha acabat amb error i torna l'error per a la
     * notificació. Si l'ha aturat la persona no és cap error: ni targeta de
     * «torn interromput», ni avís, ni notificació de «ha fallat».
     */
    internal fun GregalViewModel.turnFailed(source: Conn, epoch: Long, id: String, rotllana: Boolean, e: Exception): String {
        val stopped = aturatAra(id)
        if (stopped) return ""
        if (isCompanionOrigin(source, epoch)) {
            interruptedCompanion(id, rotllana, turnFailureText(_idioma.value, e.message.orEmpty()))
            companyError(e)
        }
        return e.message.orEmpty().ifBlank { "interrupted" }
    }

    /** Close transient UI honestly; never replay a possibly executed operation. */
    internal fun GregalViewModel.interruptedCompanion(id: String, rotllana: Boolean, reason: String = "") {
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

    /** Fase del directe en la llengua de l'app. */
    internal fun GregalViewModel.streamPhaseText(phase: String): String = when (phase) {
        "searching" -> appText("app.vents.streamSearching")
        "browsing" -> appText("app.vents.streamBrowsing")
        "scheduling" -> appText("app.vents.streamScheduling")
        "thinking" -> appText("app.vents.streamThinking")
        "speaker" -> appText("app.vents.streamSpeaker")
        "detached" -> appText("app.vents.streamDetached")
        else -> appText("app.vents.streamWorking")
    }

    /**
     * El flux s'ha tallat (has sortit de l'app i el mòbil ha congelat la
     * connexió) però el torn segueix al servidor, que el desa i t'avisa quan
     * acaba (novetat: push o el vigilant). Aquí s'espera el fil nou sense dir
     * que ha fallat; torna null només si el servidor ja no hi treballa i no hi
     * ha resposta (aleshores sí que ha fallat de debò).
     */
    internal suspend fun GregalViewModel.awaitDetachedTurn(source: Conn, epoch: Long, id: String, rotllana: Boolean, thread: String, sent: String): List<PetMsg>? {
        val known = (if (rotllana) _rotllanaChat else _windChat).value[id].orEmpty().filterNot { it.streaming }
        dropStreamingBubble(id, rotllana = rotllana)
        live(id) { it.copy(phase = "detached", writing = false, tool = "") }
        if (!source.local) VentWatch.schedule(appContext, VentWatch.SOON_MS)
        val deadline = System.currentTimeMillis() + DetachedTurn.WAIT_MS
        var misses = 0
        var idle = 0
        while (System.currentTimeMillis() < deadline) {
            kotlinx.coroutines.delay(DetachedTurn.POLL_MS)
            if (!isCompanionOrigin(source, epoch)) return null
            val (hist, busy) = try {
                withContext(Dispatchers.IO) { if (rotllana) source.api().rotllanaTurnState(id) else source.api().windTurnState(id, thread) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (++misses >= DetachedTurn.MAX_MISSES) return null
                continue
            }
            misses = 0
            if (DetachedTurn.answered(hist, known, sent)) return hist
            // Un sol «lliure» pot ser l'instant entre dos torns (el teu
            // esperava el lloc): no es dona per fallat fins que es repeteix.
            if (busy) idle = 0 else if (++idle >= DetachedTurn.IDLE_POLLS) return null
        }
        return null
    }

    /**
     * La resposta ja és a la pantalla (o l'avisarà workFinished): la novetat
     * que el servidor ha deixat perquè el client no hi era no ha de tornar a
     * sonar quan la trobi el vigilant o el push.
     */
    internal fun GregalViewModel.detachedNoticeSeen(reply: PetMsg?, target: String) {
        val id = reply?.id.orEmpty()
        if (id.isBlank()) return
        val origin = NotificationOrigins.effective(appContext, "")
        // Si el vigilant o el push ja l'han fet sonar, workFinished calla.
        if (NoticeLedger.load(appContext, origin).containsKey("m:$id")) GregalNotifications.skipNextAnswer(target)
        NoticeLedger.mark(appContext, origin, listOf("m:$id"))
    }

    internal fun GregalViewModel.toggleTempesta() { _tempesta.value = !_tempesta.value }

    internal fun GregalViewModel.sendWindMessage(windId: String, text: String) = sendWindMessage(windId, text, 0L)

    internal fun GregalViewModel.sendWindMessage(windId: String, text: String, queuedTs: Long) {
        val msg = text.trim()
        if (msg.isEmpty()) return
        // El torn treballa: el missatge hi entra com a steer (sense aturar
        // res); si el servidor ja no té el torn viu, com a missatge nou.
        if (_windBusy.value.contains(windId)) {
            steerWind(windId, msg, queuedTs)
            return
        }
        val source = _conn.value; val epoch = companionEpoch
        // Sense servidor: a la cua, i surt sol quan torni (en l'ordre en què l'has escrit).
        if (!source.local && _offline.value) {
            enqueueOffline(source, windId, msg, if (queuedTs > 0) queuedTs else System.currentTimeMillis())
            return
        }
        var reached = false
        val thread = selectedWindThreads[windId].orEmpty()
        windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
        _windChat.value = _windChat.value + (windId to (_windChat.value[windId].orEmpty() + PetMsg("user", msg, ts = System.currentTimeMillis())))
        _windBusy.value = _windBusy.value + windId
        live(windId) { VentLive() }
        traceStart(windId)
        viewModelScope.launch {
            var answered = false
            var answer = ""
            var partial = false
            var turnError = ""
            val target = "wind:$windId"
            val displayName = _winds.value.firstOrNull { it.id == windId }?.name.orEmpty().ifBlank { "Vent" }
            GregalNotifications.workStarted(appContext, target, displayName)
            try {
                try {
                    // Directe primer: el text creix a la bombolla; si el
                    // servidor no té /stream (o cau), clàssic de reserva.
                    val buf = VentStreamText()
                    val r = withContext(Dispatchers.IO) {
                        source.api().windChatStream(windId, msg, session = thread, tempesta = _tempesta.value, autonomous = windId in _windAutonomous.value) { e ->
                            reached = true
                            if (!isCompanionOrigin(source, epoch)) return@windChatStream
                            when (e) {
                                // Batec del transport: el servidor és viu, no és progrés.
                                is GregalApi.VentStreamEvent.Ping -> live(windId) { it.copy(lastEventAt = System.currentTimeMillis()) }
                                is GregalApi.VentStreamEvent.Phase -> {
                                    traceEvent(windId, e)
                                    // Una eina pel mig no esborra el que ja s'ha llegit.
                                    commitWindStreamBubble(windId, buf.take())
                                    live(windId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                    dropStreamingBubble(windId)
                                }
                                is GregalApi.VentStreamEvent.Activity -> {
                                    traceEvent(windId, e)
                                    val asking = e.winds.mapNotNull { id -> _winds.value.firstOrNull { it.id == id } }
                                    live(windId) { it.copy(phase = e.phase, tool = e.tool, step = e.step, writing = false, asking = asking) }
                                }
                                is GregalApi.VentStreamEvent.Trace -> traceEvent(windId, e)
                                is GregalApi.VentStreamEvent.Token -> {
                                    traceEvent(windId, e)
                                    buf.append(e.token)?.let { text ->
                                        live(windId) { it.copy(writing = true, receivedText = true) }
                                        setStreamingBubble(windId, text)
                                    }
                                }
                                is GregalApi.VentStreamEvent.Tempesta -> live(windId) { it.copy(tempesta = e.agents) }
                                else -> handleWindAskEvent(e, windId, false)
                            }
                        }
                    }
                    if (isCompanionOrigin(source, epoch)) {
                        traceDone(windId, r.text)
                        dropStreamingBubble(windId)
                        _windChat.value = _windChat.value + (windId to ventsRecency.completed(source, "wind", windId,
                            _windChat.value[windId].orEmpty() + PetMsg("pet", r.text, parcial = r.parcial, ts = System.currentTimeMillis()), System.currentTimeMillis()))
                        partial = r.parcial
                        answered = r.text.isNotBlank()
                        answer = r.text
                        // Prova visible que el vent ha actuat de debò: només sona
                        // quan l'eina remind s'ha cridat (mai d'una promesa buida).
                        showTurnActions(windId, r)
                        VentWatch.reminded(appContext, r.remindAt, remote = !source.local) // B7: permís en context
                    }
                } catch (_: StreamLost) {
                    // Has sortit de l'app: el torn segueix al servidor.
                    val hist = awaitDetachedTurn(source, epoch, windId, false, thread, msg) ?: throw ApiException(appText("app.chat.turnFailed"))
                    if (isCompanionOrigin(source, epoch)) {
                        _windChat.value = _windChat.value + (windId to ventsRecency.completed(source, "wind", windId, hist, System.currentTimeMillis()))
                        val last = hist.lastOrNull { it.from == "pet" }
                        traceDone(windId, last?.text.orEmpty())
                        partial = last?.parcial == true
                        answered = !last?.text.isNullOrBlank()
                        answer = last?.text.orEmpty()
                        detachedNoticeSeen(last, target)
                    }
                } catch (_: VentStreamUnavailable) {
                    dropStreamingBubble(windId)
                    val r = withContext(Dispatchers.IO) { source.api().windChat(windId, msg, session = thread, autonomous = windId in _windAutonomous.value) }
                    if (isCompanionOrigin(source, epoch)) {
                        _windChat.value = _windChat.value + (windId to ventsRecency.completed(source, "wind", windId,
                            _windChat.value[windId].orEmpty() + PetMsg("pet", r.text, parcial = r.parcial, ts = System.currentTimeMillis()), System.currentTimeMillis()))
                        partial = r.parcial
                        answered = r.text.isNotBlank()
                        answer = r.text
                        showTurnActions(windId, r)
                        VentWatch.reminded(appContext, r.remindAt, remote = !source.local) // B7: permís en context
                    }
                }
                // El vent pot haver programat un avís (remind): posa al dia
                // els jobs perquè l'alarma soni encara que tanquis l'app.
                if (isCompanionOrigin(source, epoch)) loadJobs()
            } catch (e: Exception) {
                if (e is kotlinx.coroutines.CancellationException) throw e
                if (!source.local && !reached && isUnreachable(e) && isCompanionOrigin(source, epoch)) {
                    // No ha arribat mai al servidor: res a repetir, va a la cua.
                    val cur = _windChat.value[windId].orEmpty().filterNot { it.streaming }
                    val i = cur.indexOfLast { it.from == "user" && it.text == msg }
                    _windChat.value = _windChat.value + (windId to (if (i >= 0) cur.take(i) + cur.drop(i + 1) else cur))
                    goOffline(source)
                    enqueueOffline(source, windId, msg, if (queuedTs > 0) queuedTs else System.currentTimeMillis())
                } else turnError = turnFailed(source, epoch, windId, false, e)
            } finally {
                aturats.remove(windId) // un «atura» que arriba tard no amaga el proper error
                traceEnd(windId)
                if (isCompanionOrigin(source, epoch)) endWindReply(windId, answered && !partial && turnError.isEmpty())
                if (answered && isCompanionOrigin(source, epoch)) cacheChat(source, windId)
                if (isCompanionOrigin(source, epoch) && !_offline.value) flushOutbox()
                GregalNotifications.workFinished(appContext, answered && isCompanionOrigin(source, epoch), msg, answer,
                    target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "",
                    messageId = _windChat.value[windId].orEmpty().lastOrNull { it.from == "pet" }?.id.orEmpty())
            }
        }
    }

    /**
     * «Continua»: reprèn l'última resposta parcial del vent pel mateix fil.
     * No afegeix cap missatge d'usuari: el servidor reprèn l'historial amb
     * pressupost nou. Si la continuació arriba sencera, el flag cau sol.
     */
    internal fun GregalViewModel.sendWindContinue(windId: String) {
        if (_windBusy.value.contains(windId)) return
        val source = _conn.value; val epoch = companionEpoch
        val thread = selectedWindThreads[windId].orEmpty()
        windHistoryRequests[windId] = (windHistoryRequests[windId] ?: 0L) + 1
        _windBusy.value = _windBusy.value + windId
        live(windId) { VentLive() }
        traceStart(windId)
        viewModelScope.launch {
            var answered = false
            var answer = ""
            var partial = false
            var turnError = ""
            val target = "wind:$windId"
            val displayName = _winds.value.firstOrNull { it.id == windId }?.name.orEmpty().ifBlank { "Vent" }
            GregalNotifications.workStarted(appContext, target, displayName)
            try {
                try {
                    val buf = VentStreamText()
                    val r = withContext(Dispatchers.IO) {
                        source.api().windChatStream(windId, "", cont = true, session = thread) { e ->
                            if (!isCompanionOrigin(source, epoch)) return@windChatStream
                            when (e) {
                                // Batec del transport: el servidor és viu, no és progrés.
                                is GregalApi.VentStreamEvent.Ping -> live(windId) { it.copy(lastEventAt = System.currentTimeMillis()) }
                                is GregalApi.VentStreamEvent.Phase -> {
                                    traceEvent(windId, e)
                                    // Una eina pel mig no esborra el que ja s'ha llegit.
                                    commitWindStreamBubble(windId, buf.take())
                                    live(windId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                    dropStreamingBubble(windId)
                                }
                                is GregalApi.VentStreamEvent.Activity -> {
                                    traceEvent(windId, e)
                                    val asking = e.winds.mapNotNull { id -> _winds.value.firstOrNull { it.id == id } }
                                    live(windId) { it.copy(phase = e.phase, tool = e.tool, step = e.step, writing = false, asking = asking) }
                                }
                                is GregalApi.VentStreamEvent.Trace -> traceEvent(windId, e)
                                is GregalApi.VentStreamEvent.Token -> {
                                    traceEvent(windId, e)
                                    buf.append(e.token)?.let { text ->
                                        live(windId) { it.copy(writing = true, receivedText = true) }
                                        setStreamingBubble(windId, text)
                                    }
                                }
                                else -> handleWindAskEvent(e, windId, false)
                            }
                        }
                    }
                    if (isCompanionOrigin(source, epoch)) {
                        dropStreamingBubble(windId)
                        // La parcial es fusiona amb l'anterior: un sol missatge.
                        val cur = _windChat.value[windId].orEmpty()
                        val idx = cur.indexOfLast { it.from == "pet" && !it.streaming && it.kind != "doc" }
                        val merged = if (idx >= 0) {
                            cur.toMutableList().also { it[idx] = it[idx].copy(text = it[idx].text + r.text, parcial = r.parcial) }
                        } else cur + PetMsg("pet", r.text, parcial = r.parcial)
                        if (r.text.isNotBlank()) traceDone(windId, merged.lastOrNull { it.from == "pet" && !it.streaming && it.kind != "doc" }?.text.orEmpty())
                        _windChat.value = _windChat.value + (windId to if (r.text.isBlank()) merged else
                            ventsRecency.completed(source, "wind", windId, merged, System.currentTimeMillis()))
                        partial = r.parcial
                        if (r.text.isNotBlank()) { answered = true; answer = r.text }
                        showTurnActions(windId, r)
                        VentWatch.reminded(appContext, r.remindAt, remote = !source.local) // B7: permís en context
                    }
                } catch (_: StreamLost) {
                    val hist = awaitDetachedTurn(source, epoch, windId, false, thread, "") ?: throw ApiException(appText("app.chat.turnFailed"))
                    if (isCompanionOrigin(source, epoch)) {
                        _windChat.value = _windChat.value + (windId to ventsRecency.completed(source, "wind", windId, hist, System.currentTimeMillis()))
                        val last = hist.lastOrNull { it.from == "pet" }
                        traceDone(windId, last?.text.orEmpty())
                        partial = last?.parcial == true
                        if (!last?.text.isNullOrBlank()) { answered = true; answer = last?.text.orEmpty() }
                        detachedNoticeSeen(last, target)
                    }
                } catch (_: VentStreamUnavailable) {
                    dropStreamingBubble(windId)
                    val r = withContext(Dispatchers.IO) { source.api().windChat(windId, "", cont = true, session = thread) }
                    if (isCompanionOrigin(source, epoch)) {
                        val cur = _windChat.value[windId].orEmpty()
                        val idx = cur.indexOfLast { it.from == "pet" && !it.streaming && it.kind != "doc" }
                        val merged = if (idx >= 0) {
                            cur.toMutableList().also { it[idx] = it[idx].copy(text = it[idx].text + r.text, parcial = r.parcial) }
                        } else cur + PetMsg("pet", r.text, parcial = r.parcial)
                        _windChat.value = _windChat.value + (windId to if (r.text.isBlank()) merged else
                            ventsRecency.completed(source, "wind", windId, merged, System.currentTimeMillis()))
                        partial = r.parcial
                        if (r.text.isNotBlank()) { answered = true; answer = r.text }
                        showTurnActions(windId, r)
                        VentWatch.reminded(appContext, r.remindAt, remote = !source.local) // B7: permís en context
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
                GregalNotifications.workFinished(appContext, answered && isCompanionOrigin(source, epoch), "", answer,
                    target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "",
                    messageId = _windChat.value[windId].orEmpty().lastOrNull { it.from == "pet" }?.id.orEmpty())
            }
        }
    }

    /**
     * «Continua» a la rotllana: reprèn l'última resposta del vent que la
     * va deixar a mitges (speakerId de la parcial). El servidor retorna
     * l'historial sencer amb el flag posat al dia.
     */
    internal fun GregalViewModel.sendRotllanaContinue(rotllanaId: String, wind: String = "") {
        if (_rotllanaBusy.value.contains(rotllanaId)) return
        val source = _conn.value; val epoch = companionEpoch
        val before = _rotllanaChat.value[rotllanaId].orEmpty()
        rotllanaHistoryRequests[rotllanaId] = (rotllanaHistoryRequests[rotllanaId] ?: 0L) + 1
        _rotllanaBusy.value = _rotllanaBusy.value + rotllanaId
        live(rotllanaId) { VentLive() }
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
                    val buf = VentStreamText()
                    val (_, replyText, hist) = withContext(Dispatchers.IO) {
                        source.api().rotllanaChatStream(rotllanaId, "", wind, cont = true) { e ->
                            if (!isCompanionOrigin(source, epoch)) return@rotllanaChatStream
                            when (e) {
                                // Batec del transport: el servidor és viu, no és progrés.
                                is GregalApi.VentStreamEvent.Ping -> live(rotllanaId) { it.copy(lastEventAt = System.currentTimeMillis()) }
                                is GregalApi.VentStreamEvent.Phase -> {
                                    // Una eina pel mig no esborra el que ja s'ha llegit.
                                    commitRotllanaStreamBubble(rotllanaId, buf.take(), wind)
                                    live(rotllanaId) { it.copy(phase = e.phase, writing = false, receivedText = false, tool = "") }
                                    dropStreamingBubble(rotllanaId, rotllana = true)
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
                                else -> handleWindAskEvent(e, rotllanaId, true)
                            }
                        }
                    }
                    if (!isCompanionOrigin(source, epoch)) return@launch
                    dropStreamingBubble(rotllanaId, rotllana = true)
                    _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to if (hist.isEmpty()) _rotllanaChat.value[rotllanaId].orEmpty() else
                            ventsRecency.completed(source, "rot", rotllanaId, hist, System.currentTimeMillis(), before))
                    partial = hist.lastOrNull { it.from == "pet" }?.parcial == true
                    replyText.let { if (it.isNotBlank()) { answered = true; answer = it } }
                } catch (_: StreamLost) {
                    val hist = awaitDetachedTurn(source, epoch, rotllanaId, true, "", "") ?: throw ApiException(appText("app.chat.turnFailed"))
                    if (isCompanionOrigin(source, epoch)) {
                        _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to ventsRecency.completed(source, "rot", rotllanaId, hist, System.currentTimeMillis(), before))
                        val last = hist.lastOrNull { it.from == "pet" }
                        partial = last?.parcial == true
                        if (!last?.text.isNullOrBlank()) { answered = true; answer = last?.text.orEmpty() }
                        detachedNoticeSeen(last, target)
                    }
                } catch (_: VentStreamUnavailable) {
                    dropStreamingBubble(rotllanaId, rotllana = true)
                    val (_, replyText, hist) = withContext(Dispatchers.IO) { source.api().rotllanaChat(rotllanaId, "", wind, cont = true) }
                    if (isCompanionOrigin(source, epoch))
                        _rotllanaChat.value = _rotllanaChat.value + (rotllanaId to if (hist.isEmpty()) _rotllanaChat.value[rotllanaId].orEmpty() else
                            ventsRecency.completed(source, "rot", rotllanaId, hist, System.currentTimeMillis(), before))
                    partial = hist.lastOrNull { it.from == "pet" }?.parcial == true
                    replyText.let { if (it.isNotBlank()) { answered = true; answer = it } }
                }
                if (isCompanionOrigin(source, epoch)) loadJobs()
            } catch (e: Exception) {
                if (e is kotlinx.coroutines.CancellationException) throw e
                turnError = turnFailed(source, epoch, rotllanaId, true, e)
            } finally {
                aturats.remove(rotllanaId) // un «atura» que arriba tard no amaga el proper error
                if (isCompanionOrigin(source, epoch)) { _rotllanaBusy.value = _rotllanaBusy.value - rotllanaId; endLive(rotllanaId); flushLateSteer(rotllanaId, rotllana = true) }
                GregalNotifications.workFinished(appContext, answered && isCompanionOrigin(source, epoch), "", answer,
                    target, displayName, partial, if (isCompanionOrigin(source, epoch)) turnError else "",
                    messageId = _rotllanaChat.value[rotllanaId].orEmpty().lastOrNull { it.from == "pet" }?.id.orEmpty())
            }
        }
    }

    /**
     * «Torna-ho a provar» de la targeta d'error: reenvia l'últim text de
     * l'usuari pel send actual (mateix fil, sense escriure res de nou).
     */
    internal fun GregalViewModel.retryLastMainTurn() {
        val last = _msgs.value.lastOrNull { it.role == "user" && it.text.isNotBlank() }?.text.orEmpty()
        if (last.isNotBlank()) submit(last)
    }

    internal fun GregalViewModel.retryLastWindTurn(windId: String) {
        val last = _windChat.value[windId]?.lastOrNull { it.from == "user" }?.text.orEmpty()
        if (last.isNotBlank()) sendWindMessage(windId, last)
    }

    /** El mateix per a la rotllana: reenvia l'últim text pel send actual. */
    internal fun GregalViewModel.retryLastRotllanaTurn(rotllanaId: String, wind: String = "") {
        val last = _rotllanaChat.value[rotllanaId]?.lastOrNull { it.from == "user" }?.text.orEmpty()
        if (last.isNotBlank()) sendRotllanaMessage(rotllanaId, last, wind)
    }

    /**
     * Hi ha una altra instància on continuar: ets al mòbil i hi ha un
     * servidor desat amb credencials. Al servidor no hi ha on delegar.
     */
    internal fun GregalViewModel.canTransferToServer(): Boolean = _conn.value.local && hasSavedServer()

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
    internal suspend fun GregalViewModel.serverNamesake(kind: String, id: String): Vent? {
        if (kind != "wind") return null
        val name = _winds.value.firstOrNull { it.id == id }?.name?.trim()?.lowercase().orEmpty()
        val prefs = prefsOrNull ?: return null
        if (name.isEmpty() || !canTransferToServer()) return null
        val dest = Conn(prefs.host, prefs.port, prefs.token, prefs.usuari)
        return try {
            withContext(Dispatchers.IO) { dest.api().getWinds() }.firstOrNull { it.name.trim().lowercase() == name }
        } catch (e: Exception) { if (e is CancellationException) throw e; null }
    }

    internal fun GregalViewModel.transferConversationToServer(kind: String, id: String, memory: Boolean, knowledge: Boolean, skills: Boolean, into: String = "") {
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

    internal fun GregalViewModel.loadPets() {
        viewModelScope.launch {
            try {
                _pets.value = withContext(Dispatchers.IO) { _conn.value.api().getPets() }
            } catch (e: Exception) { companyError(e) }
        }
    }

    internal fun GregalViewModel.loadPetChat(petId: String) {
        viewModelScope.launch {
            try {
                val history = withContext(Dispatchers.IO) { _conn.value.api().getPetChat(petId) }
                _petChat.value = _petChat.value + (petId to history)
            } catch (e: Exception) { companyError(e) }
        }
    }

    internal fun GregalViewModel.sendPetMessage(petId: String, text: String) {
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

    internal fun GregalViewModel.triggerPetCheckin(petId: String) {
        viewModelScope.launch {
            try {
                val c = withContext(Dispatchers.IO) { _conn.value.api().petCheckin(petId) }
                _petCheckins.value = _petCheckins.value + (petId to c)
            } catch (e: Exception) { companyError(e) }
        }
    }

