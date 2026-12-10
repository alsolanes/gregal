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

    // --- sessions ---

    /** [quiet]: la portada de Codi les carrega de passada i, sense xarxa, no ha d'omplir-se d'avisos. */
    internal fun GregalViewModel.loadSessions(quiet: Boolean = false) {
        viewModelScope.launch {
            try {
                val api = _conn.value.api()
                val (sessions, active) = loadingOf("sessions") {
                    withContext(Dispatchers.IO) { api.getSessions() to api.getActive() }
                }
                _sessions.value = sessions
                _active.value = active
            } catch (e: Exception) { if (!quiet) notify(appText("app.status.sessionsLoad", e.message.orEmpty())) }
        }
    }

    /** Actualitza només la sessió que ocupa el worker, sense tocar el xat local. */
    internal fun GregalViewModel.loadActive() {
        viewModelScope.launch {
            try {
                _active.value = withContext(Dispatchers.IO) { _conn.value.api().getActive() }
            } catch (_: Exception) { /* una actualització visual no ha d'omplir el xat d'errors */ }
        }
    }

    /**
     * En local, recorda en quina conversa érem. Si el sistema mata l'app,
     * el backend mor amb ella (línia de vida) i el nou arrenca amb una
     * conversa buida: sense això, reobrir l'app semblava haver-ho perdut tot.
     */
    internal fun GregalViewModel.rememberLocalSession() {
        if (!_conn.value.local) return
        viewModelScope.launch {
            val cur = try {
                withContext(Dispatchers.IO) { _conn.value.api().getSessions() }.firstOrNull { it.current }
            } catch (_: Exception) { null } ?: return@launch
            prefsStore.localSession = cur.name
        }
    }

    /** Després d'un reinici del backend local, torna a la conversa d'abans. */
    internal fun GregalViewModel.restoreLocalSession() {
        if (!_conn.value.local || _msgs.value.isNotEmpty() || _sending.value) return
        val name = prefsStore.localSession
        if (name.isBlank()) return
        viewModelScope.launch {
            val known = try {
                withContext(Dispatchers.IO) { _conn.value.api().getSessions() }
            } catch (_: Exception) { return@launch }
            if (known.any { it.current && it.name == name }) return@launch
            if (known.none { it.name == name }) { prefsStore.localSession = ""; return@launch }
            // La pantalla ja l'ha triada la connexió (pot ser l'execució
            // d'una notificació de job): només es recupera la conversa.
            resumeSession(name, navigate = false)
        }
    }

    /**
     * El nom desat de la conversa de Codi d'aquest fil (el que obre /api/resume).
     * El servidor el diu a «done» i a les aprovacions; els avisos el porten
     * perquè tocar-los obri aquesta conversa i no la que hi hagi oberta.
     */
    @Volatile internal var codiConversa: String = ""

    internal fun GregalViewModel.noteConversation(name: String) { if (name.isNotBlank()) codiConversa = name }

    /** «code:<nom>» per als avisos, o buit si encara no se sap. */
    internal fun GregalViewModel.codiTarget(): String = codiConversa.takeIf { it.isNotBlank() }?.let { "code:$it" }
        ?: _codeChat.value.takeIf { it.startsWith("code:") && !it.startsWith("code:new") }.orEmpty()

    internal fun GregalViewModel.resumeSession(name: String, navigate: Boolean = true) {
        if (_conn.value.local) prefsStore.localSession = name
        viewModelScope.launch {
            try {
                val o = withContext(Dispatchers.IO) {
                    _conn.value.api().post("/api/resume", JSONObject().put("name", name))
                }
                val tr = o.optJSONArray("transcript")
                val serverMsgs = o.optInt("msgs", -1)
                val list = mutableListOf<ChatMsg>()
                if (tr != null) for (i in 0 until tr.length()) {
                    val m = tr.getJSONObject(i)
                    val role = m.optString("role")
                    val text = transcriptText(m.toString())
                    if ((role == "user" || role == "assistant") && text.isNotBlank()) {
                        list += ChatMsg(if (role == "user") "user" else "assistant", text)
                    }
                }
                _msgs.value = list
                _codeChat.value = "code:$name"
                codiConversa = name
                if (list.isEmpty() && serverMsgs > 0) {
                    notify(appText("app.status.sessionHidden", serverMsgs))
                }
                refresh()
                if (navigate) go(Screen.Chat)
            } catch (e: Exception) { notify(appText("app.status.sessionResume", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.newSession() {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().post("/api/new", JSONObject()) }
                if (_conn.value.local) prefsStore.localSession = ""
                _msgs.value = emptyList()
                _codeChat.value = "code:new${nextMsgId()}"
                codiConversa = ""
                refresh()
                go(Screen.Chat)
            } catch (e: Exception) { notify(appText("app.status.sessionNew", e.message.orEmpty())) }
        }
    }

