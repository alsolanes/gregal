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

    internal fun GregalViewModel.loadAvui() {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val v = withContext(Dispatchers.IO) { c.api().avui() }
                if (_conn.value == c) { _avui.value = v; _avuiError.value = false; pollAvuiWhilePending(v) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value == c) _avuiError.value = true
            }
        }
    }

    /**
     * Una decisió sobre una targeta. La targeta canvia d'estat al moment (la
     * safata l'anima fora) i, si el servidor no ho accepta, torna on era.
     */
    internal fun GregalViewModel.avuiAct(id: String, action: String) {
        val c = _conn.value
        val before = _avui.value ?: return
        _avui.value = AvuiLogic.apply(before, id, action)
        viewModelScope.launch {
            val ok = try { withContext(Dispatchers.IO) { c.api().avuiAction(id, action) } } catch (e: Exception) {
                if (e is CancellationException) throw e
                false
            }
            if (_conn.value != c) return@launch
            if (!ok) _avui.value = AvuiLogic.revert(_avui.value ?: before, before, id)
            if (action == "resume") notify(appText(if (ok) "app.avui.resumed" else "app.avui.resumeError"))
        }
    }

    /**
     * Una acció de la targeta: obre la conversa amb el vent i li diu el que demana.
     * Si porta [AvuiAction.thread] (un fil obert, task 148), reprèn aquell fil i no hi envia res.
     */
    internal fun GregalViewModel.avuiRun(card: AvuiCard, action: AvuiAction) {
        if (card.wind.isBlank()) return
        if (action.thread.isNotBlank()) { resumeWindThread(card.wind, action.thread); return }
        openVentsChat("wind:" + card.wind)
        if (action.prompt.isNotBlank()) sendWindMessage(card.wind, avuiPrompt(card, action))
    }

    /**
     * La conversa no sap res de la targeta: només el títol no bastava i el vent
     * responia «no hi ha més detalls». S'hi afegeix el que la targeta ja diu.
     */
    internal fun GregalViewModel.avuiPrompt(card: AvuiCard, action: AvuiAction): String {
        val extra = listOf(card.why, card.body).map { it.trim() }
            .filter { it.isNotEmpty() && it != card.title && !action.prompt.contains(it) }
            .joinToString("\n")
            .take(700)
        if (extra.isEmpty()) return action.prompt
        val en = _idioma.value == "en"
        return action.prompt + "\n\n" + (if (en) "What the card says:" else "El que diu la targeta:") + "\n" + extra
    }

    /** Desa hores tranquil·les, mode tranquil i (si no és null) el que ha de tenir en compte el resum de demà. */
    internal fun GregalViewModel.saveAvuiSettings(next: AvuiSettings, tune: String? = null) {
        val c = _conn.value
        val before = _avui.value
        if (before != null) _avui.value = before.copy(settings = next.copy(tune = tune ?: before.settings.tune))
        viewModelScope.launch {
            try {
                val saved = withContext(Dispatchers.IO) { c.api().saveAvuiSettings(next, tune) }
                if (_conn.value == c) _avui.value?.let { _avui.value = it.copy(settings = saved) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value == c && before != null) _avui.value?.let { _avui.value = it.copy(settings = before.settings) }
            }
        }
    }

    /** On ets, per al temps de dalt d'«Avui». */
    internal fun GregalViewModel.setAvuiPlace(place: String) = avuiGlanceChange({ it }) { it.avuiPlace(place.trim()) }

    internal fun GregalViewModel.avuiFollow(kind: String, name: String) = avuiGlanceChange({ it }) { it.avuiFollow(kind, name.trim()) }

    /** Deixa de seguir: la targeta marxa al moment i torna si el servidor no ho accepta. */
    internal fun GregalViewModel.avuiUnfollow(id: String) = avuiGlanceChange({ v ->
        v.copy(settings = v.settings.copy(follows = v.settings.follows.filterNot { it.id == id }),
            glance = v.glance.copy(follows = v.glance.follows.filterNot { it.id == id }))
    }) { it.avuiUnfollow(id) }

    // Mentre es busca (un seguiment nou, el temps del lloc) la safata torna a mirar sola, uns minuts com a molt.
    internal fun GregalViewModel.pollAvuiWhilePending(v: AvuiView) {
        if (!GlanceLogic.pending(v)) { avuiPolls = 0; return }
        if (avuiPoll?.isActive == true || avuiPolls >= 20) return
        avuiPolls++
        avuiPoll = viewModelScope.launch { delay(15_000); loadAvui() }
    }

    /** Desa el canvi i torna a llegir la safata: la ullada nova (el temps del lloc, el que segueixes) la fa el servidor. */
    internal fun GregalViewModel.avuiGlanceChange(optimistic: (AvuiView) -> AvuiView, call: (GregalApi) -> AvuiSettings) {
        val c = _conn.value
        val before = _avui.value
        if (before != null) _avui.value = optimistic(before)
        viewModelScope.launch {
            try {
                val saved = withContext(Dispatchers.IO) { call(c.api()) }
                if (_conn.value != c) return@launch
                _avuiGlanceMsg.value = null
                avuiPolls = 0
                _avui.value?.let { _avui.value = it.copy(settings = saved) }
                loadAvui()
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value != c) return@launch
                if (before != null) _avui.value = before
                _avuiGlanceMsg.value = LocalLogic.serverMessage(e).ifBlank { tr(_idioma.value, "app.avui.glance.saveError") }
            }
        }
    }

