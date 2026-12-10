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

    /** Hi ha un servidor desat amb credencials (encara que ara siguis al mòbil). */
    internal fun GregalViewModel.hasSavedServer(): Boolean = prefsOrNull?.let { it.host.isNotBlank() && it.token.isNotBlank() } == true

    /** El nom curt del servidor desat («vents.exemple.cat»), per al selector. */
    internal fun GregalViewModel.savedServerName(): String = displayServerName(prefsOrNull?.host.orEmpty())

    /** Comprova (en 4 s com a molt) si el servidor desat respon amb la sessió desada. */
    internal fun GregalViewModel.checkServerReach() {
        val p = prefsOrNull ?: return
        if (!hasSavedServer()) { _serverReach.value = null; return }
        if (!_conn.value.local && _connected.value && !_offline.value) { _serverReach.value = true; return }
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) { pingServer(p.host, p.port, p.token) }
            _serverReach.value = ok
            if (ok && _offline.value) retryServerNow()
        }
    }

    /** El servidor contesta alguna cosa (encara que sigui un 401) en pocs segons. */
    internal fun GregalViewModel.serverAnswers(host: String, port: String): Boolean = try {
        val c = java.net.URL(baseUrlOf(host, port) + "/api/health").openConnection() as java.net.HttpURLConnection
        c.connectTimeout = 4_000
        c.readTimeout = 4_000
        try { c.responseCode !in setOf(502, 503, 504) } finally { c.disconnect() }
    } catch (_: Exception) { false }

    internal fun GregalViewModel.pingServer(host: String, port: String, token: String): Boolean = try {
        val c = java.net.URL(baseUrlOf(host, port) + "/api/me").openConnection() as java.net.HttpURLConnection
        c.connectTimeout = 4_000
        c.readTimeout = 4_000
        c.setRequestProperty("Authorization", "Bearer $token")
        try { c.responseCode == 200 } finally { c.disconnect() }
    } catch (_: Exception) { false }

    /**
     * Canvia d'un toc on viuen els vents: aquest mòbil o el servidor desat.
     * Abans calia obrir el menú, «Canvia de servidor» i tornar a escriure les
     * dades. Si el servidor no respon, no es marxa del mòbil: s'avisa i prou.
     * Sense servidor desat, s'obre la pantalla per afegir-ne un.
     */
    internal fun GregalViewModel.switchWhere(toServer: Boolean) {
        if (_switchingWhere.value || toServer == !_conn.value.local) return
        if (workPreventsOriginSwitch()) { warnOriginBusy(); return }
        if (!toServer) {
            useThisDevice()
            return
        }
        val p = prefsOrNull ?: return
        if (!hasSavedServer()) {
            p.target = Prefs.TARGET_REMOTE
            disconnect()
            return
        }
        _switchingWhere.value = true
        viewModelScope.launch {
            try {
                val ok = withContext(Dispatchers.IO) { pingServer(p.host, p.port, p.token) }
                _serverReach.value = ok
                if (!ok) {
                    notify(appText("app.where.serverDown", savedServerName()))
                    return@launch
                }
                useRemote(Conn(p.host, p.port, p.token, p.usuari))
                connect(retries = 2) { go(Screen.Company) }
            } finally {
                _switchingWhere.value = false
            }
        }
    }

    /** Engega (o reaprofita) el backend local i hi apunta la connexió. */
    internal suspend fun GregalViewModel.ensureLocal() {
        val r = LocalServer.ensure(appContext, _idioma.value)
        val c = _conn.value
        if (c.port != r.port.toString() || c.token != r.token) {
            _conn.value = c.copy(host = "127.0.0.1", port = r.port.toString(), token = r.token)
        }
    }

