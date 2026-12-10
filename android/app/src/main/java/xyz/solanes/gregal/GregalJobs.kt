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

    // --- jobs programats ---

    internal fun GregalViewModel.loadJobs() {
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
    internal fun GregalViewModel.openScreenFromNotification(name: String) {
        val screen = pantallaDeNotificacio(name) ?: return
        if (_connected.value) go(screen) else _openScreen.value = name
    }

    internal fun GregalViewModel.pantallaDeNotificacio(name: String): Screen? = when (name) {
        "chat" -> Screen.Chat
        "office" -> Screen.Office
        "jobs" -> Screen.Jobs
        "vents", "company" -> Screen.Company
        "feina" -> Screen.Feina
        else -> null
    }

    internal fun GregalViewModel.openRunFromNotification(id: String) {
        _openRun.value = id
        if (_connected.value) go(Screen.Jobs)
    }

    /**
     * Tocar un avís obre la conversa a la instància que la va provocar
     * (aquest mòbil o el servidor desat). Un origen desconegut o que ja no
     * està desat no s'obre enlloc: s'avisa i prou, mai sota la instància
     * actual. Canviar d'instància amb feina en marxa s'avisa i s'espera.
     */
    internal fun GregalViewModel.openConversationFromNotification(originId: String, target: String) {
        val p = prefsOrNull
        val conn = p?.let { NotificationOrigins.resolve(it, originId) }
        if (conn == null) {
            notify(NotificationOrigins.unavailableMessage(_idioma.value))
            return
        }
        val same = conn.local == _conn.value.local &&
            (conn.local || (conn.host == _conn.value.host && conn.port == _conn.value.port && conn.token == _conn.value.token))
        if (!same) {
            if (workPreventsOriginSwitch()) { warnOriginBusy(); return }
            if (conn.local) useThisDevice() else useRemote(conn)
        }
        when {
            target.startsWith("wind:") || target.startsWith("rot:") -> openVentsChat(target)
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
    internal fun GregalViewModel.openCodeConversationFromNotification(name: String) {
        if (name.isBlank()) { openScreenFromNotification("chat"); return }
        if (!_connected.value) { _openCode.value = name; return }
        // Una altra conversa es reprèn primer: si no es pot obrir (esborrada,
        // sense xarxa) et quedes on eres. Enrere torna on eres abans.
        if (isCurrentCodeConversation(name)) go(Screen.Chat) else resumeSession(name)
    }

    /** La conversa de Codi que es veu ara és [name]? */
    internal fun GregalViewModel.isCurrentCodeConversation(name: String): Boolean =
        name.isNotBlank() && (name == codiConversa || _codeChat.value == "code:$name")

    internal fun GregalViewModel.openRunShown() { _openRun.value = null }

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

    internal fun GregalViewModel.saveJob(j: JobItem) {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().saveJob(j) }
                loadJobs()
            } catch (e: Exception) { notify(appText("app.status.job", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.toggleJob(j: JobItem) = saveJob(j.copy(enabled = !j.enabled))

    internal fun GregalViewModel.deleteJob(id: String) {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().deleteJob(id) }
                loadJobs()
            } catch (e: Exception) { notify(appText("app.status.job", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.runJobNow(id: String, onDone: (ok: Boolean, message: String?) -> Unit = { _, _ -> }) {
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

    internal fun GregalViewModel.loadRuns(jobId: String = "") {
        viewModelScope.launch {
            try {
                _runs.value = loadingOf("runs") { withContext(Dispatchers.IO) { _conn.value.api().getRuns(jobId) } }
            } catch (e: Exception) { notify(appText("app.status.runs", e.message.orEmpty())) }
        }
    }
