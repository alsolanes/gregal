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

    internal fun GregalViewModel.localCall(okMsg: String?, block: suspend (GregalApi) -> LocalInfo?) {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val v = withContext(Dispatchers.IO) { block(c.api()) }
                if (_conn.value == c) { if (v != null) _local.value = v; _localMsg.value = okMsg }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value == c) _localMsg.value = LocalLogic.serverMessage(e).ifBlank { tr(_idioma.value, "app.local.error") }
            }
        }
    }

    internal fun GregalViewModel.loadLocal() = localCall(null) { it.localInfo() }

    internal fun GregalViewModel.saveLocal(i: LocalInfo) {
        _localFound.value = null
        localCall(tr(_idioma.value, if (i.enabled) "app.local.saved" else "app.local.savedOff")) { it.saveLocalInfo(i) }
    }

    internal fun GregalViewModel.runLocal() = localCall(tr(_idioma.value, "app.local.running")) { it.localAction("run") }

    internal fun GregalViewModel.forgetLocal() {
        _localFound.value = null
        localCall(tr(_idioma.value, "app.local.forgotten")) { it.localAction("forget") }
    }

    /** Coordenades aproximades del mòbil → nom del lloc (el servidor no desa res). */
    internal fun GregalViewModel.locateLocal(lat: Double, lon: Double) {
        val c = _conn.value
        _localMsg.value = tr(_idioma.value, "app.local.locating")
        viewModelScope.launch {
            try {
                val place = withContext(Dispatchers.IO) { c.api().localLocate(lat, lon) }
                if (_conn.value == c) { _localFound.value = place; _localMsg.value = tr(_idioma.value, "app.local.found", place.label) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value == c) _localMsg.value = LocalLogic.serverMessage(e).ifBlank { tr(_idioma.value, "app.local.noLocation") }
            }
        }
    }

    /**
     * La ubicació del mòbil és la que mana (el servidor és a casa, el mòbil
     * va amb tu). Si «A prop teu» fa servir el lloc del mòbil i hi has donat
     * permís, en obrir l'app es torna a mirar (com a molt cada 3 h) i, si has
     * canviat de poble, es desa el nou nom. Res de coordenades al servidor.
     */
    internal fun GregalViewModel.refreshDeviceLocation(ctx: android.content.Context) {
        val prefs = ctx.getSharedPreferences("gregal_local", android.content.Context.MODE_PRIVATE)
        val now = System.currentTimeMillis()
        if (!LocalLogic.autoLocateDue(prefs.getLong("auto_at", 0L), now)) return
        val c = _conn.value
        viewModelScope.launch {
            val info = runCatching { withContext(Dispatchers.IO) { c.api().localInfo() } }.getOrNull() ?: return@launch
            if (!LocalLogic.followsDevice(info)) return@launch
            coarseLocation(ctx) { loc ->
                if (loc == null) return@coarseLocation
                prefs.edit().putLong("auto_at", now).apply()
                viewModelScope.launch {
                    try {
                        val place = withContext(Dispatchers.IO) { c.api().localLocate(loc.latitude, loc.longitude) }
                        if (_conn.value != c || place.label.isBlank() || place.label == info.place.label) return@launch
                        val saved = withContext(Dispatchers.IO) { c.api().saveLocalInfo(info.copy(place = place.copy(source = "device"))) }
                        if (_conn.value == c) _local.value = saved
                    } catch (e: Exception) {
                        if (e is CancellationException) throw e
                    }
                }
            }
        }
    }

    internal fun GregalViewModel.localMessage(msg: String?) { _localMsg.value = msg }

    /** «Prova-ho ara»: una mirada amb el formulari; es mostra allà mateix. */
    internal fun GregalViewModel.tryLocal(i: LocalInfo) {
        if (i.place.label.isBlank()) { _localMsg.value = tr(_idioma.value, "app.local.tryNeedPlace"); return }
        if (i.topics.isEmpty()) { _localMsg.value = tr(_idioma.value, "app.local.needTopic"); return }
        val c = _conn.value
        localTryJob?.cancel()
        _localMsg.value = null
        _localTry.value = LocalTryResult(place = i.place.label)
        localTryJob = viewModelScope.launch {
            try {
                val id = withContext(Dispatchers.IO) { c.api().localTryStart(i) }
                var misses = 0
                while (true) {
                    val r = try {
                        withContext(Dispatchers.IO) { c.api().localTry(id) }.also { misses = 0 }
                    } catch (e: Exception) {
                        if (e is CancellationException || LocalLogic.tryGivesUp(e, ++misses)) throw e
                        kotlinx.coroutines.delay(3000)
                        continue
                    }
                    if (_conn.value != c) return@launch
                    _localTry.value = r
                    if (r.state != "running") break
                    kotlinx.coroutines.delay(2000)
                }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value == c) {
                    _localTry.value = null
                    _localMsg.value = LocalLogic.serverMessage(e).ifBlank { tr(_idioma.value, "app.local.error") }
                }
            }
        }
    }

    internal fun GregalViewModel.loadConnections() {
        val c = _conn.value
        viewModelScope.launch {
            _connections.value = try { withContext(Dispatchers.IO) { c.api().getConnections() } } catch (e: Exception) {
                if (e is CancellationException) throw e
                null
            }
        }
    }

    /** Desa un canvi de connexions i torna a llegir l'estat; l'error es mostra a la targeta. */
    internal fun GregalViewModel.saveConnections(body: org.json.JSONObject, okText: String) {
        val c = _conn.value
        _connectionsMsg.value = "…"
        viewModelScope.launch {
            _connectionsMsg.value = try {
                withContext(Dispatchers.IO) { c.api().postConnections(body) }
                _connections.value = withContext(Dispatchers.IO) { c.api().getConnections() }
                okText
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                "⚠ " + e.message.orEmpty().substringAfter(": ").take(240)
            }
        }
    }

    internal fun GregalViewModel.testConnections() {
        val c = _conn.value
        _connectionsMsg.value = "…"
        viewModelScope.launch {
            _connectionsMsg.value = try { withContext(Dispatchers.IO) { c.api().testConnections() }.ifBlank { "—" } } catch (e: Exception) {
                if (e is CancellationException) throw e
                "⚠ " + e.message.orEmpty().take(240)
            }
        }
    }

    internal fun GregalViewModel.loadServerPowers() {
        val c = _conn.value
        viewModelScope.launch {
            _serverPowers.value = try { withContext(Dispatchers.IO) { c.api().getServerPowers() } } catch (e: Exception) {
                if (e is CancellationException) throw e
                null
            }
        }
    }

    internal fun GregalViewModel.setServerPowers(enabled: Boolean? = null, notes: String? = null, onDone: (Boolean) -> Unit = {}) {
        val c = _conn.value
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { c.api().setServerPowers(enabled, notes) }
                _serverPowers.value = withContext(Dispatchers.IO) { c.api().getServerPowers() }
                onDone(true)
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                companyError(e); onDone(false)
            }
        }
    }

    /** Crea un codi d'invitació (només l'admin d'un servidor amb comptes). */
    internal fun GregalViewModel.createInvitation(onCode: (Invitation) -> Unit) {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val inv = withContext(Dispatchers.IO) { c.api().createInvitation(baseUrlOf(c.host, c.port)) }
                if (inv.code.isNotBlank()) onCode(inv) else notify(appText("app.invite.failed", ""))
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                notify(appText("app.invite.failed", if ((e.message ?: "").contains("404")) appText("app.invite.notConfigured") else e.message.orEmpty().take(120)))
            }
        }
    }

    /** Hi ha un compte (usuari i contrasenya) obert en aquest servidor. */
    internal fun GregalViewModel.signedInWithAccount(): Boolean = !_conn.value.local && _conn.value.user.isNotBlank()

    /**
     * Surt del compte: tanca la sessió al servidor i oblida el token en
     * aquest mòbil. L'adreça i el nom es queden per tornar a entrar d'un toc.
     */
    internal fun GregalViewModel.signOut() {
        val c = _conn.value
        if (c.local || workPreventsOriginSwitch()) { if (!c.local) warnOriginBusy(); return }
        viewModelScope.launch(Dispatchers.IO) { runCatching { c.api().logout() } }
        prefsStore?.save(c.host, c.port, "", c.user)
        disconnect()
        _signInReason.value = appText("app.server.signedOut")
    }

    internal fun GregalViewModel.sessionExpired(base: String, token: String) {
        val c = _conn.value
        if (c.local || !_connected.value || c.token != token || baseUrlOf(c.host, c.port) != base) return
        prefsStore?.save(c.host, c.port, "", c.user)
        disconnect()
        _signInReason.value = appText(if (c.user.isBlank()) "app.server.keyRejected" else "app.server.sessionExpired")
    }

