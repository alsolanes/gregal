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

    internal suspend fun GregalViewModel.syncWindPhotos(list: List<Wind>) {
        val c = _conn.value
        val want = list.filter { it.photo.isNotEmpty() }.associate { it.id to it.photo }
        if (list.isEmpty() || want.isEmpty()) {
            if (_windPhotos.value.isNotEmpty() && (list.isEmpty() || want.isEmpty())) { _windPhotos.value = emptyMap(); windPhotoPaths.clear() }
            return
        }
        var next = _windPhotos.value.filterKeys { it in want }
        windPhotoPaths.keys.retainAll(want.keys)
        for ((id, path) in want) {
            if (windPhotoPaths[id] == path && next.containsKey(id)) continue
            val img = try {
                withContext(Dispatchers.IO) { decodeChatBytes(c.api().windPhoto(path)) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                null
            }
            if (_conn.value != c) return
            if (img != null) { next = next + (id to img); windPhotoPaths[id] = path }
        }
        _windPhotos.value = next
    }

    /** Puja la foto retallada d'un vent i la posa al catàleg (i a la cara, a tot arreu). */
    internal fun GregalViewModel.uploadWindPhoto(windId: String, bytes: ByteArray) {
        val c = _conn.value
        changeWindPhoto(c, windId) {
            val ready = try { photoForUpload(bytes) } catch (_: OutOfMemoryError) { null }
            val (body, type) = ready ?: throw ApiException(appText("app.prefs.userPhotoBad"))
            c.api().uploadWindPhoto(windId, body, type)
        }
    }

    /** Treu la foto d'un vent: torna la cara dibuixada. */
    internal fun GregalViewModel.removeWindPhoto(windId: String) {
        val c = _conn.value
        changeWindPhoto(c, windId) { c.api().deleteWindPhoto(windId) }
    }

    internal fun GregalViewModel.changeWindPhoto(c: Conn, windId: String, call: () -> String) {
        viewModelScope.launch {
            try {
                val path = withContext(Dispatchers.IO) { call() }
                if (_conn.value != c) return@launch
                if (path.isEmpty()) { _windPhotos.value = _windPhotos.value - windId; windPhotoPaths.remove(windId) }
                _winds.value = _winds.value.map { if (it.id == windId) it.copy(photo = path) else it }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                notify(appText("app.photo.failed", e.message.orEmpty().take(120)))
            }
        }
    }
    /** Desa el tema d'avatars del compte; totes les cares el segueixen quan el servidor l'ha desat. */
    internal fun GregalViewModel.setAvatarTheme(theme: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().post("/api/winds/avatar-theme", JSONObject().put("theme", theme)) }
                if (isCompanionOrigin(source, epoch)) _avatarTheme.value = theme
            } catch (e: Exception) {
                if (!isCompanionOrigin(source, epoch)) return@launch
                // A server from before avatar themes has no such route.
                if (e.message.orEmpty().startsWith("HTTP 404")) notify(appText("winds.avatarServerOld")) else companyError(e)
            }
        }
    }

    internal fun GregalViewModel.live(id: String, change: (WindLive) -> WindLive) {
        // Cada token del streaming passa per aquí. Si només canviava l'hora de
        // l'últim esdeveniment, publicar-ho feia recompondre tot el xat a cada
        // fragment: l'hora només serveix per a «sense novetats des de fa N s»,
        // i n'hi ha prou de refrescar-la un cop per segon.
        val now = System.currentTimeMillis()
        val cur = _windLive.value[id]
        val next = change(cur ?: WindLive()).copy(lastEventAt = now)
        val same = cur != null && cur == next.copy(lastEventAt = cur.lastEventAt)
        if (!same || now - cur!!.lastEventAt >= 1_000) _windLive.value = _windLive.value + (id to next)
        val target = if (id in _rotllanaBusy.value) "rot:$id" else "wind:$id"
        GregalNotifications.workUpdated(appContext, target, windProgressLabel(_idioma.value, next))
    }
    internal fun GregalViewModel.endLive(id: String) { _windLive.value = _windLive.value - id }

    internal fun GregalViewModel.traceStart(id: String) { _windTrace.value = _windTrace.value + (id to TurnTraceLogic.start()) }
    internal fun GregalViewModel.traceEvent(id: String, e: GregalApi.WindStreamEvent) {
        val cur = _windTrace.value[id] ?: return
        val next = TurnTraceLogic.reduce(cur, e)
        if (next !== cur) _windTrace.value = _windTrace.value + (id to next)
    }
    /** La resposta ha arribat: el rastre queda lligat al seu text (els 40 últims torns). */
    internal fun GregalViewModel.traceDone(id: String, reply: String) {
        val t = _windTrace.value[id] ?: return
        if (t.steps == 0 || reply.isBlank()) return
        val all = _windTraceDone.value + (TurnTraceLogic.key(id, reply) to TurnTraceLogic.finish(t))
        _windTraceDone.value = if (all.size > 40) all.entries.drop(all.size - 40).associate { it.key to it.value } else all
    }
    internal fun GregalViewModel.traceEnd(id: String) { _windTrace.value = _windTrace.value - id }

    internal fun GregalViewModel.endWindReply(id: String, complete: Boolean) {
        if (complete) _lastWindReply.value = id to System.currentTimeMillis()
        _windBusy.value = _windBusy.value - id
        endLive(id)
        flushLateSteer(id, rotllana = false)
        // El torn ja és al disc: la conversa entra (o puja) a les recents de la portada.
        loadWindThreads()
        // La memòria s'aprèn en segon pla: es torna a mirar el fil per ensenyar «Memòria actualitzada».
        if (complete) viewModelScope.launch {
            for (wait in listOf(9_000L, 12_000L)) {
                kotlinx.coroutines.delay(wait)
                if (id in _windBusy.value) return@launch
                if (_windChat.value[id].orEmpty().lastOrNull()?.kind == "memory") return@launch
                loadWindChat(id)
            }
        }
    }

    /** «Oblida-ho» de l'avís «Memòria actualitzada» (POST /api/winds/apres). */
    internal fun GregalViewModel.forgetLearned(windId: String, facts: List<String>) {
        val c = _conn.value
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) { runCatching { c.api().forgetApres(windId, facts) }.getOrDefault(false) }
            if (!ok) notify(appText("act.failed"))
        }
    }

    /**
     * Envia el que ha arribat tard al torn que acaba. El primer obre un torn
     * nou; els altres hi entren com a steer (el vent ja torna a treballar).
     * La bombolla local del steer es treu: el missatge nou en posa una altra.
     */
    internal fun GregalViewModel.flushLateSteer(id: String, rotllana: Boolean) {
        val texts = lateSteer.remove((if (rotllana) "rot:" else "wind:") + id).orEmpty()
        if (texts.isEmpty()) return
        val store = if (rotllana) _rotllanaChat else _windChat
        var cur = store.value[id].orEmpty()
        for (t in texts) {
            val i = cur.indexOfLast { it.from == "user" && it.text == t }
            if (i >= 0) cur = cur.filterIndexed { j, _ -> j != i }
        }
        store.value = store.value + (id to cur)
        for (t in texts) if (rotllana) sendRotllanaMessage(id, t) else sendWindMessage(id, t)
    }

    internal fun GregalViewModel.refreshWindNews() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val prefs = newsPrefs
                var floor = prefs.getLong("floor", 0L)
                if (floor == 0L) {
                    floor = System.currentTimeMillis() / 1000 - WindNewsLogic.FIRST_RUN_WINDOW
                    prefs.edit().putLong("floor", floor).apply()
                }
                val list = withContext(Dispatchers.IO) { source.api().windNovetats(floor) }
                val seen = prefs.all.mapNotNull { (k, v) -> if (k.startsWith("w:") && v is Long) k.removePrefix("w:") to v else null }.toMap()
                if (isCompanionOrigin(source, epoch)) {
                    _windNews.value = WindNewsLogic.unseen(list, seen, floor)
                    _windNewsCount.value = WindNewsLogic.unseenCounts(list, seen, floor)
                    val arrived = WindNewsLogic.arrived(list, seen, floor, knownNews)
                    knownNews = WindNewsLogic.keys(list, seen, floor)
                    if (arrived.isNotEmpty()) {
                        loadWindThreads()
                        arrived.filter { _ventsOpen.value != "wind:" + it.wind }.maxByOrNull { it.ts }
                            ?.let { _windArrival.value = WindArrival(it.wind, it.name, it.text, it.messageId, System.currentTimeMillis()) }
                    }
                }
            } catch (_: Exception) {
                // Sense servidor o en mode local: cap novetat, cap soroll.
            }
        }
    }

    internal fun GregalViewModel.dismissWindArrival(a: WindArrival) { _windArrival.compareAndSet(a, null) }

    /** Tocar el bàner: el xat del vent, al missatge de la novetat. */
    internal fun GregalViewModel.openWindArrival(a: WindArrival) {
        _windArrival.compareAndSet(a, null)
        MessageFocus.open("wind:" + a.wind, a.messageId)
        openVentsChat("wind:" + a.wind)
    }

    internal fun GregalViewModel.markWindNewsSeen(id: String) {
        newsPrefs.edit().putLong("w:$id", System.currentTimeMillis() / 1000).apply()
        _windNews.value = _windNews.value - id
        _windNewsCount.value = _windNewsCount.value - id
    }

